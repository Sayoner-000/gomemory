package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"mem/adapters/secondary/persistence"
)

func hcd077Root(t *testing.T) (*Deps, string) {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".memory"), 0o700); err != nil {
		t.Fatal(err)
	}
	return &Deps{ProjectRepo: persistence.NewProjectRepository()}, root
}

func promptPayload(prompt, mode string) map[string]any {
	p := map[string]any{"prompt": prompt}
	if mode != "" {
		p["permission_mode"] = mode
	}
	return p
}

var hcd077NeutralPrompts = []string{
	"explica fitPromptSections", "corre los tests", "arregla el fallo del test", "renombra la variable",
	"sigue", "haz commit", "resume lo hecho", "ahora mide los caracteres", "cierra",
}

// HCD-077, tarea 8 (C-04, C-05, C-11): en Codex con señal verificada, el
// recordatorio de plan se comporta como en Claude Code; en las dos ramas, los
// turnos 2 a 10 sin señal ni palabra clave no lo llevan, y la compactación lo
// rearma.
func TestHCD077CodexPlanReminderWithSignal(t *testing.T) {
	// Turnos 2 a 10 sin señal ni palabra clave: 0 en las dos ramas.
	for _, signal := range []bool{false, true} {
		stubCodexPlanSignal(t, func() string { return "codex-cli 9.9.9" })(map[string]bool{"codex-cli 9.9.9": signal})
		_, root := hcd077Root(t)
		for i, p := range hcd077NeutralPrompts {
			if subsequentPlanReminder(root, dialectJSON, true, promptPayload(p, "default"), p) {
				t.Fatalf("señal=%v turno %d (%q): no debe llevar el recordatorio", signal, i+2, p)
			}
		}
	}

	// Rama con señal: permission_mode "plan" pasa a planEntryFromPrompt tal cual
	// (documento de plan una vez por sesión) y las reentradas reciben el
	// recordatorio una vez, como en Claude.
	stubCodexPlanSignal(t, func() string { return "codex-cli 9.9.9" })(map[string]bool{"codex-cli 9.9.9": true})
	deps, root := hcd077Root(t)
	plan := promptPayload("revisa esto", "plan")
	if got := planEntryPayloadFor(root, true, plan); got["permission_mode"] != "plan" {
		t.Fatal("con señal, permission_mode debe llegar a planEntryFromPrompt")
	}
	if !subsequentPlanReminder(root, dialectJSON, true, plan, "revisa esto") {
		t.Fatal("con señal, la entrada a plan debe llevar el recordatorio una vez")
	}
	if subsequentPlanReminder(root, dialectJSON, true, plan, "revisa esto") {
		t.Fatal("con señal, el recordatorio no se repite en el mismo episodio")
	}

	// La compactación rearma el recordatorio y el bootstrap (marcadores borrados).
	reset := postCompactPlanMarkers(deps, root)
	for _, want := range []string{sessionMarkerPath(deps, root), planReminderMarkerPath(root), planEnteredMarkerPath(deps, root), planKeywordWindowPath(root)} {
		if !slices.Contains(reset, want) {
			t.Errorf("la compactación debe borrar %s", want)
		}
	}
	for _, p := range reset {
		_ = os.Remove(p)
	}
	if !subsequentPlanReminder(root, dialectJSON, true, plan, "revisa esto") {
		t.Fatal("tras compactar, la entrada a plan debe volver a llevar el recordatorio")
	}

	// Claude Code y los demás dialectos no cambian.
	_, other := hcd077Root(t)
	if !subsequentPlanReminder(other, dialectJSON, false, promptPayload("sigue", ""), "sigue") {
		t.Fatal("sin --agent codex, el dialecto json sigue recibiendo el recordatorio en cada turno")
	}
}

// HCD-077, tarea 9 (C-10, C-12, Q4, Q5): en Codex sin señal, el recordatorio
// sale por palabra clave, con una ventana de 10 prompts sin repetirlo, y
// permission_mode se ignora.
func TestHCD077CodexPlanReminderKeywords(t *testing.T) {
	deps, root := hcd077Root(t)
	if codexPlanSignal(root) {
		t.Fatal("precondición: Codex 0.167.0 no tiene señal")
	}
	ask := func(prompt string) bool {
		return subsequentPlanReminder(root, dialectJSON, true, promptPayload(prompt, "default"), prompt)
	}

	for _, p := range []string{"explanation of the code", "riega la planta", "un planeta lejano", "sigue"} {
		if ask(p) {
			t.Fatalf("%q no es palabra clave", p)
		}
	}
	for _, p := range []string{"Haz un PLAN para esto", "¿qué enfoque propones?", "define la estrategia", "planifica la feature",
		"haz la planificación", "what approach?", "/plan revisa"} {
		if !codexPlanKeyword(p) {
			t.Errorf("%q debe contar como palabra clave", p)
		}
	}

	// Turno 20 con palabra clave → recordatorio; 21 a 30 con palabra → nada; 31 → recordatorio.
	if !ask("propón un plan") {
		t.Fatal("turno 20: la palabra clave debe traer el recordatorio")
	}
	for turn := 21; turn <= 30; turn++ {
		if ask(fmt.Sprintf("otro plan %d", turn)) {
			t.Fatalf("turno %d: dentro de la ventana de 10 prompts no debe repetirse", turn)
		}
	}
	if !ask("y ahora un plan nuevo") {
		t.Fatal("turno 31: pasada la ventana, la palabra clave debe traer el recordatorio")
	}

	// permission_mode "plan" no entrega documento ni recordatorio en Codex sin señal.
	plan := promptPayload("revisa esto", "plan")
	if _, ok := planEntryPayloadFor(root, true, plan)["permission_mode"]; ok {
		t.Fatal("sin señal, permission_mode no debe llegar a planEntryFromPrompt")
	}
	if subsequentPlanReminder(root, dialectJSON, true, plan, "revisa esto") {
		t.Fatal("sin señal, permission_mode \"plan\" sin palabra clave no trae el recordatorio")
	}
	// En Claude Code el mismo payload sigue entrando a plan.
	if planEntryPayloadFor(root, false, plan)["permission_mode"] != "plan" {
		t.Fatal("en Claude Code permission_mode debe seguir llegando a planEntryFromPrompt")
	}

	// La compactación y una conversación nueva reinician la ventana (la del
	// turno 31 sigue abierta: se parte de cero para comprobarlo).
	_ = os.Remove(planKeywordWindowPath(root))
	if !ask("un plan") {
		t.Fatal("precondición: abrir la ventana")
	}
	if !slices.Contains(postCompactPlanMarkers(deps, root), planKeywordWindowPath(root)) ||
		!slices.Contains(perTurnStatePaths(deps, root), planKeywordWindowPath(root)) {
		t.Fatal("la ventana debe borrarse al compactar y al empezar conversación")
	}
	if ask("otro plan") {
		t.Fatal("precondición: la ventana está abierta")
	}
	_ = os.Remove(planKeywordWindowPath(root))
	if !ask("otro plan") {
		t.Fatal("con la ventana reiniciada, la palabra clave debe traer el recordatorio")
	}
}
