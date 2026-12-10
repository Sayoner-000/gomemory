package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// HCD-099 (C-001 de acr_392f9220 y su seguimiento): el cableado completo
// `mem hook agy PreInvocation` → user-prompt-submit, con el binario real. Una
// prueba del helper aislado seguiría en verde si el hook dejara de usarlo.

const (
	hcd099Gate     = "COMPUERTA HCD"
	hcd099Reminder = "Si vas a entrar en modo plan"
)

// agyInjected ejecuta un PreInvocation de agy y devuelve el texto inyectado.
func agyInjected(t *testing.T, s *lifecycleSandbox, p, conv, input string, invocation int) string {
	t.Helper()
	ev, err := json.Marshal(map[string]any{
		"hookEventName": "PreInvocation", "conversationId": conv, "workspacePaths": []string{p},
		"lastUserInput": input, "invocationNum": invocation,
	})
	if err != nil {
		t.Fatal(err)
	}
	r := s.RunInput("", p, string(ev), "hook", "agy", "PreInvocation")
	if r.ExitCode != 0 {
		t.Fatalf("hook agy PreInvocation: exit %d\n%s\n%s", r.ExitCode, r.Stdout, r.Stderr)
	}
	var out struct {
		InjectSteps []struct {
			EphemeralMessage string `json:"ephemeralMessage"`
		} `json:"injectSteps"`
	}
	if err := json.Unmarshal([]byte(r.Stdout), &out); err != nil {
		t.Fatalf("salida de agy inválida: %v\n%s", err, r.Stdout)
	}
	var texts []string
	for _, step := range out.InjectSteps {
		texts = append(texts, step.EphemeralMessage)
	}
	return strings.Join(texts, "\n")
}

func hcd099Project(t *testing.T, s *lifecycleSandbox, name string) string {
	t.Helper()
	p := s.Project(name)
	if r := s.Run("", p, "init"); r.ExitCode != 0 {
		t.Fatalf("init: %s %s", r.Stdout, r.Stderr)
	}
	return p
}

func assertGateWithoutReminder(t *testing.T, where, text string) {
	t.Helper()
	if !strings.Contains(text, hcd099Gate) {
		t.Errorf("%s: falta la compuerta HCD:\n%s", where, firstRunes(text, 400))
	}
	if strings.Contains(text, hcd099Reminder) {
		t.Errorf("%s: la compuerta convive con el recordatorio genérico de plan", where)
	}
}

func TestHCD099AgyHook_ApprovedFirstPromptGateWithoutReminder(t *testing.T) {
	s := newLifecycleSandbox(t)
	p := hcd099Project(t, s, "agy-approved-first")
	text := agyInjected(t, s, p, "c1", "[Approved] implementation_plan.md", 0)
	assertGateWithoutReminder(t, "primer prompt", text)
	if strings.Contains(text, "ToolSearch") {
		t.Error("primer prompt de agy con ToolSearch")
	}
}

func TestHCD099AgyHook_ApprovedLaterPromptGateWithoutReminder(t *testing.T) {
	s := newLifecycleSandbox(t)
	p := hcd099Project(t, s, "agy-approved-later")
	first := agyInjected(t, s, p, "c1", "hola", 0)
	if strings.Contains(first, hcd099Gate) {
		t.Fatalf("un prompt normal no lleva compuerta:\n%s", firstRunes(first, 400))
	}
	if !strings.Contains(first, hcd099Reminder) {
		t.Fatalf("control: el primer prompt normal debe llevar el recordatorio de plan:\n%s", firstRunes(first, 400))
	}
	assertGateWithoutReminder(t, "prompt posterior", agyInjected(t, s, p, "c1", "[Approved] implementation_plan.md", 0))
}

func TestHCD099AgyHook_PlanCommandDeliversPlanDocument(t *testing.T) {
	s := newLifecycleSandbox(t)
	p := hcd099Project(t, s, "agy-plan")
	text := agyInjected(t, s, p, "c1", "/plan añade un comentario", 0)
	if !strings.Contains(text, "Descomposición Atómica") {
		t.Errorf("/plan no entrega el documento de plan:\n%s", firstRunes(text, 400))
	}
	if strings.Contains(text, hcd099Gate) {
		t.Error("/plan no es una aprobación")
	}
}
