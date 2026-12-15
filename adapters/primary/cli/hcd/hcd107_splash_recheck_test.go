package hcd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHCD107SplashRecheck_CLIFlag(t *testing.T) {
	deps, root := newDeps(t)
	run := func(stdin string, args ...string) (int, Response) {
		t.Helper()
		var out, errOut bytes.Buffer
		code := executeWithStdin(deps, append(args, "--json", "--client", "claude"), strings.NewReader(stdin), &out, &errOut)
		var r Response
		if err := json.Unmarshal(out.Bytes(), &r); err != nil {
			t.Fatalf("json (%v): %v\nstdout=%s stderr=%s", args, err, out.String(), errOut.String())
		}
		return code, r
	}

	code, r := run("", "start", "--kind", "evolution", "--lane", "full", "--title", "CLI recheck", "--why", "full", "--intent", "Probar flag recheck")
	if code != 0 {
		t.Fatalf("start: %+v", r)
	}
	docPath := filepath.Join(root, r.DocPath)
	raw, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatal(err)
	}
	updated := strings.NewReplacer(
		"Incluido: pendiente\nExcluido: pendiente", "Incluido: save.go\nExcluido: otros",
		"## ¿Qué pasa si no lo hacemos?\npendiente", "## ¿Qué pasa si no lo hacemos?\nFalla el tope.",
		"## Alternativa más barata\npendiente", "## Alternativa más barata\nNinguna.",
		"### US1. pendiente\npendiente\n- C-01: pendiente", "### US1. Recheck\nComo autor, quiero --recheck, para acotar splash.\n- C-01: Dado una ronda previa, cuando se pasa --recheck, entonces pasa.",
	).Replace(string(raw))
	if err := os.WriteFile(docPath, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}

	_, r = run("", "show")
	rev1 := r.DefinitionRev
	if c, rr := run(`{"summary":"ok"}`, "review", "--kind", "socratic", "--action", "complete", "--revision", rev1, "--operation-id", "soc-1", "--input", "-"); c != 0 {
		t.Fatalf("soc-1: %+v", rr)
	}
	if c, rr := run("", "review", "--kind", "splash", "--action", "accept", "--revision", rev1, "--operation-id", "acc-1", "--quote", "acepto"); c != 0 {
		t.Fatalf("acc-1: %+v", rr)
	}
	if c, rr := run("", "review", "--kind", "splash", "--action", "start", "--revision", rev1, "--operation-id", "st-1", "--attempt", "att-1"); c != 0 {
		t.Fatalf("st-1: %+v", rr)
	}
	if c, rr := run(`{"attempt_id":"att-1","summary":"B1","findings":[{"id":"B1","severity":"Blocker","problem":"falta"}]}`, "review", "--kind", "splash", "--action", "complete", "--revision", rev1, "--operation-id", "cp-1", "--input", "-"); c != 0 {
		t.Fatalf("cp-1: %+v", rr)
	}

	// Edit doc -> rev2
	updated2 := strings.Replace(updated, "entonces pasa.", "entonces pasa acotado.", 1)
	if err := os.WriteFile(docPath, []byte(updated2), 0o644); err != nil {
		t.Fatal(err)
	}
	_, r = run("", "show")
	rev2 := r.DefinitionRev
	if c, rr := run(`{"summary":"ok2"}`, "review", "--kind", "socratic", "--action", "complete", "--revision", rev2, "--operation-id", "soc-2", "--input", "-"); c != 0 {
		t.Fatalf("soc-2: %+v", rr)
	}
	if c, rr := run("", "review", "--kind", "splash", "--action", "accept", "--revision", rev2, "--operation-id", "acc-2", "--quote", "acepto recheck"); c != 0 {
		t.Fatalf("acc-2: %+v", rr)
	}

	// Without --recheck -> fails.
	if c, _ := run("", "review", "--kind", "splash", "--action", "start", "--revision", rev2, "--operation-id", "st-2-bad", "--attempt", "att-2"); c == 0 {
		t.Fatalf("expected start without --recheck to fail")
	}

	// With --recheck -> succeeds!
	if c, rr := run("", "review", "--kind", "splash", "--action", "start", "--revision", rev2, "--operation-id", "st-2", "--attempt", "att-2", "--recheck"); c != 0 {
		t.Fatalf("st-2 --recheck failed: %+v", rr)
	}
	if c, rr := run(`{"attempt_id":"att-2","summary":"B1 resuelto"}`, "review", "--kind", "splash", "--action", "complete", "--revision", rev2, "--operation-id", "cp-2", "--recheck", "--input", "-"); c != 0 {
		t.Fatalf("cp-2 --recheck failed: %+v", rr)
	}
}
