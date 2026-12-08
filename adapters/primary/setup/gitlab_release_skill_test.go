package setup

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"mem/version"
)

func TestGitlabReleaseSkillProcedencia(t *testing.T) {
	const name = "gitlab-release"
	const body = "contenido de prueba\n"
	rel := filepath.Join(".claude", "skills", name)
	for _, tc := range []struct {
		name, change string
		want         bool
	}{
		{"versión anterior", "", true},
		{"sin marca", "absent", false},
		{"marca alterada", "invalid", false},
		{"versión no válida", "version", false},
		{"hash distinto", "body", false},
		{"directorio intermedio enlazado", "parent-link", false},
		{"directorio de skill enlazado", "dir-link", false},
		{"cuerpo enlazado", "body-link", false},
		{"marca enlazada", "mark-link", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			dir := filepath.Join(home, rel)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			mark := bytes.Replace(skillMarkContent(name, []byte(body)), []byte(`"mem_version":"`+version.Version+`"`), []byte(`"mem_version":"1.0.0"`), 1)
			markPath := filepath.Join(dir, skillMarkFile)
			bodyPath := filepath.Join(dir, "SKILL.md")
			write := func(path string, data []byte) {
				t.Helper()
				if err := os.WriteFile(path, data, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			write(markPath, mark)
			write(bodyPath, []byte(body))
			link := func(path string) {
				t.Helper()
				other := filepath.Join(t.TempDir(), filepath.Base(path))
				if err := os.Rename(path, other); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(other, path); err != nil {
					t.Skipf("enlaces no disponibles: %v", err)
				}
			}
			switch tc.change {
			case "absent":
				if err := os.Remove(markPath); err != nil {
					t.Fatal(err)
				}
			case "invalid":
				write(markPath, []byte("{}"))
			case "version":
				write(markPath, bytes.Replace(mark, []byte(`"1.0.0"`), []byte(`"desconocida"`), 1))
			case "body":
				write(bodyPath, []byte("contenido editado"))
			case "parent-link":
				link(filepath.Dir(dir))
			case "dir-link":
				link(dir)
			case "body-link":
				link(bodyPath)
			case "mark-link":
				link(markPath)
			}
			if got := planGitlabReleaseSkillRemoval(home, rel) != nil; got != tc.want {
				t.Errorf("procedencia válida = %v, se esperaba %v", got, tc.want)
			}
		})
	}
}
