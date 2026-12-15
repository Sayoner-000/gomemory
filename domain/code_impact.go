package domain

import (
	"path"
	"sort"
	"strings"
)

// CodeImpactSource identifica qué motor produjo el análisis de impacto (HCD-108).
type CodeImpactSource string

const (
	CodeImpactSourceCodeGraph CodeImpactSource = "codegraph"
	CodeImpactSourceGoGraph   CodeImpactSource = "go-graph"
	CodeImpactSourceNone      CodeImpactSource = "none"
)

// CodeImpactCoverage declara el nivel de cobertura del análisis sin inventar
// certeza cuando el índice falta o es solo parcial (Go interno).
type CodeImpactCoverage string

const (
	CodeImpactCoverageComplete    CodeImpactCoverage = "complete"
	CodeImpactCoveragePartial     CodeImpactCoverage = "partial"
	CodeImpactCoverageUnavailable CodeImpactCoverage = "unavailable"
)

const (
	// MaxImpactItems acota el tamaño de listas de tests o símbolos devueltos para
	// mantener compacta la respuesta de CLI/JSON.
	MaxImpactItems = 50
	// maxSuggestedGoPackages evita sugerir líneas de `go test` gigantes.
	maxSuggestedGoPackages = 12
	// maxSuggestedPyFiles acota la lista de archivos sugeridos para pytest.
	maxSuggestedPyFiles = 12
)

// CodeAffectedSymbol describe un símbolo afectado por cambiar otro símbolo.
type CodeAffectedSymbol struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	FilePath  string `json:"file_path"`
	StartLine int    `json:"start_line,omitempty"`
}

// CodeAffectedResult agrupa los archivos de prueba afectados por cambios en fuente.
type CodeAffectedResult struct {
	Source                   CodeImpactSource   `json:"source"`
	Coverage                 CodeImpactCoverage `json:"coverage"`
	ChangedFiles             []string           `json:"changed_files,omitempty"`
	AffectedTests            []string           `json:"affected_tests,omitempty"`
	TotalAffectedTests       int                `json:"total_affected_tests,omitempty"`
	TotalDependentsTraversed int                `json:"total_dependents_traversed,omitempty"`
	Truncated                bool               `json:"truncated,omitempty"`
	Stale                    bool               `json:"stale,omitempty"`
	Warning                  string             `json:"warning,omitempty"`
}

// CodeImpactResult describe el radio de impacto de un símbolo concreto.
type CodeImpactResult struct {
	Source        CodeImpactSource     `json:"source"`
	Coverage      CodeImpactCoverage   `json:"coverage"`
	Symbol        string               `json:"symbol"`
	Depth         int                  `json:"depth"`
	Ambiguous     bool                 `json:"ambiguous,omitempty"`
	NodeCount     int                  `json:"node_count,omitempty"`
	EdgeCount     int                  `json:"edge_count,omitempty"`
	Affected      []CodeAffectedSymbol `json:"affected,omitempty"`
	TotalAffected int                  `json:"total_affected,omitempty"`
	Truncated     bool                 `json:"truncated,omitempty"`
	Stale         bool                 `json:"stale,omitempty"`
	Warning       string               `json:"warning,omitempty"`
}

// CodeCyclesResult lista ciclos de importación entre archivos.
type CodeCyclesResult struct {
	Source   CodeImpactSource   `json:"source"`
	Coverage CodeImpactCoverage `json:"coverage"`
	Count    int                `json:"count"`
	Cycles   [][]string         `json:"cycles,omitempty"`
	Stale    bool               `json:"stale,omitempty"`
	Warning  string             `json:"warning,omitempty"`
}

// HCDImpactReport consolida la medición de impacto para `mem hcd impact` y
// `data.impact` de `mem hcd analyze`.
type HCDImpactReport struct {
	Source                 CodeImpactSource   `json:"source"`
	Coverage               CodeImpactCoverage `json:"coverage"`
	ChangedFiles           []string           `json:"changed_files,omitempty"`
	AffectedTests          []string           `json:"affected_tests,omitempty"`
	TotalAffectedTests     int                `json:"total_affected_tests,omitempty"`
	AffectedTestsTruncated bool               `json:"affected_tests_truncated,omitempty"`
	SuggestedCommands      []string           `json:"suggested_commands,omitempty"`
	SymbolImpact           *CodeImpactResult  `json:"symbol_impact,omitempty"`
	Cycles                 *CodeCyclesResult  `json:"cycles,omitempty"`
	Stale                  bool               `json:"stale,omitempty"`
	Warning                string             `json:"warning,omitempty"`
}

// CapImpactList limpia vacíos, deduplica, ordena y acota a max elementos.
func CapImpactList(items []string, max int) ([]string, int, bool) {
	if len(items) == 0 {
		return nil, 0, false
	}
	seen := make(map[string]struct{}, len(items))
	uniq := make([]string, 0, len(items))
	for _, raw := range items {
		v := strings.TrimSpace(raw)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		uniq = append(uniq, v)
	}
	sort.Strings(uniq)
	total := len(uniq)
	if max > 0 && total > max {
		return uniq[:max], total, true
	}
	return uniq, total, false
}

// SuggestTestCommands deriva comandos ejecutables deterministas a partir de
// archivos de prueba afectados (Go por paquete y Python por archivo).
func SuggestTestCommands(affectedTests []string) []string {
	if len(affectedTests) == 0 {
		return nil
	}
	goPkgs := map[string]struct{}{}
	pyFiles := map[string]struct{}{}
	for _, raw := range affectedTests {
		p := strings.TrimSpace(strings.ReplaceAll(raw, `\`, "/"))
		if p == "" {
			continue
		}
		p = path.Clean(p)
		base := path.Base(p)
		switch {
		case strings.HasSuffix(base, "_test.go"):
			dir := path.Dir(p)
			if dir == "." || dir == "" {
				goPkgs["."] = struct{}{}
			} else {
				goPkgs["./"+strings.TrimPrefix(dir, "./")] = struct{}{}
			}
		case strings.HasSuffix(base, ".py") && (strings.HasPrefix(base, "test_") || strings.HasSuffix(base, "_test.py")):
			pyFiles[p] = struct{}{}
		}
	}
	var out []string
	if len(goPkgs) > 0 {
		pkgs := make([]string, 0, len(goPkgs))
		for k := range goPkgs {
			pkgs = append(pkgs, k)
		}
		sort.Strings(pkgs)
		if len(pkgs) > maxSuggestedGoPackages {
			pkgs = pkgs[:maxSuggestedGoPackages]
		}
		out = append(out, "go test "+strings.Join(pkgs, " "))
	}
	if len(pyFiles) > 0 {
		files := make([]string, 0, len(pyFiles))
		for k := range pyFiles {
			files = append(files, k)
		}
		sort.Strings(files)
		if len(files) > maxSuggestedPyFiles {
			files = files[:maxSuggestedPyFiles]
		}
		out = append(out, "pytest "+strings.Join(files, " "))
	}
	return out
}
