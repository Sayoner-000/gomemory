package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"mem/application/usecases"
	"mem/domain"
)

func TestHCD108Container_WiresImpactAnalyzer(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".memory"), 0o755); err != nil {
		t.Fatal(err)
	}
	c, err := NewContainer(root, "test")
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	defer c.Close()

	_, rep, err := c.HCD.Impact(context.Background(), usecases.HCDImpactInput{
		Files: []string{"domain/a.go"},
	})
	if err != nil {
		t.Fatalf("Impact sin unidad activa no debe fallar: %v", err)
	}
	if rep.Source == "" || rep.Coverage == "" {
		t.Fatalf("esperaba source y coverage informados, obtuve %+v", rep)
	}
	if rep.Coverage != domain.CodeImpactCoverageUnavailable && rep.Coverage != domain.CodeImpactCoveragePartial && rep.Coverage != domain.CodeImpactCoverageComplete {
		t.Fatalf("coverage inválido: %q", rep.Coverage)
	}
}
