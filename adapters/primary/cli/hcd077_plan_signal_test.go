package cli

import (
	"os"
	"slices"
	"testing"

	"mem/adapters/primary/setup"
	"mem/adapters/secondary/persistence"
)

// HCD-077, tarea 7 (C-09, C-15): la rama con señal de plan solo actúa en
// versiones de Codex verificadas por la sonda. La sonda de 0.167.0 no vio
// señal, así que la lista está vacía y no se consulta `codex --version`.
func TestHCD077CodexPlanSignalVersion(t *testing.T) {
	for _, v := range []string{"codex-cli 0.167.0", "codex-cli 0.166.0", "", "basura"} {
		if setup.CodexPlanSignalVersionSupported(v) {
			t.Errorf("%q: la sonda de HCD-077 no vio señal; ninguna versión debe estar verificada", v)
		}
	}
	if setup.CodexPlanSignalAny() {
		t.Fatal("la lista de versiones con señal debe estar vacía tras la sonda de 0.167.0")
	}

	root := t.TempDir()
	calls := 0
	restore := stubCodexPlanSignal(t, func() string { calls++; return "codex-cli 9.9.9" })

	// Lista vacía: rama sin señal y sin lanzar codex --version.
	if codexPlanSignal(root) {
		t.Fatal("con la lista vacía no puede haber señal")
	}
	if calls != 0 {
		t.Fatalf("con la lista vacía no debe consultarse la versión (%d llamadas)", calls)
	}

	// Lista con una versión: solo esa versión da señal, y se consulta una vez
	// por conversación (marcador cacheado).
	restore(map[string]bool{"codex-cli 9.9.9": true})
	if !codexPlanSignal(root) || !codexPlanSignal(root) {
		t.Fatal("una versión verificada debe dar la rama con señal")
	}
	if calls != 1 {
		t.Fatalf("la versión debe consultarse una vez por conversación, no %d", calls)
	}
	_ = os.Remove(codexVersionMarkerPath(root))
	restore(map[string]bool{"codex-cli 1.0.0": true})
	if codexPlanSignal(root) {
		t.Fatal("una versión fuera de la lista debe dar la rama sin señal")
	}
	_ = os.Remove(codexVersionMarkerPath(root))
	stubCodexPlanSignal(t, func() string { return "" })(map[string]bool{"codex-cli 9.9.9": true})
	if codexPlanSignal(root) {
		t.Fatal("una versión ilegible debe dar la rama sin señal")
	}

	if !slices.Contains(perTurnStatePaths(&Deps{ProjectRepo: persistence.NewProjectRepository()}, root), codexVersionMarkerPath(root)) {
		t.Fatal("el marcador de versión debe estar en perTurnStatePaths")
	}
}

// stubCodexPlanSignal sustituye la consulta de versión y devuelve una función
// para fijar la lista de versiones verificadas; todo se restaura al terminar.
func stubCodexPlanSignal(t *testing.T, version func() string) func(map[string]bool) {
	t.Helper()
	prevVersion, prevSupported, prevAny := codexInstalledVersion, codexPlanSignalSupported, codexPlanSignalAny
	t.Cleanup(func() {
		codexInstalledVersion, codexPlanSignalSupported, codexPlanSignalAny = prevVersion, prevSupported, prevAny
	})
	codexInstalledVersion = version
	return func(list map[string]bool) {
		codexPlanSignalSupported = func(v string) bool { return list[v] }
		codexPlanSignalAny = func() bool { return len(list) > 0 }
	}
}
