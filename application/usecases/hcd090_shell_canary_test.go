package usecases_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"mem/domain"
)

// fakeGit termina siempre bien y guarda el argumento de -m: el canario
// compara así el mensaje que llega a git, no solo la ausencia del marcador.
const fakeGit = `#!/bin/sh
while [ $# -gt 0 ]; do
  if [ "$1" = "-m" ]; then printf '%s' "$2" > "$HCD090_MSG"; fi
  shift
done
exit 0
`

// hcd090Shells devuelve los shells instalados con los que se ejecuta la
// sugerencia; fish solo desde la 3.0 (la primera que admite &&).
func hcd090Shells(t *testing.T) map[string][]string {
	t.Helper()
	shells := map[string][]string{}
	for name, args := range map[string][]string{
		"sh":           {"sh", "-c"},
		"bash":         {"bash", "-c"},
		"zsh-rcquotes": {"zsh", "-o", "rcquotes", "-c"},
		"fish":         {"fish", "-c"},
	} {
		if _, err := exec.LookPath(args[0]); err != nil {
			t.Logf("HCD-090 canario: %s no está instalado; se omite", args[0])
			continue
		}
		if name == "fish" {
			out, err := exec.Command("fish", "--version").Output()
			if err != nil || !regexp.MustCompile(`version [3-9]`).Match(out) {
				t.Logf("HCD-090 canario: fish < 3.0 no admite &&; se omite (%s)", strings.TrimSpace(string(out)))
				continue
			}
		}
		shells[name] = args
	}
	return shells
}

func TestHCD090ShellCanary(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("la sugerencia es sintaxis de shell Unix (HCD-090: PowerShell y cmd excluidos)")
	}
	shells := hcd090Shells(t)
	if _, ok := shells["sh"]; !ok {
		t.Fatal("el canario necesita sh")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(fakeGit), 0o755); err != nil {
		t.Fatal(err)
	}
	mark := filepath.Join(dir, "PWNED")
	msgFile := filepath.Join(dir, "msg")

	titles := []string{
		`x";touch ` + mark + `;#`,
		`$(touch ` + mark + `)`,
		"a`touch " + mark + "`b",
		`a'b;touch ` + mark + `;'`,
		`x\';touch ` + mark + `;#`,
		`termina en barra\`,
		`Arreglar "doctor"`,
	}
	for _, title := range titles {
		unit := domain.Unit{ID: "HCD-001", Slug: "s", Kind: domain.KindFix, Title: title}
		wantMsg := "fix(hcd): HCD-001 " + strings.ReplaceAll(title, "`", "'")
		for _, branch := range []string{"feature/x", "feat/$(touch " + mark + ")"} {
			advice := domain.CloseCommitAdvice(unit, domain.GitState{Repo: true, Branch: branch}, nil)
			parts := strings.Split(advice, "`")
			if len(parts) != 5 {
				t.Fatalf("consejo con %d comillas invertidas: %s", len(parts)-1, advice)
			}
			for shell, args := range shells {
				for _, frag := range []string{parts[1], parts[3]} {
					_ = os.Remove(msgFile)
					cmd := exec.Command(args[0], append(args[1:], frag)...)
					cmd.Dir = dir
					cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "HCD090_MSG="+msgFile)
					if out, err := cmd.CombinedOutput(); err != nil {
						t.Errorf("%s: %q falló: %v\n%s", shell, frag, err, out)
					}
					if _, err := os.Stat(mark); !errors.Is(err, os.ErrNotExist) {
						t.Fatalf("%s ejecutó código inyectado con %q", shell, frag)
					}
					if strings.Contains(frag, "git commit") {
						got, err := os.ReadFile(msgFile)
						if err != nil || string(got) != wantMsg {
							t.Errorf("%s: mensaje = %q (%v), want %q", shell, got, err, wantMsg)
						}
					}
				}
			}
		}
	}
}
