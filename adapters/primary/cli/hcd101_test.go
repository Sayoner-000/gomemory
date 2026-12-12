package cli

import (
	"strings"
	"testing"

	"mem/adapters/secondary/persistence"
	"mem/adapters/secondary/tokens"
	"mem/adapters/secondary/usage"
	"mem/domain"
)

// HCD-101: hallazgos H-01 a H-04 de la auditoría ACR+ADM v2.71.0
// (docs/audits/2026-12-11-acr-adm-project.md).

// H-01: /plan y /grill-me solo cuentan como comando al inicio del prompt (Q1).
// Una ruta o una mención no entra en plan ni consume la entrega única.
func TestHCD101PlanOnlyAtPromptStart(t *testing.T) {
	for _, input := range []string{"/plan", " /plan ", "/grill-me ahora", "/PLAN\nhaz el plan"} {
		_, payload := agyPromptCall(t, agyFirstInvocation(t, input))
		if payload["permission_mode"] != "plan" {
			t.Errorf("%q: permission_mode = %v, quiero plan", input, payload["permission_mode"])
		}
	}
	for _, input := range []string{"/plan.md", "/plan.txt", "no uses /plan aquí", "lee /grill-me.txt", "revisa /plan, por favor", "/plan:", "/plan."} {
		_, payload := agyPromptCall(t, agyFirstInvocation(t, input))
		if _, ok := payload["permission_mode"]; ok {
			t.Errorf("%q: no es el comando /plan y trae permission_mode=%v", input, payload["permission_mode"])
		}
	}
}

// H-02: varias ask_question en un turno dejan un solo aviso de decisiones en
// el PreInvocation siguiente; un texto distinto en cola se conserva.
func TestHCD101DecisionNudgeNotDuplicated(t *testing.T) {
	dir := agyProjectDir(t)
	ask := agyEventJSON(t, map[string]any{"conversationId": "c1", "workspacePaths": []string{dir},
		"toolCall": map[string]any{"name": "ask_question", "args": map[string]any{}}})
	store := agyPendingStore{}
	run := func(_ string, call agyCall) (string, error) {
		if call.args[0] == "nudge" {
			return "AVISO-DECISIONES", nil
		}
		return "", nil
	}
	store.push(dir, "c1", "OTRO-CONTEXTO")
	for i := 0; i < 3; i++ {
		agyHookResponseWith("PreToolUse", ask, false, run, store)
	}
	next := agyEventJSON(t, map[string]any{"conversationId": "c1", "workspacePaths": []string{dir}, "invocationNum": 2})
	out := string(agyHookResponseWith("PreInvocation", next, false, func(string, agyCall) (string, error) { return "", nil }, store))
	if n := strings.Count(out, "AVISO-DECISIONES"); n != 1 {
		t.Fatalf("el aviso de decisiones llega %d veces, quiero 1: %s", n, out)
	}
	if !strings.Contains(out, "OTRO-CONTEXTO") {
		t.Fatalf("se perdió el otro texto de la cola: %s", out)
	}
}

func mcpInstructionsFor(t *testing.T, lang string) string {
	t.Helper()
	root := t.TempDir()
	if err := persistence.WriteSettings(root, persistence.Settings{Language: lang}); err != nil {
		t.Fatalf("WriteSettings: %v", err)
	}
	db, err := persistence.Init(root)
	if err != nil {
		t.Fatalf("init db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	usageRepo := persistence.NewUsageRepository(db)
	deps := &Deps{
		Root: root, Project: "proj",
		MemoryRepo:     persistence.NewMemoryRepository(db),
		SessionRepo:    persistence.NewSessionRepository(db),
		SettingsRepo:   persistence.NewSettingsRepository(),
		UsageRepo:      usageRepo,
		UsageRecorder:  usage.NewRecorder(usageRepo, "proj", "mcp", func() string { return "" }),
		TokenCounter:   tokens.ApproximateTokenCounter{},
		ContextBuilder: contextBuilderFalso{salida: "contexto de prueba"},
	}
	raw := conectarMCPRaw(t, newMCPServer(deps, root, "proj"))
	result, errObj := raw.call("server/discover", con2026(map[string]any{}))
	if errObj != nil {
		t.Fatalf("server/discover: %v", errObj)
	}
	instr, _ := result["instructions"].(string)
	return instr
}

// H-03: las instrucciones MCP salen completas en el idioma configurado.
func TestHCD101MCPInstructionsLocalized(t *testing.T) {
	spanish := []string{"### Unidades HCD", "Antes de cambiar código", "GUARDAR PROACTIVAMENTE", "Prioridad de recuperación", "Este proyecto tiene el servidor MCP"}
	english := []string{"### HCD units", "Before changing code", "SAVE PROACTIVELY", "Retrieval priority", "This project has the"}

	en := mcpInstructionsFor(t, "en")
	for _, s := range spanish {
		if strings.Contains(en, s) {
			t.Errorf("en: las instrucciones contienen el texto español %q", s)
		}
	}
	for _, s := range english {
		if !strings.Contains(en, s) {
			t.Errorf("en: falta %q", s)
		}
	}

	es := mcpInstructionsFor(t, "es")
	for _, s := range english {
		if strings.Contains(es, s) {
			t.Errorf("es: las instrucciones contienen el texto inglés %q", s)
		}
	}
	for _, s := range append(spanish, domain.CodeRetrievalPolicy) {
		if !strings.Contains(es, s) {
			t.Errorf("es: falta %q", s)
		}
	}

	for lang, text := range map[string]string{"es": es, "en": en} {
		for _, s := range []string{integrationVersionMarker, integrationEndMarker, "mem hcd show --json", "get_plan_context"} {
			if !strings.Contains(text, s) {
				t.Errorf("%s: falta %q", lang, s)
			}
		}
		if strings.Contains(text, "%{") {
			t.Errorf("%s: quedan parámetros sin sustituir", lang)
		}
	}
}
