package cli

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRetireRunningBinaryTransientLock(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mem.exe")
	aside := filepath.Join(dir, "temp.exe")
	// os.Create no comparte el borrado en Windows. El primer traslado
	// debe esperar a que se suelte el bloqueo, sin diferir la ruta original.
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	closed := make(chan error, 1)
	time.AfterFunc(50*time.Millisecond, func() { closed <- f.Close() })
	var target string
	err = retireRunningBinary(path, aside, func(p string) error {
		target = p
		return nil
	})
	if closeErr := <-closed; closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil || target != aside {
		t.Fatalf("traslado: %v, destino programado: %q", err, target)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("la instalación no quedó libre: %v", err)
	}
}
