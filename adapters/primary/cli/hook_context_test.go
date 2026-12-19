package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mem/adapters/secondary/persistence"
)

// TestHookContext_IsolatedStdinAndNoExit verifica HCD-114: cada invocación de
// hook mantiene su propio buffer de stdin y código de salida en hookContext
// (sin globales de paquete ni os.Exit internos).
func TestHookContext_IsolatedStdinAndNoExit(t *testing.T) {
	convA, convB := &conversacionDeHook{}, &conversacionDeHook{}
	hcA := &hookContext{
		deps:     &Deps{Conversation: convA},
		stdinSrc: strings.NewReader(`{"session_id":"conv-A","prompt":"hola A"}`),
	}
	hcB := &hookContext{
		deps:     &Deps{Conversation: convB},
		stdinSrc: strings.NewReader(`{"session_id":"conv-B","prompt":"hola B"}`),
	}

	if got := hcA.promptFromStdin(); got != "hola A" {
		t.Fatalf("hcA prompt = %q, esperaba hola A", got)
	}
	if got := hcB.promptFromStdin(); got != "hola B" {
		t.Fatalf("hcB prompt = %q, esperaba hola B", got)
	}
	// Segunda lectura usa el buffer cacheado de cada instancia sin interferencia.
	if got := hcA.promptFromStdin(); got != "hola A" {
		t.Fatalf("hcA re-read = %q, esperaba hola A", got)
	}
	if convA.adoptado() != "conv-A" || convB.adoptado() != "conv-B" {
		t.Fatalf("conversaciones mezcladas: A=%q B=%q", convA.adoptado(), convB.adoptado())
	}

	// dispatch sin evento o con evento desconocido retorna 0 sin os.Exit.
	if code := newHookContext(&Deps{}).dispatch(nil); code != 0 {
		t.Fatalf("dispatch(nil) = %d, esperaba 0", code)
	}
	if code := newHookContext(&Deps{}).dispatch([]string{"evento-inexistente"}); code != 0 {
		t.Fatalf("dispatch(unknown) = %d, esperaba 0", code)
	}
}

// TestHookUserPromptSubmit_FirstPromptRespectsEmitDialect verifica C-002:
// el primer prompt de la sesión respeta --emit=text sin envolver en JSON de Claude.
func TestHookUserPromptSubmit_FirstPromptRespectsEmitDialect(t *testing.T) {
	root := t.TempDir()
	db, err := persistence.Open(root)
	if err != nil {
		t.Fatalf("persistence.Open: %v", err)
	}
	defer func() { _ = db.Close() }()

	deps := &Deps{
		ProjectRepo:  &fakeProjectRepo{root: root},
		SettingsRepo: persistence.NewSettingsRepository(),
		SessionRepo:  persistence.NewSessionRepository(db),
	}
	hc := &hookContext{
		deps:     deps,
		stdinSrc: strings.NewReader(`{"prompt":"hola"}`),
	}

	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w
	hc.hookUserPromptSubmit([]string{"--emit=text"})
	_ = w.Close()
	os.Stdout = oldStdout

	buf, err := io.ReadAll(r)
	_ = r.Close()
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	out := string(buf)
	if out == "" {
		t.Fatalf("esperaba salida de bootstrap en primer prompt con --emit=text")
	}
	if strings.Contains(out, "hookSpecificOutput") {
		t.Fatalf("primer prompt con --emit=text filtró JSON de Claude: %q", out)
	}
}

// TestReindexTouchedGoFiles_IgnoresRelativeTraversal verifica C-009:
// rutas relativas con .. fuera de root se descartan antes de indexar.
func TestReindexTouchedGoFiles_IgnoresRelativeTraversal(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "proj")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	outside := filepath.Join(parent, "outside.go")
	if err := os.WriteFile(outside, []byte("package outside\nfunc OutsideSecret() {}\n"), 0o644); err != nil {
		t.Fatalf("write outside: %v", err)
	}
	inside := filepath.Join(root, "inside.go")
	if err := os.WriteFile(inside, []byte("package proj\nfunc InsideOK() {}\n"), 0o644); err != nil {
		t.Fatalf("write inside: %v", err)
	}
	db, err := persistence.Open(root)
	if err != nil {
		t.Fatalf("persistence.Open: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := persistence.NewCodeGraphRepository(db)
	deps := &Deps{CodeGraphRepo: repo}
	reindexTouchedGoFiles(deps, root, "proj", []string{"../outside.go", outside, "inside.go"})

	if syms, err := repo.SearchNodes("proj", "OutsideSecret", 5); err != nil || len(syms) != 0 {
		t.Fatalf("se indexó archivo fuera del proyecto: syms=%+v err=%v", syms, err)
	}
	if syms, err := repo.SearchNodes("proj", "InsideOK", 5); err != nil || len(syms) == 0 {
		t.Fatalf("no se indexó archivo local válido: syms=%+v err=%v", syms, err)
	}
}
