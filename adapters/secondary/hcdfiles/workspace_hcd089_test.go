package hcdfiles

import (
	"context"
	"testing"
)

func TestHCD089GitStateSinRepositorio(t *testing.T) {
	st, err := Workspace{Root: t.TempDir()}.GitState(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st.Repo || st.Branch != "" || st.Dirty {
		t.Fatalf("sin git: %+v", st)
	}
}

func TestHCD089GitStateRamaYCambios(t *testing.T) {
	root := gitRepo(t)
	run(t, root, "git", "checkout", "-qB", "main")
	ws := Workspace{Root: root}
	ctx := context.Background()

	st, err := ws.GitState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Repo || st.Branch != "main" || st.Dirty {
		t.Fatalf("repo limpio en main: %+v", st)
	}

	// El documento de la unidad no cuenta como cambio sin guardar.
	write(t, root, "hcd/HCD-001-x.md", "# x\n")
	if st, _ = ws.GitState(ctx); st.Dirty {
		t.Fatalf("hcd/ no debe marcar cambios: %+v", st)
	}

	write(t, root, "a.go", "package a\n// cambio\n")
	if st, _ = ws.GitState(ctx); !st.Dirty {
		t.Fatalf("un cambio de código debe marcarse: %+v", st)
	}

	run(t, root, "git", "checkout", "-q", "--detach")
	if st, _ = ws.GitState(ctx); !st.Repo || st.Branch != "" {
		t.Fatalf("HEAD separado: %+v", st)
	}
}

func TestHCD089GitStateRepoSinCommits(t *testing.T) {
	root := t.TempDir()
	run(t, root, "git", "init", "-q", "-b", "develop")
	st, err := Workspace{Root: root}.GitState(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !st.Repo || st.Branch != "develop" {
		t.Fatalf("repo sin commits: %+v", st)
	}
}
