package hcdfiles

import (
	"context"
	"mem/application/ports"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestHCD108ChangedFiles_NoGitReturnsEmptyWithoutError(t *testing.T) {
	w := Workspace{Root: t.TempDir()}
	var reader ports.HCDChangedFilesReader = w
	got, err := reader.ChangedFiles(context.Background())
	if err != nil {
		t.Fatalf("unexpected error outside git: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty list outside git, got %v", got)
	}
}

func TestHCD108ChangedFiles_ListsModifiedAndUntrackedExcludingHCD(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=t@t",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init")
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "a.go")
	run("commit", "-m", "init")

	// Modify a.go, add untracked pkg/b.go, and add hcd/HCD-001.md (excluded).
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n// edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "pkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pkg", "b.go"), []byte("package pkg\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "hcd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "hcd", "HCD-001.md"), []byte("# doc\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	w := Workspace{Root: dir}
	got, err := w.ChangedFiles(context.Background())
	if err != nil {
		t.Fatalf("ChangedFiles: %v", err)
	}
	want := []string{"a.go", "pkg/b.go"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
