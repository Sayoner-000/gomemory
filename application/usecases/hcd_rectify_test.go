package usecases_test

import (
	"context"
	"mem/application/usecases"
	"mem/domain"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHCDRectifyRedPreservesHistory(t *testing.T) {
	env, ctx := newHCDEnv(t), context.Background()
	v, err := env.uc.Start(ctx, usecases.HCDStartInput{Kind: "evolution", Lane: "fast", Title: "Caracterizar", Why: "w", Intent: "i"})
	if err != nil {
		t.Fatal(err)
	}
	editDoc(t, env, v, commonFill...)
	editDoc(t, env, v, "## Checklist\n", "## Checklist\n- [ ] 1. Caracterizar → true\n")
	v, red, err := env.uc.Verify(ctx, usecases.HCDVerifyInput{Tasks: []string{"1"}, Command: hcdPasses, ExpectFail: true})
	if err != nil || red.RedObserved() {
		t.Fatal(err)
	}
	v, green, err := env.uc.Verify(ctx, usecases.HCDVerifyInput{Tasks: []string{"1"}, Command: hcdPasses})
	if err != nil || len(v.RedMissing) != 1 {
		t.Fatal(err, v.RedMissing)
	}
	in := usecases.HCDRectifyRedInput{EvidenceID: red.ID, Reason: "caracterización ya implementada; intento rojo inaplicable", Quote: "autorizo la rectificación", Client: "pi"}
	v, correction, err := env.uc.RectifyRed(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.RedMissing) != 0 || v.Tasks[0].Status != domain.TaskVerified || v.Stage != domain.StageClose || correction.Passed() || correction.RedObserved() {
		t.Fatalf("%+v %+v", v, correction)
	}
	if len(v.State.Evidence) != 3 || v.State.Evidence[0].ID != red.ID || v.State.Evidence[1].ID != green.ID || !v.State.Evidence[0].ExpectFail {
		t.Fatal("historial alterado")
	}
	doc, err := os.ReadFile(filepath.Join(env.root, v.Unit.DocPath))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"rojo NO observado", "rectificación de intento rojo", red.ID, "autorizo la rectificación"} {
		if !strings.Contains(string(doc), s) {
			t.Fatalf("auditoría sin %q", s)
		}
	}
	// Reintento idempotente conserva un único evento.
	again, ev, err := env.uc.RectifyRed(ctx, in)
	if err != nil || ev.ID != correction.ID || len(again.State.Evidence) != 3 {
		t.Fatalf("duplicado %v", err)
	}
	for _, bad := range []usecases.HCDRectifyRedInput{
		{EvidenceID: green.ID, Reason: "r", Quote: "autorizo", Client: "pi"},
		{EvidenceID: red.ID, Reason: "", Quote: "autorizo", Client: "pi"},
		{EvidenceID: red.ID, Reason: "r", Quote: "", Client: "pi"},
		{EvidenceID: "missing", Reason: "r", Quote: "autorizo", Client: "pi"},
	} {
		if _, _, err := env.uc.RectifyRed(ctx, bad); err == nil {
			t.Fatal("aceptó solicitud inválida")
		}
	}
}

// Comandos con el mismo código de salida en sh y en cmd /C (CI de Windows).
const (
	hcdPasses = "git --version"
	hcdFails  = "git grep -q hcd-rectify-no-existe -- save.go"
)

func TestHCDRectifyRedCannotEraseRealRedOrFixGate(t *testing.T) {
	for _, kind := range []string{"evolution", "fix"} {
		t.Run(kind, func(t *testing.T) {
			env, ctx := newHCDEnv(t), context.Background()
			v, err := env.uc.Start(ctx, usecases.HCDStartInput{Kind: kind, Lane: "fast", Title: "Prueba", Why: "w", Intent: "i"})
			if err != nil {
				t.Fatal(err)
			}
			editDoc(t, env, v, commonFill...)
			if kind != "fix" {
				editDoc(t, env, v, "## Checklist\n", "## Checklist\n- [ ] 1. Test → true\n")
			}
			_, red, err := env.uc.Verify(ctx, usecases.HCDVerifyInput{Tasks: []string{"1"}, Command: hcdFails, ExpectFail: true})
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := env.uc.RectifyRed(ctx, usecases.HCDRectifyRedInput{EvidenceID: red.ID, Reason: "r", Quote: "autorizo", Client: "pi"}); err == nil {
				t.Fatal("rectificó rojo real")
			}
			_, attempt, err := env.uc.Verify(ctx, usecases.HCDVerifyInput{Tasks: []string{"1"}, Command: hcdPasses, ExpectFail: true})
			if err != nil {
				t.Fatal(err)
			}
			v, _, err = env.uc.RectifyRed(ctx, usecases.HCDRectifyRedInput{EvidenceID: attempt.ID, Reason: "r", Quote: "autorizo", Client: "pi"})
			if err != nil {
				t.Fatal(err)
			}
			if kind == "fix" { // El requisito intrínseco no se exime; el rojo real existente lo satisface.
				if len(v.RedMissing) != 0 {
					t.Fatal(v.RedMissing)
				}
			}
		})
	}
}
