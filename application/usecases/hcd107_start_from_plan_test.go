package usecases_test

import (
	"context"
	"testing"

	"mem/application/usecases"
)

func TestHCD107StartFromPlan_ImportsTasksAndIntent(t *testing.T) {
	env, ctx := newHCDEnv(t), context.Background()
	plan := `🎯 Eliminar la doble planificación
├─ [1] Parser
│  ├─ [1.1] ✓ Parsear plan aprobado → go test ./domain -run TestPlan
│  └─ [1.2] ✓ Conectar flag --from-plan → go test ./adapters/primary/cli/hcd -run TestFlag (dep: 1.1)
Incluido: domain y cli hcd
Excluido: pi-gomemory
`
	view, err := env.uc.Start(ctx, usecases.HCDStartInput{
		Kind:    "evolution",
		Lane:    "fast",
		Title:   "Traspaso plan a HCD",
		Why:     "plan aprobado",
		PlanRaw: plan,
		Client:  "pi",
	})
	if err != nil {
		t.Fatalf("Start with PlanRaw: %v", err)
	}
	if len(view.Tasks) != 2 {
		t.Fatalf("expected 2 imported tasks without re-decomposing, got %d: %+v", len(view.Tasks), view.Tasks)
	}
	if view.Tasks[0].Check != "go test ./domain -run TestPlan" || view.Tasks[1].Check != "go test ./adapters/primary/cli/hcd -run TestFlag" {
		t.Fatalf("unexpected imported tasks: %+v", view.Tasks)
	}
	if view.State.Doc.Sections["Intención"] != "Eliminar la doble planificación" {
		t.Fatalf("Intent=%q", view.State.Doc.Sections["Intención"])
	}
}

func TestHCD107StartFromPlan_InvalidPlanDoesNotCreateUnit(t *testing.T) {
	env, ctx := newHCDEnv(t), context.Background()
	_, err := env.uc.Start(ctx, usecases.HCDStartInput{
		Kind:    "evolution",
		Lane:    "fast",
		Title:   "Plan roto",
		Why:     "test",
		PlanRaw: "sin hojas",
	})
	if err == nil {
		t.Fatalf("expected validation error for empty plan")
	}
	if active, err := env.uc.HasActive(ctx); err != nil || active {
		t.Fatalf("invalid plan must not create active unit: active=%v err=%v", active, err)
	}
}
