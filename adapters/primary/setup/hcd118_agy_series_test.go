package setup

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// HCD-118: la serie 1.6 de agy se observó en sesión real (agy 1.6.0) y queda
// comprobada con su evidencia; una serie nueva sigue saliendo sin comprobar.
func TestHCD118AgySeries(t *testing.T) {
	for _, v := range []string{"1.6.0", "1.6.12", "1.5.28", "1.4.12"} {
		if !isAgyVersionCompatible(v) {
			t.Errorf("%s debe ser compatible", v)
		}
	}
	for _, v := range []string{"1.7.0", "2.0.0", "1.60.0", ""} {
		if isAgyVersionCompatible(v) {
			t.Errorf("%s no se comprobó y sale como compatible", v)
		}
	}
	const evidence = "docs/evidence/hcd118/agy-1.6.0.md"
	if !strings.Contains(agyVerifiedSummary(), "1.6.x ("+evidence+")") {
		t.Errorf("el resumen del doctor no cita la evidencia de 1.6: %s", agyVerifiedSummary())
	}
}

// HCD-118 (Q1): una primera llamada lenta a `agy --version` (arranque en frío)
// no debe dejar la versión vacía en el doctor.
func TestHCD118AgyVersionLenta(t *testing.T) {
	if agyVersionTimeout < 2*time.Second {
		t.Errorf("plazo de agy --version demasiado corto para un arranque en frío: %v", agyVersionTimeout)
	}
	if runtime.GOOS == "windows" {
		t.Skip("el agy simulado es un script sh")
	}
	bin := t.TempDir()
	script := "#!/bin/sh\nsleep 1\necho 1.6.0\n"
	if err := os.WriteFile(filepath.Join(bin, "agy"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if got := agyInstalledVersion(); got != "1.6.0" {
		t.Errorf("agy lento (1 s): versión %q, se esperaba 1.6.0", got)
	}
}
