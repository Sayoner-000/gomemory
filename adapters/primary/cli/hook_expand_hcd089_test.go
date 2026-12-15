package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeGitHead simula un repositorio con HEAD en la rama dada, sin lanzar git.
func writeGitHead(t *testing.T, root, head string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".git", "HEAD"), []byte(head), 0o644); err != nil {
		t.Fatal(err)
	}
}

func activeUnit(context.Context) (bool, error) { return true, nil }

func TestHCD089HookWarnsProtectedBranch(t *testing.T) {
	var rec []recorded
	d := expandTestDeps(t, &rec)
	d.hcdActive = activeUnit
	d.settings.HCDGitFlow = "per-unit"
	writeGitHead(t, d.root, "ref: refs/heads/main\n")

	first := runHookExpand(context.Background(), d, "pre-tool", "", writePayload("s1"))
	if !strings.Contains(first.stdout, "rama protegida") || !strings.Contains(first.stdout, "«main»") {
		t.Fatalf("editar código con unidad activa en main debe avisar: %+v", first)
	}
	if strings.Contains(first.stdout, `"permissionDecision"`) {
		t.Fatalf("el aviso no bloquea: %s", first.stdout)
	}
	if second := runHookExpand(context.Background(), d, "pre-tool", "", writePayload("s1")); strings.Contains(second.stdout, "rama protegida") {
		t.Fatalf("el aviso no se repite en la sesión: %+v", second)
	}
}

func TestHCD089HookNoWarnOutsideProtected(t *testing.T) {
	cases := []struct {
		name, head string
		protected  []string
		active     bool
	}{
		{"rama de trabajo", "ref: refs/heads/chore/HCD-001-x\n", nil, true},
		{"lista del proyecto", "ref: refs/heads/main\n", []string{"trunk"}, true},
		{"HEAD separado", "0123456789abcdef0123456789abcdef01234567\n", nil, true},
		{"sin unidad activa", "ref: refs/heads/main\n", nil, false},
	}
	for _, c := range cases {
		var rec []recorded
		d := expandTestDeps(t, &rec)
		active := c.active
		d.hcdActive = func(context.Context) (bool, error) { return active, nil }
		d.settings.HCDGitFlow = "per-unit"
		d.settings.ProtectedBranches = c.protected
		writeGitHead(t, d.root, c.head)
		if out := runHookExpand(context.Background(), d, "pre-tool", "", writePayload("s-"+c.name)); strings.Contains(out.stdout, "rama protegida") {
			t.Fatalf("%s: no debe avisar de rama protegida: %+v", c.name, out)
		}
	}
}

func TestHCD089HookWorktreeGitdir(t *testing.T) {
	var rec []recorded
	d := expandTestDeps(t, &rec)
	d.hcdActive = activeUnit
	d.settings.HCDGitFlow = "per-unit"
	gitdir := filepath.Join(t.TempDir(), "wt")
	if err := os.MkdirAll(gitdir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitdir, "HEAD"), []byte("ref: refs/heads/develop\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d.root, ".git"), []byte("gitdir: "+gitdir+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out := runHookExpand(context.Background(), d, "pre-tool", "", writePayload("s1")); !strings.Contains(out.stdout, "«develop»") {
		t.Fatalf("un worktree en develop debe avisar: %+v", out)
	}
}
