package main

import (
	"testing"
)

// TestContainerToDeps_PreservesEmbeddedDeps verifica HCD-115: Container embebe
// cli.Deps y ToDeps() entrega una copia con todas las capacidades cableadas
// más los proveedores TUI, sin mapeo espejo manual propenso a omisiones.
func TestContainerToDeps_PreservesEmbeddedDeps(t *testing.T) {
	t.Setenv("GOMEMORY_DATA_HOME", t.TempDir())
	root := t.TempDir()

	c, err := NewContainer(root, "cli")
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	defer func() { _ = c.Close() }()

	d := c.ToDeps()
	if d.Root != c.Root || d.Project != c.Project {
		t.Fatalf("identidad perdida: got (%q,%q) want (%q,%q)", d.Root, d.Project, c.Root, c.Project)
	}
	if d.MemoryRepo == nil || d.SessionRepo == nil || d.RelationRepo == nil || d.SettingsRepo == nil {
		t.Fatalf("repos core nil en ToDeps")
	}
	if d.HCD == nil || d.Socratica == nil || d.SocraticaExec == nil || d.SocraticaPrint == nil {
		t.Fatalf("flujos HCD/Socrática nil en ToDeps")
	}
	if d.ReleasePort == nil || d.UpdateCheckRepo == nil {
		t.Fatalf("puertos de release nil en ToDeps")
	}
	if len(d.TUIProviders) != len(c.CodeProviders) {
		t.Fatalf("TUIProviders desalineado: got %d want %d", len(d.TUIProviders), len(c.CodeProviders))
	}
	if (d.TUIProvider != nil) != (len(c.CodeProviders) > 0) {
		t.Fatalf("TUIProvider inconsistente con CodeProviders (%d)", len(c.CodeProviders))
	}
	// La copia devuelta por ToDeps no debe mutar c.Deps si se sobrescribe.
	d.Root = "/mutated"
	if c.Root == "/mutated" {
		t.Fatalf("ToDeps devolvió alias mutable sobre c.Deps")
	}
}

// TestContainerTUIConfig_WiresHCDStarter verifica C-001: Container.RunTUI
// cablea Usage.HCD en paridad con cli.LaunchTUI y evita nil tipado.
func TestContainerTUIConfig_WiresHCDStarter(t *testing.T) {
	t.Setenv("GOMEMORY_DATA_HOME", t.TempDir())
	root := t.TempDir()

	c, err := NewContainer(root, "cli")
	if err != nil {
		t.Fatalf("NewContainer: %v", err)
	}
	defer func() { _ = c.Close() }()

	if cfg := c.tuiConfig(); cfg.Usage.HCD == nil {
		t.Fatalf("tuiConfig().Usage.HCD es nil con c.HCD != nil")
	}
	c.HCD = nil
	if cfg := c.tuiConfig(); cfg.Usage.HCD != nil {
		t.Fatalf("tuiConfig().Usage.HCD filtró un nil tipado cuando c.HCD == nil")
	}
}
