package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"mem/application/ports"
)

// HCD-099: agy no envía permission_mode; /plan, la aprobación nativa de un
// artefacto y las respuestas de ask_question no llegaban a gomemory
// (transcript real de agy 1.5.28, conversación 5eb8c2ae).

func agyPromptCall(t *testing.T, plan agyPlan) (agyCall, map[string]any) {
	t.Helper()
	for _, c := range plan.calls {
		if len(c.args) > 0 && c.args[0] == "user-prompt-submit" {
			var payload map[string]any
			if err := json.Unmarshal(c.stdin, &payload); err != nil {
				t.Fatal(err)
			}
			return c, payload
		}
	}
	t.Fatalf("sin llamada a user-prompt-submit: %v", callNames(plan))
	return agyCall{}, nil
}

func agyFirstInvocation(t *testing.T, input string) agyPlan {
	t.Helper()
	dir := agyProjectDir(t)
	return planAgyHook("PreInvocation", agyEventJSON(t, map[string]any{
		"conversationId": "c1", "workspacePaths": []string{dir}, "lastUserInput": input, "invocationNum": 0,
	}))
}

func TestHCD099PlanSlashCommandEntersPlan(t *testing.T) {
	for _, input := range []string{"/plan me gusta la asistencia", "  /PLAN", "/grill-me revisa esto", "revisa /plan, por favor"} {
		_, payload := agyPromptCall(t, agyFirstInvocation(t, input))
		if payload["permission_mode"] != "plan" {
			t.Errorf("%q: permission_mode = %v, quiero plan", input, payload["permission_mode"])
		}
	}
	for _, input := range []string{"explica /planning", "haz un plan", "", "/plans"} {
		_, payload := agyPromptCall(t, agyFirstInvocation(t, input))
		if _, ok := payload["permission_mode"]; ok {
			t.Errorf("%q: no es /plan y trae permission_mode=%v", input, payload["permission_mode"])
		}
	}
}

func TestHCD099PlanSubagentUnchanged(t *testing.T) {
	dir := agyProjectDir(t)
	plan := planAgyHookFor("PreInvocation", agyEventJSON(t, map[string]any{
		"conversationId": "hijo", "workspacePaths": []string{dir}, "lastUserInput": "/plan x", "invocationNum": 0,
	}), true)
	if len(plan.calls) != 0 {
		t.Fatalf("un subagente no debe recibir llamadas en PreInvocation: %v", callNames(plan))
	}
}

func TestHCD099ApprovedArtifactGate(t *testing.T) {
	_, payload := agyPromptCall(t, agyFirstInvocation(t, "[Approved] implementation_plan.md"))
	if payload[agyArtifactApprovedKey] != true {
		t.Fatalf("la aprobación nativa no se marca en el payload: %v", payload)
	}
	_, plain := agyPromptCall(t, agyFirstInvocation(t, "aprobado, sigue"))
	if _, ok := plain[agyArtifactApprovedKey]; ok {
		t.Fatalf("un prompt normal no es una aprobación: %v", plain)
	}

	for _, lang := range []string{"es", "en"} {
		sec, ok := agyApprovalGateSection(dialectAgy, payload, lang)
		if !ok {
			t.Fatalf("%s: sin compuerta HCD tras la aprobación", lang)
		}
		for _, want := range []string{"mem hcd show --json --client agy", "hcd"} {
			if !strings.Contains(sec.Text, want) {
				t.Errorf("%s: la compuerta no menciona %q: %s", lang, want, sec.Text)
			}
		}
	}
	if _, ok := agyApprovalGateSection(dialectAgy, plain, "es"); ok {
		t.Error("compuerta emitida sin aprobación")
	}
	for _, d := range []hookDialect{dialectClaude, dialectJSON, dialectText, dialectNeutral} {
		if _, ok := agyApprovalGateSection(d, payload, "es"); ok {
			t.Errorf("dialecto %s recibe la compuerta de agy", d)
		}
	}
}

// C-001 (acr_392f9220): en el primer prompt de la sesión, la aprobación nativa
// traía la compuerta HCD y además el recordatorio genérico de plan.
func TestHCD099ApprovedFirstPromptGateReplacesReminder(t *testing.T) {
	_, payload := agyPromptCall(t, agyFirstInvocation(t, "[Approved] implementation_plan.md"))
	for _, lang := range []string{"es", "en"} {
		reminder := GetPlanModeReminder(lang)
		sections := firstPromptPlanSections(dialectAgy, payload, false, "", ports.SettingsData{Language: lang})
		var gate bool
		for _, s := range sections {
			if s.Name == "hcd_gate" {
				gate = true
			}
			if s.Text == reminder {
				t.Errorf("%s: la compuerta convive con el recordatorio genérico de plan", lang)
			}
		}
		if !gate {
			t.Errorf("%s: sin hcd_gate en el primer prompt aprobado: %v", lang, sections)
		}
	}

	// Sin aprobación, el primer prompt conserva el recordatorio y no hay compuerta.
	_, plain := agyPromptCall(t, agyFirstInvocation(t, "hola"))
	sections := firstPromptPlanSections(dialectAgy, plain, false, "", ports.SettingsData{Language: "es"})
	if len(sections) != 1 || sections[0].Text != GetPlanModeReminder("es") {
		t.Errorf("primer prompt normal: quiero solo el recordatorio, hay %v", sections)
	}
	// En plan, el documento de plan se conserva.
	sections = firstPromptPlanSections(dialectAgy, plain, true, "DOC", ports.SettingsData{Language: "es"})
	if len(sections) != 1 || sections[0].Text != "DOC" {
		t.Errorf("primer prompt en plan: quiero solo el documento, hay %v", sections)
	}
}

func TestHCD099NudgeAutonomousInvocations(t *testing.T) {
	dir := agyProjectDir(t)
	ev := func(n int) []byte {
		return agyEventJSON(t, map[string]any{"conversationId": "c1", "workspacePaths": []string{dir}, "lastUserInput": "sigue", "invocationNum": n})
	}
	got := callNames(planAgyHook("PreInvocation", ev(3)))
	if len(got) != 1 || got[0] != "nudge --only=save --emit=agy" {
		t.Fatalf("InvocationNum>0 debe evaluar solo el recordatorio de guardado: %v", got)
	}
	for _, c := range callNames(planAgyHook("PreInvocation", ev(0))) {
		if strings.HasPrefix(c, "nudge") {
			t.Errorf("el primer PreInvocation ya evalúa el recordatorio en user-prompt-submit: %v", c)
		}
	}
	if sub := planAgyHookFor("PreInvocation", ev(3), true); len(sub.calls) != 0 {
		t.Errorf("un subagente no recibe el recordatorio: %v", callNames(sub))
	}

	save, plan, compact, decision := nudgeKinds("save")
	if !save || plan || compact || decision {
		t.Errorf("--only=save: save=%v plan=%v compact=%v decision=%v", save, plan, compact, decision)
	}
	save, plan, compact, decision = nudgeKinds("")
	if !save || !plan || !compact || decision {
		t.Errorf("sin --only cambia el comportamiento previo: save=%v plan=%v compact=%v decision=%v", save, plan, compact, decision)
	}
}

func TestHCD099DecisionNudgeAfterAskQuestion(t *testing.T) {
	dir := agyProjectDir(t)
	ask := agyEventJSON(t, map[string]any{"conversationId": "c1", "workspacePaths": []string{dir},
		"toolCall": map[string]any{"name": "ask_question", "args": map[string]any{}}})
	got := callNames(planAgyHook("PreToolUse", ask))
	if len(got) != 1 || got[0] != "nudge --only=decision --emit=agy" {
		t.Fatalf("ask_question debe pedir el aviso de decisiones y nada más: %v", got)
	}
	for _, lang := range []string{"es", "en"} {
		if !strings.Contains(decisionSaveNudge(lang), "save_memory") {
			t.Errorf("%s: el aviso de decisiones no menciona save_memory", lang)
		}
	}

	store := agyPendingStore{}
	run := func(_ string, call agyCall) (string, error) {
		if call.args[0] == "nudge" {
			return "AVISO-DECISIONES", nil
		}
		return "", nil
	}
	if out := string(agyHookResponseWith("PreToolUse", ask, false, run, store)); out != `{"decision":"allow"}` {
		t.Fatalf("ask_question no debe bloquearse: %s", out)
	}
	next := agyEventJSON(t, map[string]any{"conversationId": "c1", "workspacePaths": []string{dir}, "invocationNum": 2})
	if out := string(agyHookResponseWith("PreInvocation", next, false, func(string, agyCall) (string, error) { return "", nil }, store)); !strings.Contains(out, "AVISO-DECISIONES") {
		t.Fatalf("el aviso no llega en el PreInvocation siguiente: %s", out)
	}
}

func TestHCD099BootstrapAgyWithoutToolSearch(t *testing.T) {
	call, _ := agyPromptCall(t, agyFirstInvocation(t, "hola"))
	if hookAgentFlag(call.args) != "agy" {
		t.Fatalf("user-prompt-submit de agy sin --agent agy: %v", call.args)
	}
	for _, octopus := range []bool{false, true} {
		text := firstPromptBootstrap(call.args, ports.SettingsData{OctopusEnabled: octopus})
		for _, bad := range []string{"ToolSearch", "select:"} {
			if strings.Contains(text, bad) {
				t.Errorf("octopus=%v: el bootstrap de agy contiene %q, inejecutable en agy", octopus, bad)
			}
		}
		for _, want := range []string{"get_context", "get_plan_context"} {
			if !strings.Contains(text, want) {
				t.Errorf("octopus=%v: el bootstrap de agy no menciona %s", octopus, want)
			}
		}
		if octopus && !strings.Contains(text, "octopus_route_task") {
			t.Errorf("con Octopus activo el bootstrap de agy pierde la regla de delegación")
		}
	}
	// Claude conserva su bootstrap con ToolSearch.
	if !strings.Contains(firstPromptBootstrap(nil, ports.SettingsData{}), "ToolSearch") {
		t.Error("el bootstrap de Claude perdió ToolSearch")
	}
}
