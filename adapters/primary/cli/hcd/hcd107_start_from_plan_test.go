package hcd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHCD107StartFromPlan_CLIFromStdinAndFile(t *testing.T) {
	deps, _ := newDeps(t)
	planText := "🎯 Traspaso por CLI\n└─ [1] ✓ Crear hoja única → go test ./domain -run TestX\nIncluido: cli\nExcluido: ui\n"

	var out, errOut bytes.Buffer
	code := executeWithStdin(deps, []string{
		"start", "--kind", "evolution", "--lane", "fast",
		"--title", "Plan por stdin", "--why", "aprobado",
		"--from-plan", "-", "--json", "--client", "agy",
	}, strings.NewReader(planText), &out, &errOut)
	if code != 0 {
		t.Fatalf("exit=%d stderr=%s stdout=%s", code, errOut.String(), out.String())
	}
	var resp Response
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("json: %v\n%s", err, out.String())
	}
	if !resp.OK || len(resp.Tasks) != 1 || resp.Tasks[0].Check != "go test ./domain -run TestX" {
		t.Fatalf("unexpected CLI response: %+v", resp)
	}

	// File input on a fresh deps instance.
	deps2, root2 := newDeps(t)
	planPath := filepath.Join(root2, "plan.md")
	if err := os.WriteFile(planPath, []byte(planText), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	code = executeWithStdin(deps2, []string{
		"start", "--kind", "feature", "--lane", "fast",
		"--title", "Plan por archivo", "--why", "aprobado",
		"--from-plan", planPath, "--json", "--client", "codex",
	}, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Fatalf("file exit=%d stderr=%s stdout=%s", code, errOut.String(), out.String())
	}
	resp = Response{}
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("json: %v", err)
	}
	if !resp.OK || len(resp.Tasks) != 1 {
		t.Fatalf("unexpected file response: %+v", resp)
	}
}
