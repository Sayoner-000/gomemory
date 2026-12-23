package hcd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// HCD-119: los argumentos tras «--» llegan al shell tal como se escribieron.
// Antes se unían con espacios y `sh -c 'falla | cat'` se ejecutaba como
// `sh -c falla | cat`, con salida 0: un verde falso.
func TestHCD119VerifyArgsSinVerdeFalso(t *testing.T) {
	deps, root := newDeps(t)
	_, r := call(t, deps, "start", "--kind", "fix", "--lane", "fast", "--title", "Args", "--why", "fix claro")
	doc := filepath.Join(root, r.DocPath)
	data, _ := os.ReadFile(doc)
	filled := strings.NewReplacer("## Intención\npendiente", "## Intención\nargs", "## Reproducción\npendiente", "## Reproducción\nverify con pipe", "Incluido: pendiente", "Incluido: a", "Excluido: pendiente", "Excluido: b", "## ¿Qué pasa si no lo hacemos?\npendiente", "## ¿Qué pasa si no lo hacemos?\nx", "## Alternativa más barata\npendiente", "## Alternativa más barata\ny").Replace(string(data))
	if err := os.WriteFile(doc, []byte(filled), 0o644); err != nil {
		t.Fatal(err)
	}
	// Sin comillas, `sh -c exit 3` ejecuta `exit` con $0=3 y sale 0: verde falso.
	code, r := call(t, deps, "verify", "--task", "1", "--", "sh", "-c", "exit 3")
	if code != 0 {
		t.Fatalf("verify = %d %+v", code, r)
	}
	if r.Tasks[0].Status != "failed" {
		t.Fatalf("`sh -c 'exit 3'` quedó %q: los argumentos perdieron sus comillas", r.Tasks[0].Status)
	}
	// Sin comillas, `pack|zzz` se vuelve un pipe hacia `zzz` (salida 127).
	code, r = call(t, deps, "verify", "--task", "1", "--", "git", "grep", "-q", "-E", "pack|zzz", "--", "save.go")
	if code != 0 || r.Tasks[0].Status != "verified" {
		t.Fatalf("`git grep -E 'pack|zzz'` debe verificar: %d %q", code, r.Tasks[0].Status)
	}
}

func TestHCD119JoinCommand(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"go test ./... -run 'A|B'"}, "go test ./... -run 'A|B'"},
		{[]string{"go", "test", "./..."}, "go test ./..."},
		{[]string{"sh", "-c", "exit 3"}, "sh -c 'exit 3'"},
		{[]string{"go", "test", "-run", "A|B"}, "go test -run 'A|B'"},
		{[]string{"echo", "it's"}, `echo 'it'\''s'`},
		{[]string{"echo", ""}, "echo ''"},
		{[]string{"echo", "$HOME", "*", "a;b", "`x`"}, "echo '$HOME' '*' 'a;b' '`x`'"},
	} {
		if got := joinCommand(c.args); got != c.want {
			t.Errorf("joinCommand(%q) = %q; quiero %q", c.args, got, c.want)
		}
	}
	// Ida y vuelta por sh: cada argumento llega intacto.
	args := []string{"printf", `%s\n`, "a b", "it's", "A|B", "$HOME", "", "*", `back\slash`, "línea\nnueva"}
	line := joinCommand(args)
	out, err := exec.Command("sh", "-c", line).Output()
	if err != nil {
		t.Fatalf("sh -c %q: %v", line, err)
	}
	if want := strings.Join(args[2:], "\n") + "\n"; string(out) != want {
		t.Fatalf("sh recibió %q; quiero %q", out, want)
	}
}
