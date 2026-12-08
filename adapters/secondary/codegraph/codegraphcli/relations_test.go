package codegraphcli

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"mem/application/ports"
)

func TestHCD096RelacionesListaBlanca(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("el ejecutable simulado es un script de shell")
	}
	root := t.TempDir()
	logPath := filepath.Join(root, "calls.log")
	statusJSON := `{"initialized":true,"projectPath":"` + root + `","nodeCount":10,"edgeCount":20,"pendingChanges":{"added":0,"modified":0,"removed":0},"index":{"state":"complete"}}`
	script := `#!/bin/sh
echo "$1" >> '` + logPath + `'
case "$1" in
  status) printf '%s\n' '` + statusJSON + `' ;;
  query)
    printf '\nSearch Results for "Foo":\n\nfunction    Foo\n  pkg/a.go:10\n  ()\n'
    ;;
  callers)
    printf '\nCallers of "Foo" (1):\n\nfunction Foo (go) — pkg/a.go:10\nfunction    Bar\n  pkg/b.go:20\n'
    ;;
  callees)
    printf '\nCallees of "Foo" (1):\n\nfunction Foo (go) — pkg/a.go:10\nfunction    Baz\n  pkg/c.go:30\n'
    ;;
  node)
    printf '**Foo** (function)\n\n**Location:** pkg/a.go:10\n**Signature:** ` + "`()`" + `\n\n` + "```go\n10\tfunc Foo() {}\n```" + `\n'
    ;;
  *) echo "subcomando no esperado: $1" >&2; exit 2 ;;
esac
`
	bin := filepath.Join(root, "fake-codegraph")
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}

	var rel ports.CodeRelations = New(root, filepath.Join(root, ".memory"), bin)

	res, err := rel.SymbolDetails(context.Background(), "Foo", true)
	if err != nil {
		t.Fatalf("SymbolDetails: %v", err)
	}
	if len(res.Symbols) != 1 || res.Symbols[0].Name != "Foo" {
		t.Fatalf("símbolos inesperados: %+v", res.Symbols)
	}

	p := rel.(*Provider)
	for _, forbidden := range []string{"init", "index", "install", "uninstall", "uninit", "upgrade"} {
		if _, err := p.runAllowed(context.Background(), forbidden, root); err == nil {
			t.Fatalf("runAllowed(%q) debe rechazar subcomandos fuera de la lista blanca", forbidden)
		}
	}

	rawLog, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	allowed := map[string]bool{"status": true, "sync": true, "query": true, "callers": true, "callees": true, "node": true}
	for _, line := range strings.Split(strings.TrimSpace(string(rawLog)), "\n") {
		if !allowed[line] {
			t.Fatalf("subcomando fuera de lista blanca ejecutado: %q", line)
		}
	}
}

func TestHCD096RelacionesPlazoYSync(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("el ejecutable simulado es un script de shell")
	}
	root := t.TempDir()
	statusPending := `{"initialized":true,"projectPath":"` + root + `","nodeCount":10,"edgeCount":20,"pendingChanges":{"added":1,"modified":0,"removed":0},"index":{"state":"complete"}}`
	script := `#!/bin/sh
case "$1" in
  status) printf '%s\n' '` + statusPending + `' ;;
  sync) sleep 10 ;;
  query) printf '\nSearch Results for "Foo":\n\nfunction    Foo\n  pkg/a.go:10\n  ()\n' ;;
  callers) printf '\nCallers of "Foo" (0):\n' ;;
  callees) printf '\nCallees of "Foo" (0):\n' ;;
  *) exit 2 ;;
esac
`
	bin := filepath.Join(root, "slow-codegraph")
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	p := New(root, filepath.Join(root, ".memory"), bin)
	// Evitar que el proceso detached real modifique nada durante el test, pero
	// comprobar que MaybeRefresh se invoca con lastTrigger actualizado.
	t.Setenv("GOMEMORY_NO_CODE_REFRESH", "")

	start := time.Now()
	res, err := p.SymbolDetails(context.Background(), "Foo", false)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("SymbolDetails tras timeout de sync no debe fallar: %v", err)
	}
	if elapsed >= 5*time.Second {
		t.Fatalf("sync lento no respetó el plazo de 3 s: tardó %s", elapsed)
	}
	if !res.Stale || !strings.Contains(res.Warning, "desfasadas") {
		t.Fatalf("esperado Stale=true y aviso de desfase, obtenido Stale=%v Warning=%q", res.Stale, res.Warning)
	}
	p.mu.Lock()
	triggered := !p.lastTrigger.IsZero()
	p.mu.Unlock()
	if !triggered {
		t.Fatal("tras vencer el plazo de sync debe intentarse MaybeRefresh")
	}
}

func TestHCD096RelacionesSaltoInterfaz(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("el ejecutable simulado es un script de shell")
	}
	root := t.TempDir()
	statusJSON := `{"initialized":true,"projectPath":"` + root + `","nodeCount":10,"edgeCount":20,"pendingChanges":{"added":0,"modified":0,"removed":0},"index":{"state":"complete"}}`
	var ifaceCallers strings.Builder
	ifaceCallers.WriteString("\nCallers of \"Evaluate\" (25):\n\nmethod RulesEvaluator::Evaluate (go) — app/hook.go:21\n")
	for i := 1; i <= 25; i++ {
		ifaceCallers.WriteString("function    Caller" + strconv.Itoa(i) + "\n  app/c.go:" + strconv.Itoa(i*10) + "\n\n")
	}
	script := `#!/bin/sh
case "$1" in
  status) printf '%s\n' '` + statusJSON + `' ;;
  query)
    printf '\nSearch Results for "Evaluate":\n\nmethod      Evaluate\n  app/rules.go:26\n  ()\n\nmethod      Evaluate\n  app/other.go:10\n  ()\n'
    ;;
  callers)
    case "$*" in
      *"app/rules.go"*)
        printf '\nCallers of "Evaluate" (2):\n\nmethod ExpandRules::Evaluate (go) — app/rules.go:26\nmethod      Evaluate\n  app/hook.go:21\n\nfunction    TestDirect\n  app/rules_test.go:15\n'
        ;;
      *"app/other.go"*)
        printf '\nCallers of "Evaluate" (0):\n\nmethod OtherRules::Evaluate (go) — app/other.go:10\n'
        ;;
      *"app/hook.go"*)
        cat <<'INNER'
` + ifaceCallers.String() + `INNER
        ;;
    esac
    ;;
  callees) printf '\nCallees of "Evaluate" (0):\n' ;;
  *) exit 2 ;;
esac
`
	bin := filepath.Join(root, "fake-cg")
	if err := os.WriteFile(bin, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	p := New(root, filepath.Join(root, ".memory"), bin)

	// Con receptor: solo debe devolver ExpandRules.Evaluate, no OtherRules.Evaluate.
	res, err := p.SymbolDetails(context.Background(), "ExpandRules.Evaluate", false)
	if err != nil {
		t.Fatalf("SymbolDetails con receptor: %v", err)
	}
	if len(res.Symbols) != 1 || res.Symbols[0].File != "app/rules.go" {
		t.Fatalf("debe filtrar por receptor ExpandRules, obtenido: %+v", res.Symbols)
	}
	viaCount := 0
	for _, c := range res.Symbols[0].Callers {
		if c.ViaInterface {
			viaCount++
		}
	}
	if viaCount != maxViaInterfaceRelations {
		t.Fatalf("salto vía interfaz = %d, esperado tope %d", viaCount, maxViaInterfaceRelations)
	}

	// Sin receptor: devuelve una sección por cada definición.
	all, err := p.SymbolDetails(context.Background(), "Evaluate", false)
	if err != nil {
		t.Fatalf("SymbolDetails sin receptor: %v", err)
	}
	if len(all.Symbols) != 2 {
		t.Fatalf("sin receptor debe devolver 2 definiciones, obtenido %d", len(all.Symbols))
	}
}
