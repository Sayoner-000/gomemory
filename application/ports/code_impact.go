package ports

import (
	"context"
	"mem/domain"
)

// CodeImpactAnalyzer mide el impacto estructural de cambios en código (tests
// afectados, radio de impacto de un símbolo y ciclos de importación) con
// operaciones estrictamente de solo lectura (HCD-108).
type CodeImpactAnalyzer interface {
	AffectedTests(ctx context.Context, files []string, depth int) (domain.CodeAffectedResult, error)
	SymbolImpact(ctx context.Context, symbol, file string, depth int) (domain.CodeImpactResult, error)
	Cycles(ctx context.Context) (domain.CodeCyclesResult, error)
}

// HCDChangedFilesReader lista los archivos modificados o sin seguimiento en el
// espacio de trabajo (excluyendo hcd/), en solo lectura. Fuera de git devuelve
// una lista vacía sin error.
type HCDChangedFilesReader interface {
	ChangedFiles(ctx context.Context) ([]string, error)
}
