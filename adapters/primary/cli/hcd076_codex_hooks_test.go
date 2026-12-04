package cli

import (
	"strings"
	"testing"

	"mem/adapters/primary/setup"
)

// HCD-076, tarea 10: el arranque de Codex se identifica con --agent codex en su
// hook session-start. La instalación migra la entrada existente, es idempotente
// y conserva los hooks ajenos.
func TestHCD076CodexSessionStartHookAgent(t *testing.T) {
	var start setup.CodexHook
	for _, h := range setup.CodexGomemoryHooks() {
		if h.Event == "SessionStart" && h.Sub == "session-start" {
			start = h
		}
	}
	if got := setup.CodexHookCommand(start, "mem"); got != "mem hook session-start --agent codex" {
		t.Fatalf("comando canónico = %q", got)
	}
	old := "[[hooks.SessionStart]]\n[[hooks.SessionStart.hooks]]\ntype = \"command\"\ncommand = \"bash /otra/herramienta.sh session\"\n\n" +
		"[[hooks.SessionStart]]\nmatcher = \"startup|resume|clear\"\n[[hooks.SessionStart.hooks]]\ntype = \"command\"\ncommand = \"/opt/bin/mem hook session-start\"\n"
	out, changed, err := ensureCodexGomemoryHooks([]byte(old), "mem")
	if err != nil || changed == 0 {
		t.Fatalf("no migró: %d %v", changed, err)
	}
	s := string(out)
	if !strings.Contains(s, "/opt/bin/mem hook session-start --agent codex") {
		t.Fatalf("entrada no migrada conservando la ruta:\n%s", s)
	}
	if strings.Count(s, "hook session-start") != 1 {
		t.Fatalf("session-start duplicado:\n%s", s)
	}
	if !strings.Contains(s, "/otra/herramienta.sh session") {
		t.Fatalf("hook ajeno perdido:\n%s", s)
	}
	if _, again, err := ensureCodexGomemoryHooks(out, "mem"); err != nil || again != 0 {
		t.Fatalf("no idempotente: %d %v", again, err)
	}
}
