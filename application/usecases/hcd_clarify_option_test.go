package usecases_test

import (
	"context"
	"errors"
	"testing"

	"mem/application/usecases"
	"mem/domain"
)

// HCD-082 (Q1): una respuesta que es solo el número o la letra de una opción
// se rechaza; la aclaración sigue abierta. Con texto se acepta.
func TestHCDClarify_RechazaSoloLaOpcion(t *testing.T) {
	env, ctx := newHCDEnv(t), context.Background()
	view, err := env.uc.Start(ctx, usecases.HCDStartInput{Kind: "feature", Lane: "fast", Title: "Opciones", Why: "simple", Intent: "Probar respuestas"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := env.uc.Clarify(ctx, usecases.HCDClarifyInput{ID: view.Unit.ID, Ask: "¿Dónde?"}); err != nil {
		t.Fatal(err)
	}
	for _, a := range []string{"2", " 3 ", "b", "B)", "2.", "(1)", "opción 1", "Opción 2", "opcion b"} {
		_, _, err := env.uc.Clarify(ctx, usecases.HCDClarifyInput{ID: view.Unit.ID, Question: "Q1", Answer: a})
		if !errors.Is(err, domain.ErrValidation) {
			t.Errorf("respuesta %q: error %v, se esperaba un rechazo de validación", a, err)
		}
	}
	shown, err := env.uc.Show(ctx, view.Unit.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(shown.State.Doc.Clarifications) != 1 || !shown.State.Doc.Clarifications[0].Open {
		t.Fatalf("la aclaración debía seguir abierta: %+v", shown.State.Doc.Clarifications)
	}
	if _, _, err := env.uc.Clarify(ctx, usecases.HCDClarifyInput{ID: view.Unit.ID, Question: "Q1", Answer: "3 — en ambos sitios"}); err != nil {
		t.Fatalf("una respuesta con texto debía aceptarse: %v", err)
	}
	if _, _, err := env.uc.Clarify(ctx, usecases.HCDClarifyInput{ID: view.Unit.ID, Ask: "¿Otra?"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := env.uc.Clarify(ctx, usecases.HCDClarifyInput{ID: view.Unit.ID, Question: "Q2", Answer: "sí"}); err != nil {
		t.Fatalf("«sí» debía aceptarse: %v", err)
	}
}
