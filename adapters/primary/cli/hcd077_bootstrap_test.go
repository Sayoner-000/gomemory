package cli

import (
	"strings"
	"testing"
	"unicode/utf8"

	"mem/application/ports"
	"mem/domain"
)

// HCD-077, tarea 4 (C-01, C-02): con --agent codex el primer prompt lleva un
// bootstrap que Codex puede ejecutar (sin ToolSearch ni select:); sin él, el
// bootstrap es exactamente el de siempre.
func TestHCD077CodexBootstrap(t *testing.T) {
	off := ports.SettingsData{}
	on := ports.SettingsData{OctopusEnabled: true}

	codexArgs := [][]string{
		{"--emit=json", "--agent", "codex"},
		{"--emit=json", "--agent=codex"},
	}
	for _, args := range codexArgs {
		for _, s := range []ports.SettingsData{off, on} {
			got := firstPromptBootstrap(args, s)
			for _, banned := range []string{"ToolSearch", "select:"} {
				if strings.Contains(got, banned) {
					t.Errorf("%v octopus=%v: el bootstrap de Codex contiene %q:\n%s", args, s.OctopusEnabled, banned, got)
				}
			}
			for _, want := range []string{"get_context()", "get_plan_context()"} {
				if !strings.Contains(got, want) {
					t.Errorf("%v octopus=%v: falta %q en el bootstrap de Codex:\n%s", args, s.OctopusEnabled, want, got)
				}
			}
			if s.OctopusEnabled != strings.Contains(got, "OCTOPUS AAR — REGLA OBLIGATORIA DE DELEGACIÓN") {
				t.Errorf("%v octopus=%v: la regla de Octopus debe aparecer solo con el módulo activo", args, s.OctopusEnabled)
			}
		}
	}
	if n := utf8.RuneCountInString(firstPromptBootstrap(codexArgs[0], off)); n > 350 {
		t.Errorf("el bootstrap de Codex con Octopus apagado mide %d caracteres; el tope es 350", n)
	}

	// Sin --agent codex: idéntico al bootstrap actual, con y sin grafo y Octopus.
	for _, args := range [][]string{nil, {"--emit=json"}, {"--emit=agy"}, {"--emit=json", "--agent", "opencode"}} {
		for _, s := range []ports.SettingsData{off, on, {CodeGraphDisabled: true}} {
			want := buildMemoryToolBootstrap(!s.CodeGraphDisabled, s.OctopusEnabled)
			if got := firstPromptBootstrap(args, s); got != want {
				t.Errorf("%v: sin --agent codex el bootstrap cambió", args)
			}
		}
	}
	// El test de contrato sigue comparando el bootstrap de Claude con todas las tools.
	for _, tool := range domain.MCPAllTools() {
		if !strings.Contains(MemoryToolBootstrap(), "mcp__gomemory__"+tool) {
			t.Errorf("el bootstrap de Claude perdió mcp__gomemory__%s", tool)
		}
	}
}
