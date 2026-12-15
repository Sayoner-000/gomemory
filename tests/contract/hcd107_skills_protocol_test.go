package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHCD107SkillsProtocol(t *testing.T) {
	skills := []string{
		"hcd", "hcd-define", "hcd-clarify", "hcd-approve", "hcd-slice",
		"hcd-tasks", "hcd-implement", "hcd-verify", "hcd-analyze", "hcd-close",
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
