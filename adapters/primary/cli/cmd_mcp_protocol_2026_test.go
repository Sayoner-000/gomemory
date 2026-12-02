package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mem/adapters/secondary/persistence"
	"mem/adapters/secondary/tokens"
	"mem/adapters/secondary/usage"
	"mem/application/ports"
	"mem/domain"
)

// HCD-073: contrato MCP 2026-07-28 de newMCPServer. Los tests hablan JSON-RPC
// crudo con el servidor real sobre tuberías en memoria, igual que el stdio de
// `mem mcp`, para ejercitar tanto la ruta sin estado (_meta en cada solicitud)
// como la ruta heredada con initialize.

const mcpProtocol2026 = "2026-07-28"

// versionesAnunciadas es la lista que go-sdk v1.8.0 anuncia y que gomemory
// mantiene a propósito (HCD-073, Q2).
var versionesAnunciadas = []string{"2026-07-28", "2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"}

// mcpRaw es un cliente JSON-RPC mínimo y síncrono sobre el servidor.
type mcpRaw struct {
	t    *testing.T
	w    io.WriteCloser
	r    *bufio.Reader
	next int
}

func conectarMCPRaw(t *testing.T, server *mcp.Server) *mcpRaw {
	t.Helper()
	clienteAServidorR, clienteAServidorW := io.Pipe()
	servidorAClienteR, servidorAClienteW := io.Pipe()
	ctx, cancel := context.WithCancel(context.Background())
	ss, err := server.Connect(ctx, &mcp.IOTransport{Reader: clienteAServidorR, Writer: servidorAClienteW}, nil)
	if err != nil {
		cancel()
		t.Fatalf("server.Connect: %v", err)
	}
	t.Cleanup(func() {
		_ = clienteAServidorW.Close()
		_ = servidorAClienteR.Close()
		_ = ss.Close()
		cancel()
	})
	return &mcpRaw{t: t, w: clienteAServidorW, r: bufio.NewReader(servidorAClienteR)}
}

// notify envía una notificación (sin id) y no espera respuesta.
func (m *mcpRaw) notify(method string, params map[string]any) {
	m.t.Helper()
	m.send(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
}

func (m *mcpRaw) send(msg map[string]any) {
	m.t.Helper()
	data, err := json.Marshal(msg)
	if err != nil {
		m.t.Fatalf("marshal: %v", err)
	}
	if _, err := m.w.Write(append(data, '\n')); err != nil {
		m.t.Fatalf("escribir al servidor: %v", err)
	}
}

// call envía una solicitud y devuelve "result" y "error" de su respuesta.
func (m *mcpRaw) call(method string, params map[string]any) (map[string]any, map[string]any) {
	m.t.Helper()
	m.next++
	id := m.next
	m.send(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
	hecho := make(chan map[string]any, 1)
	go func() {
		for {
			linea, err := m.r.ReadBytes('\n')
			if err != nil {
				hecho <- map[string]any{"_lectura": err.Error()}
				return
			}
			var resp map[string]any
			if json.Unmarshal(linea, &resp) != nil {
				continue
			}
			if got, ok := resp["id"].(float64); ok && int(got) == id {
				hecho <- resp
				return
			}
		}
	}()
	select {
	case resp := <-hecho:
		if e, ok := resp["_lectura"]; ok {
			m.t.Fatalf("leer respuesta de %s: %v", method, e)
		}
		result, _ := resp["result"].(map[string]any)
		errObj, _ := resp["error"].(map[string]any)
		return result, errObj
	case <-time.After(10 * time.Second):
		m.t.Fatalf("%s: sin respuesta en 10 s", method)
		return nil, nil
	}
}

// meta2026 es el _meta que cada solicitud 2026-07-28 lleva en lugar de initialize.
func meta2026() map[string]any {
	return map[string]any{
		"io.modelcontextprotocol/protocolVersion":    mcpProtocol2026,
		"io.modelcontextprotocol/clientCapabilities": map[string]any{},
	}
}

// con2026 añade el _meta sin estado a los parámetros de una solicitud.
func con2026(params map[string]any) map[string]any {
	out := map[string]any{"_meta": meta2026()}
	for k, v := range params {
		out[k] = v
	}
	return out
}

// initializeHeredado completa el apretón de manos de 2024-11-05..2025-11-25.
func (m *mcpRaw) initializeHeredado(version string) map[string]any {
	m.t.Helper()
	result, errObj := m.call("initialize", map[string]any{
		"protocolVersion": version,
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "hcd073", "version": "1"},
	})
	if errObj != nil {
		m.t.Fatalf("initialize %s: %v", version, errObj)
	}
	m.notify("notifications/initialized", map[string]any{})
	return result
}

// fixtureMCP2026 es un servidor real con una base temporal y una memoria
// sembrada, para comparar rutas sin compartir estado entre ellas.
type fixtureMCP2026 struct {
	root      string
	usageRepo ports.UsageRepository
	memoryID  int64
	raw       *mcpRaw
}

func nuevoFixtureMCP2026(t *testing.T, octopus bool) *fixtureMCP2026 {
	t.Helper()
	root := t.TempDir()
	if octopus {
		if err := persistence.WriteSettings(root, persistence.Settings{OctopusEnabled: true}); err != nil {
			t.Fatalf("WriteSettings: %v", err)
		}
	}
	db, err := persistence.Init(root)
	if err != nil {
		t.Fatalf("init db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	memRepo := persistence.NewMemoryRepository(db)
	id, err := memRepo.Insert(&domain.Memory{Project: "proj", Type: domain.Decision, Title: "decisión", Content: "contenido de la memoria sembrada"})
	if err != nil {
		t.Fatalf("sembrar memoria: %v", err)
	}
	usageRepo := persistence.NewUsageRepository(db)
	deps := &Deps{
		Root: root, Project: "proj",
		MemoryRepo:     memRepo,
		SessionRepo:    persistence.NewSessionRepository(db),
		SettingsRepo:   persistence.NewSettingsRepository(),
		UsageRepo:      usageRepo,
		UsageRecorder:  usage.NewRecorder(usageRepo, "proj", "mcp", func() string { return "" }),
		TokenCounter:   tokens.ApproximateTokenCounter{},
		ContextBuilder: contextBuilderFalso{salida: "contexto de prueba"},
	}
	return &fixtureMCP2026{root: root, usageRepo: usageRepo, memoryID: id, raw: conectarMCPRaw(t, newMCPServer(deps, root, "proj"))}
}

func nombresDeTools(t *testing.T, result map[string]any) []string {
	t.Helper()
	lista, _ := result["tools"].([]any)
	var out []string
	for _, item := range lista {
		if tool, ok := item.(map[string]any); ok {
			if name, ok := tool["name"].(string); ok {
				out = append(out, name)
			}
		}
	}
	sort.Strings(out)
	return out
}

func textosDe(result map[string]any) string {
	var b strings.Builder
	contenido, _ := result["content"].([]any)
	for _, c := range contenido {
		if m, ok := c.(map[string]any); ok {
			if s, ok := m["text"].(string); ok {
				b.WriteString(s)
			}
		}
	}
	return b.String()
}

// C-01: server/discover con _meta 2026-07-28 anuncia la versión y las instrucciones.
func TestMCP2026_DiscoverAnunciaVersionEInstrucciones(t *testing.T) {
	fx := nuevoFixtureMCP2026(t, false)
	result, errObj := fx.raw.call("server/discover", con2026(map[string]any{}))
	if errObj != nil {
		t.Fatalf("server/discover: %v", errObj)
	}
	versiones, _ := result["supportedVersions"].([]any)
	var got []string
	for _, v := range versiones {
		got = append(got, fmt.Sprint(v))
	}
	if !contieneTexto(got, mcpProtocol2026) {
		t.Fatalf("supportedVersions = %v, falta %s", got, mcpProtocol2026)
	}
	if instr, _ := result["instructions"].(string); !strings.Contains(instr, integrationVersionMarker) {
		t.Fatalf("instructions no contiene el marcador del protocolo %q", integrationVersionMarker)
	}
}

// C-02: tools/list y tools/call sin initialize; la lista depende solo del
// estado de Octopus.
func TestMCP2026_ToolsListYGetContextSinInitialize(t *testing.T) {
	for _, octopus := range []bool{false, true} {
		t.Run(fmt.Sprintf("octopus=%v", octopus), func(t *testing.T) {
			fx := nuevoFixtureMCP2026(t, octopus)
			lista, errObj := fx.raw.call("tools/list", con2026(map[string]any{}))
			if errObj != nil {
				t.Fatalf("tools/list: %v", errObj)
			}
			got := nombresDeTools(t, lista)
			want := append([]string(nil), domain.MCPToolsFor(octopus)...)
			sort.Strings(want)
			if strings.Join(got, ",") != strings.Join(want, ",") {
				t.Fatalf("tools/list = %v\nwant domain.MCPToolsFor(%v) = %v", got, octopus, want)
			}
			res, errObj := fx.raw.call("tools/call", con2026(map[string]any{"name": "get_context", "arguments": map[string]any{}}))
			if errObj != nil {
				t.Fatalf("tools/call get_context: %v", errObj)
			}
			if isErr, _ := res["isError"].(bool); isErr || !strings.Contains(textosDe(res), "contexto de prueba") {
				t.Fatalf("get_context sin initialize: isError=%v texto=%q", isErr, textosDe(res))
			}
		})
	}
}

// C-03: get_memory no se cuenta a sí misma, así que el middleware de uso la
// registra; la ruta sin estado debe dejar la misma telemetría que initialize.
func TestMCP2026_GetMemoryTelemetriaIgualQueInitialize(t *testing.T) {
	leerTelemetria := func(fx *fixtureMCP2026) (domain.UsageRecord, int) {
		t.Helper()
		recs, err := fx.usageRepo.Totals("proj")
		if err != nil {
			t.Fatalf("Totals: %v", err)
		}
		if len(recs) != 1 {
			t.Fatalf("registros de uso = %+v, quiero exactamente uno", recs)
		}
		return recs[0], footprintRead(fx.root)
	}
	args := func(fx *fixtureMCP2026) map[string]any {
		return map[string]any{"name": "get_memory", "arguments": map[string]any{"id": fx.memoryID}}
	}

	sinEstado := nuevoFixtureMCP2026(t, false)
	if _, errObj := sinEstado.raw.call("tools/call", con2026(args(sinEstado))); errObj != nil {
		t.Fatalf("get_memory 2026-07-28: %v", errObj)
	}
	uso2026, huella2026 := leerTelemetria(sinEstado)

	heredado := nuevoFixtureMCP2026(t, false)
	heredado.raw.initializeHeredado("2025-11-25")
	if _, errObj := heredado.raw.call("tools/call", args(heredado)); errObj != nil {
		t.Fatalf("get_memory con initialize: %v", errObj)
	}
	usoHeredado, huellaHeredada := leerTelemetria(heredado)

	if uso2026.Operation != domain.OpGetMemory {
		t.Fatalf("operación 2026 = %q, quiero %q", uso2026.Operation, domain.OpGetMemory)
	}
	if usoHeredado.Operation != domain.OpGetMemory {
		t.Fatalf("operación con initialize = %q, quiero %q", usoHeredado.Operation, domain.OpGetMemory)
	}
	if uso2026.BaselineTokens != usoHeredado.BaselineTokens || uso2026.EmittedTokens != usoHeredado.EmittedTokens {
		t.Fatalf("tokens 2026 raw/emitidos = %d/%d, con initialize = %d/%d",
			uso2026.BaselineTokens, uso2026.EmittedTokens, usoHeredado.BaselineTokens, usoHeredado.EmittedTokens)
	}
	if huella2026 <= 0 || huella2026 != huellaHeredada {
		t.Fatalf("huella 2026 = %d bytes, con initialize = %d bytes; deben coincidir y ser > 0", huella2026, huellaHeredada)
	}
}

// C-04: los clientes con initialize negocian cada versión heredada tal cual.
func TestMCPLegacy_InitializeNegociaCadaVersion(t *testing.T) {
	for _, version := range []string{"2024-11-05", "2025-03-26", "2025-06-18", "2025-11-25"} {
		t.Run(version, func(t *testing.T) {
			fx := nuevoFixtureMCP2026(t, false)
			result := fx.raw.initializeHeredado(version)
			if got, _ := result["protocolVersion"].(string); got != version {
				t.Fatalf("protocolVersion = %q, quiero %q", got, version)
			}
			caps, _ := result["capabilities"].(map[string]any)
			for _, nombre := range []string{"tools", "resources"} {
				cap, _ := caps[nombre].(map[string]any)
				if cap == nil || cap["listChanged"] != true {
					t.Fatalf("capabilities.%s = %v, quiero listChanged true", nombre, caps[nombre])
				}
			}
		})
	}
}

// C-05 y C-06: ningún resultado cacheable de la ruta 2026-07-28 se marca como
// público; la memoria del proyecto no debe quedar en cachés compartidas.
func TestMCP2026_CacheScopePrivado(t *testing.T) {
	fx := nuevoFixtureMCP2026(t, false)
	casos := []struct {
		metodo string
		params map[string]any
	}{
		{"server/discover", map[string]any{}},
		{"tools/list", map[string]any{}},
		{"resources/list", map[string]any{}},
		{"resources/templates/list", map[string]any{}},
		{"resources/read", map[string]any{"uri": "mem://context"}},
		{"resources/read", map[string]any{"uri": fmt.Sprintf("mem://memory/%d", fx.memoryID)}},
	}
	for _, c := range casos {
		nombre := c.metodo
		if uri, ok := c.params["uri"].(string); ok {
			nombre += " " + uri
		}
		t.Run(nombre, func(t *testing.T) {
			result, errObj := fx.raw.call(c.metodo, con2026(c.params))
			if errObj != nil {
				t.Fatalf("%s: %v", c.metodo, errObj)
			}
			if scope, _ := result["cacheScope"].(string); scope != "private" {
				t.Fatalf("cacheScope = %q, quiero \"private\"", scope)
			}
			if ttl, ok := result["ttlMs"].(float64); !ok || ttl != 0 {
				t.Fatalf("ttlMs = %v, quiero 0", result["ttlMs"])
			}
		})
	}
}

// C-07: el servidor no anuncia logging (obsoleto en 2026-07-28 y sin uso en
// gomemory), conserva tools y resources, y anuncia exactamente las cinco
// versiones del SDK.
func TestMCP_CapacidadesSinLoggingYCincoVersiones(t *testing.T) {
	comprobar := func(t *testing.T, caps map[string]any) {
		t.Helper()
		if _, hay := caps["logging"]; hay {
			t.Fatalf("capabilities anuncia logging: %v", caps)
		}
		for _, nombre := range []string{"tools", "resources"} {
			cap, _ := caps[nombre].(map[string]any)
			if cap == nil || cap["listChanged"] != true {
				t.Fatalf("capabilities.%s = %v, quiero listChanged true", nombre, caps[nombre])
			}
		}
	}

	t.Run("server/discover", func(t *testing.T) {
		fx := nuevoFixtureMCP2026(t, false)
		result, errObj := fx.raw.call("server/discover", con2026(map[string]any{}))
		if errObj != nil {
			t.Fatalf("server/discover: %v", errObj)
		}
		caps, _ := result["capabilities"].(map[string]any)
		comprobar(t, caps)
		var got []string
		versiones, _ := result["supportedVersions"].([]any)
		for _, v := range versiones {
			got = append(got, fmt.Sprint(v))
		}
		if strings.Join(got, ",") != strings.Join(versionesAnunciadas, ",") {
			t.Fatalf("supportedVersions = %v, quiero %v", got, versionesAnunciadas)
		}
	})

	t.Run("initialize", func(t *testing.T) {
		fx := nuevoFixtureMCP2026(t, false)
		result := fx.raw.initializeHeredado("2025-11-25")
		caps, _ := result["capabilities"].(map[string]any)
		comprobar(t, caps)
	})
}

// C-08: un cliente heredado que aún pide logging/setLevel recibe una respuesta
// de éxito vacía (comportamiento de go-sdk v1.8.0) y su sesión sigue viva. Si
// una versión futura del SDK cambia esa respuesta, este test debe fallar.
func TestMCPLegacy_SetLevelSinCapacidadLogging(t *testing.T) {
	fx := nuevoFixtureMCP2026(t, false)
	fx.raw.initializeHeredado("2024-11-05")

	result, errObj := fx.raw.call("logging/setLevel", map[string]any{"level": "info"})
	if errObj != nil || result == nil || len(result) != 0 {
		t.Fatalf("logging/setLevel = result %v, error %v; quiero una respuesta de éxito vacía", result, errObj)
	}

	lista, errObj := fx.raw.call("tools/list", map[string]any{})
	if errObj != nil {
		t.Fatalf("tools/list tras setLevel: %v", errObj)
	}
	got := nombresDeTools(t, lista)
	want := append([]string(nil), domain.MCPToolsFor(false)...)
	sort.Strings(want)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("tools/list tras setLevel = %v, quiero %v", got, want)
	}
}

func contieneTexto(lista []string, buscado string) bool {
	for _, s := range lista {
		if s == buscado {
			return true
		}
	}
	return false
}
