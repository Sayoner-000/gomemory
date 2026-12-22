package usecases_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"mem/adapters/secondary/hcdfiles"
	"mem/adapters/secondary/persistence"
	"mem/application/usecases"
	"mem/domain"
)

func hasWarning(ws []string, sub string) bool {
	for _, w := range ws {
		if strings.Contains(w, sub) {
			return true
		}
	}
	return false
}

func TestHCD089ShowSuggestsBranch(t *testing.T) {
	env, ctx := newHCDEnv(t), context.Background()
	env.uc.ConfigureGitFlow(domain.HCDGitFlowPerUnit)
	gitIn(t, env.root, "checkout", "-qB", "main")
	view, err := env.uc.Start(ctx, usecases.HCDStartInput{Kind: "fix", Lane: "fast", Title: "Guardado pierde datos", Why: "w", Intent: "i"})
	if err != nil {
		t.Fatal(err)
	}
	want := "git switch -c 'bugfix/HCD-001-guardado-pierde-datos'"
	if !hasWarning(view.Warnings, want) || !hasWarning(view.Warnings, "«main»") {
		t.Fatalf("start en main con per-unit debe sugerir %q: %v", want, view.Warnings)
	}
	if hasWarning(view.Warnings, "sin guardar") {
		t.Fatalf("solo el documento hcd/ no es un cambio sin guardar: %v", view.Warnings)
	}

	// HCD-107: Show no repite el aviso de rama; expone el dato en view.Git.
	writeIn(t, env.root, "save.go", "package save // wip\n")
	view, _ = env.uc.Show(ctx, "")
	if hasWarning(view.Warnings, "git switch") {
		t.Fatalf("Show no debe repetir el aviso de rama: %v", view.Warnings)
	}
	if view.Git == nil || !view.Git.Dirty || !view.Git.Protected {
		t.Fatalf("view.Git debe reflejar dirty y protected: %+v", view.Git)
	}

	// En rama de trabajo, ni siquiera Start avisaría.
	gitIn(t, env.root, "switch", "-qc", "bugfix/HCD-001-guardado-pierde-datos")
	view, _ = env.uc.Show(ctx, "")
	if view.Git == nil || view.Git.Protected {
		t.Fatalf("en la rama de trabajo protected debe ser false: %+v", view.Git)
	}

	gitIn(t, env.root, "switch", "-q", "main")
	env.uc.ConfigureBranches([]string{"trunk"})
	view, _ = env.uc.Show(ctx, "")
	if view.Git == nil || view.Git.Protected {
		t.Fatalf("con ramas protegidas del proyecto, main no es protegida: %+v", view.Git)
	}
}

func TestHCD089NoGitSuggestsInit(t *testing.T) {
	root := t.TempDir()
	db, err := persistence.Init(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	tpl, err := os.ReadFile("../../infrastructure/templates/hcd/unit/unit.md")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	uc := usecases.NewHCD(persistence.NewHCDStore(db, "p"), hcdfiles.Workspace{Root: root}, &hcdTickClock{t: time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)}, func() string { n++; return fmt.Sprintf("id-%d", n) }, string(tpl))
	uc.ConfigureGitFlow(domain.HCDGitFlowPerUnit)
	view, err := uc.Start(context.Background(), usecases.HCDStartInput{Kind: "feature", Lane: "fast", Title: "Sin repositorio", Why: "w", Intent: "i"})
	if err != nil {
		t.Fatal(err)
	}
	if !hasWarning(view.Warnings, "git init") || !hasWarning(view.Warnings, "commit") {
		t.Fatalf("sin git en per-unit debe proponer git init y commit inicial: %v", view.Warnings)
	}
	if hasWarning(view.Warnings, "git switch") {
		t.Fatalf("sin git no se propone rama: %v", view.Warnings)
	}
}

func TestHCD089CloseSuggestsCommit(t *testing.T) {
	env, ctx := newHCDEnv(t), context.Background()
	env.uc.ConfigureGitFlow(domain.HCDGitFlowPerUnit)
	gitIn(t, env.root, "checkout", "-qB", "main")
	view, err := env.uc.Start(ctx, usecases.HCDStartInput{Kind: "technical", Lane: "fast", Title: "Ramas de trabajo", Why: "w", Intent: "i"})
	if err != nil {
		t.Fatal(err)
	}
	gitIn(t, env.root, "switch", "-qc", "chore/HCD-001-ramas-de-trabajo")
	editDoc(t, env, view, append(commonFill, "## Checklist\n", "## Checklist\n- [ ] 1. Cambiar guardado → git grep -q ramas -- save.go\n")...)
	writeIn(t, env.root, "save.go", "package save // ramas\n")
	if view, _, err = env.uc.Verify(ctx, usecases.HCDVerifyInput{Tasks: []string{"1"}, Command: "git grep -q ramas -- save.go"}); err != nil {
		t.Fatal(err)
	}
	writeFusion(t, env, view, "omitida: Vía rápida sin señales.")
	view, err = env.uc.Close(ctx, usecases.HCDCloseInput{Quote: "apruebo", Client: "pi"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`git commit -m 'chore(hcd): HCD-001 Ramas de trabajo'`, "git push -u origin 'chore/HCD-001-ramas-de-trabajo'", "gitlab-release"} {
		if !hasWarning(view.Warnings, want) {
			t.Fatalf("el cierre debe sugerir %q: %v", want, view.Warnings)
		}
	}
}
