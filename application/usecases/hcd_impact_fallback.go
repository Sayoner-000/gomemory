package usecases

import (
	"context"
	"fmt"
	"path"
	"strings"

	"mem/application/ports"
	"mem/domain"
)

const goFallbackWarning = "cobertura parcial (solo grafo Go interno; instala o indexa codegraph para impacto multi-lenguaje y ciclos)"

// GoGraphImpactAnalyzer implementa un respaldo de solo lectura sobre el grafo
// Go propio de gomemory cuando codegraph no está disponible (HCD-108).
type GoGraphImpactAnalyzer struct {
	repo    ports.CodeGraphRepository
	project string
}

func NewGoGraphImpactAnalyzer(repo ports.CodeGraphRepository, project string) *GoGraphImpactAnalyzer {
	return &GoGraphImpactAnalyzer{repo: repo, project: project}
}

func (g *GoGraphImpactAnalyzer) AffectedTests(_ context.Context, files []string, _ int) (domain.CodeAffectedResult, error) {
	cleanFiles, _, _ := domain.CapImpactList(files, 0)
	if g == nil || g.repo == nil {
		return domain.CodeAffectedResult{
			Source:       domain.CodeImpactSourceNone,
			Coverage:     domain.CodeImpactCoverageUnavailable,
			ChangedFiles: cleanFiles,
			Warning:      "sin analizador de impacto disponible",
		}, nil
	}
	hashes, err := g.repo.FileHashes(g.project)
	if err != nil || len(hashes) == 0 {
		return domain.CodeAffectedResult{
			Source:       domain.CodeImpactSourceNone,
			Coverage:     domain.CodeImpactCoverageUnavailable,
			ChangedFiles: cleanFiles,
			Warning:      "grafo de código no indexado",
		}, nil
	}
	dirs := map[string]struct{}{}
	for _, f := range cleanFiles {
		dirs[path.Dir(path.Clean(strings.ReplaceAll(f, `\`, "/")))] = struct{}{}
	}
	var rawTests []string
	for indexed := range hashes {
		p := path.Clean(strings.ReplaceAll(indexed, `\`, "/"))
		if !strings.HasSuffix(path.Base(p), "_test.go") {
			continue
		}
		if _, ok := dirs[path.Dir(p)]; ok {
			rawTests = append(rawTests, p)
		}
	}
	tests, total, truncated := domain.CapImpactList(rawTests, domain.MaxImpactItems)
	return domain.CodeAffectedResult{
		Source:             domain.CodeImpactSourceGoGraph,
		Coverage:           domain.CodeImpactCoveragePartial,
		ChangedFiles:       cleanFiles,
		AffectedTests:      tests,
		TotalAffectedTests: total,
		Truncated:          truncated,
		Warning:            goFallbackWarning,
	}, nil
}

func (g *GoGraphImpactAnalyzer) SymbolImpact(_ context.Context, symbol, file string, depth int) (domain.CodeImpactResult, error) {
	symbol = strings.TrimSpace(symbol)
	if symbol == "" {
		return domain.CodeImpactResult{}, fmt.Errorf("%w: symbol requerido", domain.ErrValidation)
	}
	if depth <= 0 {
		depth = 2
	}
	if depth > 5 {
		depth = 5
	}
	if g == nil || g.repo == nil {
		return domain.CodeImpactResult{
			Source:   domain.CodeImpactSourceNone,
			Coverage: domain.CodeImpactCoverageUnavailable,
			Symbol:   symbol,
			Depth:    depth,
			Warning:  "sin analizador de impacto disponible",
		}, nil
	}
	nodes, err := g.repo.NodesByName(g.project, symbol)
	if err != nil {
		return domain.CodeImpactResult{}, err
	}
	if len(nodes) == 0 {
		return domain.CodeImpactResult{
			Source:   domain.CodeImpactSourceGoGraph,
			Coverage: domain.CodeImpactCoveragePartial,
			Symbol:   symbol,
			Depth:    depth,
			Warning:  goFallbackWarning,
		}, nil
	}
	if f := strings.TrimSpace(file); f != "" {
		var filtered []domain.CodeNode
		for _, n := range nodes {
			if n.File == f || strings.HasSuffix(n.File, "/"+f) {
				filtered = append(filtered, n)
			}
		}
		if len(filtered) > 0 {
			nodes = filtered
		}
	}
	seen := map[int64]bool{}
	var all []domain.CodeAffectedSymbol
	for _, n := range nodes {
		nbrs, _, err := g.repo.Neighbors(g.project, n.ID, "", "in", depth)
		if err != nil {
			continue
		}
		if len(nbrs) == 0 {
			nbrs = []domain.CodeNode{n}
		}
		for _, nb := range nbrs {
			if seen[nb.ID] {
				continue
			}
			seen[nb.ID] = true
			all = append(all, domain.CodeAffectedSymbol{
				Name:      nb.Name,
				Kind:      string(nb.Kind),
				FilePath:  nb.File,
				StartLine: nb.StartLine,
			})
		}
	}
	total := len(all)
	truncated := false
	if len(all) > domain.MaxImpactItems {
		all = all[:domain.MaxImpactItems]
		truncated = true
	}
	return domain.CodeImpactResult{
		Source:        domain.CodeImpactSourceGoGraph,
		Coverage:      domain.CodeImpactCoveragePartial,
		Symbol:        symbol,
		Depth:         depth,
		Ambiguous:     len(nodes) > 1,
		NodeCount:     total,
		Affected:      all,
		TotalAffected: total,
		Truncated:     truncated,
		Warning:       goFallbackWarning,
	}, nil
}

func (g *GoGraphImpactAnalyzer) Cycles(_ context.Context) (domain.CodeCyclesResult, error) {
	return domain.CodeCyclesResult{
		Source:   domain.CodeImpactSourceGoGraph,
		Coverage: domain.CodeImpactCoverageUnavailable,
		Warning:  "detección de ciclos de importación requiere codegraph",
	}, nil
}

// CompositeImpactAnalyzer consulta el analizador principal (codegraph) y cae al
// respaldo Go interno si el principal no está configurado o falla.
type CompositeImpactAnalyzer struct {
	primary  ports.CodeImpactAnalyzer
	fallback ports.CodeImpactAnalyzer
}

func NewCompositeImpactAnalyzer(primary, fallback ports.CodeImpactAnalyzer) *CompositeImpactAnalyzer {
	return &CompositeImpactAnalyzer{primary: primary, fallback: fallback}
}

func (c *CompositeImpactAnalyzer) AffectedTests(ctx context.Context, files []string, depth int) (domain.CodeAffectedResult, error) {
	if c.primary != nil {
		if res, err := c.primary.AffectedTests(ctx, files, depth); err == nil {
			return res, nil
		}
	}
	if c.fallback != nil {
		return c.fallback.AffectedTests(ctx, files, depth)
	}
	return domain.CodeAffectedResult{
		Source:   domain.CodeImpactSourceNone,
		Coverage: domain.CodeImpactCoverageUnavailable,
	}, nil
}

func (c *CompositeImpactAnalyzer) SymbolImpact(ctx context.Context, symbol, file string, depth int) (domain.CodeImpactResult, error) {
	if c.primary != nil {
		if res, err := c.primary.SymbolImpact(ctx, symbol, file, depth); err == nil {
			return res, nil
		}
	}
	if c.fallback != nil {
		return c.fallback.SymbolImpact(ctx, symbol, file, depth)
	}
	return domain.CodeImpactResult{
		Source:   domain.CodeImpactSourceNone,
		Coverage: domain.CodeImpactCoverageUnavailable,
		Symbol:   symbol,
		Depth:    depth,
	}, nil
}

func (c *CompositeImpactAnalyzer) Cycles(ctx context.Context) (domain.CodeCyclesResult, error) {
	if c.primary != nil {
		if res, err := c.primary.Cycles(ctx); err == nil {
			return res, nil
		}
	}
	if c.fallback != nil {
		return c.fallback.Cycles(ctx)
	}
	return domain.CodeCyclesResult{
		Source:   domain.CodeImpactSourceNone,
		Coverage: domain.CodeImpactCoverageUnavailable,
	}, nil
}
