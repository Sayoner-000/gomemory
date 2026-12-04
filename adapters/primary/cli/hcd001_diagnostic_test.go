package cli

import (
	"strings"
	"testing"
)

// Desde HCD-076 el estado de Codex depende de la versión instalada (C-02): la
// sonda se sustituye por una versión sin contrato observado para que la prueba
// no dependa del Codex de la máquina.
func TestHCD001DiagnosticStates(t *testing.T) {
	withCodexVersion(t, "codex-cli 0.159.0", "")
	t.Setenv("USERPROFILE", t.TempDir())
	for _, enabled := range []bool{false, true} {
		got := toolOutputHookStates(t.TempDir(), enabled)["codex"]
		if !strings.Contains(got, "verific") || !strings.Contains(got, "0.159.0") {
			t.Errorf("enabled=%v: debe separar política local de evidencia actual: %q", enabled, got)
		}
		if strings.Contains(got, "no permite") || strings.Contains(got, "siempre") {
			t.Errorf("no puede extrapolar el rechazo histórico al host actual: %q", got)
		}
	}
	c := buildDoctorCompression(&Deps{}, t.TempDir())
	for _, key := range []string{"own_output", "selection", "session_delta", "external_output", "conversation_compaction"} {
		if c.Mechanisms[key] == "" {
			t.Errorf("mecanismo sin diagnóstico: %s", key)
		}
	}
	if !strings.Contains(c.ToolOutput["codex"], "0.159.0") {
		t.Fatal("el rechazo histórico necesita versión acotada")
	}
}
