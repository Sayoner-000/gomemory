package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// HCD-107 (reemplaza el comportamiento por defecto de HCD-089): las skills de
// entrada, implementación y cierre desacoplan Git de HCD por defecto, delegan
// ramas/lotes/PRs a gitlab-release y no proponen git stash ni git add -A.
func TestHCD089SkillsProposeBranchAndCommit(t *testing.T) {
	want := map[string][]string{
		"hcd":           {"gitlab-release", "data.git", "warnings"},
		"hcd-implement": {"gitlab-release", "data.git", "warnings"},
		"hcd-close":     {"gitlab-release", "warnings"},
	}
	for name, subs := range want {
		data, err := os.ReadFile(filepath.Join("../../../infrastructure/templates/hcd", name, "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		body := string(data)
		for _, s := range subs {
			if !strings.Contains(body, s) {
				t.Errorf("%s/SKILL.md no menciona %q", name, s)
			}
		}
		for _, forbidden := range []string{"git stash", "git add -A"} {
			if strings.Contains(body, forbidden) {
				t.Errorf("%s/SKILL.md no debe mencionar %q", name, forbidden)
			}
		}
	}
}
