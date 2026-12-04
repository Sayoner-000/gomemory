package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mem/domain"
)

// HCD-077, tarea 6 (C-08): el hook user-prompt-submit de Codex sin --agent
// codex sigue presente pero desactualizado; mem doctor lo marca StateOutdated
// con el comando que lo arregla. Con --agent codex o --agent=codex está al día;
// sin el hook, falta.
func TestHCD077CodexPlanEntryOutdated(t *testing.T) {
	for _, tc := range []struct {
		name    string
		command string
		want    domain.ChannelState
	}{
		{"sin --agent", "/opt/bin/mem hook user-prompt-submit --emit=json", domain.StateOutdated},
		{"con --agent codex", "/opt/bin/mem hook user-prompt-submit --emit=json --agent codex", domain.StateOK},
		{"con --agent=codex", "mem hook user-prompt-submit --emit=json --agent=codex", domain.StateOK},
		{"sin el hook", "", domain.StateMissing},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			config := "[[hooks.Stop]]\n[[hooks.Stop.hooks]]\ntype = 'command'\ncommand = 'mem hook turn-end'\n"
			if tc.command != "" {
				config += "\n[[hooks.UserPromptSubmit]]\n[[hooks.UserPromptSubmit.hooks]]\ntype = 'command'\ncommand = '" + tc.command + "'\n"
			}
			if err := os.MkdirAll(filepath.Join(home, ".codex"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(home, ".codex", "config.toml"), []byte(config), 0o644); err != nil {
				t.Fatal(err)
			}
			c := inspectCodexPlanEntry()
			if c.State != tc.want {
				t.Fatalf("estado %v, want %v (%q)", c.State, tc.want, c.Detail)
			}
			if tc.want == domain.StateOutdated {
				for _, want := range []string{"--agent codex", "mem setup-mcp --scope global --agents codex"} {
					if !strings.Contains(c.Detail, want) {
						t.Errorf("el detalle debe nombrar %q: %q", want, c.Detail)
					}
				}
			}
		})
	}
}
