package domain

import (
	"reflect"
	"testing"
)

func TestHCD108SuggestTestCommands_GoPackages(t *testing.T) {
	got := SuggestTestCommands([]string{
		"application/usecases/hcd_test.go",
		"domain/hcd_branch_test.go",
		"domain/hcd107_git_policy_test.go",
		"adapters/secondary/persistence/hcd_test.go",
	})
	want := []string{"go test ./adapters/secondary/persistence ./application/usecases ./domain"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestHCD108SuggestTestCommands_RootAndPython(t *testing.T) {
	got := SuggestTestCommands([]string{
		"main_test.go",
		"scripts/test_sync.py",
		"scripts/helper_test.py",
	})
	want := []string{
		"go test .",
		"pytest scripts/helper_test.py scripts/test_sync.py",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestHCD108SuggestTestCommands_Empty(t *testing.T) {
	if got := SuggestTestCommands(nil); len(got) != 0 {
		t.Fatalf("expected empty commands, got %v", got)
	}
}

func TestHCD108CapImpactList_DedupSortAndCap(t *testing.T) {
	items, total, truncated := CapImpactList([]string{"b.go", "a.go", "b.go", "c.go"}, 2)
	if total != 3 || !truncated {
		t.Fatalf("total=%d truncated=%v, want 3 true", total, truncated)
	}
	want := []string{"a.go", "b.go"}
	if !reflect.DeepEqual(items, want) {
		t.Fatalf("got %v, want %v", items, want)
	}
}
