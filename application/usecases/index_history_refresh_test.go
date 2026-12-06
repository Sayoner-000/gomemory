package usecases_test

import (
	"context"
	"testing"

	"mem/adapters/secondary/persistence"
	"mem/application/ports"
	"mem/application/usecases"
	"mem/domain"
)

// HCD-082: Refresh crea y actualiza fichas, nunca retira memorias de pasos, y
// sin cambios no escribe.
func TestIndexHistory_RefreshNoRetiraPasos(t *testing.T) {
	env, ctx := newHCDEnv(t), context.Background()
	if _, err := env.uc.Start(ctx, usecases.HCDStartInput{Kind: "feature", Lane: "fast", Title: "Primera", Why: "simple", Intent: "Hacer algo"}); err != nil {
		t.Fatal(err)
	}
	memRepo := persistence.NewMemoryRepository(env.db)
	step := domain.Memory{Project: "p", Type: domain.Decision, Title: "HCD-001: carril fast", Content: "Carril fast"}
	if _, err := memRepo.Insert(&step); err != nil {
		t.Fatal(err)
	}
	uc := &usecases.IndexHistory{
		Units:    env.uc,
		Audits:   fakeAudits{"docs/audits/2026-11-06-x.md": "# Informe X\n\n## 2. Hallazgos\n\n| ID | Severidad | Problema |\n|---|---|---|\n| H-01 | Alta | Fuga en `adapters/x.go` |\n"},
		Memories: memRepo.(ports.HistoryMemories),
		History:  persistence.NewDecisionHistoryRepository(env.db),
		Project:  "p",
	}

	rep, err := uc.Refresh(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Created != 2 || rep.Deleted != 0 || !rep.Applied {
		t.Fatalf("refresh = %+v, se esperaban 2 fichas creadas y 0 retiradas", rep)
	}
	for _, topic := range []string{"hcd/HCD-001", "audit/2026-11-06-x.md"} {
		if n := countWhere(t, env.db, `topic_key = ?`, topic); n != 1 {
			t.Fatalf("fichas con %s = %d", topic, n)
		}
	}
	if n := countWhere(t, env.db, `title = 'HCD-001: carril fast'`); n != 1 {
		t.Fatalf("Refresh retiró la memoria de paso: quedan %d", n)
	}

	again, err := uc.Refresh(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if again.Created != 0 || again.Updated != 0 || again.Unchanged != 2 {
		t.Fatalf("repetir = %+v, se esperaba todo sin cambios", again)
	}
}
