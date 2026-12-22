package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRetireRunningBinary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mem.exe")
	if err := os.WriteFile(path, []byte("mem"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Sin un destino válido no se puede dar por retirada la instalación
	// ni programar el borrado de una posible reinstalación.
	scheduled := ""
	schedule := func(target string) error {
		scheduled = target
		return nil
	}
	missing := filepath.Join(dir, "missing", "temp.exe")
	if err := retireRunningBinary(path, missing, schedule); err == nil || scheduled != "" {
		t.Fatalf("falló el traslado: error=%v, borrado programado=%q", err, scheduled)
	}

	aside := filepath.Join(dir, "temp.exe")
	if err := retireRunningBinary(path, aside, schedule); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) || scheduled != aside {
		t.Fatalf("ruta original: %v, borrado programado=%q", err, scheduled)
	}
	if data, err := os.ReadFile(aside); err != nil || string(data) != "mem" {
		t.Fatalf("temporal: %q, error=%v", data, err)
	}
}

func TestPlanBinaries_SoloDentroDeHome(t *testing.T) {
	home, fuera := t.TempDir(), t.TempDir()
	dentro := filepath.Join(home, ".local", "bin", "mem")
	if err := os.MkdirAll(filepath.Dir(dentro), 0o755); err != nil {
		t.Fatal(err)
	}
	if !binaryInsideHome(home, dentro) {
		t.Fatal("un binario dentro de HOME debe retirarse")
	}
	if binaryInsideHome(home, filepath.Join(fuera, "mem")) {
		t.Fatal("un binario fuera de HOME debe conservarse")
	}
	if binaryInsideHome(home, home+"-otro/mem") {
		t.Fatal("un prefijo de ruta no es estar dentro")
	}
	enlace := filepath.Join(home, "enlace")
	if err := os.Symlink(fuera, enlace); err != nil {
		t.Skip("sin symlinks")
	}
	if binaryInsideHome(home, filepath.Join(enlace, "mem")) {
		t.Fatal("un enlace que sale de HOME no cuenta como dentro")
	}
}
