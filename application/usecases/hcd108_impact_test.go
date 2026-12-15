package usecases_test

import (
	"context"
	"testing"

	"mem/application/usecases"
	"mem/domain"
)

type stubImpactAnalyzer struct {
	affected domain.CodeAffectedResult
	symbol   domain.CodeImpactResult
	cycles   domain.CodeCyclesResult
}

func (s stubImpactAnalyzer) AffectedTests(context.Context, []string, int) (domain.CodeAffectedResult, error) {
	return s.affected, nil
}
func (s stubImpactAnalyzer) SymbolImpact(context.Context, string, string, int) (domain.CodeImpactResult, error) {
	return s.symbol, nil
}
func (s stubImpactAnalyzer) Cycles(context.Context) (domain.CodeCyclesResult, error) {
	return s.cycles, nil
}

func TestHCD108ImpactAndAnalyze_WithCyclesEmitsMediumFinding(t *testing.T) {
	env := newHCDEnv(t)
	ctx := context.Background()
	view, err := env.uc.Start(ctx, usecases.HCDStartInput{
		Kind: string(domain.KindEvolution), Lane: string(domain.LaneFast),
		Title: "Impacto HCD-108", Why: "Medir impacto real",
	})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	env.uc.ConfigureImpactAnalyzer(stubImpactAnalyzer{
		affected: domain.CodeAffectedResult{
			Source:             domain.CodeImpactSourceCodeGraph,
			Coverage:           domain.CodeImpactCoverageComplete,
			ChangedFiles:       []string{"domain/hcd_branch.go"},
			AffectedTests:      []string{"domain/hcd_branch_test.go"},
			TotalAffectedTests: 1,
		},
		symbol: domain.CodeImpactResult{
			Source:        domain.CodeImpactSourceCodeGraph,
			Coverage:      domain.CodeImpactCoverageComplete,
			Symbol:        "HCDGitFlow",
			Depth:         1,
			NodeCount:     2,
			Affected:      []domain.CodeAffectedSymbol{{Name: "ParseHCDGitFlow", Kind: "function", FilePath: "domain/hcd_branch.go", StartLine: 28}},
			TotalAffected: 1,
		},
		cycles: domain.CodeCyclesResult{
			Source:   domain.CodeImpactSourceCodeGraph,
			Coverage: domain.CodeImpactCoverageComplete,
			Count:    1,
			Cycles:   [][]string{{"a/a.go", "b/b.go", "a/a.go"}},
		},
	})

	_, rep, err := env.uc.Impact(ctx, usecases.HCDImpactInput{
		ID:            view.Unit.ID,
		Files:         []string{"domain/hcd_branch.go"},
		Symbol:        "HCDGitFlow",
		Depth:         1,
		IncludeCycles: true,
	})
	if err != nil {
		t.Fatalf("Impact: %v", err)
	}
	if rep.Source != domain.CodeImpactSourceCodeGraph || len(rep.SuggestedCommands) != 1 || rep.SuggestedCommands[0] != "go test ./domain" {
		t.Fatalf("reporte inesperado: %+v", rep)
	}
	if rep.SymbolImpact == nil || rep.SymbolImpact.Symbol != "HCDGitFlow" {
		t.Fatalf("symbol impact ausente: %+v", rep.SymbolImpact)
	}

	anView, findings, err := env.uc.Analyze(ctx, view.Unit.ID)
	if err != nil {
		t.Fatalf("Analyze: %v", err)
	}
	if anView.Impact == nil || anView.Impact.Cycles == nil || anView.Impact.Cycles.Count != 1 {
		t.Fatalf("esperaba data.impact con 1 ciclo, obtuve %+v", anView.Impact)
	}
	foundCycle := false
	for _, f := range findings {
		if f.Code == "IMPORT-CYCLES" {
			foundCycle = true
			if f.Severity != domain.SeverityMedium {
				t.Fatalf("IMPORT-CYCLES debe ser MEDIUM (informativo), fue %s", f.Severity)
			}
		}
	}
	if !foundCycle {
		t.Fatalf("esperaba hallazgo IMPORT-CYCLES en findings, obtuve %+v", findings)
	}
}
