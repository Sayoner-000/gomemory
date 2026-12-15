package usecases_test

import (
	"context"
	"strings"
	"testing"

	"mem/application/usecases"
	"mem/domain"
)

func TestHCD107SplashRecheck_UsecaseEnforcesOneFullRound(t *testing.T) {
	env, ctx := newHCDEnv(t), context.Background()
	view, err := env.uc.Start(ctx, usecases.HCDStartInput{Kind: "evolution", Lane: "full", Title: "Tope splash", Why: "full", Intent: "Limitar rondas de splash"})
	if err != nil {
		t.Fatal(err)
	}
	editDoc(t, env, view, append(commonFill,
		"### US1. pendiente\npendiente\n- C-01: pendiente",
		"### US1. Tope de splash\nComo autor, quiero una ronda completa y recheck acotado, para cerrar sin scope creep.\n- C-01: Dado una ronda completada, cuando se corrige un blocker, entonces solo se permite recheck.",
	)...)
	view, err = env.uc.Show(ctx, view.Unit.ID)
	if err != nil {
		t.Fatal(err)
	}
	rev1 := domain.HCDReviewRevision(view.DefinitionRevision)
	if _, _, err := env.uc.RecordDefinitionReview(ctx, usecases.HCDDefinitionReviewInput{
		ID: view.Unit.ID, Revision: rev1, OperationID: "soc-1", Kind: "socratic", Action: "complete", Client: "pi",
		Payload: domain.HCDDefinitionReviewPayload{Summary: "Contexto suficiente"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := env.uc.RecordDefinitionReview(ctx, usecases.HCDDefinitionReviewInput{
		ID: view.Unit.ID, Revision: rev1, OperationID: "acc-1", Kind: "splash", Action: "accept", Client: "pi",
		Payload: domain.HCDDefinitionReviewPayload{Quote: "acepto"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := env.uc.RecordDefinitionReview(ctx, usecases.HCDDefinitionReviewInput{
		ID: view.Unit.ID, Revision: rev1, OperationID: "st-1", Kind: "splash", Action: "start", Client: "pi",
		Payload: domain.HCDDefinitionReviewPayload{AttemptID: "att-1"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := env.uc.RecordDefinitionReview(ctx, usecases.HCDDefinitionReviewInput{
		ID: view.Unit.ID, Revision: rev1, OperationID: "cp-1", Kind: "splash", Action: "complete", Client: "pi",
		Payload: domain.HCDDefinitionReviewPayload{
			AttemptID: "att-1",
			Summary:   "Un blocker",
			Findings:  []domain.HCDReviewFinding{{ID: "B1", Severity: "Blocker", Problem: "Aclarar criterio"}},
		},
	}); err != nil {
		t.Fatal(err)
	}

	// Edit definition to fix B1 -> new revision rev2.
	editDoc(t, env, view, "solo se permite recheck.", "solo se permite recheck sobre hallazgos abiertos.")
	view, err = env.uc.Show(ctx, view.Unit.ID)
	if err != nil {
		t.Fatal(err)
	}
	rev2 := domain.HCDReviewRevision(view.DefinitionRevision)
	if rev2 == rev1 {
		t.Fatal("expected definition revision to change after fix")
	}
	if _, _, err := env.uc.RecordDefinitionReview(ctx, usecases.HCDDefinitionReviewInput{
		ID: view.Unit.ID, Revision: rev2, OperationID: "soc-2", Kind: "socratic", Action: "complete", Client: "pi",
		Payload: domain.HCDDefinitionReviewPayload{Summary: "Tras corregir B1"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := env.uc.RecordDefinitionReview(ctx, usecases.HCDDefinitionReviewInput{
		ID: view.Unit.ID, Revision: rev2, OperationID: "acc-2", Kind: "splash", Action: "accept", Client: "pi",
		Payload: domain.HCDDefinitionReviewPayload{Quote: "recheck B1"},
	}); err != nil {
		t.Fatal(err)
	}

	// Second full start MUST fail.
	if _, _, err := env.uc.RecordDefinitionReview(ctx, usecases.HCDDefinitionReviewInput{
		ID: view.Unit.ID, Revision: rev2, OperationID: "st-2-full", Kind: "splash", Action: "start", Client: "pi",
		Payload: domain.HCDDefinitionReviewPayload{AttemptID: "att-2"},
	}); err == nil || !strings.Contains(err.Error(), "recheck") {
		t.Fatalf("expected second full start rejected, got %v", err)
	}

	// Recheck start + clean complete succeeds and unlocks Approve.
	if _, _, err := env.uc.RecordDefinitionReview(ctx, usecases.HCDDefinitionReviewInput{
		ID: view.Unit.ID, Revision: rev2, OperationID: "st-2", Kind: "splash", Action: "start", Client: "pi",
		Payload: domain.HCDDefinitionReviewPayload{AttemptID: "att-2", Recheck: true},
	}); err != nil {
		t.Fatalf("recheck start: %v", err)
	}
	if _, _, err := env.uc.RecordDefinitionReview(ctx, usecases.HCDDefinitionReviewInput{
		ID: view.Unit.ID, Revision: rev2, OperationID: "cp-2-new", Kind: "splash", Action: "complete", Client: "pi",
		Payload: domain.HCDDefinitionReviewPayload{
			AttemptID: "att-2", Summary: "Scope creep", Recheck: true,
			Findings: []domain.HCDReviewFinding{{ID: "B99", Severity: "Blocker", Problem: "Inventado"}},
		},
	}); err == nil || !strings.Contains(err.Error(), "B99") {
		t.Fatalf("expected scope-creep finding rejected, got %v", err)
	}
	if _, _, err := env.uc.RecordDefinitionReview(ctx, usecases.HCDDefinitionReviewInput{
		ID: view.Unit.ID, Revision: rev2, OperationID: "cp-2", Kind: "splash", Action: "complete", Client: "pi",
		Payload: domain.HCDDefinitionReviewPayload{AttemptID: "att-2", Summary: "B1 resuelto", Recheck: true},
	}); err != nil {
		t.Fatalf("recheck complete: %v", err)
	}
	if _, err := env.uc.Approve(ctx, usecases.HCDApproveInput{ID: view.Unit.ID, Quote: "apruebo " + string(rev2), Client: "pi"}); err != nil {
		t.Fatalf("approve after recheck: %v", err)
	}
}
