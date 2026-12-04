package hcd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRectifyRedCLI(t *testing.T) {
	deps, root := newDeps(t)
	code, r := call(t, deps, "start", "--kind", "evolution", "--lane", "fast", "--title", "Caracterizar", "--why", "w")
	if code != 0 {
		t.Fatal(r)
	}
	path := filepath.Join(root, r.DocPath)
	data, _ := os.ReadFile(path)
	filled := strings.NewReplacer("## Intención\npendiente", "## Intención\ncaracterizar", "Incluido: pendiente", "Incluido: a", "Excluido: pendiente", "Excluido: b", "## ¿Qué pasa si no lo hacemos?\npendiente", "## ¿Qué pasa si no lo hacemos?\nx", "## Alternativa más barata\npendiente", "## Alternativa más barata\ny", "## Checklist\n", "## Checklist\n- [ ] 1. Caracterizar → git --version\n").Replace(string(data))
	if err := os.WriteFile(path, []byte(filled), 0644); err != nil {
		t.Fatal(err)
	}
	code, r = call(t, deps, "verify", "--task", "1", "--expect-fail", "--", "git --version")
	if code != 0 {
		t.Fatal(r)
	}
	id := r.Data["evidence"].(map[string]any)["id"].(string)
	code, r = call(t, deps, "verify", "--task", "1", "--", "git --version")
	if code != 0 || len(r.RedMissing) != 1 {
		t.Fatal(r)
	}
	code, r = call(t, deps, "rectify-red", "--evidence", id, "--reason", "caracterización ya implementada", "--quote", "autorizo rectificación", "--client", "pi")
	if code != 0 || r.Stage != "close" || len(r.RedMissing) != 0 {
		t.Fatalf("%d %+v", code, r)
	}
	if r.Data["rectification"].(map[string]any)["original_id"] != id {
		t.Fatal(r.Data)
	}
}
