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

const gitlabReleaseMark = ".gomemory-skill.json"

func TestGitlabReleaseSkillProtocol(t *testing.T) {
	s := newLifecycleSandbox(t)
	p := s.Project("release-protocol")
	r := s.Run("", p, "skill", "gitlab-release")
	if r.ExitCode != 0 || r.Stdout != readAll(t, "../../skills/gitlab-release/SKILL.md") {
		t.Fatalf("mem skill no coincide con la copia descargable (exit=%d): %s", r.ExitCode, r.Stderr)
	}
	body := r.Stdout
	steps := []string{
		"Por defecto, solo integra",
		"### Consulta temprana de CI",
		"## 2. Prepara la versión antes del primer push",
		"## 3. Envía el cambio por su rama",
		"### Un solo lote por SHA final",
		"### Verifica los bytes publicados",
	}
	pos := 0
	for _, step := range steps {
		i := strings.Index(body[pos:], step)
		if i < 0 {
			t.Fatalf("falta el paso del protocolo o está fuera de orden: %q", step)
		}
		pos += i + len(step)
	}
	for _, guard := range []string{
		"actions/workflows", "rules/branches", "check-runs", "ci_config_path", "external_status_checks",
		"visibilidad incompleta", "CI Skip para esta publicación", "autorización explícita para publicar",
		"sin recompilar",
		"Paraleliza los controles independientes",
		"solo debe aprobar si todos sus controles terminan con éxito",
		"Un fallo, una cancelación, una omisión o un resultado ausente bloquean el merge",
		"Perfila las pruebas lentas",
		"hereda `PATH`, `HOME` o herramientas reales del runner",
		"sin eliminar pruebas ni debilitar controles",
		"varias mediciones en el mismo tipo de evento",
	} {
		if !strings.Contains(body, guard) {
			t.Errorf("falta la consulta o salvaguarda %q", guard)
		}
	}
}

func TestGitlabReleaseSkillDesinstalacion(t *testing.T) {
	s := newLifecycleSandbox(t)
	p := s.Project("gitlab-release")
	for _, agent := range []string{".claude", ".codex"} {
		mustMkdir(t, filepath.Join(s.Home, agent))
	}
	r := s.Run("", p, "install", p, "--scope", "global", "--agents", "claude,codex", "--yes")
	if r.ExitCode != 0 {
		t.Fatalf("install: %s%s", r.Stdout, r.Stderr)
	}
	managed := filepath.Join(s.Home, ".codex", "skills", "gitlab-release")
	body := readAll(t, filepath.Join(managed, "SKILL.md"))
	old := filepath.Join(s.Home, ".opencode", "skills", "gitlab-release")
	oldMark := fmt.Sprintf(`{"schema":1,"skill":"gitlab-release","mem_version":"1.0.0","sha256":"%x"}`, sha256.Sum256([]byte(body)))
	mustWrite(t, filepath.Join(old, "SKILL.md"), body)
	mustWrite(t, filepath.Join(old, gitlabReleaseMark), oldMark)
	mustWrite(t, filepath.Join(managed, "NOTAS.md"), "notas de usuario")
	unowned := filepath.Join(s.Home, ".config", "opencode", "skills", "gitlab-release", "SKILL.md")
	mustWrite(t, unowned, body)
	edited := filepath.Join(s.Home, ".claude", "skills", "gitlab-release", "SKILL.md")
	mustWrite(t, edited, "contenido local")
	outside := filepath.Join(s.Root, "otra-skill")
	mustWrite(t, filepath.Join(outside, "SKILL.md"), body)
	mustWrite(t, filepath.Join(outside, gitlabReleaseMark), oldMark)
	link := filepath.Join(s.Home, ".gemini", "config", "skills", "gitlab-release")
	mustMkdir(t, filepath.Dir(link))
	linked := os.Symlink(outside, link) == nil

	r = s.Run("", p, "uninstall", "--all", "--yes", "--keep-memory")
	if r.ExitCode != 0 {
		t.Fatalf("uninstall: %s%s", r.Stdout, r.Stderr)
	}
	for _, path := range []string{old, filepath.Join(managed, "SKILL.md"), filepath.Join(managed, gitlabReleaseMark)} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Errorf("queda un artefacto gestionado %s: %v", path, err)
		}
	}
	for path, want := range map[string]string{
		filepath.Join(managed, "NOTAS.md"): "notas de usuario", edited: "contenido local", unowned: body,
		filepath.Join(outside, "SKILL.md"): body, filepath.Join(outside, gitlabReleaseMark): oldMark,
	} {
		if got := readAll(t, path); got != want {
			t.Errorf("se cambió %s", path)
		}
	}
	if linked {
		if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Errorf("se retiró el enlace ajeno: %v", err)
		}
	}
}

func TestGitlabReleaseSkillInstalacion(t *testing.T) {
	body := readAll(t, "../../infrastructure/templates/gitlab-release/SKILL.md")
	for _, mode := range []string{"install", "setup-mcp"} {
		t.Run(mode, func(t *testing.T) {
			s := newLifecycleSandbox(t)
			for _, agent := range []string{".claude", ".codex", filepath.Join(".config", "opencode")} {
				mustMkdir(t, filepath.Join(s.Home, agent))
			}
			claude := filepath.Join(s.Home, ".claude", "skills", "gitlab-release", "SKILL.md")
			legacy := filepath.Join(s.Home, ".opencode", "skills", "gitlab-release", "SKILL.md")
			mustWrite(t, claude, "copia local editada\n")
			mustWrite(t, legacy, body)
			p := s.Project("gitlab-release")
			args := []string{mode, "--scope", "global", "--agents", "claude,codex,opencode"}
			if mode == "install" {
				args = append(args, "--yes", p)
			}
			r := s.Run("", p, args...)
			if r.ExitCode != 0 {
				t.Fatalf("%s: %s", mode, r.Stdout+r.Stderr)
			}
			installed := filepath.Join(s.Home, ".codex", "skills", "gitlab-release")
			if got := readAll(t, filepath.Join(installed, "SKILL.md")); got != body {
				t.Fatal("el cuerpo instalado difiere de la plantilla")
			}
			var mark struct {
				Schema     int    `json:"schema"`
				Skill      string `json:"skill"`
				MemVersion string `json:"mem_version"`
				SHA256     string `json:"sha256"`
			}
			if err := json.Unmarshal([]byte(readAll(t, filepath.Join(installed, gitlabReleaseMark))), &mark); err != nil {
				t.Fatal(err)
			}
			if mark.Schema != 1 || mark.Skill != "gitlab-release" || mark.MemVersion != version.Version || mark.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(body))) {
				t.Fatalf("marca incorrecta: %+v", mark)
			}
			for path, want := range map[string]string{claude: "copia local editada\n", legacy: body} {
				if got := readAll(t, path); got != want {
					t.Errorf("se cambió %s", path)
				}
				if _, err := os.Lstat(filepath.Join(filepath.Dir(path), gitlabReleaseMark)); !os.IsNotExist(err) {
					t.Errorf("se reclamó %s: %v", path, err)
				}
			}
			if !strings.Contains(r.Stdout+r.Stderr, "migración explícita") {
				t.Errorf("faltó avisar del conflicto: %s%s", r.Stdout, r.Stderr)
			}
		})
	}
}
