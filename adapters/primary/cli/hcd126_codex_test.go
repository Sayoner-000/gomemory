package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mem/adapters/primary/setup"
)

func TestHCD126Repair(t *testing.T) {
	home := t.TempDir()
	custom := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CODEX_HOME", custom)
	t.Setenv("PATH", t.TempDir())

	homeCodex := filepath.Join(home, ".codex")
	if err := os.MkdirAll(homeCodex, 0755); err != nil {
		t.Fatal(err)
	}
	sentinelPath := filepath.Join(homeCodex, "config.toml")
	sentinel := []byte("# centinela HCD-126: no tocar\n[features]\nhooks = false\n")
	if err := os.WriteFile(sentinelPath, sentinel, 0600); err != nil {
		t.Fatal(err)
	}

	cfgPath := filepath.Join(custom, "config.toml")
	hooksPath := filepath.Join(custom, "hooks.json")
	if err := os.WriteFile(cfgPath, []byte("[features]\nhooks = true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	legacy := `{"hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"vendor-neutral start","timeout":10}]}]}}`
	if err := os.WriteFile(hooksPath, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}

	if setup.CodexGlobalRegistrationExists() {
		t.Fatal("no debía existir registro global antes del setup")
	}

	ref := BinRef{MCPCommand: "mem", MCPArgs: []string{"mcp"}}
	if !setupCodexGlobal(ref) {
		t.Fatal("el primer setup debía completar")
	}

	if _, err := os.Stat(hooksPath); !os.IsNotExist(err) {
		t.Fatalf("hooks.json legacy en CODEX_HOME debía retirarse, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(homeCodex, "hooks.json")); !os.IsNotExist(err) {
		t.Fatalf("no debía crearse hooks.json en ~/.codex, err=%v", err)
	}
	if !setup.CodexGlobalRegistrationExists() {
		t.Fatal("el registro global debía existir tras el setup")
	}
	if missing := setup.CodexMissingGomemoryHooks(); len(missing) != 0 {
		t.Fatalf("faltan hooks de gomemory: %v", missing)
	}

	first, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	s := string(first)
	if strings.Count(s, "vendor-neutral start") != 1 {
		t.Fatalf("la config personalizada debía conservar el hook de tercero una vez:\n%s", s)
	}
	if strings.Count(s, "[mcp_servers.gomemory]") != 1 {
		t.Fatalf("esperaba un único registro gomemory:\n%s", s)
	}

	if !setupCodexGlobal(ref) {
		t.Fatal("el segundo setup debía completar")
	}
	second, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("el segundo setup no fue idempotente:\nantes:\n%s\ndespués:\n%s", first, second)
	}
	if got, err := os.ReadFile(sentinelPath); err != nil || !bytes.Equal(got, sentinel) {
		t.Fatalf("el centinela cambió tras el segundo setup: err=%v\n%s", err, got)
	}
}
