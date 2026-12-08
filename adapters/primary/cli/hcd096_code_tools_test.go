package cli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mem/adapters/secondary/clock"
	"mem/adapters/secondary/codegraph/codegraphcli"
	"mem/adapters/secondary/compression/native"
	"mem/adapters/secondary/persistence"
	"mem/application/ports"
	"mem/domain"
)

func setupHCD096GoProject(t *testing.T) (string, *Deps, func(string, map[string]any) string) {
	t.Helper()
	root := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module demo\n\ngo 1.22\n")
	write("app/app.go", `package app

type Servicio struct{}

func (Servicio) Ejecutar() string { return Saludo("mundo") }

func Saludo(nombre string) string { return nombre }

func Usar() string {
	var s Servicio
	return s.Ejecutar()
}
`)
	db, err := persistence.Init(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	deps := &Deps{Root: root, Project: "proj", CodeGraphRepo: persistence.NewCodeGraphRepository(db)}
	cs := connectMCPTestSession(t, deps, root, "proj")
	call := func(tool string, args map[string]any) string {
		t.Helper()
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
		if err != nil || res.IsError {
			t.Fatalf("%s: err=%v res=%s", tool, err, toolText(res))
		}
		return toolText(res)
	}
	if got := call("index_project", map[string]any{"force": true}); !strings.Contains(got, "Índice actualizado") {
		t.Fatalf("index_project: %q", got)
	}
	return root, deps, call
}

func TestHCD096GetSymbolAvisoMetodosSinResolver(t *testing.T) {
	_, _, call := setupHCD096GoProject(t)

	got := call("get_symbol", map[string]any{"name": "Servicio.Ejecutar"})
	if !strings.Contains(got, "relaciones de métodos no están resueltas en el índice propio") {
		t.Fatalf("get_symbol sobre un método desde el índice propio debe avisar que no resuelve relaciones de métodos:\n%s", got)
	}
	if !strings.Contains(got, "Ubicación: app/app.go") {
		t.Fatalf("get_symbol debe conservar sus encabezados actuales:\n%s", got)
	}
}

func TestHCD096ListDependenciesAvisoMetodos(t *testing.T) {
	_, _, call := setupHCD096GoProject(t)

	for _, dir := range []string{"in", "out", "both"} {
		got := call("list_dependencies", map[string]any{"name": "Servicio.Ejecutar", "direction": dir})
		if !strings.Contains(got, "relaciones de métodos no están resueltas en el índice propio") {
			t.Fatalf("list_dependencies (direction=%s) sobre un método debe avisar:\n%s", dir, got)
		}
	}
}

type fakeCodeRelations struct {
	searchFn func(ctx context.Context, query string, limit int) (ports.CodeSearchResult, error)
	symbolFn func(ctx context.Context, name string, includeBody bool) (ports.CodeSymbolResult, error)
}

func (f *fakeCodeRelations) SearchSymbols(ctx context.Context, query string, limit int) (ports.CodeSearchResult, error) {
	if f.searchFn != nil {
		return f.searchFn(ctx, query, limit)
	}
	return ports.CodeSearchResult{}, ports.ErrRelationsUnavailable
}

func (f *fakeCodeRelations) SymbolDetails(ctx context.Context, name string, includeBody bool) (ports.CodeSymbolResult, error) {
	if f.symbolFn != nil {
		return f.symbolFn(ctx, name, includeBody)
	}
	return ports.CodeSymbolResult{}, ports.ErrRelationsUnavailable
}

type spyCompressor struct {
	lastInput string
	lastKeep  []string
	called    int
}

func (s *spyCompressor) Compress(input string, opts ports.CompressionOptions) (ports.CompressionResult, error) {
	s.called++
	s.lastInput = input
	s.lastKeep = append([]string(nil), opts.Keep...)
	// Simular compresión en nivel max que omite contenido pero respeta Keep.
	return ports.CompressionResult{
		Content:    input,
		Refs:       nil,
		Compressed: false,
	}, nil
}

func TestHCD096GetSymbolIncludeBody(t *testing.T) {
	root, deps, _ := setupHCD096GoProject(t)
	bodyText := "111\tfunc resetDeliveries(deps *Deps) {\n112\t\treturn\n113\t}"
	spy := &spyCompressor{}
	deps.CompressionLevel = ports.CompressionMax
	deps.Compressor = spy
	deps.CodeRelations = &fakeCodeRelations{
		symbolFn: func(_ context.Context, name string, includeBody bool) (ports.CodeSymbolResult, error) {
			d := ports.CodeSymbolDetail{
				Kind:      "function",
				Name:      name,
				File:      "adapters/primary/cli/context_output.go",
				Line:      111,
				Signature: "(deps *Deps)",
				Callers:   []ports.CodeRelation{{Kind: "function", Name: "hookPostCompact", File: "adapters/primary/cli/cmd_hook.go", Line: 450}},
			}
			if includeBody {
				d.Body = bodyText
			}
			return ports.CodeSymbolResult{Symbols: []ports.CodeSymbolDetail{d}}, nil
		},
	}

	cs := connectMCPTestSession(t, deps, root, "proj")
	call := func(args map[string]any) string {
		t.Helper()
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "get_symbol", Arguments: args})
		if err != nil || res.IsError {
			t.Fatalf("get_symbol: err=%v res=%s", err, toolText(res))
		}
		return toolText(res)
	}

	without := call(map[string]any{"name": "resetDeliveries"})
	withFalse := call(map[string]any{"name": "resetDeliveries", "include_body": false})
	if without != withFalse {
		t.Fatalf("sin include_body debe ser idéntico a include_body=false:\nsin:\n%s\nfalse:\n%s", without, withFalse)
	}
	if strings.Contains(without, "111\tfunc resetDeliveries") {
		t.Fatalf("sin include_body no debe incluir el cuerpo:\n%s", without)
	}

	withTrue := call(map[string]any{"name": "resetDeliveries", "include_body": true})
	if !strings.Contains(withTrue, bodyText) {
		t.Fatalf("include_body=true debe devolver el cuerpo numerado:\n%s", withTrue)
	}
	if strings.Contains(withTrue, "⟦mem⟧") {
		t.Fatalf("el cuerpo numerado no debe llevar marcas de omisión:\n%s", withTrue)
	}
	if spy.called == 0 {
		t.Fatal("get_symbol debe pasar la parte estructural por compressDeliveredContext en nivel max")
	}
	if strings.Contains(spy.lastInput, "111\tfunc resetDeliveries") {
		t.Fatalf("el cuerpo no debe pasar por el compresor; recibido:\n%s", spy.lastInput)
	}
	if len(spy.lastKeep) == 0 {
		t.Fatal("las líneas de relación deben pasarse como literales keep al compresor")
	}
}

func repoRootForHCD096(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Clean(filepath.Join(wd, "..", "..", ".."))
	if _, err := os.Stat(filepath.Join(root, ".codegraph")); err != nil {
		t.Skip("este entorno no tiene .codegraph/ inicializado")
	}
	if _, err := exec.LookPath("codegraph"); err != nil {
		t.Skip("codegraph no está en PATH")
	}
	return root
}

func TestHCD096GetSymbolCodegraphRepo(t *testing.T) {
	repoRoot := repoRootForHCD096(t)
	dbRoot := t.TempDir()
	db, err := persistence.Init(dbRoot)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	prov := codegraphcli.New(repoRoot, filepath.Join(repoRoot, ".memory"), "codegraph")
	engine := native.NewEngine(persistence.NewOriginalStoreRepository(db, clock.SystemClock{}, 100, 3600), nil, nil, "proj")

	for _, tc := range []struct {
		name  string
		level ports.CompressionLevel
	}{
		{"default", ports.CompressionStructural},
		{"max", ports.CompressionMax},
	} {
		t.Run(tc.name, func(t *testing.T) {
			deps := &Deps{
				Root:             repoRoot,
				Project:          "proj",
				CodeGraphRepo:    persistence.NewCodeGraphRepository(db),
				CodeRelations:    prov,
				Compressor:       engine,
				CompressionLevel: tc.level,
			}
			cs := connectMCPTestSession(t, deps, repoRoot, "proj")
			call := func(name string) string {
				t.Helper()
				res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "get_symbol", Arguments: map[string]any{"name": name}})
				if err != nil || res.IsError {
					t.Fatalf("get_symbol(%s): err=%v res=%s", name, err, toolText(res))
				}
				return toolText(res)
			}

			// 1) Provider.Refresh: mismos llamadores que `codegraph callers Refresh --file ...`
			refOut, err := exec.Command("codegraph", "callers", "-p", repoRoot, "-f", "adapters/secondary/codegraph/codegraphcli/provider.go", "Refresh").Output()
			if err != nil {
				t.Fatalf("codegraph callers Refresh: %v", err)
			}
			gotRefresh := call("Provider.Refresh")
			for _, want := range []string{"TestLiveCodeGraph_RefrescaIndiceInstalado", "TestRefresh_InicializaAutonomamenteProyectoNuevo"} {
				if strings.Contains(string(refOut), want) && !strings.Contains(gotRefresh, want) {
					t.Fatalf("Provider.Refresh omite el llamador %q:\n%s", want, gotRefresh)
				}
			}

			// 2) ExpandRules.Evaluate: mismos llamadores que codegraph callers + interfaz + Run vía interfaz
			gotEval := call("ExpandRules.Evaluate")
			for _, want := range []string{
				"application/usecases/expand_hook.go:21",
				"Run",
				"application/usecases/expand_hook.go",
				"vía interfaz",
			} {
				if !strings.Contains(gotEval, want) {
					t.Fatalf("ExpandRules.Evaluate sin %q:\n%s", want, gotEval)
				}
			}
		})
	}
}

func TestHCD096GetSymbolTamano(t *testing.T) {
	repoRoot := repoRootForHCD096(t)
	dbRoot := t.TempDir()
	db, err := persistence.Init(dbRoot)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	prov := codegraphcli.New(repoRoot, filepath.Join(repoRoot, ".memory"), "codegraph")
	deps := &Deps{
		Root:          repoRoot,
		Project:       "proj",
		CodeGraphRepo: persistence.NewCodeGraphRepository(db),
		CodeRelations: prov,
	}
	cs := connectMCPTestSession(t, deps, repoRoot, "proj")
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "get_symbol", Arguments: map[string]any{"name": "resetDeliveries"}})
	if err != nil || res.IsError {
		t.Fatalf("get_symbol(resetDeliveries): err=%v res=%s", err, toolText(res))
	}
	got := toolText(res)
	t.Logf("resetDeliveries get_symbol = %d caracteres (referencia: 849 índice propio, 2068 codegraph_explore)", len(got))
	if len(got) > 1200 {
		t.Fatalf("get_symbol(resetDeliveries) supera 1200 caracteres (%d):\n%s", len(got), got)
	}
	if strings.Contains(got, "func resetDeliveries(") {
		t.Fatalf("get_symbol sin include_body no debe incluir cuerpos:\n%s", got)
	}
	for _, want := range []string{"hookPostCompact", "hookPreCompact", "entregaContextoDeArranqueLimit"} {
		if !strings.Contains(got, want) {
			t.Fatalf("get_symbol(resetDeliveries) omite %q:\n%s", want, got)
		}
	}
}

func TestHCD096SearchCodeMultilenguaje(t *testing.T) {
	repoRoot := repoRootForHCD096(t)
	dbRoot := t.TempDir()
	db, err := persistence.Init(dbRoot)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	prov := codegraphcli.New(repoRoot, filepath.Join(repoRoot, ".memory"), "codegraph")
	deps := &Deps{
		Root:          repoRoot,
		Project:       "proj",
		CodeGraphRepo: persistence.NewCodeGraphRepository(db),
		CodeRelations: prov,
	}
	cs := connectMCPTestSession(t, deps, repoRoot, "proj")
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "search_code", Arguments: map[string]any{"query": "queueExpand", "limit": 10}})
	if err != nil || res.IsError {
		t.Fatalf("search_code(queueExpand): err=%v res=%s", err, toolText(res))
	}
	got := toolText(res)
	for _, want := range []string{
		"function queueExpand — infrastructure/plugin/opencode/gomemory.ts:110",
		"specs/032-opencode-v2-plugin-compat/baseline/gomemory.v1.ts:101",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("search_code(queueExpand) sin %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "[") {
		t.Fatalf("search_code desde codegraph no debe incluir [ID] del índice propio:\n%s", got)
	}
}

func TestHCD096RespaldoSinCodegraph(t *testing.T) {
	t.Run("codegraph ausente", func(t *testing.T) {
		_, _, call := setupHCD096GoProject(t)

		s := call("search_code", map[string]any{"query": "Saludo"})
		if !strings.Contains(s, "Saludo") || !strings.Contains(s, "índice propio") {
			t.Fatalf("search_code sin codegraph debe responder desde el índice propio con aviso:\n%s", s)
		}
		g := call("get_symbol", map[string]any{"name": "Saludo"})
		if !strings.Contains(g, "Ubicación: app/app.go") || !strings.Contains(g, "índice propio") {
			t.Fatalf("get_symbol sin codegraph debe responder desde el índice propio con aviso:\n%s", g)
		}
	})

	t.Run("fallo de codegraph", func(t *testing.T) {
		root, deps, _ := setupHCD096GoProject(t)
		deps.CodeRelations = &fakeCodeRelations{
			searchFn: func(context.Context, string, int) (ports.CodeSearchResult, error) {
				return ports.CodeSearchResult{}, errors.New("writer lock held")
			},
			symbolFn: func(context.Context, string, bool) (ports.CodeSymbolResult, error) {
				return ports.CodeSymbolResult{}, errors.New("writer lock held")
			},
		}
		cs := connectMCPTestSession(t, deps, root, "proj")
		call := func(tool string, args map[string]any) string {
			t.Helper()
			res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: tool, Arguments: args})
			if err != nil || res.IsError {
				t.Fatalf("%s: err=%v res=%s", tool, err, toolText(res))
			}
			return toolText(res)
		}

		s := call("search_code", map[string]any{"query": "Saludo"})
		if !strings.Contains(s, "writer lock held") || !strings.Contains(s, "Saludo") {
			t.Fatalf("search_code tras fallo debe explicar el fallo y responder desde el índice propio:\n%s", s)
		}
		g := call("get_symbol", map[string]any{"name": "Servicio.Ejecutar"})
		if !strings.Contains(g, "writer lock held") || !strings.Contains(g, "relaciones de métodos no están resueltas en el índice propio") {
			t.Fatalf("get_symbol tras fallo debe explicar el fallo y avisar relaciones de métodos:\n%s", g)
		}
	})
}

type uninitProviderSpy struct {
	fakeCodeRelations
	refreshCalls int
}

func (u *uninitProviderSpy) Name() string { return "codegraph" }
func (u *uninitProviderSpy) Snapshot() domain.CodeProviderSnapshot {
	return domain.CodeProviderSnapshot{}
}
func (u *uninitProviderSpy) MaybeRefresh() { u.refreshCalls++ }

func TestHCD096InicializacionRaizSegura(t *testing.T) {
	runCase := func(t *testing.T, root string, wantCalls int) {
		t.Helper()
		db, err := persistence.Init(root)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = db.Close() })
		spy := &uninitProviderSpy{
			fakeCodeRelations: fakeCodeRelations{
				symbolFn: func(context.Context, string, bool) (ports.CodeSymbolResult, error) {
					return ports.CodeSymbolResult{}, ports.ErrRelationsNotInitialized
				},
			},
		}
		deps := &Deps{
			Root:          root,
			Project:       "proj",
			CodeGraphRepo: persistence.NewCodeGraphRepository(db),
			CodeRelations: spy,
			CodeProviders: []ports.CodeGraphProvider{spy},
		}
		cs := connectMCPTestSession(t, deps, root, "proj")
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "get_symbol", Arguments: map[string]any{"name": "Saludo"}})
		if err != nil || res.IsError {
			t.Fatalf("get_symbol: err=%v res=%s", err, toolText(res))
		}
		if !strings.Contains(toolText(res), "índice propio") {
			t.Fatalf("sin .codegraph/ debe responder desde el índice propio con aviso:\n%s", toolText(res))
		}
		if spy.refreshCalls != wantCalls {
			t.Fatalf("MaybeRefresh llamadas = %d, esperado %d (root=%s)", spy.refreshCalls, wantCalls, root)
		}
	}

	// Aparta el directorio temporal del sistema de las raíces de prueba. En
	// Windows os.TempDir() lee TMP/TEMP, no TMPDIR.
	setOtherTemp := func(t *testing.T) {
		t.Helper()
		otherTmp := t.TempDir()
		for _, k := range []string{"TMPDIR", "TMP", "TEMP"} {
			t.Setenv(k, otherTmp)
		}
	}

	t.Run("temporal no inicializa", func(t *testing.T) {
		dir := t.TempDir()
		_ = exec.Command("git", "-C", dir, "init", "-q").Run()
		runCase(t, dir, 0)
	})

	t.Run("HOME no inicializa", func(t *testing.T) {
		dir := t.TempDir()
		setOtherTemp(t)
		t.Setenv("HOME", dir)
		t.Setenv("USERPROFILE", dir)
		_ = exec.Command("git", "-C", dir, "init", "-q").Run()
		runCase(t, dir, 0)
	})

	t.Run("sin git no inicializa", func(t *testing.T) {
		dir := t.TempDir()
		setOtherTemp(t)
		runCase(t, dir, 0)
	})

	t.Run("raiz git segura si inicializa", func(t *testing.T) {
		dir := t.TempDir()
		setOtherTemp(t)
		if err := exec.Command("git", "-C", dir, "init", "-q").Run(); err != nil {
			t.Fatalf("git init: %v", err)
		}
		runCase(t, dir, 1)
	})
}
