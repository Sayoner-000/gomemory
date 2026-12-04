package cli

import (
	"testing"

	"mem/application/ports"
)

// HCD-077, tarea 12 (C-02, C-06): Claude Code, agy y OpenCode reciben el
// bootstrap y el recordatorio de plan en los mismos turnos que antes. Es una
// prueba de no regresión: no tiene rojo, comprueba que la política de Codex
// no se filtra a los demás.
func TestHCD077OtherAgentsUnchanged(t *testing.T) {
	// Bootstrap del primer prompt: idéntico sin --agent codex.
	s := ports.SettingsData{OctopusEnabled: true}
	for _, args := range [][]string{nil, {"--emit=agy"}, {"--emit=json"}} {
		if firstPromptBootstrap(args, s) != buildMemoryToolBootstrap(true, true) {
			t.Fatalf("%v: el bootstrap cambió", args)
		}
	}

	// Claude Code: solo al entrar en plan (permission_mode), una vez por episodio.
	_, root := hcd077Root(t)
	for _, p := range hcd077NeutralPrompts {
		if subsequentPlanReminder(root, dialectClaude, false, promptPayload(p, "default"), p) {
			t.Fatalf("Claude Code no debe recibir el recordatorio sin entrar en plan (%q)", p)
		}
	}
	if !subsequentPlanReminder(root, dialectClaude, false, promptPayload("x", "plan"), "x") ||
		subsequentPlanReminder(root, dialectClaude, false, promptPayload("x", "plan"), "x") {
		t.Fatal("Claude Code: el recordatorio sale una vez al entrar en plan")
	}
	if planEntryPayloadFor(root, false, promptPayload("x", "plan"))["permission_mode"] != "plan" {
		t.Fatal("Claude Code: permission_mode debe seguir llegando a planEntryFromPrompt")
	}

	// agy (y cualquier dialecto sin --agent codex): en cada turno, con o sin palabra clave.
	for _, d := range []hookDialect{dialectAgy, dialectJSON, dialectText} {
		_, r := hcd077Root(t)
		for _, p := range append(hcd077NeutralPrompts, "un plan", "otro plan") {
			if !subsequentPlanReminder(r, d, false, promptPayload(p, ""), p) {
				t.Fatalf("%s: debe seguir recibiendo el recordatorio en cada turno (%q)", d, p)
			}
		}
	}

	// OpenCode lo recibe por hookNudge, que no pasa por la política de Codex:
	// computePlanModeReminderWithLang sigue devolviéndolo con el plan activo.
	if _, ok := computePlanModeReminderWithLang("", false); !ok {
		t.Fatal("OpenCode (hookNudge) debe seguir recibiendo el recordatorio en cada turno")
	}
}
