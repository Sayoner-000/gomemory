package hcd

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"mem/domain"
)

type cliStubImpact struct{}

func (cliStubImpact) AffectedTests(context.Context, []string, int) (domain.CodeAffectedResult, error) {
	return domain.CodeAffectedResult{
		Source:             domain.CodeImpactSourceCodeGraph,
		Coverage:           domain.CodeImpactCoverageComplete,
		ChangedFiles:       []string{"domain/hcd_branch.go"},
		AffectedTests:      []string{"domain/hcd_branch_test.go"},
		TotalAffectedTests: 1,
	}, nil
}

func (cliStubImpact) SymbolImpact(context.Context, string, string, int) (domain.CodeImpactResult, error) {
	return domain.CodeImpactResult{
		Source:        domain.CodeImpactSourceCodeGraph,
		Coverage:      domain.CodeImpactCoverageComplete,
		Symbol:        "HCDGitFlow",
		Depth:         1,
		NodeCount:     2,
		Affected:      []domain.CodeAffectedSymbol{{Name: "ParseHCDGitFlow", Kind: "function", FilePath: "domain/hcd_branch.go", StartLine: 28}},
		TotalAffected: 1,
	}, nil
}

func (cliStubImpact) Cycles(context.Context) (domain.CodeCyclesResult, error) {
	return domain.CodeCyclesResult{
		Source:   domain.CodeImpactSourceCodeGraph,
		Coverage: domain.CodeImpactCoverageComplete,
		Count:    1,
		Cycles:   [][]string{{"a.go", "b.go", "a.go"}},
	}, nil
}

func TestHCD108CLI_ImpactAndAnalyzeJSON(t *testing.T) {
	deps, _ := newDeps(t)
	deps.HCD.ConfigureImpactAnalyzer(cliStubImpact{})

	var out, errOut bytes.Buffer
	code := run(deps, []string{"start", "--kind", "evolution", "--lane", "fast", "--title", "CLI Impact", "--why", "test", "--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("start code=%d err=%s out=%s", code, errOut.String(), out.String())
	}

	out.Reset()
	errOut.Reset()
	code = run(deps, []string{"impact", "--files", "domain/hcd_branch.go", "--symbol", "HCDGitFlow", "--depth", "1", "--cycles", "--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("impact code=%d err=%s out=%s", code, errOut.String(), out.String())
	}
	var resp Response
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal impact: %v\n%s", err, out.String())
	}
	if !resp.OK {
		t.Fatalf("impact not ok: %+v", resp)
	}
	rawImpact, ok := resp.Data["impact"].(map[string]any)
	if !ok {
		t.Fatalf("expected data.impact map, got %#v", resp.Data["impact"])
	}
	if rawImpact["source"] != "codegraph" || rawImpact["coverage"] != "complete" {
		t.Fatalf("unexpected impact meta: %#v", rawImpact)
	}

	// Text mode should also render concisely without error.
	out.Reset()
	errOut.Reset()
	code = run(deps, []string{"impact", "--files", "domain/hcd_branch.go"}, &out, &errOut)
	if code != 0 || !strings.Contains(out.String(), "go test ./domain") {
		t.Fatalf("expected suggested command in text output, code=%d out=%q err=%q", code, out.String(), errOut.String())
	}

	// Analyze should expose data.impact and MEDIUM IMPORT-CYCLES.
	out.Reset()
	errOut.Reset()
	code = run(deps, []string{"analyze", "--json"}, &out, &errOut)
	if code != 0 {
		t.Fatalf("analyze code=%d err=%s out=%s", code, errOut.String(), out.String())
	}
	resp = Response{}
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal analyze: %v", err)
	}
	if _, ok := resp.Data["impact"]; !ok {
		t.Fatalf("expected data.impact in analyze response: %+v", resp.Data)
	}
	found := false
	for _, f := range resp.Findings {
		if f.Code == "IMPORT-CYCLES" && f.Severity == string(domain.SeverityMedium) {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected MEDIUM IMPORT-CYCLES finding, got %+v", resp.Findings)
	}
}
