package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mem/adapters/primary/setup"
)

// HCD-077, tarea 5 (C-03): setup-mcp instala y migra el hook user-prompt-submit
// de Codex con --agent codex, conserva la ruta del binario, no duplica, avisa de
// que Codex pedirá autorizarlo de nuevo y la segunda ejecución no cambia nada.
func TestHCD077CodexPromptHookAgent(t *testing.T) {
	var prompt setup.CodexHook
	for _, h := range setup.CodexGomemoryHooks() {
		if h.SostieneEntradaDePlan() {
			prompt = h
		}
	}
	if got := setup.CodexHookCommand(prompt, "mem"); got != "mem hook user-prompt-submit --emit=json --agent codex" {
		t.Fatalf("comando canónico = %q", got)
	}

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	cfg := filepath.Join(home, ".codex", "config.toml")
	if err := os.MkdirAll(filepath.Dir(cfg), 0o755); err != nil {
		t.Fatal(err)
	}
	old := "[mcp_servers.gomemory]\ncommand = \"mem\"\nargs = [\"mcp\"]\n\n" +
		"[[hooks.UserPromptSubmit]]\n[[hooks.UserPromptSubmit.hooks]]\ntype = \"command\"\ncommand = \"bash /otra/herramienta.sh prompt\"\n\n" +
		"[[hooks.UserPromptSubmit]]\n[[hooks.UserPromptSubmit.hooks]]\ntype = \"command\"\ncommand = \"/opt/bin/mem hook user-prompt-submit --emit=json\"\n"
	if err := os.WriteFile(cfg, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}

	first := captureStdout(t, func() { setupCodexGlobal(BinRef{MCPCommand: "mem"}) })
	data, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	if !strings.Contains(s, "/opt/bin/mem hook user-prompt-submit --emit=json --agent codex") {
		t.Fatalf("hook no migrado conservando la ruta:\n%s", s)
	}
	if strings.Count(s, "hook user-prompt-submit") != 1 {
		t.Fatalf("user-prompt-submit duplicado:\n%s", s)
	}
	if !strings.Contains(s, "/otra/herramienta.sh prompt") {
		t.Fatalf("hook ajeno perdido:\n%s", s)
	}
	if !strings.Contains(first, "autoriza") {
		t.Fatalf("la migración debe avisar de que Codex pedirá autorizar el hook de nuevo:\n%s", first)
	}

	second := captureStdout(t, func() { setupCodexGlobal(BinRef{MCPCommand: "mem"}) })
	again, _ := os.ReadFile(cfg)
	if string(again) != s {
		t.Fatalf("la segunda ejecución cambió config.toml")
	}
	if strings.Contains(second, "autoriza") {
		t.Fatalf("sin cambios no debe pedir autorizar de nuevo:\n%s", second)
	}
}
