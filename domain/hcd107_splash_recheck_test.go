package domain_test

import (
	"strings"
	"testing"
	"time"

	"mem/domain"
)

func TestHCD107SplashRecheck_TransitionsAndSummary(t *testing.T) {
	now := time.Now().UTC()
	rev1 := domain.HCDReviewRevision("a1fa639ae55a")
	rev2 := domain.HCDReviewRevision("b2eb740bf66b")

	// Round 1: accept -> start -> complete with Blocker B1 and Major M1.
	history := []domain.HCDDefinitionReviewEvent{
		{OperationID: "op-a1", UnitID: "HCD-107", Revision: rev1, Kind: "splash", Action: "accept", Client: "pi", CreatedAt: now, Payload: domain.HCDDefinitionReviewPayload{Quote: "acepto"}},
		{OperationID: "op-s1", UnitID: "HCD-107", Revision: rev1, Kind: "splash", Action: "start", Client: "pi", CreatedAt: now, Payload: domain.HCDDefinitionReviewPayload{AttemptID: "att-1"}},
		{OperationID: "op-c1", UnitID: "HCD-107", Revision: rev1, Kind: "splash", Action: "complete", Client: "pi", CreatedAt: now, Payload: domain.HCDDefinitionReviewPayload{
			AttemptID: "att-1",
			Summary:   "Primera ronda",
			Findings: []domain.HCDReviewFinding{
				{ID: "B1", Severity: "Blocker", Problem: "Ruta inexistente"},
				{ID: "M1", Severity: "Major", Problem: "Criterio vago"},
			},
		}},
	}

	// Recheck without a prior completed round must be rejected.
	recheckEarly := domain.HCDDefinitionReviewEvent{
		OperationID: "op-early", UnitID: "HCD-107", Revision: rev1, Kind: "splash", Action: "start", Client: "pi", CreatedAt: now,
		Payload: domain.HCDDefinitionReviewPayload{AttemptID: "att-0", Recheck: true},
	}
	if err := recheckEarly.ValidateTransition(history[:1]); err == nil || !strings.Contains(err.Error(), "recheck") {
		t.Fatalf("expected recheck without prior round rejected, got %v", err)
	}

	// After editing doc (rev2): accept rev2, then a 2nd full start (Recheck=false) MUST be rejected.
	acceptRev2 := domain.HCDDefinitionReviewEvent{
		OperationID: "op-a2", UnitID: "HCD-107", Revision: rev2, Kind: "splash", Action: "accept", Client: "pi", CreatedAt: now,
		Payload: domain.HCDDefinitionReviewPayload{Quote: "recheck B1"},
	}
	history = append(history, acceptRev2)

	secondFullStart := domain.HCDDefinitionReviewEvent{
		OperationID: "op-s2-full", UnitID: "HCD-107", Revision: rev2, Kind: "splash", Action: "start", Client: "pi", CreatedAt: now,
		Payload: domain.HCDDefinitionReviewPayload{AttemptID: "att-2", Recheck: false},
	}
	if err := secondFullStart.ValidateTransition(history); err == nil || !strings.Contains(err.Error(), "recheck") {
		t.Fatalf("expected second full splash start rejected without --recheck, got %v", err)
	}

	// Start with Recheck=true succeeds.
	recheckStart := domain.HCDDefinitionReviewEvent{
		OperationID: "op-s2", UnitID: "HCD-107", Revision: rev2, Kind: "splash", Action: "start", Client: "pi", CreatedAt: now,
		Payload: domain.HCDDefinitionReviewPayload{AttemptID: "att-2", Recheck: true},
	}
	if err := recheckStart.ValidateTransition(history); err != nil {
		t.Fatalf("expected recheck start allowed, got %v", err)
	}
	history = append(history, recheckStart)

	// Recheck complete introducing a brand-new finding B99 (scope creep) MUST be rejected.
	creepComplete := domain.HCDDefinitionReviewEvent{
		OperationID: "op-c2-creep", UnitID: "HCD-107", Revision: rev2, Kind: "splash", Action: "complete", Client: "pi", CreatedAt: now,
		Payload: domain.HCDDefinitionReviewPayload{
			AttemptID: "att-2",
			Summary:   "Encontré algo nuevo fuera de alcance",
			Recheck:   true,
			Findings:  []domain.HCDReviewFinding{{ID: "B99", Severity: "Blocker", Problem: "Atestación nueva"}},
		},
	}
	if err := creepComplete.ValidateTransition(history); err == nil || !strings.Contains(err.Error(), "B99") {
		t.Fatalf("expected new finding B99 rejected in recheck, got %v", err)
	}

	// Recheck complete reporting only previously open finding B1 or empty findings MUST succeed.
	stillOpen := domain.HCDDefinitionReviewEvent{
		OperationID: "op-c2-open", UnitID: "HCD-107", Revision: rev2, Kind: "splash", Action: "complete", Client: "pi", CreatedAt: now,
		Payload: domain.HCDDefinitionReviewPayload{
			AttemptID: "att-2",
			Summary:   "B1 sigue pendiente",
			Recheck:   true,
			Findings:  []domain.HCDReviewFinding{{ID: "B1", Severity: "Blocker", Problem: "Ruta aún inexistente"}},
		},
	}
	if err := stillOpen.ValidateTransition(history); err != nil {
		t.Fatalf("expected recheck citing prior open B1 allowed, got %v", err)
	}

	cleanComplete := domain.HCDDefinitionReviewEvent{
		OperationID: "op-c2-clean", UnitID: "HCD-107", Revision: rev2, Kind: "splash", Action: "complete", Client: "pi", CreatedAt: now,
		Payload: domain.HCDDefinitionReviewPayload{
			AttemptID: "att-2",
			Summary:   "B1 corregido",
			Recheck:   true,
		},
	}
	if err := cleanComplete.ValidateTransition(history); err != nil {
		t.Fatalf("expected clean recheck complete allowed, got %v", err)
	}

	// DefinitionReviewSummary exposes splash_rounds, splash_recheck_only and splash_open_findings.
	doc := validFullDoc()
	d, pending := domain.ParseUnitDoc([]byte(doc), domain.KindEvolution, domain.LaneFull)
	st := domain.HCDState{
		Unit:         domain.Unit{ID: "HCD-107", Kind: domain.KindEvolution, Lane: domain.LaneFull, State: domain.UnitActive},
		Doc:          d,
		Pending:      pending,
		ReviewEvents: history[:3], // 1 completed round on rev1, current doc is another rev
	}
	summary := st.DefinitionReviewSummary()
	if rounds, _ := summary["splash_rounds"].(int); rounds != 1 {
		t.Fatalf("splash_rounds=%v, want 1", summary["splash_rounds"])
	}
	if recheckOnly, _ := summary["splash_recheck_only"].(bool); !recheckOnly {
		t.Fatalf("splash_recheck_only=%v, want true", summary["splash_recheck_only"])
	}
	openIDs, _ := summary["splash_open_findings"].([]string)
	if len(openIDs) != 2 || openIDs[0] != "B1" || openIDs[1] != "M1" {
		t.Fatalf("splash_open_findings=%v, want [B1 M1]", openIDs)
	}
}
