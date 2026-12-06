package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// HCD-082: mem hcd history encuentra una unidad y una auditoría sin haber
// ejecutado nunca mem hcd index --apply.
func TestHCDHistory_SeRefrescaSolo(t *testing.T) {
	bin := buildMemBinary(t)
	proyecto := dirDeProyecto(t)
	escribir := func(rel, contenido string) {
		t.Helper()
		p := filepath.Join(proyecto, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(contenido), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	escribir("hcd/HCD-007-traida-de-otro-worktree.md", "# Traída de otro worktree\n\nID: HCD-007\nTipo: fix\nCarril: fast\nMotivo: creada en otro worktree\n\n## Intención\nCorregir el guardado.\n\n## Siguiente\nCerrada con aprobación sobre la revisión abc123abc123.\n")
	escribir("docs/audits/2026-12-06-qa.md", "# Auditoría QA\n\n## 2. Hallazgos\n\n| ID | Severidad | Problema |\n|---|---|---|\n| H-01 | Alta | Fuga en `x.go` |\n")

	cmd := exec.Command(bin, "hcd", "history", "--json")
	cmd.Dir = proyecto
	cmd.Env = append(os.Environ(), "GOMEMORY_DATA_HOME="+t.TempDir(), "GOMEMORY_NO_UPDATE_CHECK=1", "NO_COLOR=1")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("mem hcd history: %v\n%s", err, out)
	}
	var r struct {
		OK   bool `json:"ok"`
		Data struct {
			Items []struct {
				Topic string `json:"topic_key"`
			} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatalf("JSON: %v\n%s", err, out)
	}
	topics := map[string]bool{}
	for _, it := range r.Data.Items {
		topics[it.Topic] = true
	}
	for _, want := range []string{"hcd/HCD-007", "audit/2026-12-06-qa.md"} {
		if !topics[want] {
			t.Errorf("falta la ficha %s; fichas: %v", want, topics)
		}
	}
}
