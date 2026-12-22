package usecases_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"mem/adapters/secondary/hcdfiles"
	"mem/adapters/secondary/persistence"
	"mem/application/usecases"
	"mem/domain"
)

func TestHCD107GitPolicy_OffIsDefaultAndSilent(t *testing.T) {
	env, ctx := newHCDEnv(t), context.Background()
	gitIn(t, env.root, "checkout", "-qB", "main")

	view, err := env.uc.Start(ctx, usecases.HCDStartInput{Kind: "evolution", Lane: "fast", Title: "Sin avisos git", Why: "w", Intent: "i"})
	if err != nil {
		t.Fatal(err)
	}
	if view.Git == nil || view.Git.Flow != domain.HCDGitFlowOff || !view.Git.Repo || view.Git.Branch != "main" || !view.Git.Protected {
		t.Fatalf("expected passive Git info with flow=off on main, got %+v", view.Git)
	}
	if hasWarning(view.Warnings, "git switch") || hasWarning(view.Warnings, "rama protegida") {
		t.Fatalf("default flow=off must not warn on Start: %v", view.Warnings)
	}

	writeIn(t, env.root, "save.go", "package save // dirty\n")
	editDoc(t, env, view, append(commonFill, "## Checklist\n", "## Checklist\n- [ ] 1. Cambiar guardado → git grep -q dirty -- save.go\n")...)
	view, _, err = env.uc.Verify(ctx, usecases.HCDVerifyInput{Tasks: []string{"1"}, Command: "git grep -q dirty -- save.go"})
	if err != nil {
		t.Fatal(err)
	}
	if hasWarning(view.Warnings, "git switch") || hasWarning(view.Warnings, "git stash") {
		t.Fatalf("default flow=off must not warn on Verify: %v", view.Warnings)
	}
	if view.Git == nil || !view.Git.Dirty {
		t.Fatalf("expected passive Git.Dirty=true, got %+v", view.Git)
	}

	writeFusion(t, env, view, "omitida: Vía rápida sin señales.")
	view, err = env.uc.Close(ctx, usecases.HCDCloseInput{Quote: "apruebo", Client: "pi"})
	if err != nil {
		t.Fatal(err)
	}
	if hasWarning(view.Warnings, "git commit") || hasWarning(view.Warnings, "git push") || hasWarning(view.Warnings, "git add") {
		t.Fatalf("default flow=off must not emit git commit/push advice on Close: %v", view.Warnings)
	}
}

func TestHCD107GitPolicy_BatchDelegatesCloseToRelease(t *testing.T) {
	env, ctx := newHCDEnv(t), context.Background()
	env.uc.ConfigureGitFlow(domain.HCDGitFlowBatch)
	gitIn(t, env.root, "checkout", "-qB", "main")

	view, err := env.uc.Start(ctx, usecases.HCDStartInput{Kind: "feature", Lane: "fast", Title: "Modo lote", Why: "w", Intent: "i"})
	if err != nil {
		t.Fatal(err)
	}
	if hasWarning(view.Warnings, "git switch") {
		t.Fatalf("batch mode must not warn about branch on Start: %v", view.Warnings)
	}
	writeIn(t, env.root, "save.go", "package save // batch\n")
	editDoc(t, env, view, append(commonFill, "## Checklist\n", "## Checklist\n- [ ] 1. Cambiar guardado → git grep -q batch -- save.go\n")...)
	if view, _, err = env.uc.Verify(ctx, usecases.HCDVerifyInput{Tasks: []string{"1"}, Command: "git grep -q batch -- save.go"}); err != nil {
		t.Fatal(err)
	}
	writeFusion(t, env, view, "omitida: Vía rápida sin señales.")
	view, err = env.uc.Close(ctx, usecases.HCDCloseInput{Quote: "apruebo", Client: "pi"})
	if err != nil {
		t.Fatal(err)
	}
	if hasWarning(view.Warnings, "git commit") || hasWarning(view.Warnings, "git switch") || hasWarning(view.Warnings, "git add") {
		t.Fatalf("batch mode must not emit git commands on Close: %v", view.Warnings)
	}
	if !hasWarning(view.Warnings, "gitlab-release") {
		t.Fatalf("batch mode should mention gitlab-release on Close: %v", view.Warnings)
	}
}

func TestHCD107GitPolicy_PerUnitWarnsOnceOnStartNotShowOrVerify(t *testing.T) {
	env, ctx := newHCDEnv(t), context.Background()
	env.uc.ConfigureGitFlow(domain.HCDGitFlowPerUnit)
	gitIn(t, env.root, "checkout", "-qB", "main")

	view, err := env.uc.Start(ctx, usecases.HCDStartInput{Kind: "fix", Lane: "fast", Title: "Modo por unidad", Why: "w", Intent: "i"})
	if err != nil {
		t.Fatal(err)
	}
	if !hasWarning(view.Warnings, "git switch -c 'bugfix/HCD-001-modo-por-unidad'") {
		t.Fatalf("per-unit Start on main must suggest branch once: %v", view.Warnings)
	}

	writeIn(t, env.root, "save.go", "package save // wip\n")
	shown, err := env.uc.Show(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if hasWarning(shown.Warnings, "git switch") || hasWarning(shown.Warnings, "git stash") {
		t.Fatalf("Show must not repeat branch warning even in per-unit: %v", shown.Warnings)
	}
}

func TestHCD107GitPolicy_NoGitInOffModeIsInformational(t *testing.T) {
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
	uc := usecases.NewHCD(persistence.NewHCDStore(db, "p"), hcdfiles.Workspace{Root: root}, &hcdTickClock{t: time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)}, func() string { n++; return fmt.Sprintf("id-%d", n) }, string(tpl))
	view, err := uc.Start(context.Background(), usecases.HCDStartInput{Kind: "feature", Lane: "fast", Title: "Sin repo", Why: "w", Intent: "i"})
	if err != nil {
		t.Fatal(err)
	}
	if hasWarning(view.Warnings, "git init") {
		t.Fatalf("off mode without git must not propose git init: %v", view.Warnings)
	}
	if !hasWarning(view.Warnings, "no usa git") {
		t.Fatalf("without git should still report informational fingerprint limit: %v", view.Warnings)
	}
}
