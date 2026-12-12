package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func hcd100Template(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "infrastructure", "templates", rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Tarea 2: el protocolo pide comprobar la unidad HCD antes de cambiar código
// y proponerla si no hay; antes ningún agente lo recibía.
func TestHCD100ProtocolMentionsHCD(t *testing.T) {
	texts := map[string]string{
		"es":    hcd100Template(t, "locales/es/get_context.md.tmpl"),
		"en":    hcd100Template(t, "locales/en/get_context.md.tmpl"),
		"go":    memoryProtocolReminder,
		"es-rt": getMemoryProtocolReminder("es"),
		"mcp":   buildIntegrationBlock("es"),
	}
	for name, text := range texts {
		for _, want := range []string{"HCD", "mem hcd show", "hcd"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s: el protocolo no menciona %q", name, want)
			}
		}
	}
}

// HCD-100: pendientes de HCD-099.

// Tarea 3: el método de plan pide la comprobación HCD al aprobarse el plan,
// antes de ejecutar.
func TestHCD100PlanMethodMentionsHCD(t *testing.T) {
	for _, rel := range []string{"atomic-plan-method.md", "locales/es/atomic_plan.md.tmpl", "locales/en/atomic_plan.md.tmpl"} {
		text := hcd100Template(t, rel)
		for _, want := range []string{"mem hcd show", "hcd"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s: el método de plan no menciona %q", rel, want)
			}
		}
	}
	if a, b := hcd100Template(t, "atomic-plan-method.md"), hcd100Template(t, "locales/es/atomic_plan.md.tmpl"); a != b {
		t.Error("la plantilla embebida y la de locales/es divergen")
	}
}

// Tarea 1: la entrada a plan por prompt registra el agente real; antes todo
// contaba como claude y ocultaba un canal de Claude roto.
func TestHCD100PlanEntryAgent(t *testing.T) {
	for _, agent := range []string{"agy", "codex", "claude"} {
		deps, act, root := newPlanPromptDeps(t, false)
		if _, ok := planEntryFromPromptFor(deps, root, map[string]any{"permission_mode": "plan"}, agent); !ok {
			t.Fatalf("%s: en modo plan debe entregar el documento", agent)
		}
		want := agent + "/user/plan_entry"
		if len(act.fired) != 1 || act.fired[0] != want {
			t.Errorf("%s: rastro %v, quiero [%s]", agent, act.fired, want)
		}
	}
	for args, want := range map[string]string{"--agent codex": "codex", "--emit=agy": "agy", "": "claude"} {
		var a []string
		dialect := dialectClaude
		switch args {
		case "--agent codex":
			a, dialect = []string{"--agent", "codex", "--emit=json"}, dialectJSON
		case "--emit=agy":
			a, dialect = []string{"--agent", "agy", "--emit=agy"}, dialectAgy
		}
		if got := promptHookAgent(a, dialect); got != want {
			t.Errorf("promptHookAgent(%v) = %q, quiero %q", a, got, want)
		}
	}
}
