package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// HCD-100: la serie 1.5 de agy se observó en sesión real (agy 1.5.28) y queda
// comprobada con su evidencia; una serie nueva sigue saliendo sin comprobar.
func TestHCD100AgySeries(t *testing.T) {
	for _, v := range []string{"1.5.28", "1.5.0", "1.4.12"} {
		if !isAgyVersionCompatible(v) {
			t.Errorf("%s debe ser compatible", v)
		}
	}
	// 1.6 se comprobó después, en HCD-118: la serie sin comprobar de ejemplo es 1.7.
	for _, v := range []string{"1.7.0", "2.0.1", "1.50.0", ""} {
		if isAgyVersionCompatible(v) {
			t.Errorf("%s no se comprobó y sale como compatible", v)
		}
	}
	const evidence = "docs/evidence/hcd100/agy-1.5.28.md"
	if !strings.Contains(agyVerifiedSummary(), "1.5.x ("+evidence+")") {
		t.Errorf("el resumen del doctor no cita la evidencia de 1.5: %s", agyVerifiedSummary())
	}
	for _, v := range agyVerifiedSeries {
		if _, err := os.Stat(filepath.Join("..", "..", "..", v.evidence)); err != nil {
			t.Errorf("serie %s sin evidencia en el repositorio: %v", v.series, err)
		}
	}
}
