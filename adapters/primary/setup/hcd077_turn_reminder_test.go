package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mem/domain"
)

// HCD-077, tarea 10 (C-13): con el hook migrado, el canal turn_reminder de
// Codex describe la política nueva y declara la entrada a plan de mejor
// esfuerzo por palabras clave; sin migrar sigue diciendo «por turno»; los
// demás agentes no cambian.
func TestHCD077CodexTurnReminderDetail(t *testing.T) {
	detail := func(command string) map[string]string {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		if err := os.MkdirAll(filepath.Join(home, ".codex"), 0o755); err != nil {
			t.Fatal(err)
		}
		config := "[[hooks.UserPromptSubmit]]\n[[hooks.UserPromptSubmit.hooks]]\ntype = 'command'\ncommand = '" + command + "'\n"
		if err := os.WriteFile(filepath.Join(home, ".codex", "config.toml"), []byte(config), 0o644); err != nil {
			t.Fatal(err)
		}
		out := map[string]string{}
		for _, c := range NewActivationInspector().Inspect(t.TempDir()) {
			if c.Kind == domain.KindTurnReminder && c.Scope == domain.ScopeUser {
				out[c.Agent] = c.Detail
			}
		}
		return out
	}

	migrated := detail("mem hook user-prompt-submit --emit=json --agent codex")
	codex := migrated["codex"]
	if strings.Contains(codex, "por turno") {
		t.Errorf("con el hook migrado, Codex no debe decir «por turno»: %q", codex)
	}
	for _, want := range []string{"palabras clave", "mejor esfuerzo"} {
		if !strings.Contains(codex, want) {
			t.Errorf("el detalle de Codex debe nombrar %q: %q", want, codex)
		}
	}

	legacy := detail("mem hook user-prompt-submit --emit=json")
	if !strings.Contains(legacy["codex"], "por turno") {
		t.Errorf("con el hook sin migrar, Codex sigue recibiendo el recordatorio por turno: %q", legacy["codex"])
	}

	for agent, d := range migrated {
		if agent == "codex" || agent == "opencode" {
			continue
		}
		if d != "recordatorio por turno activo" && !strings.Contains(d, "atomic_plan_disabled") {
			t.Errorf("el detalle de %s cambió: %q", agent, d)
		}
	}
}
