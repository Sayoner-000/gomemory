package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"

	"mem/application/ports"
	"mem/application/usecases"
	"mem/domain"
)

// hookPlanApproved corre cuando el usuario APRUEBA un plan. Persiste el plan
// aprobado como memoria type=decision y cierra el episodio de plan.
func (hc *hookContext) hookPlanApproved() {
	deps := hc.deps
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		return
	}
	project := deps.ProjectRepo.Key(root)

	// Cierra el episodio de plan (feature 019, data-model.md §2): aprobar
	// el plan reinicia el contador de devoluciones de plan-guard, sin
	// importar si el resto de este hook logra extraer texto o guardar
	// memoria — la aprobación en sí misma es la señal de cierre.
	planEpisodeReset(root)

	payload := hc.readStdin()
	if payload == nil {
		return
	}

	plan := extractPlanFromPayload(payload)
	if plan == "" {
		return // Sin texto de plan: nada que guardar.
	}

	sessionID := ""
	if sess, _ := deps.SessionRepo.Active(project); sess != nil {
		sessionID = sess.ID
	}

	mem := planMemory(project, sessionID, plan)
	_, _ = deps.MemoryRepo.Insert(&mem)
}

// planMemory arma la decisión de un plan aprobado con identidad explícita por
// contenido (ADM-02/03): el título deriva del primer renglón y no basta para
// distinguir planes, así que topic_key es «plan:» + 16 hex de sha256 del plan.
func planMemory(project, sessionID, plan string) domain.Memory {
	sum := sha256.Sum256([]byte(plan))
	return domain.Memory{
		Project:   project,
		SessionID: sessionID,
		Type:      domain.Decision,
		Title:     planTitle(plan),
		Content:   plan,
		TopicKey:  "plan:" + hex.EncodeToString(sum[:])[:16],
	}
}

// extractPlanFromPayload obtiene el texto del plan del payload del hook,
// aceptando tanto el formato de Claude Code (tool_input.plan) como el genérico
// (plan de nivel superior).
func extractPlanFromPayload(payload map[string]any) string {
	if p, ok := payload["plan"].(string); ok {
		if s := strings.TrimSpace(p); s != "" {
			return s
		}
	}
	if ti, ok := payload["tool_input"].(map[string]any); ok {
		if p, ok := ti["plan"].(string); ok {
			return strings.TrimSpace(p)
		}
	}
	return ""
}

// planTitle deriva un título breve del plan: la primera línea con contenido, sin
// marcadores de encabezado markdown, acotada para no inflar el título.
func planTitle(plan string) string {
	line := ""
	for _, l := range strings.Split(plan, "\n") {
		if s := strings.TrimSpace(l); s != "" {
			line = strings.TrimSpace(strings.TrimLeft(s, "#*-> "))
			break
		}
	}
	if line == "" {
		line = "plan aprobado"
	}
	const maxLen = 80
	if len(line) > maxLen {
		line = strings.TrimSpace(domain.TruncateUTF8(line, maxLen)) + "…"
	}
	return "Plan aprobado: " + line
}

// planGuardDenialReason redacta el motivo de una devolución de plan-guard:
// qué falta, qué hacer, y el aviso de que no se repetirá
// (contracts/hook-plan-guard.md, «Requisitos del motivo»).
func planGuardDenialReason() string {
	return "El plan no cumple el contrato de forma del proyecto: falta el árbol de tareas atómicas. " +
		"Cada hoja debe ser un verbo + objeto con un resultado verificable " +
		"(`[1.1] verbo + objeto → resultado`). Llama a get_plan_context() si necesitas el método y " +
		"el historial, y presenta el plan otra vez. Este aviso se emite una sola vez por plan."
}

// hookPlanGuard implementa `mem hook plan-guard`: el borde de salida
// determinista del modo plan atómico (feature 019, Historia 1).
func (hc *hookContext) hookPlanGuard(args []string) {
	deps := hc.deps
	raw := hc.readStdinRaw()
	payload, plan := parseHookPayload(raw)
	dialect := detectDialect(payload, emitFlagValue(args))

	permit := func() {
		hc.emit(renderGuardDecision(dialect, planGuardDecision{}))
	}

	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		permit()
		return
	}
	if deps.SettingsRepo.Read(root).PlanGuardDisabled {
		permit()
		return
	}
	if planEpisodeDenied(root) {
		permit()
		return
	}
	if domain.EvaluatePlanShape(plan) != domain.ShapeMissing {
		permit()
		return
	}

	planEpisodeMarkDenied(root)
	hc.emit(renderGuardDecision(dialect, planGuardDecision{deny: true, reason: planGuardDenialReason()}))
}

// defaultPlanEnteredBudget es el tope aplicado por defecto al documento de
// plan-entered: 9500 caracteres, con margen de 500 sobre el tope documentado
// de 10000 para salidas de hook.
const defaultPlanEnteredBudget = 9500

// planEnteredShortReminder es lo que se emite en la segunda invocación de la
// misma sesión en adelante (FR-008): no repite el bloque completo, solo
// recuerda el método y cómo recuperarlo.
const planEnteredShortReminder = "Modo plan: aplica el método de descomposición atómica ya cargado esta sesión. " +
	"Si necesitas el método completo y el historial de nuevo, llama a get_plan_context()."

// recordPlanEntryActivity deja rastro de que el canal plan_entry de Claude se
// ejerció, en paridad con lo que hace el complemento de OpenCode.
func recordPlanEntryActivity(deps *Deps) {
	recordPlanEntryActivityFor(deps, "claude")
}

// recordPlanEntryActivityFor anota la entrada a plan del agente que la hizo.
func recordPlanEntryActivityFor(deps *Deps, agent string) {
	if deps == nil || deps.ChannelActivity == nil {
		return
	}
	_ = deps.ChannelActivity.RecordFired(agent, "user", "plan_entry")
}

// promptHookAgent nombra el agente de user-prompt-submit: --agent si viene
// (Codex, agy) y, si no, el del dialecto.
func promptHookAgent(args []string, dialect hookDialect) string {
	if agent := hookAgentFlag(args); agent != "" {
		return agent
	}
	return agentOfDialect(dialect)
}

// planEntryFromPrompt cubre la entrada al modo plan que no pasa por la
// herramienta EnterPlanMode.
func planEntryFromPrompt(deps *Deps, root string, payload map[string]any) (string, bool) {
	return planEntryFromPromptFor(deps, root, payload, "claude")
}

// planEntryFromPromptFor es planEntryFromPrompt registrando la entrada con el
// agente que hizo el prompt (HCD-100).
func planEntryFromPromptFor(deps *Deps, root string, payload map[string]any, agent string) (string, bool) {
	if mode, _ := payload["permission_mode"].(string); mode != "plan" {
		return "", false
	}
	recordPlanEntryActivityFor(deps, agent)
	if deps.SettingsRepo.Read(root).AtomicPlanDisabled {
		return "", false
	}
	marker := planEnteredMarkerPath(deps, root)
	if _, err := os.Stat(marker); err == nil {
		return "", false
	}
	if !claimPlanEntryMarker(deps, root) {
		return planEntryUnmarkedReminder, true
	}
	planEpisodeReset(root)
	return planEntryDocument(deps, defaultPlanEnteredBudget), true
}

// claimPlanEntryMarker registra que el documento completo de plan ya se entregó
// en la sesión.
func claimPlanEntryMarker(deps *Deps, root string) bool {
	return writeHookMarker(planEnteredMarkerPath(deps, root)) == nil
}

// writeHookMarker escribe un marcador de sesión de los hooks.
func writeHookMarker(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte("1"), 0o600)
}

// planEntryUnmarkedReminder sustituye al documento completo cuando no se puede
// registrar su entrega en la sesión.
const planEntryUnmarkedReminder = "Modo plan: llama a get_plan_context() antes de redactar el plan " +
	"(no se pudo registrar la entrega del método en esta sesión)."

// planEntryDocument arma el documento de entrada al modo plan.
func planEntryDocument(deps *Deps, budget int) string {
	lang := ""
	if deps != nil && deps.SettingsRepo != nil {
		lang = deps.SettingsRepo.Read(deps.Root).Language
	}
	method := planMethod
	if lang != "" {
		if tmpl, err := getCatalog().GetTemplate(lang, "atomic_plan"); err == nil && tmpl != "" {
			method = tmpl
		}
	}
	context, err := contextBuilderForLang(deps, lang).Build()
	if err != nil {
		context = "> Historial del proyecto no disponible (" + err.Error() + "): llama a get_plan_context() para reintentarlo."
	} else if contextAlreadyDelivered(deps, context) {
		context = planDocMemoryDelivered
	}
	return domain.AdjustPlanDocumentToBudget(method, context, budget)
}

const planDocMemoryDelivered = "> La memoria del proyecto ya se entregó al iniciar esta sesión; " +
	"si la necesitas de nuevo, llama a get_plan_context(full=true)."

// contextAlreadyDelivered dice si el registro de entregas de la sesión anota
// exactamente este documento de contexto como ya entregado.
func contextAlreadyDelivered(deps *Deps, ctx string) bool {
	if deps == nil || deps.DeliveryLog == nil {
		return false
	}
	hash, ok := deps.DeliveryLog.Last(ports.DeliveryContext)
	return ok && hash == usecases.HashDeContenido(ctx)
}

// hookPlanEntered implementa `mem hook plan-entered`: el borde de entrada al
// modo plan atómico (feature 019, Historia 2 — mejor esfuerzo).
func (hc *hookContext) hookPlanEntered(args []string) {
	deps := hc.deps
	raw := hc.readStdinRaw()
	payload, _ := parseHookPayload(raw)
	dialect := detectDialect(payload, emitFlagValue(args))

	silence := func() {
		hc.emit(renderEnteredDocument(dialect, ""))
	}

	recordPlanEntryActivity(deps)

	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		silence()
		return
	}
	if deps.SettingsRepo.Read(root).AtomicPlanDisabled {
		silence()
		return
	}

	planEpisodeReset(root) // entrar en modo plan abre un episodio nuevo

	marker := planEnteredMarkerPath(deps, root)
	if _, statErr := os.Stat(marker); statErr == nil {
		// Ya se emitió el documento completo esta sesión (FR-008): un
		// recordatorio corto basta, sin volver a saturar la conversación.
		hc.emit(renderEnteredDocument(dialect, planEnteredShortReminder))
		return
	}
	if !claimPlanEntryMarker(deps, root) {
		hc.emit(renderEnteredDocument(dialect, planEntryUnmarkedReminder))
		return
	}

	budget := defaultPlanEnteredBudget
	if b := budgetFlagValue(args); b > 0 {
		budget = b
	}
	hc.emit(renderEnteredDocument(dialect, planEntryDocument(deps, budget)))
}
