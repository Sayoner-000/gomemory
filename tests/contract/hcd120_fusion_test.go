package main

import (
	"reflect"
	"strings"
	"testing"

	"mem/domain"
)

// HCD-120: /hcd-fusion revisa la mantenibilidad del diff de la unidad tras el
// último verde, y la Constitución y el Playbook la previenen desde el diseño.
func TestHCDFusion(t *testing.T) {
	const base = "../../infrastructure/templates/"
	requireAll := func(t *testing.T, body string, guards ...string) {
		t.Helper()
		for _, guard := range guards {
			if !strings.Contains(body, guard) {
				t.Errorf("falta %q", guard)
			}
		}
	}

	t.Run("constitucion", func(t *testing.T) {
		body := readAll(t, base+"speckit-constitution-gen.md")
		// HCD-121: la plantilla no fija fechas; las da el historial de cada rama.
		for _, banned := range []string{"Fecha de corte", "Última enmienda", "fecha de corte"} {
			if strings.Contains(body, banned) {
				t.Errorf("la plantilla no debe contener %q", banned)
			}
		}
		_, section, found := strings.Cut(body, "### 16.1 Diseño mantenible")
		if !found {
			t.Fatal("falta la §16.1 «Diseño mantenible»")
		}
		section, _, _ = strings.Cut(section, "\n## ")
		requireAll(t, section, "1000 líneas", "condicionales ad hoc", "indirección",
			"casts", "opcionales", "capa canónica", "utilidades existentes", "atómica",
			"redistribuir", "/hcd-fusion")
	})

	t.Run("playbook", func(t *testing.T) {
		body := readAll(t, base+"hcd/hcd-playbook.md")
		for i := 1; i <= 7; i++ {
			id := "### HCD-QUALITY-0" + string(rune('0'+i)) + "."
			_, rule, found := strings.Cut(body, id)
			if !found {
				t.Errorf("falta %s", id)
				continue
			}
			rule, _, _ = strings.Cut(rule, "\n### ")
			requireAll(t, rule, "Descripción:", "Ámbito:", "Comprobación:", "Evidencia:", "§16.1")
		}
		requireAll(t, body, "| §16.1 | HCD-QUALITY-01–07 |")
	})

	t.Run("skill", func(t *testing.T) {
		body := readAll(t, base+"hcd/hcd-fusion/SKILL.md")
		requireAll(t, body, "name: hcd-fusion", "diff de la unidad", "mem hcd impact",
			"--cycles", "Bloqueos presuntos", "/hcd-tasks", "rechazo justificado",
			"1000 líneas", "300 líneas", "## Fusión", "work_revision", "huella")
		// ACR C-001: el motor solo calcula ciclos con --cycles; la consulta del
		// radio de impacto de la revisión (paso 2) debe pedirlos siempre.
		_, step2, _ := strings.Cut(body, "## 2.")
		step2, _, _ = strings.Cut(step2, "## 3.")
		if !strings.Contains(step2, "mem hcd impact --cycles --json") {
			t.Error("el paso 2 debe consultar el impacto con --cycles")
		}
		// C-08: agnóstica del agente.
		for _, foreign := range []string{"Claude", "Codex", "OpenCode", "agy", "Pi ", ".claude", "~/", "--client pi", "Agent tool", "subagent"} {
			if strings.Contains(body, foreign) {
				t.Errorf("nombra %q, propio de un agente", foreign)
			}
		}
		requireAll(t, readAll(t, base+"hcd/commands/hcd-fusion.md"), "Carga la skill `hcd-fusion`")
	})

	t.Run("ceremonia", func(t *testing.T) {
		requireAll(t, readAll(t, base+"hcd/hcd/SKILL.md"), "/hcd-fusion")
		verify := readAll(t, base+"hcd/hcd-verify/SKILL.md")
		step1, _, _ := strings.Cut(verify, "\n2. ")
		fusion := strings.Index(step1, "/hcd-fusion")
		stale := strings.Index(step1, "mem hcd verify --stale")
		if fusion < 0 || stale < 0 || fusion > stale {
			t.Errorf("el paso 1 de hcd-verify debe pedir /hcd-fusion antes de --stale (fusión=%d, stale=%d)", fusion, stale)
		}
	})

	t.Run("cierre", func(t *testing.T) {
		requireAll(t, readAll(t, base+"hcd/hcd-close/SKILL.md"), "## Fusión", "work_revision", "/hcd-fusion", "omisión")
		// La sección del informe no forma parte de las revisiones: escribirla no
		// invalida la aprobación ni la evidencia.
		doc := "# HCD-999 · x\n\n## Intención\nAlgo.\n\n## Checklist\n- [ ] 1. Hacer → go test ./...\n"
		before, _ := domain.ParseUnitDoc([]byte(doc), domain.KindEvolution, domain.LaneFast)
		after, _ := domain.ParseUnitDoc([]byte(doc+"\n## Fusión\nwork_revision: abc123abc123\n"), domain.KindEvolution, domain.LaneFast)
		if domain.WorkRevision(before) != domain.WorkRevision(after) || domain.DefinitionRevision(before) != domain.DefinitionRevision(after) {
			t.Error("la sección «## Fusión» altera las revisiones")
		}
	})

	t.Run("define", func(t *testing.T) {
		requireAll(t, readAll(t, base+"hcd/hcd-define/SKILL.md"), "Hogar canónico:", "/hcd-fusion")
		doc := func(extra string) []byte {
			return []byte("# HCD-999 · x\n\n## Intención\nAlgo.\n\n## Alcance\nIncluido: a\nExcluido: b\n" + extra +
				"\n## ¿Qué pasa si no lo hacemos?\nNada.\n\n## Alternativa más barata\nNinguna.\n\n## Checklist\n- [ ] 1. Hacer → go test ./...\n")
		}
		_, without := domain.ParseUnitDoc(doc(""), domain.KindFeature, domain.LaneFast)
		_, with := domain.ParseUnitDoc(doc("Hogar canónico: domain/x.go\n"), domain.KindFeature, domain.LaneFast)
		if !reflect.DeepEqual(without, with) {
			t.Errorf("«Hogar canónico» cambia los faltantes: %v → %v", without, with)
		}
	})
}
