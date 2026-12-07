package native

import "testing"

// HCD-093 (C-004 de acr_11132420): una aserción en prosa con «ok» o «FAIL» no
// es una frontera de go test y no cierra el bloque del test fallido; los
// resúmenes de paquete sí lo cierran, con o sin el prefijo de `gh run view --log`.
func TestHCD093GoTestBoundaryPorForma(t *testing.T) {
	for _, prefix := range []string{"", "Linux\tgo test\t2026-10-22T12:00:00Z "} {
		lines := []string{
			prefix + "--- FAIL: TestX (0.01s)",
			prefix + "    x_test.go:31: el estado es ok pero esperaba 2",
			prefix + "    x_test.go:32: la compuerta devolvió FAIL en vez de PASS antes del corte",
			prefix + "    x_test.go:33: detalle final",
			prefix + "FAIL\tmem/pkg\t0.20s",
			prefix + "    y_test.go:1: fuera del bloque",
		}
		keep := protectedLines(lines)
		for i := 1; i <= 3; i++ {
			if !keep[i] {
				t.Errorf("%q: la línea %d del bloque debe conservarse: %q", prefix, i, lines[i])
			}
		}
		if keep[5] {
			t.Errorf("%q: el resumen de paquete debe cerrar el bloque", prefix)
		}
	}
	for _, l := range []string{"ok  \tmem/pkg\t0.12s", "ok  \tmem/pkg\t(cached)", "FAIL", "FAIL\tmem/pkg [build failed]", "PASS", "=== RUN   TestY", "--- PASS: TestY (0.00s)"} {
		if !goTestBoundary.MatchString(l) {
			t.Errorf("%q debe ser frontera", l)
		}
	}
}
