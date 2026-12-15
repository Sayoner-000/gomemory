package codegraphcli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"mem/application/ports"
	"mem/domain"
)

var _ ports.CodeImpactAnalyzer = (*Provider)(nil)

const (
	defaultAffectedDepth = 1
	defaultImpactDepth   = 2
	maxImpactDepth       = 5
)

type cgAffectedResponse struct {
	ChangedFiles             []string `json:"changedFiles"`
	AffectedTests            []string `json:"affectedTests"`
	TotalDependentsTraversed int      `json:"totalDependentsTraversed"`
}

type cgImpactResponse struct {
	Symbol    string `json:"symbol"`
	Depth     int    `json:"depth"`
	Ambiguous bool   `json:"ambiguous"`
	NodeCount int    `json:"nodeCount"`
	EdgeCount int    `json:"edgeCount"`
	Affected  []struct {
		Name      string `json:"name"`
		Kind      string `json:"kind"`
		FilePath  string `json:"filePath"`
		StartLine int    `json:"startLine"`
	} `json:"affected"`
}

type cgCyclesResponse struct {
	Count  int        `json:"count"`
	Cycles [][]string `json:"cycles"`
}

func clampDepth(depth, def int) int {
	if depth <= 0 {
		return def
	}
	if depth > maxImpactDepth {
		return maxImpactDepth
	}
	return depth
}

func (p *Provider) AffectedTests(ctx context.Context, files []string, depth int) (domain.CodeAffectedResult, error) {
	cleanFiles, _, _ := domain.CapImpactList(files, 0)
	if len(cleanFiles) == 0 {
		return domain.CodeAffectedResult{
			Source:   domain.CodeImpactSourceCodeGraph,
			Coverage: domain.CodeImpactCoverageComplete,
		}, nil
	}
	stale, warning, err := p.ensureRelationsReady(ctx)
	if err != nil {
		return domain.CodeAffectedResult{}, err
	}
	d := clampDepth(depth, defaultAffectedDepth)
	args := make([]string, 0, 5+len(cleanFiles))
	args = append(args, "--json", "-d", strconv.Itoa(d), "-p", p.root)
	args = append(args, cleanFiles...)
	out, err := p.runAllowed(ctx, "affected", args...)
	if err != nil {
		return domain.CodeAffectedResult{}, err
	}
	var raw cgAffectedResponse
	if err := json.Unmarshal(out, &raw); err != nil {
		return domain.CodeAffectedResult{}, fmt.Errorf("codegraph affected json: %w", err)
	}
	tests, total, truncated := domain.CapImpactList(raw.AffectedTests, domain.MaxImpactItems)
	changed, _, _ := domain.CapImpactList(raw.ChangedFiles, 0)
	if len(changed) == 0 {
		changed = cleanFiles
	}
	return domain.CodeAffectedResult{
		Source:                   domain.CodeImpactSourceCodeGraph,
		Coverage:                 domain.CodeImpactCoverageComplete,
		ChangedFiles:             changed,
		AffectedTests:            tests,
		TotalAffectedTests:       total,
		TotalDependentsTraversed: raw.TotalDependentsTraversed,
		Truncated:                truncated,
		Stale:                    stale,
		Warning:                  warning,
	}, nil
}

func (p *Provider) SymbolImpact(ctx context.Context, symbol, file string, depth int) (domain.CodeImpactResult, error) {
	symbol = strings.TrimSpace(symbol)
	if symbol == "" {
		return domain.CodeImpactResult{}, fmt.Errorf("%w: symbol requerido", domain.ErrValidation)
	}
	stale, warning, err := p.ensureRelationsReady(ctx)
	if err != nil {
		return domain.CodeImpactResult{}, err
	}
	d := clampDepth(depth, defaultImpactDepth)
	args := []string{"--json", "-p", p.root, "-d", strconv.Itoa(d)}
	if f := strings.TrimSpace(file); f != "" {
		args = append(args, "-f", f)
	}
	args = append(args, symbol)
	out, err := p.runAllowed(ctx, "impact", args...)
	if err != nil {
		return domain.CodeImpactResult{}, err
	}
	var raw cgImpactResponse
	if err := json.Unmarshal(out, &raw); err != nil {
		return domain.CodeImpactResult{}, fmt.Errorf("codegraph impact json: %w", err)
	}
	total := len(raw.Affected)
	limit := total
	truncated := false
	if limit > domain.MaxImpactItems {
		limit = domain.MaxImpactItems
		truncated = true
	}
	affected := make([]domain.CodeAffectedSymbol, 0, limit)
	for i := 0; i < limit; i++ {
		a := raw.Affected[i]
		affected = append(affected, domain.CodeAffectedSymbol{
			Name:      a.Name,
			Kind:      a.Kind,
			FilePath:  a.FilePath,
			StartLine: a.StartLine,
		})
	}
	if raw.Symbol != "" {
		symbol = raw.Symbol
	}
	if raw.Depth > 0 {
		d = raw.Depth
	}
	return domain.CodeImpactResult{
		Source:        domain.CodeImpactSourceCodeGraph,
		Coverage:      domain.CodeImpactCoverageComplete,
		Symbol:        symbol,
		Depth:         d,
		Ambiguous:     raw.Ambiguous,
		NodeCount:     raw.NodeCount,
		EdgeCount:     raw.EdgeCount,
		Affected:      affected,
		TotalAffected: total,
		Truncated:     truncated,
		Stale:         stale,
		Warning:       warning,
	}, nil
}

// Cycles ejecuta `codegraph cycles --json <root>` (ruta posicional, sin -p).
// El binario sale con código 1 cuando encuentra ciclos y escribe el JSON válido
// por stdout, por lo que se acepta código 1 si la salida es JSON válido.
func (p *Provider) Cycles(ctx context.Context) (domain.CodeCyclesResult, error) {
	stale, warning, err := p.ensureRelationsReady(ctx)
	if err != nil {
		return domain.CodeCyclesResult{}, err
	}
	out, err := p.runAllowedAllowExit1(ctx, "cycles", "--json", p.root)
	if err != nil {
		return domain.CodeCyclesResult{}, err
	}
	var raw cgCyclesResponse
	if err := json.Unmarshal(out, &raw); err != nil {
		return domain.CodeCyclesResult{}, fmt.Errorf("codegraph cycles json: %w", err)
	}
	count := raw.Count
	if count == 0 && len(raw.Cycles) > 0 {
		count = len(raw.Cycles)
	}
	return domain.CodeCyclesResult{
		Source:   domain.CodeImpactSourceCodeGraph,
		Coverage: domain.CodeImpactCoverageComplete,
		Count:    count,
		Cycles:   raw.Cycles,
		Stale:    stale,
		Warning:  warning,
	}, nil
}

func (p *Provider) runAllowedAllowExit1(ctx context.Context, subcmd string, args ...string) ([]byte, error) {
	if !allowedQuerySubcommands[subcmd] {
		return nil, fmt.Errorf("subcomando de codegraph no permitido: %q", subcmd)
	}
	if p.binPath == "" {
		return nil, ports.ErrRelationsUnavailable
	}
	cctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	fullArgs := append([]string{subcmd}, args...)
	cmd := exec.CommandContext(cctx, p.binPath, fullArgs...)
	cmd.WaitDelay = 200 * time.Millisecond
	out, err := cmd.Output()
	if err != nil {
		if errors.Is(cctx.Err(), context.DeadlineExceeded) {
			return nil, fmt.Errorf("codegraph %s: plazo de %s vencido: %w", subcmd, queryTimeout, cctx.Err())
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 && len(strings.TrimSpace(string(out))) > 0 {
			return out, nil
		}
		return nil, fmt.Errorf("codegraph %s: %w", subcmd, err)
	}
	return out, nil
}
