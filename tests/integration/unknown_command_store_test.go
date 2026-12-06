package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// HCD-081 (C-04): un comando inexistente sale con código 1 y el error de hoy,
// sin abrir ni crear un store en el almacén global.
func TestComandoDesconocidoNoCreaStore(t *testing.T) {
	bin := buildMemBinary(t)
	data := t.TempDir()
	proyecto := t.TempDir()

	cmd := exec.Command(bin, "comando-inexistente")
	cmd.Dir = proyecto
	cmd.Env = append(os.Environ(), "GOMEMORY_DATA_HOME="+data, "GOMEMORY_NO_UPDATE_CHECK=1", "NO_COLOR=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("código de salida = %v, se esperaba 1", err)
	}
	if !strings.HasPrefix(stderr.String(), "Error: comando desconocido 'comando-inexistente'") {
		t.Errorf("stderr = %q, se esperaba el error de hoy", stderr.String())
	}
	entries, err := os.ReadDir(data + "/projects")
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("el comando inexistente creó %d store(s) en projects/", len(entries))
	}
}
