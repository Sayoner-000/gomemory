package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mem/version"
)

// HCD-112: `mem update` refresca la integración con `mem install` de alcance
// proyecto. Ese install debe dejar al día las skills que solo instala el
// alcance global, pero únicamente donde ya hay una copia íntegra de gomemory.
func TestInstallProyectoRefrescaSkillsGlobalesGestionadas(t *testing.T) {
	s := newLifecycleSandbox(t)
	for _, agent := range []string{".claude", ".codex"} {
		mustMkdir(t, filepath.Join(s.Home, agent))
	}
	oldMark := func(skill, body string) string {
		return fmt.Sprintf(`{"schema":1,"skill":%q,"mem_version":"0.0.1","sha256":"%x"}`+"\n", skill, sha256.Sum256([]byte(body)))
	}
	intact := func(agent, skill string) string {
		dir := filepath.Join(s.Home, agent, "skills", skill)
		mustWrite(t, filepath.Join(dir, "SKILL.md"), "versión antigua\n")
		mustWrite(t, filepath.Join(dir, gitlabReleaseMark), oldMark(skill, "versión antigua\n"))
		return dir
	}
	release := intact(".codex", "gitlab-release")
	adversarial := intact(".codex", "adversarial-consensus-review")

	// Copia editada por la persona: la marca ya no coincide con el contenido.
	edited := filepath.Join(s.Home, ".claude", "skills", "gitlab-release")
	mustWrite(t, filepath.Join(edited, "SKILL.md"), "copia editada\n")
	mustWrite(t, filepath.Join(edited, gitlabReleaseMark), oldMark("gitlab-release", "versión antigua\n"))
	editedMark := readAll(t, filepath.Join(edited, gitlabReleaseMark))

	p := s.Project("refresco-skills")
	r := s.Run("", p, "install", "--yes", "--scope", "project", "--agents", "codex", p)
	if r.ExitCode != 0 {
		t.Fatalf("install: %s%s", r.Stdout, r.Stderr)
	}

	for dir, tpl := range map[string]string{
		release:     "gitlab-release/SKILL.md",
		adversarial: "adversarial-consensus-review/SKILL.md",
	} {
		body := readAll(t, filepath.Join("../../infrastructure/templates", tpl))
		if got := readAll(t, filepath.Join(dir, "SKILL.md")); got != body {
			t.Errorf("%s no se refrescó con la plantilla", dir)
		}
		var mark struct {
			MemVersion string `json:"mem_version"`
			SHA256     string `json:"sha256"`
		}
		if err := json.Unmarshal([]byte(readAll(t, filepath.Join(dir, gitlabReleaseMark))), &mark); err != nil {
			t.Fatal(err)
		}
		if mark.MemVersion != version.Version || mark.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(body))) {
			t.Errorf("%s: marca sin actualizar: %+v", dir, mark)
		}
	}

	if got := readAll(t, filepath.Join(edited, "SKILL.md")); got != "copia editada\n" {
		t.Error("se sobrescribió una copia editada")
	}
	if got := readAll(t, filepath.Join(edited, gitlabReleaseMark)); got != editedMark {
		t.Error("se reescribió la marca de una copia editada")
	}
	if !strings.Contains(r.Stdout+r.Stderr, filepath.Join(".claude", "skills", "gitlab-release")) {
		t.Errorf("no se informó la copia conservada: %s", r.Stdout)
	}

	// Sin copia previa no se instala nada nuevo.
	for _, absent := range []string{
		filepath.Join(s.Home, ".claude", "skills", "adversarial-consensus-review"),
		filepath.Join(s.Home, ".codex", "skills", "defensive-qa-audit"),
		filepath.Join(s.Home, ".codex", "skills", "socratica"),
	} {
		if _, err := os.Lstat(absent); !os.IsNotExist(err) {
			t.Errorf("se creó %s sin copia previa (%v)", absent, err)
		}
	}
}
