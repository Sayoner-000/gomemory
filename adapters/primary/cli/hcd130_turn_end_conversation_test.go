package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mem/adapters/secondary/persistence"
	"mem/domain"
)

// HCD-130: turn-end debe leer la huella de la conversación que trae el hook.
// Antes evaluaba el aviso de compactación sin haber adoptado el session_id del
// payload: si el host no había enlazado su proceso (agy -p al reanudar con -r),
// la huella se buscaba en otra carpeta y el aviso al agente no se escribía.
func TestHCD130TurnEndAdoptaLaConversacionAntesDeLaHuella(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, persistence.MemDir), 0o700); err != nil {
		t.Fatal(err)
	}
	settings := `{"compact_threshold":1,"compact_agent_notice":true}`
	if err := os.WriteFile(filepath.Join(root, persistence.MemDir, "settings.json"), []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	defer func() { stateConversation = nil }()

	// Estado que dejó la conversación del host en turnos anteriores.
	previa := &conversacionDeHook{id: "conv-agy"}
	stateConversation = previa
	if err := writeConversation(root, domain.Conversation{ID: "conv-agy", StartedAt: 1}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(footprintPath(root), []byte("100000"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Proceso nuevo del hook, sin enlace de host: solo el payload la identifica.
	conv := &conversacionDeHook{}
	stateConversation = conv
	hc := &hookContext{
		deps: &Deps{
			ProjectRepo:  &fakeProjectRepo{root: root},
			SettingsRepo: persistence.NewSettingsRepository(),
			Conversation: conv,
		},
		stdinSrc: strings.NewReader(`{"session_id":"conv-agy"}`),
	}
	captureStdout(t, func() { hc.hookTurnEnd([]string{"--emit=agy"}) })

	stateConversation = previa
	got, ok := consumePendingAgentNotice(root)
	if !ok || got != domain.AgentPrepareNotice {
		t.Fatalf("turn-end no dejó el aviso pendiente en la conversación del hook: ok=%v texto=%q", ok, got)
	}
}
