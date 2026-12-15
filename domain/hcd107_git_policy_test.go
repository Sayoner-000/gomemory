package domain

import (
	"strings"
	"testing"
)

func TestHCD107GitPolicy_NoStashOrAddAll(t *testing.T) {
	u := Unit{ID: "HCD-107", Slug: "s", Kind: KindEvolution, Title: "Politica git"}
	bw := BranchWarning(u, GitState{Repo: true, Branch: "main", Dirty: true}, nil)
	if strings.Contains(bw, "git stash") {
		t.Fatalf("BranchWarning must not suggest git stash: %s", bw)
	}
	ca := CloseCommitAdvice(u, GitState{Repo: true, Branch: "feature/x"}, nil)
	if strings.Contains(ca, "git add -A") {
		t.Fatalf("CloseCommitAdvice must not suggest git add -A: %s", ca)
	}
	if !strings.Contains(ca, "git commit -m ") {
		t.Fatalf("CloseCommitAdvice should still suggest git commit: %s", ca)
	}
	if strings.Contains(HCDNoGitInfo, "git init") {
		t.Fatalf("HCDNoGitInfo must be purely informational, without git init: %s", HCDNoGitInfo)
	}
}
