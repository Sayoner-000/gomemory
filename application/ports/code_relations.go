package ports

import (
	"context"
	"errors"
)

// Errores centinela de CodeRelations para que las tools MCP distingan
// ausencia/fallo de un índice aún sin inicializar (HCD-096).
var (
	ErrRelationsUnavailable    = errors.New("codegraph no disponible")
	ErrRelationsNotInitialized = errors.New("codegraph sin inicializar en el proyecto")
)

// CodeSymbolMatch es un resultado individual de SearchSymbols.
type CodeSymbolMatch struct {
	Kind      string
	Name      string
	File      string
	Line      int
	Signature string
}

// CodeRelation es un llamador o llamado directo (o un salto vía interfaz).
type CodeRelation struct {
	Kind         string
	Name         string
	File         string
	Line         int
	ViaInterface bool
}

// CodeSymbolDetail describe una definición resuelta por CodeRelations.
type CodeSymbolDetail struct {
	Kind      string
	Name      string
	Receiver  string
	File      string
	Line      int
	Signature string
	Callers   []CodeRelation
	Callees   []CodeRelation
	Body      string
}

// CodeSearchResult agrupa los resultados de SearchSymbols y cualquier aviso de
// frescura del índice.
type CodeSearchResult struct {
	Matches []CodeSymbolMatch
	Stale   bool
	Warning string
}

// CodeSymbolResult agrupa las definiciones encontradas para un símbolo y
// cualquier aviso de frescura del índice.
type CodeSymbolResult struct {
	Symbols []CodeSymbolDetail
	Stale   bool
	Warning string
}

// CodeRelations es el puerto síncrono y acotado de consulta de símbolos y
// relaciones sobre el grafo externo (HCD-096, examen socrático S4).
//
// Vive separado de CodeGraphProvider para preservar el contrato de no bloqueo
// del hot path de contexto (get_context / hooks). Solo lo consumen las tools
// MCP search_code y get_symbol, cada invocación tiene plazo acotado (3 s) y
// cualquier fallo o plazo vencido degrada al índice propio con aviso.
type CodeRelations interface {
	SearchSymbols(ctx context.Context, query string, limit int) (CodeSearchResult, error)
	SymbolDetails(ctx context.Context, name string, includeBody bool) (CodeSymbolResult, error)
}
