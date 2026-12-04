package setup

import "testing"

// HCD-076, tarea 4: la sonda de docs/evidence/hcd076/codex-0.167.0.md observó la
// sustitución en 0.167.0 (exec y TUI); 0.166.0 sigue admitida por HCD-014.
func TestHCD076CodexShellVersionMatchesProbe(t *testing.T) {
	for _, v := range []string{"codex-cli 0.166.0", "codex-cli 0.167.0\n", " codex-cli 0.167.0 "} {
		if !CodexShellFeedbackVersionSupported(v) {
			t.Errorf("versión observada rechazada: %q", v)
		}
	}
	for _, v := range []string{"", "codex-cli 0.167.1", "codex-cli 0.168.0", "codex-cli 0.165.0", "codex 0.167.0", "unexpected"} {
		if CodexShellFeedbackVersionSupported(v) {
			t.Errorf("versión no observada admitida: %q", v)
		}
	}
}
