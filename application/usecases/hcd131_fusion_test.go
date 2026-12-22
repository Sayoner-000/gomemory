package usecases_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"mem/application/usecases"
	"mem/domain"
)

func TestHCD131FusionGateInUsecase(t *testing.T) {
	t.Run("full_blocks_missing_and_omitted_then_closes_with_report", func(t *testing.T) {
		env, ctx := newHCDEnv(t), context.Background()
		view, err := env.uc.Start(ctx, usecases.HCDStartInput{Kind: "evolution", Lane: "full", Title: "Puerta fusión", Why: "contrato", Intent: "i"})
		if err != nil {
			t.Fatal(err)
		}
		editDoc(t, env, view, append(append(commonFill, storyFill...), "## Slices\n", "## Slices\n### VS-01. a\nTareas: 1\nCriterios: C-01\n", "## Checklist\n", "## Checklist\n- [ ] 1. a → git --version\n")...)
		view, _ = env.uc.Show(ctx, view.Unit.ID)
		view = completeReviewForApproval(t, env, view)
		if _, err := env.uc.Approve(ctx, usecases.HCDApproveInput{Quote: "apruebo"}); err != nil {
			t.Fatal(err)
		}
		view, _, err = env.uc.Verify(ctx, usecases.HCDVerifyInput{Tasks: []string{"1"}, Command: "git --version"})
		if err != nil || view.Stage != domain.StageClose || view.Next.Skill != "hcd-fusion" {
			t.Fatalf("after green without fusion = %s %+v %v", view.Stage, view.Next, err)
		}
		if _, err := env.uc.Close(ctx, usecases.HCDCloseInput{Quote: "apruebo"}); !errors.Is(err, domain.ErrNotAllowed) || !strings.Contains(err.Error(), "Fusión") {
			t.Fatalf("close without fusion must fail: %v", err)
		}
		writeFusion(t, env, view, "omitida: sin señales")
		if _, err := env.uc.Close(ctx, usecases.HCDCloseInput{Quote: "apruebo"}); !errors.Is(err, domain.ErrNotAllowed) || !strings.Contains(err.Error(), "omisión") {
			t.Fatalf("full close with omitted fusion must fail: %v", err)
		}
		editDoc(t, env, view, "Resultado: omitida: sin señales", "Resultado: sin hallazgos")
		view, err = env.uc.Show(ctx, view.Unit.ID)
		if err != nil || view.Next.Skill != "hcd-close" {
			t.Fatalf("show after valid fusion = %+v %v", view.Next, err)
		}
		closed, err := env.uc.Close(ctx, usecases.HCDCloseInput{Quote: "apruebo"})
		if err != nil || closed.Unit.State != domain.UnitClosed {
			t.Fatalf("close after valid fusion = %+v %v", closed.Unit, err)
		}
	})

	t.Run("fast_blocks_missing_and_accepts_omitted_with_reason", func(t *testing.T) {
		env, ctx := newHCDEnv(t), context.Background()
		view, err := env.uc.Start(ctx, usecases.HCDStartInput{Kind: "technical", Lane: "fast", Title: "Ajuste menor", Why: "simple", Intent: "i"})
		if err != nil {
			t.Fatal(err)
		}
		editDoc(t, env, view, append(commonFill, "## Checklist\n", "## Checklist\n- [ ] 1. Paso → git --version\n")...)
		view, _, err = env.uc.Verify(ctx, usecases.HCDVerifyInput{Tasks: []string{"1"}, Command: "git --version"})
		if err != nil || view.Next.Skill != "hcd-fusion" {
			t.Fatalf("fast after green without fusion = %+v %v", view.Next, err)
		}
		if _, err := env.uc.Close(ctx, usecases.HCDCloseInput{Quote: "apruebo"}); !errors.Is(err, domain.ErrNotAllowed) {
			t.Fatalf("fast close without fusion must fail: %v", err)
		}
		writeFusion(t, env, view, "omitida: Vía rápida sin señales.")
		closed, err := env.uc.Close(ctx, usecases.HCDCloseInput{Quote: "apruebo"})
		if err != nil || closed.Unit.State != domain.UnitClosed {
			t.Fatalf("fast close with omitted reason = %+v %v", closed.Unit, err)
		}
	})
}
