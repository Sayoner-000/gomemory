package domain

import (
	"strings"
	"testing"
)

func withFusionSection(doc, rev, result string) string {
	return doc + "\n## Fusión\nwork_revision: " + rev + "\nHuella: constitution_revision c6817f49005c · playbook_revision 7b71397043de\nResultado: " + result + "\n"
}

func TestHCD131Fusion_NextActionAndSatisfaction(t *testing.T) {
	t.Run("full_before_stale_requires_fusion_first", func(t *testing.T) {
		doc := fill(render(t, KindFeature, LaneFull), LaneFull)
		doc = string(ReplaceSection([]byte(doc), SectionSlices, "### VS-01. Entrega\nTareas: 1, 2\nCriterios: C-01", ""))
		doc = strings.Replace(doc, "## Checklist\n", "## Checklist\n- [ ] 1. Uno → go test ./a\n- [ ] 2. Dos → go test ./b\n", 1)
		s := stateOf(t, doc, KindFeature, LaneFull)
		s.ReviewEvents = []HCDDefinitionReviewEvent{socratic(s)}
		s.Approvals = []Approval{approve(s)}
		// Tarea 1 pasó en f1 (caducada en f2), tarea 2 pasó en f2 (vigente).
		s.Fingerprint = "f2"
		s.Evidence = []Evidence{
			green(s, "f1", t0, "1"),
			green(s, "f2", t0.Add(1), "2"),
		}
		if s.Stage() != StageVerify {
			t.Fatalf("stage = %s, want verify", s.Stage())
		}
		if next := s.NextAction(); next.Skill != "hcd-fusion" {
			t.Fatalf("next_action before fusion = %+v, want skill hcd-fusion", next)
		}

		// En full, omitida NO satisface la puerta.
		sOmitted := stateOf(t, withFusionSection(doc, s.WorkRevision(), "omitida: sin señales"), KindFeature, LaneFull)
		sOmitted.ReviewEvents = []HCDDefinitionReviewEvent{socratic(sOmitted)}
		sOmitted.Approvals = []Approval{approve(sOmitted)}
		sOmitted.Fingerprint = "f2"
		sOmitted.Evidence = s.Evidence
		if ok, _ := sOmitted.FusionSatisfied(); ok {
			t.Fatal("full lane must not accept omitted fusion")
		}
		if next := sOmitted.NextAction(); next.Skill != "hcd-fusion" {
			t.Fatalf("full omitted next_action = %+v, want hcd-fusion", next)
		}

		// Con informe válido y misma work_revision, avanza a hcd-verify (--stale).
		sValid := stateOf(t, withFusionSection(doc, s.WorkRevision(), "sin hallazgos"), KindFeature, LaneFull)
		sValid.ReviewEvents = []HCDDefinitionReviewEvent{socratic(sValid)}
		sValid.Approvals = []Approval{approve(sValid)}
		sValid.Fingerprint = "f2"
		sValid.Evidence = s.Evidence
		if ok, reason := sValid.FusionSatisfied(); !ok {
			t.Fatalf("expected fusion satisfied, got %q", reason)
		}
		if next := sValid.NextAction(); next.Skill != "hcd-verify" || !strings.Contains(next.Why, "--stale") {
			t.Fatalf("next_action after fusion = %+v, want hcd-verify --stale", next)
		}
	})

	t.Run("fast_in_close_requires_fusion_and_accepts_omitted_with_reason", func(t *testing.T) {
		doc := withTask(fill(render(t, KindFeature, LaneFast), LaneFast))
		s := stateOf(t, doc, KindFeature, LaneFast)
		s.Evidence = []Evidence{green(s, "f1", t0, "1")}
		if s.Stage() != StageClose {
			t.Fatalf("stage = %s, want close", s.Stage())
		}
		if next := s.NextAction(); next.Skill != "hcd-fusion" {
			t.Fatalf("fast close without fusion next_action = %+v, want hcd-fusion", next)
		}

		// omitida sin motivo no basta.
		sEmptyOmit := stateOf(t, withFusionSection(doc, s.WorkRevision(), "omitida:"), KindFeature, LaneFast)
		sEmptyOmit.Evidence = s.Evidence
		if ok, _ := sEmptyOmit.FusionSatisfied(); ok {
			t.Fatal("fast lane must reject omitida without reason")
		}

		// work_revision distinta no basta.
		sWrongRev := stateOf(t, withFusionSection(doc, "000000000000", "sin hallazgos"), KindFeature, LaneFast)
		sWrongRev.Evidence = s.Evidence
		if ok, _ := sWrongRev.FusionSatisfied(); ok {
			t.Fatal("mismatched work_revision must not satisfy fusion")
		}

		// omitida con motivo sí basta y avanza a hcd-close; las revisiones no cambian.
		sValid := stateOf(t, withFusionSection(doc, s.WorkRevision(), "omitida: Vía rápida sin señales."), KindFeature, LaneFast)
		sValid.Evidence = s.Evidence
		if sValid.WorkRevision() != s.WorkRevision() || sValid.DefinitionRevision() != s.DefinitionRevision() {
			t.Fatal("adding ## Fusión altered revisions")
		}
		if ok, reason := sValid.FusionSatisfied(); !ok {
			t.Fatalf("expected fast omitted with reason satisfied, got %q", reason)
		}
		if next := sValid.NextAction(); next.Skill != "hcd-close" {
			t.Fatalf("next_action after valid fusion = %+v, want hcd-close", next)
		}
	})

	t.Run("closed_unit_does_not_require_fusion", func(t *testing.T) {
		doc := withTask(fill(render(t, KindFeature, LaneFast), LaneFast))
		s := stateOf(t, doc, KindFeature, LaneFast)
		s.Unit.State = UnitClosed
		if s.Stage() != StageClosed {
			t.Fatalf("stage = %s, want closed", s.Stage())
		}
		if next := s.NextAction(); next.Skill != "hcd" {
			t.Fatalf("closed next_action = %+v, want hcd", next)
		}
		if got := codes(s.Analyze()); got["FUSION-MISSING:"+s.WorkRevision()] != "" || got["FUSION-INVALID:"+s.WorkRevision()] != "" {
			t.Fatalf("closed unit must not report fusion findings: %v", got)
		}
	})
}

func TestHCD131Fusion_AnalyzeGate(t *testing.T) {
	t.Run("full_missing_and_omitted_are_critical", func(t *testing.T) {
		doc := fill(render(t, KindFeature, LaneFull), LaneFull)
		doc = string(ReplaceSection([]byte(doc), SectionSlices, "### VS-01. Entrega\nTareas: 1\nCriterios: C-01", ""))
		doc = strings.Replace(doc, "## Checklist\n", "## Checklist\n- [ ] 1. Entregar en domain/x.go → go test ./domain\n", 1)
		s := stateOf(t, doc, KindFeature, LaneFull)
		s.ReviewEvents = []HCDDefinitionReviewEvent{socratic(s)}
		s.Approvals = []Approval{approve(s)}
		s.Evidence = []Evidence{green(s, "f1", t0, "1")}

		if got := codes(s.Analyze()); got["FUSION-MISSING:"+s.WorkRevision()] != SeverityCritical {
			t.Fatalf("full without fusion must report critical FUSION-MISSING: %v", got)
		}

		sOmitted := stateOf(t, withFusionSection(doc, s.WorkRevision(), "omitida: sin señales"), KindFeature, LaneFull)
		sOmitted.ReviewEvents = []HCDDefinitionReviewEvent{socratic(sOmitted)}
		sOmitted.Approvals = []Approval{approve(sOmitted)}
		sOmitted.Evidence = s.Evidence
		if got := codes(sOmitted.Analyze()); got["FUSION-INVALID:"+sOmitted.WorkRevision()] != SeverityCritical {
			t.Fatalf("full with omitted fusion must report critical FUSION-INVALID: %v", got)
		}

		sValid := stateOf(t, withFusionSection(doc, s.WorkRevision(), "sin hallazgos"), KindFeature, LaneFull)
		sValid.ReviewEvents = []HCDDefinitionReviewEvent{socratic(sValid)}
		sValid.Approvals = []Approval{approve(sValid)}
		sValid.Evidence = s.Evidence
		if HasCritical(sValid.Analyze()) {
			t.Fatalf("full with valid fusion must have no critical findings: %+v", sValid.Analyze())
		}
	})

	t.Run("fast_missing_is_critical_and_omitted_with_reason_passes", func(t *testing.T) {
		doc := withTask(fill(render(t, KindFeature, LaneFast), LaneFast))
		s := stateOf(t, doc, KindFeature, LaneFast)
		s.Evidence = []Evidence{green(s, "f1", t0, "1")}

		if got := codes(s.Analyze()); got["FUSION-MISSING:"+s.WorkRevision()] != SeverityCritical {
			t.Fatalf("fast without fusion must report critical FUSION-MISSING: %v", got)
		}

		sEmptyOmit := stateOf(t, withFusionSection(doc, s.WorkRevision(), "omitida:"), KindFeature, LaneFast)
		sEmptyOmit.Evidence = s.Evidence
		if got := codes(sEmptyOmit.Analyze()); got["FUSION-INVALID:"+sEmptyOmit.WorkRevision()] != SeverityCritical {
			t.Fatalf("fast with empty omitida must report critical FUSION-INVALID: %v", got)
		}

		sValid := stateOf(t, withFusionSection(doc, s.WorkRevision(), "omitida: Vía rápida sin señales."), KindFeature, LaneFast)
		sValid.Evidence = s.Evidence
		if HasCritical(sValid.Analyze()) {
			t.Fatalf("fast with valid omitida must have no critical findings: %+v", sValid.Analyze())
		}
	})
}
