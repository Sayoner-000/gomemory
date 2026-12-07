package cli

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"mem/adapters/secondary/persistence"
)

// runSettingsQuiet ejecuta CmdSettings descartando su salida.
func runSettingsQuiet(t *testing.T, deps *Deps, args ...string) string {
	t.Helper()
	orig := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	CmdSettings(deps, args)
	w.Close()
	os.Stdout = orig
	out, _ := io.ReadAll(r)
	return string(out)
}

func TestHCD089ProtectedBranchesFlag(t *testing.T) {
	tmp := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tmp, persistence.MemDir), 0o755); err != nil {
		t.Fatal(err)
	}
	repo := persistence.NewSettingsRepository()
	deps := &Deps{ProjectRepo: &fakeProjectRepo{root: tmp}, SettingsRepo: repo}

	out := runSettingsQuiet(t, deps, "--show")
	if !strings.Contains(out, "main, master, develop") {
		t.Fatalf("sin ajuste debe mostrar las ramas por defecto, salida: %s", out)
	}

	runSettingsQuiet(t, deps, "--protected-branches= trunk ,release,")
	if got := repo.Read(tmp).ProtectedBranches; !slices.Equal(got, []string{"trunk", "release"}) {
		t.Fatalf("ramas guardadas = %v", got)
	}
	data, err := os.ReadFile(persistence.SettingsPath(tmp))
	if err != nil || !strings.Contains(string(data), `"protected_branches"`) {
		t.Fatalf("settings.json no guarda protected_branches: %s %v", data, err)
	}

	runSettingsQuiet(t, deps, "--protected-branches=")
	if got := repo.Read(tmp).ProtectedBranches; len(got) != 0 {
		t.Fatalf("un valor vacío vuelve al defecto, quedó %v", got)
	}
}
