package domain

import (
	"encoding/json"
	"testing"
	"time"
)

func TestRedCorrectionIsNotEvidenceAndPreservesFixGate(t *testing.T) {
	for _, kind := range []Kind{KindFeature, KindFix} {
		doc := fill(render(t, kind, LaneFast), LaneFast)
		if kind != KindFix {
			doc = withTask(doc)
		}
		s := stateOf(t, doc, kind, LaneFast)
		attempt := red(s, "f0", t0, "1")
		attempt.ID = "attempt"
		attempt.ExitCode = 0
		raw, _ := json.Marshal(RedCorrectionDetails{Reason: "characterization", Quote: "autorizo", Client: "pi"})
		correction := Evidence{ID: "correction", UnitID: attempt.UnitID, Kind: EvidenceRedCorrection, Command: attempt.ID, Excerpt: string(raw), CreatedAt: t0.Add(time.Second), Revision: s.WorkRevision(), Fingerprint: s.Fingerprint}
		if correction.Passed() || correction.RedObserved() {
			t.Fatal("correction counts as test")
		}
		s.Evidence = []Evidence{attempt, green(s, s.Fingerprint, t0.Add(time.Second), "1"), correction}
		missing := s.RedMissing()
		if kind == KindFix && len(missing) != 1 || kind != KindFix && len(missing) != 0 {
			t.Fatalf("%s: %v", kind, missing)
		}
		if s.TaskStatuses()["1"] != TaskVerified {
			t.Fatal("correction changed green status")
		}
		// No green can be manufactured by a correction alone.
		s.Evidence = []Evidence{attempt, correction}
		if s.TaskStatuses()["1"] == TaskVerified {
			t.Fatal("manufactured green")
		}
		for _, variant := range []string{"bad-json", "missing-quote", "wrong-unit", "wrong-tasks", "before"} {
			c := correction
			switch variant {
			case "bad-json":
				c.Excerpt = "bad"
			case "missing-quote":
				c.Excerpt = `{"reason":"r","client":"pi"}`
			case "wrong-unit":
				c.UnitID = "other"
			case "wrong-tasks":
				c.Tasks = []string{"99"}
			case "before":
				c.CreatedAt = t0.Add(-time.Second)
			}
			s.Evidence = []Evidence{attempt, c}
			if _, ok := s.RedAttemptCorrection(attempt); ok {
				t.Fatal("invalid correction", variant)
			}
		}
	}
}
