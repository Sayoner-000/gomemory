package cli

import (
	"strings"
	"testing"
)

func TestHCD107PlanHandoffTemplates(t *testing.T) {
	for _, rel := range []string{
		"atomic-plan-method.md",
		"locales/es/atomic_plan.md.tmpl",
		"locales/en/atomic_plan.md.tmpl",
	} {
		text := hcd100Template(t, rel)
		if !strings.Contains(text, "--from-plan") {
			t.Errorf("%s: falta traspaso con --from-plan", rel)
		}
	}

	for _, lang := range []string{"es", "en"} {
		gate := ResolveHint(lang, "agy_plan_approved_gate")
		if !strings.Contains(gate, "--from-plan") {
			t.Errorf("agy_plan_approved_gate (%s) no indica --from-plan: %s", lang, gate)
		}
		ctxTmpl := hcd100Template(t, "locales/"+lang+"/get_context.md.tmpl")
		if !strings.Contains(ctxTmpl, "--from-plan") {
			t.Errorf("get_context.md.tmpl (%s) no indica --from-plan", lang)
		}
		mcpTmpl := hcd100Template(t, "locales/"+lang+"/mcp_instructions.md.tmpl")
		if !strings.Contains(mcpTmpl, "--from-plan") {
			t.Errorf("mcp_instructions.md.tmpl (%s) no indica --from-plan", lang)
		}
	}

	if !strings.Contains(memoryProtocolReminder, "--from-plan") {
		t.Errorf("memoryProtocolReminder no indica --from-plan")
	}
}
