package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mem/application/ports"
	"mem/domain"
)

// HCD-076, tarea 11 (C-07): con Codex detectado, doctor informa que las
// salidas MCP ajenas llegan sin comprimir; sin Codex no lo menciona.
func TestHCD076DoctorCodexMCPLimit(t *testing.T) {
	root := t.TempDir()
	withCodexVersion(t, "codex-cli 0.167.0", "")
	got := buildDoctorCompression(&Deps{}, root).Mechanisms["external_output"]
	if !strings.Contains(got, "codegraph_explore") || !strings.Contains(got, "sin comprimir") {
		t.Fatalf("Codex detectado sin límite MCP: %q", got)
	}
	withCodexVersion(t, "", "")
	if got := buildDoctorCompression(&Deps{}, root).Mechanisms["external_output"]; strings.Contains(got, "codegraph_explore") {
		t.Fatalf("límite MCP sin Codex: %q", got)
	}
}

// HCD-076, tarea 7 (C-03): en codex-shell las lecturas exactas y las salidas
// por debajo de ToolOutputMinTokens llegan intactas (sin salida del hook).
func TestHCD076CodexShellKeepsSmallAndExactReads(t *testing.T) {
	big := strings.Repeat("linea de salida voluminosa\n", 2000)
	payload := func(cmd, out string) []byte {
		b, _ := json.Marshal(map[string]any{"tool_name": "Bash", "tool_input": map[string]any{"command": cmd}, "tool_response": out})
		return b
	}
	always := func(s string) (string, bool) { return "REDUCIDO", true }
	for _, cmd := range []string{"cat README.md", "sed -n 1,200p main.go"} {
		if out := rewriteToolOutput("codex-shell", payload(cmd, big), always); out != nil {
			t.Errorf("lectura exacta %q reescrita: %s", cmd, out)
		}
	}
	if out := rewriteToolOutput("codex-shell", payload("go test ./...", big), always); !strings.Contains(string(out), "REDUCIDO") {
		t.Fatalf("control: salida grande no excluida no se reescribió: %s", out)
	}
	calls := 0
	deps := &Deps{Compressor: toolOutputCompressionStub(func(s string, _ ports.CompressionOptions) (ports.CompressionResult, error) {
		calls++
		return ports.CompressionResult{Content: "REDUCIDO", Refs: []string{"r"}}, nil
	})}
	compress := toolOutputCompress(deps, ports.AutomaticOriginalScope{}, func() string { return "" }, func() bool { return false })
	small := strings.Repeat("x", 4*domain.ToolOutputMinTokens-8)
	if out := rewriteToolOutput("codex-shell", payload("go test ./...", small), compress); out != nil || calls != 0 {
		t.Fatalf("salida bajo el umbral reescrita: %s (llamadas %d)", out, calls)
	}
}

// withCodexVersion sustituye la sonda de versión de Codex y aísla HOME.
func withCodexVersion(t *testing.T, version string, config string) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir en Windows
	if config != "" {
		if err := os.MkdirAll(filepath.Join(home, ".codex"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(home, ".codex", "config.toml"), []byte(config), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	prev := codexInstalledVersion
	codexInstalledVersion = func() string { return version }
	t.Cleanup(func() { codexInstalledVersion = prev })
	return home
}

const codexShellHookConfig = "[[hooks.PostToolUse]]\nmatcher = \"^Bash$\"\n[[hooks.PostToolUse.hooks]]\ntype = \"command\"\ncommand = \"mem hook tool-output codex-shell\"\n"

// HCD-076, tarea 6 (C-08): tool_output_compression solo se activa de forma
// explícita. doctor indica cómo hacerlo con una versión verificada, y
// setupCodexGlobal no toca los ajustes del proyecto.
func TestHCD076ToolOutputCompressionExplicit(t *testing.T) {
	root := t.TempDir()
	const hint = "mem settings --tool-output-compression"
	home := withCodexVersion(t, "codex-cli 0.167.0", "")
	if got := toolOutputHookStates(root, false)["codex"]; !strings.Contains(got, hint) || !strings.Contains(got, "mem install") {
		t.Fatalf("versión verificada sin indicación de activación: %q", got)
	}
	if got := toolOutputHookStates(root, true)["codex"]; strings.Contains(got, hint) {
		t.Fatalf("indicación con el ajuste ya activo: %q", got)
	}
	withCodexVersion(t, "codex-cli 0.168.0", "")
	if got := toolOutputHookStates(root, false)["codex"]; strings.Contains(got, hint) {
		t.Fatalf("indicación con versión no verificada: %q", got)
	}

	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	settings := filepath.Join(root, ".memory", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settings), 0o755); err != nil {
		t.Fatal(err)
	}
	const before = `{"tool_output_compression":false}`
	if err := os.WriteFile(settings, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	setupCodexGlobal(BinRef{MCPCommand: "mem", MCPArgs: []string{"mcp"}})
	if data, _ := os.ReadFile(settings); string(data) != before {
		t.Fatalf("setupCodexGlobal cambió los ajustes: %s", data)
	}
}

// HCD-076, tarea 5 (C-02): doctor informa el estado del hook shell según la
// versión instalada, sin inferir cobertura de una versión no observada.
func TestHCD076DoctorCodexShellStatus(t *testing.T) {
	root := t.TempDir()
	withCodexVersion(t, "codex-cli 0.167.0", codexShellHookConfig)
	got := toolOutputHookStates(root, true)["codex"]
	if !strings.Contains(got, "codex-cli 0.167.0 verificada") || !strings.Contains(got, "hook shell registrado") {
		t.Fatalf("versión admitida con hook: %q", got)
	}
	withCodexVersion(t, "codex-cli 0.167.0", "")
	if got := toolOutputHookStates(root, true)["codex"]; !strings.Contains(got, "verificada") || !strings.Contains(got, "no registrado") {
		t.Fatalf("versión admitida sin hook: %q", got)
	}
	withCodexVersion(t, "codex-cli 0.168.0", codexShellHookConfig)
	got = toolOutputHookStates(root, true)["codex"]
	if !strings.Contains(got, "codex-cli 0.168.0 no verificada") || !strings.Contains(got, "no se registra ni actúa") || strings.Contains(got, " verificada;") {
		t.Fatalf("versión no admitida: %q", got)
	}
	withCodexVersion(t, "", "")
	if got := toolOutputHookStates(root, true)["codex"]; !strings.Contains(got, "no detectado") {
		t.Fatalf("sin Codex: %q", got)
	}
}
