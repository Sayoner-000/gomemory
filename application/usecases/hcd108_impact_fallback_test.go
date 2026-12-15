package usecases

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"mem/application/ports"
	"mem/domain"
)

type fakeGoGraphRepo struct {
	ports.CodeGraphRepository
	hashes    map[string]string
	nodes     map[string][]domain.CodeNode
	neighbors map[int64][]domain.CodeNode
}

func (f fakeGoGraphRepo) FileHashes(string) (map[string]string, error) { return f.hashes, nil }
func (f fakeGoGraphRepo) NodesByName(_ string, name string) ([]domain.CodeNode, error) {
	return f.nodes[name], nil
}
func (f fakeGoGraphRepo) Neighbors(_ string, nodeID int64, _ domain.CodeEdgeKind, _ string, _ int) ([]domain.CodeNode, []domain.CodeEdge, error) {
	return f.neighbors[nodeID], nil, nil
}

type failingImpactAnalyzer struct{ err error }

func (f failingImpactAnalyzer) AffectedTests(context.Context, []string, int) (domain.CodeAffectedResult, error) {
	return domain.CodeAffectedResult{}, f.err
}
func (f failingImpactAnalyzer) SymbolImpact(context.Context, string, string, int) (domain.CodeImpactResult, error) {
	return domain.CodeImpactResult{}, f.err
}
func (f failingImpactAnalyzer) Cycles(context.Context) (domain.CodeCyclesResult, error) {
	return domain.CodeCyclesResult{}, f.err
}

func TestHCD108Fallback_GoGraphPartialCoverage(t *testing.T) {
	repo := fakeGoGraphRepo{
		hashes: map[string]string{
			"domain/hcd_branch.go":             "h1",
			"domain/hcd_branch_test.go":        "h2",
			"domain/hcd107_git_policy_test.go": "h3",
			"other/other_test.go":              "h4",
		},
		nodes: map[string][]domain.CodeNode{
			"ParseHCDGitFlow": {{ID: 1, Name: "ParseHCDGitFlow", Kind: domain.NodeFunction, File: "domain/hcd_branch.go", StartLine: 28}},
		},
		neighbors: map[int64][]domain.CodeNode{
			1: {
				{ID: 1, Name: "ParseHCDGitFlow", Kind: domain.NodeFunction, File: "domain/hcd_branch.go", StartLine: 28},
				{ID: 2, Name: "applyHCDGitFlow", Kind: domain.NodeFunction, File: "adapters/primary/cli/cmd_settings.go", StartLine: 90},
			},
		},
	}

	analyzer := NewCompositeImpactAnalyzer(
		failingImpactAnalyzer{err: errors.New("codegraph no instalado")},
		NewGoGraphImpactAnalyzer(repo, "proj"),
	)

	aff, err := analyzer.AffectedTests(context.Background(), []string{"domain/hcd_branch.go"}, 1)
	if err != nil {
		t.Fatalf("AffectedTests fallback: %v", err)
	}
	if aff.Source != domain.CodeImpactSourceGoGraph || aff.Coverage != domain.CodeImpactCoveragePartial {
		t.Fatalf("esperado go-graph/partial, obtuve %+v", aff)
	}
	wantTests := []string{"domain/hcd107_git_policy_test.go", "domain/hcd_branch_test.go"}
	if !reflect.DeepEqual(aff.AffectedTests, wantTests) {
		t.Fatalf("AffectedTests=%v, want %v", aff.AffectedTests, wantTests)
	}

	imp, err := analyzer.SymbolImpact(context.Background(), "ParseHCDGitFlow", "", 2)
	if err != nil {
		t.Fatalf("SymbolImpact fallback: %v", err)
	}
	if imp.Source != domain.CodeImpactSourceGoGraph || imp.Coverage != domain.CodeImpactCoveragePartial {
		t.Fatalf("esperado go-graph/partial, obtuve %+v", imp)
	}
	if len(imp.Affected) != 2 {
		t.Fatalf("Affected=%+v, want 2", imp.Affected)
	}

	cyc, err := analyzer.Cycles(context.Background())
	if err != nil {
		t.Fatalf("Cycles fallback: %v", err)
	}
	if cyc.Coverage != domain.CodeImpactCoverageUnavailable {
		t.Fatalf("Cycles en fallback Go debe declarar unavailable, obtuve %+v", cyc)
	}
}

func TestHCD108Fallback_EmptyRepoDegradesToNoneUnavailable(t *testing.T) {
	analyzer := NewGoGraphImpactAnalyzer(fakeGoGraphRepo{}, "proj")
	aff, err := analyzer.AffectedTests(context.Background(), []string{"domain/a.go"}, 1)
	if err != nil {
		t.Fatalf("AffectedTests: %v", err)
	}
	if aff.Source != domain.CodeImpactSourceNone || aff.Coverage != domain.CodeImpactCoverageUnavailable {
		t.Fatalf("esperado none/unavailable, obtuve %+v", aff)
	}
}
