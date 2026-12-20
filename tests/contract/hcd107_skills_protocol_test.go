package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHCDContextualBranchPreflight(t *testing.T) {
	const root = "../../infrastructure/templates/"
	skill := readAll(t, root+"hcd/hcd/SKILL.md")
	before, _, ok := strings.Cut(skill, "mem hcd start")
	if !ok {
		t.Fatal("falta start en la entrada HCD")
	}
	for _, rule := range []string{
		"Preflight Git", "git status --short --branch", "mem settings", "sin Git",
		"rama protegida", "cambios ajenos", "HEAD separado", "lote", "git switch -c",
		"autorización explícita", "al retomar", "--from-plan",
	} {
		if !strings.Contains(before, rule) {
			t.Errorf("falta %q antes de start", rule)
		}
	}
	for _, path := range []string{
		"atomic-plan-method.md", "locales/es/atomic_plan.md.tmpl", "locales/en/atomic_plan.md.tmpl",
		"locales/es/mcp_instructions.md.tmpl", "locales/en/mcp_instructions.md.tmpl",
		"locales/es/get_context.md.tmpl", "locales/en/get_context.md.tmpl",
	} {
		checkHCDPreflight(t, path, readAll(t, root+path))
	}
	for _, lang := range []string{"es", "en"} {
		path := root + "locales/" + lang + "/messages.json"
		var gate struct {
			Approved string `json:"agy_plan_approved_gate"`
		}
		if err := json.Unmarshal([]byte(readAll(t, path)), &gate); err != nil {
			t.Fatal(err)
		}
		checkHCDPreflight(t, path, gate.Approved)
	}
	_, hook, _ := strings.Cut(readAll(t, "../../adapters/primary/cli/hook_prompt.go"), "var memoryProtocolReminder =")
	checkHCDPreflight(t, "memoryProtocolReminder", hook)
}

func checkHCDPreflight(t *testing.T, path, prompt string) {
	t.Helper()
	prefix, resume, found := strings.Cut(prompt, "--from-plan")
	if !found || !strings.Contains(prefix, "preflight") {
		t.Errorf("%s: falta preflight antes de --from-plan", path)
	}
	beforeAction, _, found := strings.Cut(resume, "next_action")
	if !found || !strings.Contains(beforeAction, "preflight") {
		t.Errorf("%s: falta preflight al retomar antes de next_action", path)
	}
}

func TestHCD107SkillsProtocol(t *testing.T) {
	skills := []string{
		"hcd", "hcd-define", "hcd-clarify", "hcd-approve", "hcd-slice",
		"hcd-tasks", "hcd-implement", "hcd-verify", "hcd-fusion", "hcd-analyze", "hcd-close",
	}
	base := "../../infrastructure/templates/hcd"

	for _, name := range skills {
		raw, err := os.ReadFile(filepath.Join(base, name, "SKILL.md"))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		text := string(raw)

		// Regla 9 (P5): no obligar a releer Constitución y Playbook en 4 pasos;
		// leer una sola vez al definir (o si norms_changed) y citar solo huellas.
		if strings.Contains(text, "Antes de definir, aprobar, implementar y cerrar, lee `mem constitution` y `mem playbook`") {
			t.Errorf("%s: todavía obliga a releer Constitución y Playbook en 4 pasos", name)
		}
		if !strings.Contains(text, "norms_changed") || !strings.Contains(text, "huella") {
			t.Errorf("%s: Regla 9 debe indicar lectura al definir/norms_changed y cita por huella", name)
		}

		// Regla 7 (P5): warnings informativos y un único next_action.
		if !strings.Contains(text, "informativo") {
			t.Errorf("%s: Regla 7 debe aclarar que los warnings son informativos frente a next_action", name)
		}

		// OpenCode wrapper parity check: each command wrapper exists and delegates cleanly.
		wrapper, err := os.ReadFile(filepath.Join(base, "commands", name+".md"))
		if err != nil {
			t.Fatalf("commands/%s.md: %v", name, err)
		}
		if !strings.Contains(string(wrapper), "Carga la skill `"+name+"`") {
			t.Errorf("commands/%s.md no delega en la skill %s", name, name)
		}
	}

	// P1+P2: HCD delegates Git to gitlab-release; no git add -A or git stash in skills.
	for _, name := range []string{"hcd", "hcd-implement", "hcd-close"} {
		raw, _ := os.ReadFile(filepath.Join(base, name, "SKILL.md"))
		text := string(raw)
		if strings.Contains(text, "git add -A") || strings.Contains(text, "git stash") {
			t.Errorf("%s: no debe mencionar git add -A ni git stash", name)
		}
		if !strings.Contains(text, "gitlab-release") {
			t.Errorf("%s: debe delegar ramas/lotes/PR a gitlab-release", name)
		}
	}

	// P3: plan handoff without re-decomposing.
	for _, name := range []string{"hcd", "hcd-define", "hcd-tasks"} {
		raw, _ := os.ReadFile(filepath.Join(base, name, "SKILL.md"))
		text := string(raw)
		if !strings.Contains(text, "--from-plan") && !strings.Contains(text, "plan aprobado") {
			t.Errorf("%s: debe documentar el traspaso del plan aprobado sin re-descomponer", name)
		}
	}

	// P4: Splash 1 full round + --recheck + closed lens (no open-ended "supuestos sin evidencia").
	approveRaw, _ := os.ReadFile(filepath.Join(base, "hcd-approve", "SKILL.md"))
	approveText := string(approveRaw)
	if !strings.Contains(approveText, "--recheck") {
		t.Errorf("hcd-approve: falta flujo --recheck para segundas rondas")
	}
	if strings.Contains(approveText, "supuestos sin evidencia") {
		t.Errorf("hcd-approve: la lente de splash no debe incluir 'supuestos sin evidencia' abierto")
	}
}
