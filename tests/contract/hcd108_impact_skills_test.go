package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHCD108SkillsImpactProtocol(t *testing.T) {
	base := "../../infrastructure/templates/hcd"
	read := func(skill string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(base, skill, "SKILL.md"))
		if err != nil {
			t.Fatalf("read %s: %v", skill, err)
		}
		return string(b)
	}

	impl := read("hcd-implement")
	if !strings.Contains(impl, "mem hcd impact") {
		t.Error("hcd-implement/SKILL.md debe documentar `mem hcd impact` antes de editar símbolos/archivos compartidos")
	}

	ver := read("hcd-verify")
	if !strings.Contains(ver, "mem hcd impact") {
		t.Error("hcd-verify/SKILL.md debe documentar `mem hcd impact` para seleccionar las pruebas afectadas del diff")
	}

	ana := read("hcd-analyze")
	if !strings.Contains(ana, "data.impact") || !strings.Contains(ana, "IMPORT-CYCLES") {
		t.Error("hcd-analyze/SKILL.md debe documentar `data.impact` y el hallazgo informativo `IMPORT-CYCLES`")
	}
}
