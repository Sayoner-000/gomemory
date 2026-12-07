package persistence

import (
	"context"
	"math"
	"path/filepath"
	"testing"
	"time"

	"mem/adapters/secondary/expandstate"
	"mem/application/usecases"
	"mem/domain"
)

func newEvidenceFixture(t *testing.T, global *InstinctGlobalStore, origin string) (*usecases.Instincts, *InstinctStore) {
	t.Helper()
	root := t.TempDir()
	db, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	project := ProjectKey(root)
	repo := NewInstinctRepository(db, project)
	return &usecases.Instincts{Queue: expandstate.NewQueue(filepath.Join(root, MemDir)), Repo: repo, Global: global, Project: project,
		CommandOrigin: origin, Now: instinctClock{}.Now}, repo
}

func observeEvidenceCommands(t *testing.T, u *usecases.Instincts, n int) {
	t.Helper()
	ctx := context.Background()
	for range n {
		if err := u.Observe(ctx, domain.ExpandSignals{Event: domain.ExpandPostTool, Tool: domain.ToolShell, Command: "go test /tmp/test-fixture"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := u.Fold(ctx); err != nil {
		t.Fatal(err)
	}
}

func seedHistoricalCommand(t *testing.T, global *InstinctGlobalStore, origin string) {
	t.Helper()
	if err := global.RecordProject(context.Background(), origin, domain.Instinct{
		Slug: "cmd:go-test", Kind: "cmd", Status: "proposed", Confidence: .9,
		Description: "go test /tmp/historical-fixture",
	}, instinctClock{}.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
}

func TestInstinctVerifiedConfidenceExcludesHistory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("GOMEMORY_DATA_HOME", home)
	global, err := OpenInstinctGlobal(home)
	if err != nil {
		t.Fatal(err)
	}
	defer global.Close()
	u, repo := newEvidenceFixture(t, global, "git:verified")
	seedHistoricalCommand(t, global, u.CommandOrigin)
	ctx := context.Background()
	stamp := u.Now().Add(-time.Hour)
	if _, err := repo.db.Exec(`INSERT INTO instinct_stats(project,slug,kind,description,observations,confidence,first_seen,last_seen)
		VALUES(?, 'cmd:go-test', 'cmd', 'go test /tmp/historical-fixture', 64, .9, ?, ?)`, u.Project, stamp.Format(time.RFC3339Nano), stamp.Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	old := domain.Observation{ID: "legacy-pending", T: stamp, Key: "cmd:go-test", Kind: "cmd", Sample: "go test"}
	if err := u.Queue.Append(ctx, old); err != nil {
		t.Fatal(err)
	}
	for _, obs := range []domain.Observation{
		{ID: "other-origin", T: u.Now(), Key: "cmd:go-test", Kind: "cmd", Sample: "go test", CommandOrigin: "git:other"},
		{ID: "retry", T: u.Now(), Key: "cmd:go-test", Kind: "cmd", Sample: "go test", CommandOrigin: u.CommandOrigin},
	} {
		if err := u.Queue.Append(ctx, obs); err != nil {
			t.Fatal(err)
		}
	}
	observeEvidenceCommands(t, u, 3)
	// The historical file remains available for explicit maintenance; no
	// promotion pass may copy the local confidence or rewrite this example.
	var description string
	var confidence float64
	if err := global.db.QueryRow(`SELECT description,confidence FROM instinct_global WHERE slug='cmd:go-test'`).Scan(&description, &confidence); err != nil || description != "go test /tmp/historical-fixture" || confidence != .9 {
		t.Fatalf("historical row changed: %q %.2f %v", description, confidence, err)
	}
	var observations int
	if err := global.db.QueryRow(`SELECT observations FROM instinct_verified_commands WHERE origin=? AND slug='cmd:go-test'`, u.CommandOrigin).Scan(&observations); err != nil || observations != 4 {
		t.Fatalf("expected four new observations, got %d, %v", observations, err)
	}
	if err := u.Fold(ctx); err != nil {
		t.Fatal(err)
	}
	if err := global.db.QueryRow(`SELECT observations FROM instinct_verified_commands WHERE origin=? AND slug='cmd:go-test'`, u.CommandOrigin).Scan(&observations); err != nil || observations != 4 {
		t.Fatalf("empty fold changed evidence: %d, %v", observations, err)
	}
	if err := u.Queue.Append(ctx, domain.Observation{ID: "retry", T: u.Now(), Key: "cmd:go-test", Kind: "cmd", Sample: "go test", CommandOrigin: u.CommandOrigin}); err != nil {
		t.Fatal(err)
	}
	if err := u.Fold(ctx); err != nil {
		t.Fatal(err)
	}
	if err := global.db.QueryRow(`SELECT observations FROM instinct_verified_commands WHERE origin=? AND slug='cmd:go-test'`, u.CommandOrigin).Scan(&observations); err != nil || observations != 4 {
		t.Fatalf("retry changed evidence: %d, %v", observations, err)
	}
}

func TestInstinctEvidenceMigrationFromV15(t *testing.T) {
	t.Setenv("GOMEMORY_DATA_HOME", t.TempDir())
	root := t.TempDir()
	db, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	// Model the v15 catalog: the only v16 local addition is the evidence table.
	stamp := instinctClock{}.Now().Format(time.RFC3339Nano)
	if _, err := db.Exec(`DROP TABLE instinct_command_evidence; PRAGMA user_version=15;`); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO instinct_stats(project,slug,kind,description,observations,confidence,first_seen,last_seen)
VALUES(?, 'cmd:go-test', 'cmd', 'go test /tmp/historical-fixture', 64, .9, ?, ?)`, ProjectKey(root), stamp, stamp); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var description string
	if err := db.QueryRow(`SELECT description FROM instinct_stats WHERE slug='cmd:go-test'`).Scan(&description); err != nil || description != "go test /tmp/historical-fixture" {
		t.Fatalf("migration altered historical description: %q %v", description, err)
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM instinct_command_evidence`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("migration credited historical observations: %d, %v", count, err)
	}
}

func TestInstinctGlobalRequalificationThresholds(t *testing.T) {
	home := t.TempDir()
	t.Setenv("GOMEMORY_DATA_HOME", home)
	global, err := OpenInstinctGlobal(home)
	if err != nil {
		t.Fatal(err)
	}
	defer global.Close()
	first, _ := newEvidenceFixture(t, global, "git:first")
	second, _ := newEvidenceFixture(t, global, "git:second")
	reader, local := newEvidenceFixture(t, global, "git:reader")
	seedHistoricalCommand(t, global, first.CommandOrigin)
	seedHistoricalCommand(t, global, second.CommandOrigin)
	ctx := context.Background()
	check := func(wantList, wantContext bool, confidence float64) {
		t.Helper()
		list, err := reader.List(ctx, false)
		if err != nil || (len(list) == 1) != wantList || (!wantList && len(list) != 0) {
			t.Fatalf("listing: got %+v (%v), want global command=%v", list, err, wantList)
		}
		if wantList && (list[0].Slug != "cmd:go-test" || list[0].Description != "go test" || list[0].Scope != "global" || len(list[0].Projects) != 2 || math.Abs(list[0].Confidence-confidence) > 1e-9) {
			t.Fatalf("listing reported incorrect evidence: %+v", list[0])
		}
		injected, err := usecases.InstinctContext(ctx, local, global, first.Now())
		if err != nil || (len(injected) == 1) != wantContext || (!wantContext && len(injected) != 0) {
			t.Fatalf("context: got %+v (%v), want global command=%v", injected, err, wantContext)
		}
		if wantContext && (injected[0].Slug != "cmd:go-test" || math.Abs(injected[0].Confidence-confidence) > 1e-9) {
			t.Fatalf("context reported incorrect evidence: %+v", injected[0])
		}
	}
	observeEvidenceCommands(t, first, 0)
	check(false, false, 0)
	observeEvidenceCommands(t, first, 4)
	observeEvidenceCommands(t, second, 3)
	check(false, false, 0)
	observeEvidenceCommands(t, second, 1)
	check(true, false, .5)
	observeEvidenceCommands(t, first, 11)
	check(true, false, .6)
	observeEvidenceCommands(t, first, 1)
	check(true, true, .7)
}
