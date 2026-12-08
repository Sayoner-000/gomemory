package domain

import (
	"strings"
	"testing"
)

// HCD-021 / HCD-096: agy tampoco comprime resultados externos (PostToolUse sin
// salida); la política le dice qué tools de gomemory llegan comprimidas en
// origen y aclara el alcance real de la compresión y del cuerpo de get_symbol.
func TestCodeRetrievalPolicy_Antigravity(t *testing.T) {
	for _, want := range []string{"Antigravity", "get_context", "search_memories", "search_code", "get_symbol"} {
		if !strings.Contains(CodeRetrievalPolicy, want) {
			t.Errorf("la política no menciona %q", want)
		}
	}
	if !strings.Contains(CodeRetrievalPolicy, "la compresión de search_code y get_symbol solo actúa en el nivel max") {
		t.Error("la política debe acotar cuándo actúa la compresión de search_code y get_symbol")
	}
}

func TestHCD096PoliticaRecuperacion(t *testing.T) {
	for _, want := range []string{
		"get_symbol entrega firma, ubicación y relaciones; el cuerpo solo con include_body",
		"la compresión de search_code y get_symbol solo actúa en el nivel max",
		"sin codegraph, search_code y get_symbol solo cubren Go y no resuelven llamadas a métodos",
	} {
		if !strings.Contains(CodeRetrievalPolicy, want) {
			t.Errorf("CodeRetrievalPolicy debe incluir %q", want)
		}
	}
	for _, forbidden := range []string{
		"sin asumir que entrega cuerpos",
		"usa search_code para búsquedas Go cubiertas",
	} {
		if strings.Contains(CodeRetrievalPolicy, forbidden) {
			t.Errorf("CodeRetrievalPolicy no debe conservar %q", forbidden)
		}
	}
}
