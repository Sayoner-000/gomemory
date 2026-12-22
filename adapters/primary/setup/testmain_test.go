package setup

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	dataHome, err := os.MkdirTemp("", "gomemory-setup-test-*")
	if err != nil {
		panic(err)
	}
	if err := os.Setenv("GOMEMORY_DATA_HOME", dataHome); err != nil {
		panic(err)
	}

	// Las pruebas que aíslan HOME no deben heredar el perfil real de Codex.
	if err := os.Unsetenv("CODEX_HOME"); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(dataHome)
	os.Exit(code)
}
