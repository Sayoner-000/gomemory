package persistence

import (
	"testing"

	"mem/application/ports"
	"mem/domain"
)

func TestHCD107GitFlowSettings_PersistenceRoundtrip(t *testing.T) {
	root := t.TempDir()
	repo := NewSettingsRepository()

	// Default when settings.json is absent: effective flow is "off".
	got := repo.Read(root)
	if domain.ParseHCDGitFlow(got.HCDGitFlow) != domain.HCDGitFlowOff {
		t.Fatalf("default HCDGitFlow=%q, want effective %q", got.HCDGitFlow, domain.HCDGitFlowOff)
	}

	// Write each valid mode and verify roundtrip via SettingsRepository.
	for _, want := range []string{string(domain.HCDGitFlowOff), string(domain.HCDGitFlowBatch), string(domain.HCDGitFlowPerUnit)} {
		s := repo.Read(root)
		s.HCDGitFlow = want
		if err := repo.Write(root, s); err != nil {
			t.Fatalf("Write(%q): %v", want, err)
		}
		after := repo.Read(root)
		if after.HCDGitFlow != want {
			t.Fatalf("Read after Write(%q): got %q", want, after.HCDGitFlow)
		}
	}

	// Unrelated write preserves HCDGitFlow.
	s := repo.Read(root)
	s.Language = "en"
	if err := repo.Write(root, s); err != nil {
		t.Fatalf("Write unrelated: %v", err)
	}
	if after := repo.Read(root); after.HCDGitFlow != string(domain.HCDGitFlowPerUnit) {
		t.Fatalf("HCDGitFlow lost on unrelated write: got %q", after.HCDGitFlow)
	}
	_ = ports.SettingsData{HCDGitFlow: "off"}
}
