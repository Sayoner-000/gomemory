package codegraphcli

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"mem/application/ports"
	"mem/domain"
)

func TestHCD108CodeGraphImpact_AffectedImpactAndCycles(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("el ejecutable simulado es un script de shell")
	}
	root := t.TempDir()
	statusJSON := `{"initialized":true,"projectPath":"` + root + `","nodeCount":100,"edgeCount":200,"pendingChanges":{"added":0,"modified":0,"removed":0},"index":{"state":"complete"}}`
	affectedJSON := `{"changedFiles":["domain/hcd_branch.go"],"affectedTests":["domain/hcd_branch_test.go","domain/hcd107_git_policy_test.go"],"totalDependentsTraversed":5}`
	impactJSON := `{"symbol":"HCDGitFlow","depth":1,"ambiguous":false,"nodeCount":2,"edgeCount":1,"affected":[{"name":"HCDGitFlow","kind":"type_alias","filePath":"domain/hcd_branch.go","startLine":9},{"name":"ParseHCDGitFlow","kind":"function","filePath":"domain/hcd_branch.go","startLine":28}]}`
	cyclesJSON := `{"count":1,"cycles":[["a/a.go","b/b.go","a/a.go"]]}`

	script := `#!/bin/sh
case "$1" in
  status) printf '%s\n' '` + statusJSON + `' ;;
  affected)
    # Verifica que se usa -d 1 y -p <root>
    case "$*" in
      *"-d 1"*"-p ` + root + `"*) printf '%s\n' '` + affectedJSON + `' ;;
      *) echo "args inesperados en affected: $*" >&2; exit 2 ;;
    esac
    ;;
  impact)
    case "$*" in
      *"-p ` + root + `"*"-d 1"*"-f domain/hcd_branch.go"*"HCDGitFlow"*) printf '%s\n' '` + impactJSON + `' ;;
      *) echo "args inesperados en impact: $*" >&2; exit 2 ;;
    esac
    ;;
  cycles)
    # Verifica que cycles recibe ruta posicional sin -p y puede salir con código 1 cuando hay ciclos
    case "$*" in
      *"-p"*) echo "cycles no admite -p: $*" >&2; exit 2 ;;
      *"--json ` + root + `"*) printf '%s\n' '` + cyclesJSON + `'; exit 1 ;;
      *) echo "args inesperados en cycles: $*" >&2; exit 2 ;;
    esac
    ;;
  *) echo "subcomando no esperado: $1" >&2; exit 2 ;;
esac
`
	bin := filepath.Join(root, "fake-codegraph")
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}

	var analyzer ports.CodeImpactAnalyzer = New(root, filepath.Join(root, ".memory"), bin)

	aff, err := analyzer.AffectedTests(context.Background(), []string{"domain/hcd_branch.go"}, 0)
	if err != nil {
		t.Fatalf("AffectedTests: %v", err)
	}
	if aff.Source != domain.CodeImpactSourceCodeGraph || aff.Coverage != domain.CodeImpactCoverageComplete {
		t.Fatalf("source/coverage inesperados: %+v", aff)
	}
	wantTests := []string{"domain/hcd107_git_policy_test.go", "domain/hcd_branch_test.go"}
	if !reflect.DeepEqual(aff.AffectedTests, wantTests) {
		t.Fatalf("AffectedTests=%v, want %v", aff.AffectedTests, wantTests)
	}

	imp, err := analyzer.SymbolImpact(context.Background(), "HCDGitFlow", "domain/hcd_branch.go", 1)
	if err != nil {
		t.Fatalf("SymbolImpact: %v", err)
	}
	if imp.NodeCount != 2 || len(imp.Affected) != 2 || imp.Affected[1].Name != "ParseHCDGitFlow" {
		t.Fatalf("SymbolImpact inesperado: %+v", imp)
	}

	cyc, err := analyzer.Cycles(context.Background())
	if err != nil {
		t.Fatalf("Cycles (con exit 1 y JSON válido) no debe fallar: %v", err)
	}
	if cyc.Count != 1 || len(cyc.Cycles) != 1 || len(cyc.Cycles[0]) != 3 {
		t.Fatalf("Cycles inesperado: %+v", cyc)
	}
}
