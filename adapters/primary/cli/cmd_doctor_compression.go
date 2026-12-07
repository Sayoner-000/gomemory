package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"mem/adapters/primary/setup"
	"mem/application/ports"
	"mem/application/usecases"
	"mem/domain"
)

// codexInstalledVersion es la sonda de versión de Codex; las pruebas la sustituyen.
var codexInstalledVersion = setup.CodexInstalledVersion

// codexShellHookState describe el hook shell de Codex para la versión instalada
// (HCD-076): solo una versión con contrato observado puede actuar.
func codexShellHookState(registered bool) string {
	v := codexInstalledVersion()
	switch {
	case v == "":
		return "Codex no detectado"
	case !setup.CodexShellFeedbackVersionSupported(v):
		return v + " no verificada para el hook shell: no se registra ni actúa"
	case registered:
		return v + " verificada; hook shell registrado; requiere confianza del host; no cubre MCP ni historial"
	default:
		return v + " verificada; hook shell no registrado (ejecuta mem install)"
	}
}

// doctorCompressionJSON es la sección «Compresión» de `mem doctor` (feature
// 033, FR-029), también bajo la clave "compression" de --json.
type doctorCompressionJSON struct {
	Level          string                                `json:"level"`
	Origin         string                                `json:"origin"`
	OriginalsBytes int64                                 `json:"originals_bytes"`
	OriginalsMax   int64                                 `json:"originals_max_bytes"`
	OriginalsRefs  int                                   `json:"originals_refs"`
	NearLimit      bool                                  `json:"near_limit"`
	StoreWritable  bool                                  `json:"store_writable"`
	ToolOutput     map[string]string                     `json:"tool_output_hooks"`
	Mechanisms     map[string]string                     `json:"mechanisms"`
	Tuning         []string                              `json:"tuning"`
	Problems       []string                              `json:"problems"`
	Coverage       []ports.CompressionCoverageAssessment `json:"coverage"`
}

// Estado del hook de salidas por runtime. Los valores de Codex y OpenCode
// reflejan lo verificado contra los binarios (research R11, tarea T062).
func toolOutputHookStates(root string, enabled bool) map[string]string {
	states := map[string]string{"agy": "no disponible: PostToolUse de agy no entrega la salida", "claude": "inactivo", "codex": "solo en origen; sustitución externa deshabilitada por gomemory; soporte del host actual sin verificar (rechazo histórico en Codex 0.159.0)", "opencode": "inactivo"}
	if !enabled {
		// HCD-076 (C-08): el ajuste afecta también a Claude Code y OpenCode, así
		// que no se activa solo; con una versión verificada se indica cómo.
		if v := codexInstalledVersion(); v != "" && setup.CodexShellFeedbackVersionSupported(v) {
			states["codex"] = v + " verificada para el hook shell; compresión de salidas desactivada en el proyecto: actívala con `mem settings --tool-output-compression` y `mem install` (afecta también a Claude Code y OpenCode)"
		}
		return states
	}
	if data, err := os.ReadFile(filepath.Join(root, ".claude", "settings.json")); err == nil && strings.Contains(string(data), "hook tool-output claude") {
		states["claude"] = "activo"
	} else {
		states["claude"] = "no registrado (ejecuta mem install)"
	}
	// La política local no es una prueba del soporte del host instalado.
	// El rechazo histórico no se extrapola a otra versión ni superficie.
	if home, err := os.UserHomeDir(); err == nil {
		data, _ := os.ReadFile(filepath.Join(home, ".codex", "config.toml"))
		shell := strings.Contains(string(data), "hook tool-output codex-shell")
		states["codex"] = codexShellHookState(shell)
		if !shell && strings.Contains(string(data), "hook tool-output codex") {
			states["codex"] += " · hook antiguo registrado: ejecuta mem install para retirarlo"
		}
	}
	states["opencode"] = "activo (best-effort: emite reescritura, la sustitución depende del runtime)"
	return states
}

// codexExternalOutputMechanism describe la cobertura de salidas externas en
// Codex. El límite MCP queda documentado (HCD-076, Q2): el host no admite
// reescribir salidas MCP de terceros.
func codexExternalOutputMechanism() string {
	if codexInstalledVersion() == "" {
		return "Codex no detectado; no se infiere cobertura por registro o ejecución de hooks"
	}
	return "Codex: salidas de Bash comprimibles con el hook shell solo en versiones verificadas; las salidas MCP ajenas (p. ej. codegraph_explore) llegan sin comprimir porque el host no admite reescribirlas; no se infiere cobertura por registro o ejecución de hooks"
}

func buildDoctorCompression(deps *Deps, root string) doctorCompressionJSON {
	var st ports.SettingsData
	if deps.SettingsRepo != nil {
		st = deps.SettingsRepo.Read(root)
	}
	out := doctorCompressionJSON{
		Level:      domain.ParseCompressionLevel(st.ContextCompressionLevel, st.ContextCompressionDisabled),
		ToolOutput: toolOutputHookStates(root, st.ToolOutputCompression),
		Coverage:   usecases.BuildCompressionCoverageMatrix(deps.CompressionCoverage),
		Tuning:     []string{},
		Problems:   []string{},
		Mechanisms: map[string]string{
			"own_output":              "configurado por el nivel de compresión; comprime antes de entregar; no demuestra ahorro de una sesión",
			"selection":               "pack_build selecciona candidatos por consulta y presupuesto; no equivale a compresión del mismo contenido",
			"session_delta":           "deduplicación de contexto y búsquedas en nivel max; full evita el delta; se reinicia tras compactación",
			"external_output":         codexExternalOutputMechanism(),
			"conversation_compaction": "gestionada por el host; gomemory recupera contexto, no reemplaza la compactación del modelo",
		},
	}
	switch {
	case st.ContextCompressionLevel != "":
		out.Origin = "ajuste"
	case st.ContextCompressionDisabled:
		out.Origin = "heredado (context_compression_disabled)"
	default:
		out.Origin = "por defecto"
	}
	out.OriginalsMax = domain.EffectiveOriginalsMaxBytes(st.CompressionOriginalsMaxMB)
	ctx, cancel := context.WithTimeout(context.Background(), 4*domain.StoreTimeout)
	defer cancel()
	if deps.OriginalStore != nil {
		if b, n, err := deps.OriginalStore.Usage(ctx); err == nil {
			out.OriginalsBytes, out.OriginalsRefs = b, n
			out.NearLimit = b*10 >= out.OriginalsMax*9
		}
		// Sonda sin efecto: el diagnóstico no purga ni expulsa originales (HCD-086).
		if err := deps.OriginalStore.CheckWritable(ctx); err == nil {
			out.StoreWritable = true
		}
	}
	if out.Level == domain.CompressionLevelMax && !out.StoreWritable {
		out.Problems = append(out.Problems, "nivel max con el almacén de originales no escribible: toda compresión degradará a structural")
	}
	if out.NearLimit {
		out.Problems = append(out.Problems, "almacén de originales al 90 % del tope: ejecuta mem pack purge o sube compression_originals_max_mb")
	}
	if deps.CompressionTuning != nil {
		if list, err := deps.CompressionTuning.List(ctx, deps.Project); err == nil {
			for _, e := range list {
				out.Tuning = append(out.Tuning, fmt.Sprintf("%s: agresividad %d (%s)", e.ContentType, e.Aggressiveness, e.Reason))
			}
		}
	}
	return out
}

func printDoctorCompression(c doctorCompressionJSON) {
	humanln("\nCompresión:")
	humanf("  nivel: %s (%s)\n", c.Level, c.Origin)
	humanf("  originales: %.1f MB de %.0f MB · %d refs · escribible: %v\n", float64(c.OriginalsBytes)/(1<<20), float64(c.OriginalsMax)/(1<<20), c.OriginalsRefs, c.StoreWritable)
	for _, rt := range []string{"claude", "codex", "opencode", "agy"} {
		humanf("  hook de salidas (%s): %s\n", rt, c.ToolOutput[rt])
	}
	for _, mechanism := range []string{"own_output", "selection", "session_delta", "external_output", "conversation_compaction"} {
		humanf("  %s: %s\n", mechanism, c.Mechanisms[mechanism])
	}
	for _, row := range c.Coverage {
		humanf("  cobertura (%s/%s, versión=%q modalidad=%q): %s · %s\n", row.Scope.Agent, row.Scope.ContentClass, row.Scope.Version, row.Scope.Mode, row.Status, row.Reason)
	}
	for _, t := range c.Tuning {
		humanln("  ajuste adaptativo: " + t)
	}
	for _, p := range c.Problems {
		humanln("  ⚠ " + p)
	}
}
