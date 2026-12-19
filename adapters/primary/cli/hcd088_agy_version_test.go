package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mem/adapters/primary/setup"
	"mem/domain"
)

// HCD-088: un agy con versión sin comprobar no tiene corrección automática.

func agyInstalado(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	ref := setup.AgentRef{HookCommand: "mem", MCPCommand: "mem", MCPArgs: []string{"mcp"}}
	if _, err := setup.InstallAgyGlobal(home, ref, time.Now()); err != nil {
		t.Fatal(err)
	}
	return home
}

// Tarea 1: --fix no propone setup-mcp para una versión sin comprobar; un
// grupo manual conserva su remedio.
func TestBuildFixPlan_AgyVersionSinComprobarNoPropone(t *testing.T) {
	// 1.5 y 1.6 quedaron comprobadas en HCD-100 y HCD-118: la serie sin
	// comprobar de ejemplo es 1.7.
	version := setup.InspectAgyEntry(agyInstalado(t), "1.7.0")
	if version.State != domain.StateOutdated {
		t.Fatalf("precondición: agy 1.7.0 debe salir outdated: %+v", version)
	}
	st := doctorState{report: domain.CoverageReport{Channels: []domain.ActivationChannel{version}}}
	if got := fixCommands(buildFixPlan(st)); len(got) != 0 {
		t.Errorf("una versión sin comprobar no se repara con un comando: plan %v", got)
	}

	manualHome := t.TempDir()
	path := filepath.Join(manualHome, ".gemini", "config", "hooks.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"gomemory-lifecycle":{"Stop":[]}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	manual := setup.InspectAgyEntry(manualHome, "1.4.12")
	st = doctorState{report: domain.CoverageReport{Channels: []domain.ActivationChannel{manual}}}
	if got := fixCommands(buildFixPlan(st)); len(got) != 1 || !strings.Contains(got[0], "--agents agy") {
		t.Errorf("un grupo manual debe conservar su remedio: plan %v", got)
	}
}

// Tarea 3: el informe y --json no ofrecen setup-mcp y dicen qué falta.
func TestDoctorRemedies_AgyVersionSinComprobar(t *testing.T) {
	ch := setup.InspectAgyEntry(agyInstalado(t), "1.7.0")
	report := domain.CoverageReport{Channels: []domain.ActivationChannel{ch}}
	out := captureStdout(t, func() { printDoctorRemedies(report) })
	if strings.Contains(out, "setup-mcp") || strings.Contains(out, "mem install") {
		t.Errorf("el informe no debe proponer un comando que no lo resuelve:\n%s", out)
	}
	if !strings.Contains(out, "Sin corrección automática") || !strings.Contains(out, "1.7.0") {
		t.Errorf("el informe debe decir qué falta:\n%s", out)
	}

	t.Setenv("GOMEMORY_DATA_HOME", t.TempDir())
	orig := collectDoctor
	collectDoctor = func(*Deps, string) doctorState { return doctorState{report: report, problems: report.Problems()} }
	t.Cleanup(func() { collectDoctor = orig })
	raw := captureStdout(t, func() { CmdDoctor(&Deps{Root: t.TempDir()}, []string{"--json"}) })
	var m struct {
		Channels []struct {
			Agent   string `json:"agent"`
			State   string `json:"state"`
			Remedio string `json:"remedio"`
		} `json:"channels"`
	}
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("JSON inválido: %v\n%s", err, raw)
	}
	if len(m.Channels) != 1 || m.Channels[0].State != "outdated" || m.Channels[0].Remedio != "" {
		t.Errorf("--json no debe dar remedio a una versión sin comprobar: %+v", m.Channels)
	}
}
