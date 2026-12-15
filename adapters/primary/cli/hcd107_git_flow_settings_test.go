package cli

import (
	"strings"
	"testing"

	"mem/application/ports"
	"mem/domain"
)

func TestHCD107GitFlowSettings_ApplyAndFormat(t *testing.T) {
	var s ports.SettingsData
	if out := formatHCDGitFlow(s.HCDGitFlow); !strings.Contains(out, "off") || !strings.Contains(out, "por defecto") {
		t.Fatalf("default formatHCDGitFlow=%q, want off (por defecto)", out)
	}

	for _, raw := range []string{"off", "BATCH", " per-unit "} {
		if err := applyHCDGitFlow(&s, raw); err != nil {
			t.Fatalf("applyHCDGitFlow(%q): %v", raw, err)
		}
	}
	if s.HCDGitFlow != string(domain.HCDGitFlowPerUnit) {
		t.Fatalf("got %q, want %q", s.HCDGitFlow, domain.HCDGitFlowPerUnit)
	}
	if out := formatHCDGitFlow(s.HCDGitFlow); !strings.Contains(out, "per-unit") || !strings.Contains(out, "ajuste") {
		t.Fatalf("explicit formatHCDGitFlow=%q, want per-unit (ajuste)", out)
	}

	if err := applyHCDGitFlow(&s, "invalid-mode"); err == nil {
		t.Fatalf("expected error for invalid --hcd-git-flow")
	}
}
