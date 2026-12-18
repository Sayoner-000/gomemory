package setup

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"mem/version"
)

func TestRefreshManagedGlobalSkills(t *testing.T) {
	const name = "gitlab-release"
	const oldBody = "versión antigua\n"
	const newBody = "versión nueva\n"
	oldMark := bytes.Replace(skillMarkContent(name, []byte(oldBody)), []byte(`"mem_version":"`+version.Version+`"`), []byte(`"mem_version":"0.0.1"`), 1)
	newOldMark := bytes.Replace(skillMarkContent(name, []byte(newBody)), []byte(`"mem_version":"`+version.Version+`"`), []byte(`"mem_version":"0.0.1"`), 1)

	for _, tc := range []struct {
		name        string
		prepare     func(t *testing.T, home, dir string)
		wantBody    string
		wantMark    []byte
		wantUpdated bool
		wantKept    bool
	}{
		{
			name:        "copia íntegra antigua se actualiza",
			prepare:     func(t *testing.T, _, dir string) { writeSkill(t, dir, oldBody, oldMark) },
			wantBody:    newBody,
			wantMark:    skillMarkContent(name, []byte(newBody)),
			wantUpdated: true,
		},
		{
			name:     "contenido al día solo repara la marca",
			prepare:  func(t *testing.T, _, dir string) { writeSkill(t, dir, newBody, newOldMark) },
			wantBody: newBody,
			wantMark: skillMarkContent(name, []byte(newBody)),
		},
		{
			name:     "copia editada se conserva",
			prepare:  func(t *testing.T, _, dir string) { writeSkill(t, dir, "editada\n", oldMark) },
			wantBody: "editada\n",
			wantMark: oldMark,
			wantKept: true,
		},
		{
			name:     "copia sin marca se conserva",
			prepare:  func(t *testing.T, _, dir string) { writeSkill(t, dir, oldBody, nil) },
			wantBody: oldBody,
			wantKept: true,
		},
		{
			name: "SKILL.md enlazado se conserva",
			prepare: func(t *testing.T, home, dir string) {
				target := filepath.Join(home, "dotfiles", "SKILL.md")
				mustWriteFile(t, target, oldBody)
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(target, filepath.Join(dir, "SKILL.md")); err != nil {
					t.Fatal(err)
				}
				mustWriteFile(t, filepath.Join(dir, skillMarkFile), string(oldMark))
			},
			wantBody: oldBody,
			wantMark: oldMark,
			wantKept: true,
		},
		{
			name: "carpeta de skills enlazada se conserva",
			prepare: func(t *testing.T, home, dir string) {
				real := filepath.Join(home, "dotfiles", "skills")
				writeSkill(t, filepath.Join(real, name), oldBody, oldMark)
				if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(real, filepath.Dir(dir)); err != nil {
					t.Fatal(err)
				}
			},
			wantBody: oldBody,
			wantMark: oldMark,
			wantKept: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			dir := filepath.Join(home, ".claude", "skills", name)
			tc.prepare(t, home, dir)

			r, err := RefreshManagedGlobalSkills(map[string]string{name: newBody})
			if err != nil {
				t.Fatal(err)
			}
			if got := (len(r.Updated) == 1); got != tc.wantUpdated {
				t.Errorf("Updated = %v", r.Updated)
			}
			if got := (len(r.Kept) == 1); got != tc.wantKept {
				t.Errorf("Kept = %v", r.Kept)
			}
			if got, _ := os.ReadFile(filepath.Join(dir, "SKILL.md")); string(got) != tc.wantBody {
				t.Errorf("SKILL.md = %q, quiero %q", got, tc.wantBody)
			}
			got, err := os.ReadFile(filepath.Join(dir, skillMarkFile))
			if tc.wantMark == nil {
				if !os.IsNotExist(err) {
					t.Errorf("se creó una marca: %q (%v)", got, err)
				}
			} else if !bytes.Equal(got, tc.wantMark) {
				t.Errorf("marca = %q, quiero %q", got, tc.wantMark)
			}
		})
	}

	t.Run("sin copia previa no crea nada", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		for _, agent := range []string{".claude", ".codex"} {
			if err := os.MkdirAll(filepath.Join(home, agent), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		r, err := RefreshManagedGlobalSkills(map[string]string{name: newBody})
		if err != nil || len(r.Updated)+len(r.Kept) != 0 {
			t.Fatalf("r=%+v err=%v", r, err)
		}
		for _, agent := range []string{".claude", ".codex"} {
			if _, err := os.Lstat(filepath.Join(home, agent, "skills", name)); !os.IsNotExist(err) {
				t.Errorf("se creó la skill en %s: %v", agent, err)
			}
		}
	})
}

func writeSkill(t *testing.T, dir, body string, mark []byte) {
	t.Helper()
	mustWriteFile(t, filepath.Join(dir, "SKILL.md"), body)
	if mark != nil {
		mustWriteFile(t, filepath.Join(dir, skillMarkFile), string(mark))
	}
}

func mustWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
