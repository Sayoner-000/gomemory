package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// HCD-089: las skills de entrada, implementación y cierre proponen la rama de
// trabajo y el commit/push sin ejecutarlos.
func TestHCD089SkillsProposeBranchAndCommit(t *testing.T) {
	want := map[string][]string{
		"hcd":           {"git switch -c", "warnings", "confirm"},
		"hcd-implement": {"rama protegida", "warnings"},
		"hcd-close":     {"git push", "gitlab-release", "warnings"},
	}
	for name, subs := range want {
		data, err := os.ReadFile(filepath.Join("../../../infrastructure/templates/hcd", name, "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range subs {
			if !strings.Contains(string(data), s) {
				t.Errorf("%s/SKILL.md no menciona %q", name, s)
			}
		}
	}
}
