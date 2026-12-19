package cli

import (
	"fmt"
	"os"
	"strings"

	"mem/application/usecases"
	"mem/domain"
)

// hookPreCompact se ejecuta ANTES de la compactación del contexto. Es el
// registro legado: su salida es justo lo que la compactación resume/descarta,
// por eso el mecanismo vigente es hookPostCompact (SessionStart matcher=compact),
// cuya salida sobrevive a la compactación. Se conserva el handler para
// instalaciones anteriores que aún lo tengan registrado.
func (hc *hookContext) hookPreCompact() {
	resetDeliveries(hc.deps) // lo entregado antes de compactar se pierde (FR-019)
	printRecoveryAndContext(hc.deps)
}

// postCompactPlanMarkers son los marcadores que la compactación borra para que
// el siguiente prompt vuelva a llevar el bootstrap y el recordatorio de plan:
// el de sesión (re-materializa las tools), el del documento de plan, el del
// recordatorio (FR-008) y la ventana de palabras clave de Codex (HCD-077).
func postCompactPlanMarkers(deps *Deps, root string) []string {
	return []string{
		sessionMarkerPath(deps, root),
		planEnteredMarkerPath(deps, root),
		planReminderMarkerPath(root),
		planKeywordWindowPath(root),
	}
}

// hookPostCompact corre DESPUÉS de la compactación (SessionStart matcher=compact).
// A diferencia de PreCompact, su salida sobrevive a la compactación: re-inyecta
// las instrucciones de recuperación + el contexto previo, y borra el marcador de
// sesión para que el siguiente user-prompt-submit re-materialice las tools MCP
// diferidas (que la compactación descarta) vía el bootstrap de ToolSearch.
func (hc *hookContext) hookPostCompact() {
	// El payload trae la conversación compactada: se adopta antes de tocar su
	// sesión y sus entregas (HCD-036).
	_ = hc.readStdin()
	if root, err := hc.deps.ProjectRepo.FindRoot(); err == nil {
		for _, p := range postCompactPlanMarkers(hc.deps, root) {
			_ = os.Remove(p)
		}
		footprintReset(root)                        // tras compactar, la huella cuenta desde cero
		_ = os.Remove(pendingAgentNoticePath(root)) // el aviso de US4 también arranca de cero
		_ = os.Remove(octopusEmittedPath(root))     // y la regla de Octopus se vuelve a comunicar (FR-008a)
		ensureActiveSession(hc.deps, root)          // R4: sin esto, toda memoria guardada tras
		// compactar quedaba sin sesión asociada (ver dominio de RecoverySteps).
	}
	// Tras compactar, el agente perdió lo entregado: get_context y
	// get_plan_context deben volver a entregarlo completo (FR-019).
	resetDeliveries(hc.deps)
	printRecoveryAndContext(hc.deps)
}

// hookCompactionContext implementa `mem hook compaction-context` (feature
// 030, US1, capacidad C1): lo usan las integraciones que pueden aportar texto
// al compresor ANTES de compactar (contracts/hooks.md). Emite el contexto de
// la sesión activa —si hay una— seguido de la orden de persistir el resumen.
// A diferencia de post-compact, NO toca estado (ni abre sesión, ni resetea
// marcadores): esta llamada ocurre antes de que la compactación exista.
func (hc *hookContext) hookCompactionContext() {
	deps := hc.deps
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		fmt.Print(domain.CompactorPersistOrder)
		return
	}
	project := deps.ProjectRepo.Key(root)
	budget := 0
	if deps.SettingsRepo != nil {
		budget = deps.SettingsRepo.Read(root).Budget
	}

	var compactCtx string
	if deps.SessionRepo != nil && deps.SessionMemories != nil {
		compactCtx, _ = usecases.BuildCompactionContext(deps.SessionRepo, deps.SessionMemories, project, compactionContextBudget(budget))
	}

	if compactCtx != "" {
		fmt.Print(compactCtx)
		fmt.Print("\n")
	}
	fmt.Print(domain.CompactorPersistOrder)
}

// hookCompactSummary implementa `mem hook compact-summary` (feature 030, US2,
// capacidad C6): lo usan las integraciones que reciben el resumen compactado
// del propio cliente (contracts/hooks.md). Acepta tanto "compact_summary"
// (el campo del cliente, p. ej. PostCompact de Claude Code) como "summary"
// (forma neutral para integraciones que no lo tienen). Si llegan ambas, gana
// "compact_summary" salvo que venga en blanco, en cuyo caso se usa "summary".
// Un resumen vacío no hace nada — nunca crea una sesión ni persiste ruido.
func (hc *hookContext) hookCompactSummary(args []string) {
	deps := hc.deps
	dialect := dialectClaude
	if v := emitFlagValue(args); isKnownDialect(v) {
		dialect = hookDialect(v)
	}

	summary := ""
	if payload := hc.readStdin(); payload != nil {
		for _, key := range []string{"compact_summary", "summary"} {
			if s, ok := payload[key].(string); ok && strings.TrimSpace(s) != "" {
				summary = s
				break
			}
		}
	}

	if strings.TrimSpace(summary) != "" {
		if root, err := deps.ProjectRepo.FindRoot(); err == nil {
			project := deps.ProjectRepo.Key(root)
			sess, err := deps.SessionRepo.Active(project)
			if err == nil && sess == nil {
				sess, err = deps.SessionRepo.Start(project)
			}
			if err == nil && sess != nil && deps.SessionSummaries != nil {
				_ = deps.SessionSummaries.UpdateSummary(sess.ID, summary)
			}
		}
	}

	if dialect == dialectJSON {
		fmt.Print("{}")
	}
}

// compactionContextBudgetFraction es la parte del presupuesto de arranque que
// se reserva para el contexto de compactación (feature 030, research.md R7):
// deja el resto para los pasos de recuperación (nunca se recortan) y el
// contexto de proyecto en modo índice.
const compactionContextBudgetFraction = 0.40

// compactionContextBudget calcula el tope del contexto de compactación a
// partir del presupuesto de arranque. <=0 se propaga como "sin límite",
// misma semántica que Settings.Budget (spec 008, FR-004).
func compactionContextBudget(arranqueBudget int) int {
	if arranqueBudget <= 0 {
		return 0
	}
	return int(float64(arranqueBudget) * compactionContextBudgetFraction)
}

// printRecoveryAndContext imprime, en orden, los pasos de recuperación
// (domain.RecoverySteps), la memoria de la sesión activa acotada a esta
// sesión (US1) y el contexto de proyecto en modo índice — compartido por los
// hooks de pre y post compactación. El orden importa: recuperación primero
// (nunca se recorta), sesión después (lo más específico y accionable),
// proyecto al final (lo más genérico).
func printRecoveryAndContext(deps *Deps) {
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		fmt.Print(domain.RecoverySteps)
		return
	}
	project := deps.ProjectRepo.Key(root)

	budget := 0
	if deps.SettingsRepo != nil {
		budget = deps.SettingsRepo.Read(root).Budget
	}

	// Mismo tope que el arranque (feature 035, FR-004): esta salida también es
	// contexto inyectado por SessionStart. La recuperación nunca se recorta.
	sections := []domain.HookSection{{Name: "recovery", Priority: domain.HookPriorityProtocol, Text: domain.RecoverySteps}}
	if deps.SessionRepo != nil && deps.SessionMemories != nil {
		compactCtx, err := usecases.BuildCompactionContext(deps.SessionRepo, deps.SessionMemories, project, compactionContextBudget(budget))
		if err == nil && compactCtx != "" {
			sections = append(sections, domain.HookSection{Name: "session", Priority: domain.HookPriorityPlan,
				Text: compressDeliveredContext(deps, compactCtx), Trimmable: true})
		}
	}

	builder := deps.CompactContextBuilder
	if builder == nil {
		builder = deps.ContextBuilder
	}
	if builder != nil {
		if ctx, err := builder.Build(); err == nil && ctx != "" {
			sections = append(sections, domain.HookSection{Name: "memory", Priority: domain.HookPriorityMemory,
				Text: "Contexto de la sesión previa:\n" + compressDeliveredContext(deps, ctx), Trimmable: true})
		}
	}
	out, _ := fitHookSections(deps, agentOfDialect(sessionStartDialect(nil, os.Getenv)), sections)
	fmt.Print(out)
}
