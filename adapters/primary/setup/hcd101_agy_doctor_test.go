package setup

import (
	"encoding/json"
	"strings"
	"testing"

	"mem/domain"
)

// HCD-101 H-04: mem doctor da OK a un hooks.json de agy cuyo matcher de
// PreToolUse es anterior a v2.71.0 (sin ask_question), aunque el aviso de
// decisiones nunca llegue. El diagnóstico sigue el contrato del instalador.
func TestHCD101DoctorAgyOutdatedMatcher(t *testing.T) {
	write := func(t *testing.T, edit func(map[string]any)) string {
		home := t.TempDir()
		writeAgyInstalledHooks(t, home, edit)
		return home
	}

	old := write(t, func(g map[string]any) {
		g["PreToolUse"] = agyToolHook(AgentRef{HookCommand: "mem"}, "PreToolUse", "run_command|write_file|edit_file|invoke_subagent")
	})
	ch := InspectAgyEntry(old, "1.4.12")
	if ch.State != domain.StateOutdated || ch.NoRemedy || !strings.Contains(ch.Detail, "mem install --agents agy") {
		t.Fatalf("matcher v2.70.x: quiero outdated con remedio, hay %v (%s)", ch.State, ch.Detail)
	}

	current := write(t, nil)
	if ch := InspectAgyEntry(current, "1.4.12"); ch.State != domain.StateOK {
		t.Fatalf("hooks actuales: quiero OK, hay %v (%s)", ch.State, ch.Detail)
	}
}

// writeAgyInstalledHooks escribe el grupo de hooks que deja el instalador,
// con edit para simular una instalación anterior o retocada.
func writeAgyInstalledHooks(t *testing.T, home string, edit func(map[string]any)) {
	t.Helper()
	group := agyLifecycleGroup(AgentRef{HookCommand: "mem"})
	if edit != nil {
		edit(group)
	}
	data, err := json.Marshal(map[string]any{agyHookGroup: group})
	if err != nil {
		t.Fatal(err)
	}
	writeAgyFile(t, home, "hooks.json", string(data))
}
