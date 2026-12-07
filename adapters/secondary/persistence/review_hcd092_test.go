package persistence

import (
	"reflect"
	"testing"
)

// TestHCD092ListReviewReJudgmentsEquivale: la lectura en bloque de los
// re-juicios de una revisión devuelve, por hallazgo, lo mismo que
// ListReJudgments, con la evidencia protegida y sin mezclar proyectos
// (HCD-092).
func TestHCD092ListReviewReJudgmentsEquivale(t *testing.T) {
	db := openTestDB(t)
	seedLedgerHistorico(t, db)
	for _, q := range []string{
		`INSERT INTO consensus_findings (id, review_id, consensus_local_id, status, severity, claim, source_finding_ids) VALUES (2, 1, 'C2', 'SUSPECT', 'LOW', 'otro', '[2]')`,
		`INSERT INTO rejudgments (id, review_id, round, consensus_finding_id, reviewer, state, evidence) VALUES (2, 1, 2, 1, 'B', 'UNRESOLVED', '["b"]')`,
		`INSERT INTO rejudgments (id, review_id, round, consensus_finding_id, reviewer, state, evidence) VALUES (3, 1, 1, 2, 'B', 'RESOLVED', '["c2"]')`,
		`INSERT INTO consensus_findings (id, review_id, consensus_local_id, status, severity, claim, source_finding_ids) VALUES (3, 1, 'C3', 'SUSPECT', 'LOW', 'sin re-juicios', '[2]')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	repo := NewReviewRepository(db).(*ReviewRepository)

	all, err := repo.ListReviewReJudgments("proj", "rv1")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("hallazgos con re-juicios = %d (%v), want 2", len(all), all)
	}
	for _, id := range []string{"C1", "C2", "C3"} {
		one, err := repo.ListReJudgments("proj", "rv1", id)
		if err != nil {
			t.Fatal(err)
		}
		if len(one) == 0 && len(all[id]) == 0 {
			continue
		}
		if !reflect.DeepEqual(all[id], one) {
			t.Fatalf("%s: en bloque %+v, por hallazgo %+v", id, all[id], one)
		}
	}
	assertProtected(t, "ListReviewReJudgments.evidence", all["C1"][0].Evidence[0])

	if _, err := repo.ListReviewReJudgments("proj", "no-existe"); err == nil {
		t.Fatal("una revisión inexistente debe fallar como ListReJudgments")
	}
}
