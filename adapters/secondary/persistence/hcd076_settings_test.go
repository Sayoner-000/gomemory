package persistence

import (
	"os"
	"path/filepath"
	"testing"
)

// HCD-076, tarea 8: codex_context_budget vive en los settings del proyecto
// (Q3), es opcional y sobrevive a la escritura de cualquier otro ajuste.
func TestHCD076CodexContextBudgetSettings(t *testing.T) {
	root := t.TempDir()
	repo := NewSettingsRepository()
	if got := repo.Read(root).CodexContextBudget; got != 0 {
		t.Fatalf("ausente = %d, want 0 (sin ajuste el arranque no cambia)", got)
	}

	if err := os.MkdirAll(filepath.Join(root, MemDir), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(SettingsPath(root), []byte(`{"codex_context_budget": 3000}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := repo.Read(root).CodexContextBudget; got != 3000 {
		t.Fatalf("valor del proyecto = %d, want 3000", got)
	}

	s := repo.Read(root)
	s.AutoApprove = !s.AutoApprove
	if err := repo.Write(root, s); err != nil {
		t.Fatal(err)
	}
	if got := repo.Read(root).CodexContextBudget; got != 3000 {
		t.Fatalf("tras otra escritura = %d, want 3000", got)
	}
}
