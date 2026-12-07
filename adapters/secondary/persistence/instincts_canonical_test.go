package persistence

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"mem/adapters/secondary/expandstate"
	"mem/application/usecases"
	"mem/domain"
)

func TestInstinctNewCommandsStoreOnlyCanonicalPattern(t *testing.T) {
	ctx := context.Background()
	home, root := t.TempDir(), t.TempDir()
	t.Setenv("GOMEMORY_DATA_HOME", home)
	db, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	global, err := OpenInstinctGlobal(home)
	if err != nil {
		t.Fatal(err)
	}
	defer global.Close()
	project := ProjectKey(root)
	now := time.Date(2026, 10, 21, 0, 0, 0, 0, time.UTC)
	repo := NewInstinctRepository(db, project)
	q := expandstate.NewQueue(filepath.Join(root, MemDir))
	inst := &usecases.Instincts{Queue: q, Repo: repo, Global: global, Project: project, CommandOrigin: project, Now: func() time.Time { return now }}
	const historical = "git status /tmp/historical-fixture"
	if err := repo.Fold(ctx, []domain.Observation{{ID: "historical", Kind: "cmd", Key: "cmd:git-status", Sample: historical}}, now); err != nil {
		t.Fatal(err)
	}
	for _, arg := range []string{"borrador", "otro", "/tmp/instinct-fixture-one", "/tmp/instinct-fixture-two"} {
		if err := inst.Observe(ctx, domain.ExpandSignals{Event: domain.ExpandPostTool, Tool: domain.ToolShell, Command: "cp " + arg + " destino"}); err != nil {
			t.Fatal(err)
		}
	}
	batch, err := q.ReadBatch(ctx, 10)
	if err != nil || len(batch) != 4 {
		t.Fatalf("queued = %d, err = %v", len(batch), err)
	}
	for _, obs := range batch {
		if obs.Key != "cmd:cp" || obs.Sample != "cp" {
			t.Errorf("queued pattern = %q, text = %q; expected cmd:cp and its canonical label", obs.Key, obs.Sample)
		}
	}
	if err := inst.Fold(ctx); err != nil {
		t.Fatal(err)
	}
	var description string
	var count int
	if err := db.QueryRow(`SELECT description, observations FROM instinct_stats WHERE project=? AND slug='cmd:cp'`, project).Scan(&description, &count); err != nil || description != "cp" || count != 4 {
		t.Errorf("local = %q, %d, %v", description, count, err)
	}
	if err := global.db.QueryRow(`SELECT label FROM instinct_verified_commands WHERE slug='cmd:cp'`).Scan(&description); err != nil || description != "cp" {
		t.Errorf("global = %q, %v", description, err)
	}
	if err := db.QueryRow(`SELECT description FROM instinct_stats WHERE project=? AND slug='cmd:git-status'`, project).Scan(&description); err != nil || description != historical {
		t.Errorf("historical = %q, %v", description, err)
	}
}
