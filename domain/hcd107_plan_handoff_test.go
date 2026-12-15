package domain

import (
	"os"
	"strings"
	"testing"
)

func TestHCD107ParseAtomicPlan_MarkdownTree(t *testing.T) {
	raw := "```text\n" +
		"🎯 Optimizar el protocolo HCD sin doble planificación\n" +
		"├─ [1] Política de Git\n" +
		"│  ├─ [1.1] ✓ Añadir HCDGitFlow en settings → go test ./adapters/secondary/persistence -run TestGitFlow\n" +
		"│  └─ [1.2] ✓ Retirar avisos repetidos → go test ./domain -run TestGitPolicy   (dep: 1.1)\n" +
		"├─ [2] Traspaso plan→HCD (∥)\n" +
		"│  └─ [2.1] ✓ Parsear plan→HCD en domain → go test ./domain -run TestPlan   (∥)\n" +
		"└─ [3] ⚠ no atómica → falta decisión externa\n" +
		"```\n" +
		"Incluido: motor HCD y plantillas\n" +
		"Excluido: pi-gomemory\n"

	plan, err := ParseAtomicPlan(raw)
	if err != nil {
		t.Fatalf("ParseAtomicPlan: %v", err)
	}
	if plan.Objective != "Optimizar el protocolo HCD sin doble planificación" {
		t.Fatalf("Objective=%q", plan.Objective)
	}
	if plan.Included != "motor HCD y plantillas" || plan.Excluded != "pi-gomemory" {
		t.Fatalf("scope included=%q excluded=%q", plan.Included, plan.Excluded)
	}
	if len(plan.Tasks) != 3 {
		t.Fatalf("got %d tasks, want 3: %+v", len(plan.Tasks), plan.Tasks)
	}
	if plan.Tasks[0].Text != "Añadir HCDGitFlow en settings" || plan.Tasks[0].Check != "go test ./adapters/secondary/persistence -run TestGitFlow" {
		t.Fatalf("task 0 = %+v", plan.Tasks[0])
	}
	if plan.Tasks[1].Text != "Retirar avisos repetidos" || plan.Tasks[1].Check != "go test ./domain -run TestGitPolicy" {
		t.Fatalf("task 1 = %+v", plan.Tasks[1])
	}
	// Internal arrow in task text must not break split on the final check arrow.
	if strings.Contains(plan.Tasks[2].Text, "→") || plan.Tasks[2].Check != "go test ./domain -run TestPlan" {
		t.Fatalf("task 2 = %+v", plan.Tasks[2])
	}
	if len(plan.OpenItems) != 1 {
		t.Fatalf("expected 1 non-atomic open item, got %+v", plan.OpenItems)
	}
}

func TestHCD107ParseAtomicPlan_JSONAndValidation(t *testing.T) {
	raw := `{"objective":"Traspaso JSON","included":"pkg/a","excluded":"pkg/b","tasks":[{"text":"Crear parser","check":"go test ./domain"}]}`
	plan, err := ParseAtomicPlan(raw)
	if err != nil {
		t.Fatalf("ParseAtomicPlan JSON: %v", err)
	}
	if plan.Objective != "Traspaso JSON" || len(plan.Tasks) != 1 || plan.Tasks[0].Check != "go test ./domain" {
		t.Fatalf("unexpected JSON plan: %+v", plan)
	}
	if _, err := ParseAtomicPlan("sin hojas ejecutables"); err == nil {
		t.Fatalf("expected validation error when no tasks exist")
	}
}

func TestHCD107RenderUnitFromPlan(t *testing.T) {
	tpl, err := os.ReadFile("../infrastructure/templates/hcd/unit/unit.md")
	if err != nil {
		t.Fatal(err)
	}
	plan := AtomicPlan{
		Objective: "Importar hojas del plan aprobado",
		Included:  "domain/hcd_doc.go",
		Excluded:  "pi-gomemory",
		Tasks: []AtomicPlanTask{
			{Text: "Parsear hojas", Check: "go test ./domain -run TestA"},
			{Text: "Renderizar checklist", Check: "go test ./domain -run TestB"},
		},
	}
	u := Unit{ID: "HCD-107", Title: "Plan handoff", Kind: KindEvolution, Lane: LaneFast, Why: "plan aprobado"}
	rendered := RenderUnitFromPlan(string(tpl), u, "", plan)

	doc, pending := ParseUnitDoc([]byte(rendered), u.Kind, u.Lane)
	if doc.Sections[SectionIntent] != "Importar hojas del plan aprobado" {
		t.Fatalf("Intent=%q", doc.Sections[SectionIntent])
	}
	if len(doc.Tasks) != 2 {
		t.Fatalf("expected 2 parsed tasks, got %d (%+v), pending=%+v", len(doc.Tasks), doc.Tasks, pending)
	}
	if doc.Tasks[0].ID != "1" || doc.Tasks[0].Check != "go test ./domain -run TestA" {
		t.Fatalf("task 1 = %+v", doc.Tasks[0])
	}
	if doc.Tasks[1].ID != "2" || doc.Tasks[1].Check != "go test ./domain -run TestB" {
		t.Fatalf("task 2 = %+v", doc.Tasks[1])
	}
	// Scope should have no pending checks since Included and Excluded came from plan.
	for _, p := range pending {
		if strings.HasPrefix(p.Field, SectionScope) || p.Field == SectionIntent || p.Code == "CHECKLIST-FORMAT" {
			t.Fatalf("unexpected pending check from plan handoff: %+v", p)
		}
	}
}
