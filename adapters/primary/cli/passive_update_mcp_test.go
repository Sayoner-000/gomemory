package cli

import (
	"context"
	"strings"
	"testing"
	"time"

	"mem/adapters/secondary/persistence"
	"mem/domain"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestPassiveMCPUpdateNoticeRefreshUsesPorts(t *testing.T) {
	t.Setenv("GOMEMORY_NO_UPDATE_CHECK", "")
	t.Setenv("GOMEMORY_DATA_HOME", t.TempDir())
	if mcpUpdateRefresh(&Deps{}) != nil {
		t.Fatal("un servidor sin puertos no debe lanzar I/O de fondo")
	}
	repo := &lifecycleUpdateRepoStub{}
	root := t.TempDir()
	deps := &Deps{Root: root, ReleasePort: &lifecycleReleaseStub{tag: "v999.0.0"}, UpdateCheckRepo: repo}
	refresh := mcpUpdateRefresh(deps)
	if refresh == nil {
		t.Fatal("faltó cablear el refresco MCP con los puertos inyectados")
	}
	refresh(root)
	if repo.writes != 1 || repo.written.Latest != "v999.0.0" {
		t.Fatalf("no se actualizó la caché por los puertos inyectados: %+v", repo.written)
	}
}

type passiveNoticeTestContext struct{}

func (passiveNoticeTestContext) Build() (string, error) { return "# Contexto de prueba", nil }
func (passiveNoticeTestContext) WriteFile() error       { return nil }

func TestPassiveMCPUpdateNotice(t *testing.T) {
	t.Setenv("GOMEMORY_NO_UPDATE_CHECK", "")
	root := t.TempDir()
	db, err := persistence.Init(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	const project = "proj"
	sessions := persistence.NewSessionRepository(db)
	sess, err := sessions.Start(project)
	if err != nil {
		t.Fatal(err)
	}
	cache := &lifecycleUpdateRepoStub{read: domain.UpdateCheck{Latest: "v999.0.0", CheckedAt: time.Now()}}
	deps := &Deps{Root: root, Project: project, SessionRepo: sessions, ContextBuilder: passiveNoticeTestContext{}, UpdateCheckRepo: cache}
	client := connectMCPTestSession(t, deps, root, project)
	call := func(want string) {
		t.Helper()
		result, err := client.CallTool(context.Background(), &mcp.CallToolParams{Name: "get_context", Arguments: map[string]any{"full": true}})
		if err != nil {
			t.Fatal(err)
		}
		text := toolText(result)
		if result.IsError || !strings.Contains(text, "# Contexto de prueba") {
			t.Fatalf("contexto MCP no disponible: %s", text)
		}
		if want != "" && !strings.Contains(text, "Informa a la persona: gomemory "+want+" disponible") {
			t.Fatalf("falta el aviso %s: %s", want, text)
		}
		if want == "" && strings.Contains(text, "→ mem update") {
			t.Fatalf("aviso duplicado o desactivado: %s", text)
		}
	}
	// Simula la marca del hook; MCP no debe repetir esa misma release.
	if err := writeUpdateNotice(root, domain.UpdateNotice{Version: "v999.0.0", Session: sess.ID}); err != nil {
		t.Fatal(err)
	}
	call("")
	cache.read.Latest = "v999.1.0"
	lock := claimUpdateNotice(root, domain.UpdateNotice{Version: cache.read.Latest, Session: sess.ID})
	if lock == nil {
		t.Fatal("no se pudo simular un hook en vuelo")
	}
	call("")
	lock()
	call("v999.1.0")
	call("")
	if mark := readUpdateNotice(root); mark.Version != "v999.1.0" || mark.Session != sess.ID {
		t.Fatalf("marca: %+v", mark)
	}
	cache.read.Latest = "v999.2.0"
	t.Setenv("GOMEMORY_NO_UPDATE_CHECK", "1")
	call("")
}
