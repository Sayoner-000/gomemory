package main

import (
	"testing"

	"mem/adapters/primary/cli"
)

// HCD-081 (C-05): toda entrada de rootIndependentCommands es un comando que
// cli.IsCommand reconoce; si no, main la rechazaría como desconocida.
func TestRootIndependentCommandsSonConocidos(t *testing.T) {
	for name := range rootIndependentCommands {
		if !cli.IsCommand(name) {
			t.Errorf("rootIndependentCommands[%q] no es un comando conocido", name)
		}
	}
}
