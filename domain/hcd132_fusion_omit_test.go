package domain

import (
	"strings"
	"testing"
)

// HCD-132 (ACR acr_d3eb79d5 S1 y S4): «omitida» seguida de cualquier separador
// es una omisión, y la falta de work_revision da un mensaje legible.
func TestHCD132FusionOmitidaConCualquierSeparador(t *testing.T) {
	cases := []struct {
		result     string
		omitted    bool
		omitReason string
	}{
		{"omitida: Vía rápida sin señales.", true, "Vía rápida sin señales."},
		{"omitida — sin señales", true, "sin señales"},
		{"omitida – sin señales", true, "sin señales"},
		{"omitida - sin señales", true, "sin señales"},
		{"Omitida, sin señales", true, "sin señales"},
		{"omitida.", true, ""},
		{"omitida", true, ""},
		{"omitidamente revisada", false, ""},
		{"sin hallazgos", false, ""},
	}
	for _, c := range cases {
		doc := UnitDoc{Sections: map[string]string{SectionFusion: "work_revision: abc\nResultado: " + c.result}}
		got := doc.ParseFusion()
		if got.Omitted != c.omitted || got.OmitReason != c.omitReason {
			t.Errorf("ParseFusion(%q) = omitted %v, reason %q; want %v, %q", c.result, got.Omitted, got.OmitReason, c.omitted, c.omitReason)
		}
	}
}

func TestHCD132FusionPuertaRechazaOmisionesMalEscritas(t *testing.T) {
	full := fill(render(t, KindFeature, LaneFull), LaneFull)
	full = string(ReplaceSection([]byte(full), SectionSlices, "### VS-01. Entrega\nTareas: 1\nCriterios: C-01", ""))
	full = strings.Replace(full, "## Checklist\n", "## Checklist\n- [ ] 1. Entregar en domain/x.go → go test ./domain\n", 1)
	base := stateOf(t, full, KindFeature, LaneFull)
	for _, result := range []string{"omitida — sin señales", "omitida.", "omitida - sin señales"} {
		s := stateOf(t, withFusionSection(full, base.WorkRevision(), result), KindFeature, LaneFull)
		if ok, _ := s.FusionSatisfied(); ok {
			t.Errorf("carril completo con %q no debe satisfacer la puerta", result)
		}
	}

	fast := withTask(fill(render(t, KindFeature, LaneFast), LaneFast))
	fbase := stateOf(t, fast, KindFeature, LaneFast)
	for _, result := range []string{"omitida.", "omitida —"} {
		s := stateOf(t, withFusionSection(fast, fbase.WorkRevision(), result), KindFeature, LaneFast)
		if ok, _ := s.FusionSatisfied(); ok {
			t.Errorf("vía rápida con %q (sin motivo) no debe satisfacer la puerta", result)
		}
	}
	s := stateOf(t, withFusionSection(fast, fbase.WorkRevision(), "omitida — sin señales"), KindFeature, LaneFast)
	if ok, reason := s.FusionSatisfied(); !ok {
		t.Errorf("vía rápida con motivo tras «—» debe satisfacer la puerta: %q", reason)
	}
}

func TestHCD132FusionSinWorkRevisionDaMensajeLegible(t *testing.T) {
	fast := withTask(fill(render(t, KindFeature, LaneFast), LaneFast))
	doc := fast + "\n## Fusión\nResultado: sin hallazgos\n"
	s := stateOf(t, doc, KindFeature, LaneFast)
	ok, reason := s.FusionSatisfied()
	if ok {
		t.Fatal("sin work_revision no debe satisfacer la puerta")
	}
	if strings.Contains(reason, "revisión  ") || !strings.Contains(reason, "work_revision") || !strings.Contains(reason, s.WorkRevision()) {
		t.Fatalf("mensaje sin work_revision = %q; debe nombrar work_revision y la vigente %s", reason, s.WorkRevision())
	}
}
