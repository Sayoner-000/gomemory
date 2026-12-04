package cli

import (
	"strings"
	"testing"
	"unicode/utf8"

	"mem/application/ports"
	"mem/domain"
)

type hcd076Settings struct {
	ports.SettingsRepository
	data ports.SettingsData
}

func (s hcd076Settings) Read(string) ports.SettingsData { return s.data }

// HCD-076, tarea 9 (C-05): codex_context_budget solo acota el arranque
// identificado como Codex; sin ajuste o para otros agentes nada cambia.
func TestHCD076SessionStartCodexBudget(t *testing.T) {
	deps := func(budget int) *Deps {
		return &Deps{SettingsRepo: hcd076Settings{data: ports.SettingsData{CodexContextBudget: budget}}}
	}
	codex := []string{"--agent", "codex"}
	for _, tc := range []struct {
		name   string
		budget int
		args   []string
		want   int
	}{
		{"codex sin ajuste", 0, codex, domain.HookInlineContextMaxChars},
		{"codex con ajuste", 3000, codex, 3000},
		{"codex con forma =", 3000, []string{"--agent=codex"}, 3000},
		{"ajuste mayor que el tope", 50000, codex, domain.HookInlineContextMaxChars},
		{"ajuste negativo", -1, codex, domain.HookInlineContextMaxChars},
		{"claude con ajuste", 3000, nil, domain.HookInlineContextMaxChars},
		{"otro agente con ajuste", 3000, []string{"--agent", "opencode"}, domain.HookInlineContextMaxChars},
	} {
		if got := sessionStartLimit(deps(tc.budget), "/r", tc.args); got != tc.want {
			t.Errorf("%s: límite %d, want %d", tc.name, got, tc.want)
		}
	}

	memory := strings.Repeat("## Sección\nentrada de memoria con texto suficiente para recortar\n\n", 400)
	full, _ := fitHookSectionsLimit(nil, "claude", arranqueSections(memory), domain.HookInlineContextMaxChars)
	same, _ := fitHookSections(nil, "claude", arranqueSections(memory))
	if full != same {
		t.Fatal("sin presupuesto de Codex la salida cambió")
	}
	small, trimmed := fitHookSectionsLimit(nil, "codex", arranqueSections(memory), 3000)
	if !trimmed || utf8.RuneCountInString(small) > 3000 {
		t.Fatalf("presupuesto de Codex no respetado: %d runas", utf8.RuneCountInString(small))
	}
}
