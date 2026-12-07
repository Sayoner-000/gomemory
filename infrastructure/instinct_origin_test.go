package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"mem/domain"
)

func initInstinctTestGit(t *testing.T, root string, args ...string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git required for the provenance fixture")
	}
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func foldInstinctOriginFixture(t *testing.T, root string) *Container {
	t.Helper()
	c, err := NewContainer(root, "hook")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	ctx := context.Background()
	for range 4 {
		if err := c.Instincts.Observe(ctx, domain.ExpandSignals{Event: domain.ExpandPostTool, Tool: domain.ToolShell, Command: "go test ./..."}); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Instincts.Fold(ctx); err != nil {
		t.Fatal(err)
	}
	list, err := c.Instincts.Repo.List(ctx, false)
	if err != nil || len(list) != 1 || list[0].Slug != "cmd:go-test" || list[0].Observations != 4 {
		t.Fatalf("expected local learning in every root: %+v %v", list, err)
	}
	return c
}

func assertGlobalInstinctOriginCount(t *testing.T, c *Container, want int) {
	t.Helper()
	list, err := c.Instincts.Global.GlobalFor(context.Background(), .5)
	if err != nil {
		t.Fatal(err)
	}
	if want == 0 {
		if len(list) != 0 {
			t.Fatalf("unexpected global proposals: %+v", list)
		}
		return
	}
	if len(list) != 1 || list[0].Slug != "cmd:go-test" || len(list[0].Projects) != want {
		t.Fatalf("want one proposal with %d independent repositories, got %+v", want, list)
	}
}

func moveInstinctFixtureTempDir(t *testing.T) {
	t.Helper()
	tmp := t.TempDir()
	for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(key, tmp)
	}
}

func instinctNonTemporaryFixture(t *testing.T) string {
	t.Helper()
	cwd, _ := os.Getwd()
	home, _ := os.UserHomeDir()
	for _, parent := range []string{cwd, home} {
		if parent == "" || isInstinctTemporaryRoot(parent) {
			continue
		}
		root, err := os.MkdirTemp(parent, "hcd084-origin-")
		if err == nil {
			t.Cleanup(func() { _ = os.RemoveAll(root) })
			return root
		}
	}
	t.Skip("no writable fixture directory outside the platform temporary directory")
	return ""
}

func TestInstinctGitOriginRequiresValidMetadata(t *testing.T) {
	t.Setenv("GOMEMORY_DATA_HOME", t.TempDir())
	valid, plain, broken, corrupt, second := instinctNonTemporaryFixture(t), instinctNonTemporaryFixture(t), instinctNonTemporaryFixture(t), instinctNonTemporaryFixture(t), instinctNonTemporaryFixture(t)
	initInstinctTestGit(t, valid, "init", "-q")
	initInstinctTestGit(t, second, "init", "-q")
	if err := os.WriteFile(filepath.Join(broken, ".git"), []byte("gitdir: missing-metadata\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(corrupt, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(corrupt, ".git", "HEAD"), []byte("not a Git head\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	moveInstinctFixtureTempDir(t)
	for _, root := range []string{valid, plain, broken, corrupt} {
		assertGlobalInstinctOriginCount(t, foldInstinctOriginFixture(t, root), 0)
	}
	assertGlobalInstinctOriginCount(t, foldInstinctOriginFixture(t, second), 2)
}

func TestInstinctTemporaryRootsRemainLocal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires the Unix standard temporary directory independently of TMPDIR")
	}
	t.Setenv("GOMEMORY_DATA_HOME", t.TempDir())
	valid := instinctNonTemporaryFixture(t)
	temporary, err := os.MkdirTemp("/tmp", "hcd084-origin-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(temporary) })
	initInstinctTestGit(t, valid, "init", "-q")
	initInstinctTestGit(t, temporary, "init", "-q")
	moveInstinctFixtureTempDir(t)
	assertGlobalInstinctOriginCount(t, foldInstinctOriginFixture(t, valid), 0)
	assertGlobalInstinctOriginCount(t, foldInstinctOriginFixture(t, temporary), 0)
}

func TestInstinctWorktreesShareGlobalOrigin(t *testing.T) {
	t.Setenv("GOMEMORY_DATA_HOME", t.TempDir())
	main, linked, other := instinctNonTemporaryFixture(t), instinctNonTemporaryFixture(t), instinctNonTemporaryFixture(t)
	initInstinctTestGit(t, main, "init", "-q")
	initInstinctTestGit(t, main, "-c", "user.name=Instinct Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "fixture")
	initInstinctTestGit(t, main, "worktree", "add", "-q", "--detach", linked)
	initInstinctTestGit(t, other, "init", "-q")
	c := foldInstinctOriginFixture(t, main)
	linkedContainer := foldInstinctOriginFixture(t, linked)
	if c.Project == linkedContainer.Project {
		t.Fatal("local identity must remain separate for each worktree")
	}
	assertGlobalInstinctOriginCount(t, linkedContainer, 0)
	assertGlobalInstinctOriginCount(t, foldInstinctOriginFixture(t, other), 2)
}
