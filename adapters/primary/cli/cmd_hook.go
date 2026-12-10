package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"mem/adapters/primary/cli/clikit"
	"mem/adapters/primary/setup"
	"mem/adapters/secondary/persistence"
	"mem/application/ports"
	"mem/application/usecases"
	"mem/domain"
	"mem/version"
)

// backupKeepEnvOverride permite ajustar cuántos snapshots automáticos de
// backup se retienen por proyecto (specs/009-mitigacion-riesgos, Historia de
// Usuario 1). Mismo patrón que dataHomeEnvOverride en globalstore.go: una
// constante + os.Getenv leída en el punto de uso, sin struct de config nueva.
const backupKeepEnvOverride = "GOMEMORY_BACKUP_KEEP"
const defaultBackupKeep = 10

// CmdHook es el entrypoint portable de los hooks de agentes.
//
// Reemplaza los scripts bash + curl (session-start.sh, session-stop.sh,
// post-compaction.sh, user-prompt-submit.sh) por un único binario que habla
// directo a los repositorios, sin servidor HTTP ni dependencias de shell.
// Funciona igual en Linux, macOS y Windows.
//
// Regla de oro: un hook NUNCA debe abortar el arranque del agente. Ante
// cualquier error se sale con código 0 y, como mucho, sin salida.
func CmdHook(deps *Deps, args []string) {
	if len(args) == 0 {
		// Sin evento: no romper nada.
		os.Exit(0)
	}
	// Cada payload que lea el handler fija la conversación del proceso
	// (HCD-036): ver readHookStdin.
	hookDeps = deps

	if reentryGuardedEvents[args[0]] {
		dropDuplicateHook(deps, args[0], args[1:])
		// Los handlers protegidos retornan a CmdHook: publicamos el recibo solo
		// tras completarlos y liberamos el lock al salir.
		defer releaseHookLockForEvent(deps, args[0])
	}

	switch args[0] {
	case "session-start":
		hookSessionStart(deps, args[1:])
	case "session-end":
		hookSessionEnd(deps)
	case "pre-compact":
		hookPreCompact(deps)
	case "post-compact":
		hookPostCompact(deps)
	case "compaction-context":
		hookCompactionContext(deps)
	case "compact-summary":
		hookCompactSummary(deps, args[1:])
	case "user-prompt-submit":
		hookUserPromptSubmit(deps, args[1:])
	case "nudge":
		hookNudge(deps, args[1:])
	case "octopus-delegation-policy":
		hookOctopusDelegationPolicy(deps, args[1:])
	case "channel-fired":
		hookChannelActivity(deps, args[1:], "")
	case "channel-error":
		hookChannelActivity(deps, args[1:], firstOr(args, 4, "fallo sin descripción"))
	case "turn-end":
		hookTurnEnd(deps, args[1:])
	case "subagent-start":
		hookSubagentStart(deps, args[1:])
	case "subagent-stop":
		hookSubagentStop(deps, args[1:])
	case "plan-approved":
		hookPlanApproved(deps)
	case "plan-guard":
		hookPlanGuard(deps, args[1:])
	case "plan-entered":
		hookPlanEntered(deps, args[1:])
	case "socratica-decide":
		hookSocraticaDecide(deps)
	case "prompt":
		hookPrompt(deps)
	case "agent-notice":
		hookAgentNotice(deps)
	case "tool-output":
		hookToolOutput(deps, args[1:])
	case "expand":
		hookExpand(deps, args[1:])
	case "agy":
		hookAgy(args[1:])
	default:
		// Evento desconocido: salida vacía, sin error.
		os.Exit(0)
	}
	if reentryGuardedEvents[args[0]] {
		markHookCompletedForEvent(deps, args[0])
	}
}

// sessionMarkerPath es el archivo que marca que el recordatorio de protocolo
// ya se inyectó en la sesión actual (ver hookUserPromptSubmit). Debe borrarse
// en cada nuevo arranque de sesión para que el recordatorio vuelva a
// inyectarse una vez por sesión, no una sola vez en toda la vida del proyecto.
func sessionMarkerPath(deps *Deps, root string) string {
	return perConversationPathIn(root, deps.ProjectRepo.MemDir(), ".session-tools-injected")
}

// planEnteredMarkerPath marca si el documento completo de plan-entered
// (feature 019, Historia 2) ya se emitió en la sesión actual (FR-008:
// reentrar en modo plan no debe repetir el bloque completo). Se borra en los
// mismos puntos que sessionMarkerPath — sesión nueva o tras compactar — para
// que "una vez por sesión" sea consistente con el bootstrap de ToolSearch.
func planEnteredMarkerPath(deps *Deps, root string) string {
	return perConversationPathIn(root, deps.ProjectRepo.MemDir(), ".plan-entered-emitted")
}

// hookSessionStart inicia (si no existe) la sesión activa e inyecta el
// contexto de sesiones previas como additionalContext del agente.
func hookSessionStart(deps *Deps, args []string) {
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		return // No se pudo resolver el directorio de trabajo: nada que hacer.
	}
	project := deps.ProjectRepo.Key(root)

	// Conversación nueva (session_id distinto) → estado por turno desde cero y
	// rotación de la sesión inactiva; una reanudación no reinicia nada (feature
	// 035, FR-016/FR-017). Los matchers del host ya separan la compactación,
	// que va a post-compact.
	payload := readHookStdin()
	convID, _ := payload["session_id"].(string)
	// El host abre, reanuda o limpia una conversación: se enlaza con ella para
	// que su MCP y su CLI la encuentren (HCD-036, Q1).
	adoptHookConversation(deps, payload, true)
	if convID == "" {
		// SessionStart es un borde explícito del host. Sin id no podemos
		// compararlo con el anterior; abrir uno local evita heredar avisos y
		// relojes. Una reanudación señalada como tal conserva la conversación.
		if source, _ := payload["source"].(string); source != "resume" {
			_ = os.Remove(conversationPath(root))
		}
	}
	beginConversation(deps, root, convID)

	active, _ := deps.SessionRepo.Active(project)
	if active == nil {
		active, _ = deps.SessionRepo.Start(project)
	}

	// Nueva sesión: el recordatorio del protocolo debe volver a inyectarse en
	// el primer prompt (best-effort; si no existe, os.Remove no falla nada).
	_ = os.Remove(sessionMarkerPath(deps, root))
	_ = os.Remove(planEnteredMarkerPath(deps, root))

	// Una copia local de gomemory se retira en cuanto hay un global (FR-003):
	// es lo que deja a todos los proyectos en la misma versión. Best-effort:
	// si falla, el hook sigue igual y no se anuncia nada (FR-004).
	var avisos []string
	if global, ok := resolveGlobalBinary(root); ok {
		if c, retired, _ := retireLocalCopy(root, global); retired {
			avisos = append(avisos, retiredNotice(c, global))
		}
	}

	sessionID := ""
	if active != nil {
		sessionID = active.ID
	}
	mark := updateNoticeForSession(deps, root, sessionID)
	if mark != nil {
		avisos = append(avisos, mark.notice)
	}
	// Hooks de gomemory en el ámbito de usuario y en el de proyecto: cada evento
	// corre dos veces (feature 035, FR-001a). Solo se avisa a la persona; la
	// configuración del host nunca se reescribe durante el arranque.
	if home, err := os.UserHomeDir(); err == nil {
		if dups := setup.DuplicateClaudeHookSubs(home, root); len(dups) > 0 {
			avisos = append(avisos, duplicateHooksNotice(dups))
		}
	}

	// El contexto se ajusta al tope del canal (FR-004): por encima, Claude Code
	// solo le mostraba al modelo una vista previa de 2 KB. Cuando no cabe,
	// entregaContextoDeArranque solo anota lo que este recorte deja pasar
	// (C-002 de acr_961a1676, HCD-037).
	dialect := sessionStartDialect(args, os.Getenv)
	limit := sessionStartLimit(deps, root, args)
	agent := agentOfDialect(dialect)
	if hookAgentFlag(args) != "" {
		agent = hookAgentFlag(args)
	}
	ctx, _ := fitHookSectionsLimit(deps, agent, arranqueSections(entregaContextoDeArranqueLimit(deps, limit)), limit)
	if out := renderSessionStart(dialect, ctx, avisos); out != "" {
		fmt.Print(out)
	}
	if mark != nil {
		_ = writeUpdateNotice(root, mark.UpdateNotice)
	}
	return
}

// duplicateHooksNotice es el aviso a la persona cuando los hooks de gomemory
// están registrados en ambos ámbitos de Claude Code.
func duplicateHooksNotice(subs []string) string {
	return "gomemory: hooks duplicados en usuario y proyecto (cada evento corre dos veces: " +
		strings.Join(subs, ", ") + "). Corrígelo con: mem update"
}

type pendingUpdateNotice struct {
	domain.UpdateNotice
	notice string
}

// updateNoticeForSession decide el aviso de versión nueva de esta sesión
// (FR-028…FR-031) y, si la caché venció, lanza la consulta en segundo plano:
// session-start nunca espera a la red (SC-006). Desactivado, ni consulta ni
// avisa (SC-008).
func updateNoticeForSession(deps *Deps, root, sessionID string) *pendingUpdateNotice {
	if updateCheckDisabled(root) {
		return nil
	}
	ctx := context.Background()
	cache, ok := updateCheckRepoOf(deps).Read(ctx)
	d := usecases.DecideUpdateNotice(usecases.UpdateNoticeInput{
		Current:    version.Version,
		Cache:      cache,
		CacheOK:    ok,
		Now:        time.Now(),
		LastNotice: readUpdateNotice(root),
		SessionID:  sessionID,
	})
	if d.RefreshNeeded {
		spawnUpdateCheck(root)
	}
	if d.Notice == "" || d.Mark == nil {
		return nil
	}
	return &pendingUpdateNotice{UpdateNotice: *d.Mark, notice: d.Notice}
}

func readUpdateNotice(root string) domain.UpdateNotice {
	var n domain.UpdateNotice
	if data, err := os.ReadFile(updateNoticePath(root)); err == nil {
		_ = json.Unmarshal(data, &n)
	}
	return n
}

func writeUpdateNotice(root string, n domain.UpdateNotice) error {
	data, err := json.Marshal(n)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(updateNoticePath(root)), 0o700); err != nil {
		return err
	}
	return os.WriteFile(updateNoticePath(root), data, 0o600)
}

// arranqueSections son las secciones que emite el arranque. Las comparten
// hookSessionStart, que las ajusta al tope, y entregaContextoDeArranque, que
// reproduce ese mismo ajuste para saber qué llegó entero (HCD-037).
func arranqueSections(memory string) []domain.HookSection {
	return []domain.HookSection{{Name: "memory", Priority: domain.HookPriorityMemory, Text: memory, Trimmable: true}}
}

// entregaContextoDeArranque construye el contexto de la sesión y deja constancia
// de la entrega. Devuelve "" cuando no hay nada que emitir.
//
// Anotar la entrega es lo que permite a get_plan_context no reenviar el mismo
// historial en esta sesión (feature 023, FR-006), igual que ya hacen el handler
// MCP de get_context y `mem context`. Sin esta anotación la supresión no se
// aplicaba NUNCA en uso real: la entrega dominante es este hook —479 llamadas
// por canal cli contra 88 por mcp en un proyecto medido—, así que la guarda se
// quedaba sin nada con que comparar y el historial completo viajaba dos veces
// en la misma sesión.
//
// Vive fuera de hookSessionStart, que termina en os.Exit, para poder verificarla.
func entregaContextoDeArranque(deps *Deps) string {
	return entregaContextoDeArranqueLimit(deps, domain.HookInlineContextMaxChars)
}

// entregaContextoDeArranqueLimit anota lo que deja pasar un tope propio (el de
// Codex con codex_context_budget, HCD-076); con el tope del canal es idéntica.
func entregaContextoDeArranqueLimit(deps *Deps, limit int) string {
	ctx, err := deps.ContextBuilder.Build()
	if err != nil || ctx == "" {
		return ""
	}
	resetDeliveries(deps)
	out := compressDeliveredContext(deps, ctx)
	// Una salida mayor que el tope del canal se recorta. Darla entera por
	// entregada haría que get_context y get_plan_context devolvieran marcadores
	// de lo que el agente nunca leyó (C-002 de acr_961a1676), así que solo se
	// anotan las entradas que el recorte deja pasar completas, y el canal no se
	// registra (HCD-037). El tope se mide en caracteres, no en bytes (C-001 de
	// acr_6793454b).
	if utf8.RuneCountInString(out) > limit {
		visible, _ := domain.FitHookOutput(arranqueSections(out), limit)
		markVisibleDelivered(deps, ctx, visible)
		return out
	}
	if deps.DeliveryLog != nil {
		_ = deps.DeliveryLog.Record(ports.DeliveryContext, usecases.HashDeContenido(ctx))
	}
	// Arranque: el agente recibe el contexto completo, así que el registro de
	// la sesión se vacía y se anota todo como entregado (FR-019). El hash del
	// canal se registra sobre el documento crudo (I1).
	markContextDelivered(deps, ctx)
	return out
}

// hookSessionEnd cierra la sesión activa como red de seguridad. El resumen
// rico lo aporta el modelo llamando a end_session; aquí solo se garantiza el
// cierre. Acepta un resumen opcional vía payload JSON en stdin.
func hookSessionEnd(deps *Deps) {
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		os.Exit(0)
	}
	project := deps.ProjectRepo.Key(root)
	// El payload va primero: trae la conversación que se cierra (HCD-036).
	payload := readHookStdin()

	// Best-effort defensivo: cubre compactación/cierre sin un session-start
	// intermedio, para que el próximo primer prompt vuelva a inyectar el
	// recordatorio del protocolo.
	_ = os.Remove(sessionMarkerPath(deps, root))
	endConversation(root)

	if endOwnSession(deps, project, payload) {
		backupSessionSnapshot(deps, project)
	}
	os.Exit(0)
}

// endOwnSession cierra la sesión de la conversación del payload, nunca la de
// otro agente del proyecto (HCD-036, C-04). Devuelve si cerró alguna.
func endOwnSession(deps *Deps, project string, payload map[string]any) bool {
	adoptHookConversation(deps, payload, false)
	active, err := deps.SessionRepo.Active(project)
	if err != nil || active == nil {
		return false // Sin sesión activa: nada que cerrar.
	}
	summary, _ := payload["summary"].(string)
	return deps.SessionRepo.End(active.ID, summary) == nil
}

// hookDeps son las dependencias del hook en curso; readHookStdin las usa para
// adoptar la conversación del payload en cuanto se lee.
var hookDeps *Deps

// adoptHookConversation fija la conversación del proceso con el session_id del
// payload (HCD-036). publish la enlaza además con su host: solo SessionStart,
// que es cuando el host abre, reanuda o limpia una conversación.
func adoptHookConversation(deps *Deps, payload map[string]any, publish bool) {
	id, _ := payload["session_id"].(string)
	if deps == nil || strings.TrimSpace(id) == "" {
		return
	}
	if deps.Conversation != nil {
		deps.Conversation.Adopt(id)
	}
	if publish && deps.HostBinding != nil {
		_ = deps.HostBinding.Publish(id)
	}
}

// backupSessionSnapshot genera, en modo best-effort, un snapshot automático de
// memorias+relaciones al cerrar sesión (specs/009-mitigacion-riesgos, Historia
// de Usuario 1: mitigar la ausencia de backup entre máquinas). Cualquier error
// se descarta en silencio — regla de oro de este archivo: un hook nunca debe
// abortar ni retrasar el cierre de sesión.
func backupSessionSnapshot(deps *Deps, project string) {
	dir, err := persistence.BackupDir(project)
	if err != nil {
		return
	}

	keep := defaultBackupKeep
	if v := os.Getenv(backupKeepEnvOverride); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			keep = n
		}
	}

	_, _ = usecases.CreateSnapshot(deps.MemoryRepo, deps.RelationRepo, project, dir, keep)
}

// hookPreCompact se ejecuta ANTES de la compactación del contexto. Es el
// registro legado: su salida es justo lo que la compactación resume/descarta,
// por eso el mecanismo vigente es hookPostCompact (SessionStart matcher=compact),
// cuya salida sobrevive a la compactación. Se conserva el handler para
// instalaciones anteriores que aún lo tengan registrado.
func hookPreCompact(deps *Deps) {
	resetDeliveries(deps) // lo entregado antes de compactar se pierde (FR-019)
	printRecoveryAndContext(deps)
	os.Exit(0)
}

// hookPostCompact corre DESPUÉS de la compactación (SessionStart matcher=compact).
// A diferencia de PreCompact, su salida sobrevive a la compactación: re-inyecta
// las instrucciones de recuperación + el contexto previo, y borra el marcador de
// sesión para que el siguiente user-prompt-submit re-materialice las tools MCP
// diferidas (que la compactación descarta) vía el bootstrap de ToolSearch.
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

func hookPostCompact(deps *Deps) {
	// El payload trae la conversación compactada: se adopta antes de tocar su
	// sesión y sus entregas (HCD-036).
	_ = readHookStdin()
	if root, err := deps.ProjectRepo.FindRoot(); err == nil {
		for _, p := range postCompactPlanMarkers(deps, root) {
			_ = os.Remove(p)
		}
		footprintReset(root)                        // tras compactar, la huella cuenta desde cero
		_ = os.Remove(pendingAgentNoticePath(root)) // el aviso de US4 también arranca de cero
		_ = os.Remove(octopusEmittedPath(root))     // y la regla de Octopus se vuelve a comunicar (FR-008a)
		ensureActiveSession(deps, root)             // R4: sin esto, toda memoria guardada tras
		// compactar quedaba sin sesión asociada (ver dominio de RecoverySteps).
	}
	// Tras compactar, el agente perdió lo entregado: get_context y
	// get_plan_context deben volver a entregarlo completo (FR-019).
	resetDeliveries(deps)
	printRecoveryAndContext(deps)
	os.Exit(0)
}

// hookCompactionContext implementa `mem hook compaction-context` (feature
// 030, US1, capacidad C1): lo usan las integraciones que pueden aportar texto
// al compresor ANTES de compactar (contracts/hooks.md). Emite el contexto de
// la sesión activa —si hay una— seguido de la orden de persistir el resumen.
// A diferencia de post-compact, NO toca estado (ni abre sesión, ni resetea
// marcadores): esta llamada ocurre antes de que la compactación exista.
func hookCompactionContext(deps *Deps) {
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		fmt.Print(domain.CompactorPersistOrder)
		os.Exit(0)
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
	os.Exit(0)
}

// hookCompactSummary implementa `mem hook compact-summary` (feature 030, US2,
// capacidad C6): lo usan las integraciones que reciben el resumen compactado
// del propio cliente (contracts/hooks.md). Acepta tanto "compact_summary"
// (el campo del cliente, p. ej. PostCompact de Claude Code) como "summary"
// (forma neutral para integraciones que no lo tienen). Si llegan ambas, gana
// "compact_summary" salvo que venga en blanco, en cuyo caso se usa "summary".
// Un resumen vacío no hace nada — nunca crea una sesión ni persiste ruido.
func hookCompactSummary(deps *Deps, args []string) {
	dialect := dialectClaude
	if v := emitFlagValue(args); isKnownDialect(v) {
		dialect = hookDialect(v)
	}

	summary := ""
	if payload := readHookStdin(); payload != nil {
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
	os.Exit(0)
}

// ensureActiveSession abre una sesión si no hay ninguna activa. Existe porque
// la recuperación tras compactar pedía end_session() —que CIERRA la
// sesión— y nada la reabría: toda memoria guardada después de la primera
// compactación quedaba con session_id vacío (feature 030, research.md R4).
// Best-effort: un fallo aquí no debe impedir imprimir la recuperación.
func ensureActiveSession(deps *Deps, root string) {
	project := deps.ProjectRepo.Key(root)
	if active, _ := deps.SessionRepo.Active(project); active == nil {
		_, _ = deps.SessionRepo.Start(project)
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

// hookUserPromptSubmit corre en cada prompt del usuario. En el primer prompt
// de la sesión inyecta el bootstrap de tools y un recordatorio del protocolo
// de memoria; en los siguientes es pasivo para no agregar overhead.
func hookUserPromptSubmit(deps *Deps, args []string) {
	// El dialecto se resuelve ANTES de cualquier salida, incluida la de fallo:
	// un `{}` impreso a un agente que lee stdout como contexto le inyectaría
	// esas dos llaves como si fueran una instrucción.
	//
	// El defecto es Claude y NO el neutral de detectDialect: Claude Code y Codex
	// validan el sobre JSON del protocolo de hooks. Los adaptadores que reciben
	// texto plano deben pedirlo explícitamente con --emit=text.
	dialect := dialectClaude
	if v := emitFlagValue(args); isKnownDialect(v) {
		dialect = hookDialect(v)
	}

	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		writeHookOutput(renderPromptContext(dialect, ""))
		return
	}
	project := deps.ProjectRepo.Key(root)

	// Provenance: persistir el prompt de este turno en la sesión activa para que
	// InsertMemory lo adjunte a lo que se guarde. Transversal con OpenCode, que
	// hace lo mismo vía `mem hook prompt` desde su evento chat.message.
	//
	// El payload se lee una sola vez: además del prompt trae permission_mode, la
	// única señal de una entrada a plan hecha con Shift+Tab.
	payload := readHookStdin()
	prompt, _ := payload["prompt"].(string)
	// Socratica decide una sola vez por turno: la marca de despacho se
	// consume al clasificar, así que procedencia y directiva comparten
	// resultado (feature 039, US6).
	socratica := classifySocraticaPrompt(deps, project, agentOfDialect(dialect), usecases.PromptSignals{Text: prompt, DispatchID: os.Getenv(socraticaDispatchEnv)})
	if strings.TrimSpace(prompt) != "" {
		recordPromptProvenance(deps, project, prompt, socratica)
	}
	// Codex se identifica por --agent codex, no por el dialecto (HCD-077).
	codex := hookAgentFlag(args) == "codex"
	planDoc, planEntered := planEntryFromPromptFor(deps, root, planEntryPayloadFor(root, codex, payload), promptHookAgent(args, dialect))

	marker := sessionMarkerPath(deps, root)
	if _, err := os.Stat(marker); err == nil {
		// Prompts subsiguientes: ya no son mudos. Si el agente lleva rato sin
		// guardar nada real, se le recuerda (con debounce) que llame a
		// save_memory; si no toca, salida pasiva.
		//
		// Va en additionalContext, NO en systemMessage: systemMessage es un
		// aviso que Claude Code muestra SOLO al humano en la terminal, nunca se
		// inyecta en el contexto del modelo (confirmado contra la documentación
		// oficial de hooks). saveNudgeMessage está escrito en segunda persona
		// dirigido al agente ("llama a save_memory ahora") — con systemMessage
		// el agente jamás lo veía, así que el recordatorio de guardado nunca
		// llegaba a aplicarse, solo se mostraba en la UI del usuario.
		var sections []domain.HookSection
		// Aviso de preparación pendiente (feature 030, US4): lo dejó turn-end
		// en un dialecto sin canal doble en el mismo fin de turno. Va primero
		// —es lo más urgente si el turno anterior cruzó el umbral— y se
		// consume una sola vez.
		if msg, ok := consumePendingAgentNotice(root); ok {
			sections = append(sections, domain.HookSection{Name: "notice", Priority: domain.HookPriorityOctopus + 5, Text: msg})
		}
		if planEntered {
			sections = append(sections, domain.HookSection{Name: "plan", Priority: domain.HookPriorityPlan, Text: planDoc, Trimmable: true})
		}
		// Aprobación nativa de un artefacto en agy (HCD-099): la compuerta HCD
		// sustituye al recordatorio de plan, que en ese turno ya no aplica.
		gate, gated := agyApprovalGateSection(dialect, payload, deps.SettingsRepo.Read(root).Language)
		if gated {
			sections = append(sections, gate)
		}
		if msg, ok := computeSaveNudge(deps, root, project); ok {
			sections = append(sections, domain.HookSection{Name: "nudge", Priority: domain.HookPriorityMemory, Text: msg})
		}
		// Recordatorio de modo plan (feature 019, Historia 2). Como
		// additionalContext se acumula en el historial, no se repite en cada
		// turno donde hay otra señal: Claude Code (permission_mode) al inicio,
		// tras compactar y al entrar en plan (feature 035, FR-008); Codex por
		// palabras clave mientras no tenga señal verificada (HCD-077). Los
		// demás dialectos sin señal lo siguen recibiendo en cada turno. Sobra
		// en el turno que ya entregó el documento completo.
		if msg, ok := computePlanModeReminderWithLang(deps.SettingsRepo.Read(root).Language, deps.SettingsRepo.Read(root).AtomicPlanDisabled); ok && !planEntered && !gated {
			if subsequentPlanReminder(root, dialect, codex, payload, prompt) {
				sections = append(sections, domain.HookSection{Name: "plan_reminder", Priority: domain.HookPriorityPlan, Text: msg})
			}
		} else if planEntered {
			_ = writeHookMarker(planReminderMarkerPath(root))
		}
		// Regla de delegación de Octopus (ACR 029, C-002: activarla a mitad de
		// sesión debe llegar al agente raíz). user-prompt-submit se acumula en
		// el historial, así que se emite cuando cambia la activación, no en cada
		// turno (feature 035, FR-008a).
		if msg, ok := octopusDelegationReminderOnChange(root, deps.SettingsRepo.Read(root).OctopusEnabled); ok {
			sections = append(sections, domain.HookSection{Name: "octopus", Priority: domain.HookPriorityOctopus, Text: msg})
		}
		sections = appendSocraticaSection(sections, socratica)

		writeHookOutput(renderPromptContext(dialect, fitPromptSections(deps, dialect, sections)))
		return
	}

	// Primer prompt de la sesión: forzar la carga de las tools MCP diferidas y
	// el recordatorio del protocolo, ambos en additionalContext (lo único que
	// Claude Code inyecta en el contexto del modelo). El bootstrap de ToolSearch
	// vivía antes en "systemMessage", que Claude Code muestra SOLO al humano en
	// la terminal y NUNCA inyecta en el contexto del modelo (confirmado contra
	// la documentación oficial de hooks) — por eso el agente nunca ejecutaba el
	// ToolSearch forzado ni materializaba el grafo de código automáticamente:
	// la instrucción "PRIMERA ACCIÓN — ejecuta este ToolSearch AHORA" jamás
	// llegaba a su contexto, solo aparecía como texto en la UI del usuario. El
	// campo "tools": true que se usaba antes de eso tampoco era un campo
	// soportado por Claude Code en UserPromptSubmit: era un no-op silencioso.
	//
	// Se dispara SIEMPRE aquí, sin mirar qué pide el prompt (chat, plan,
	// resumen, lo que sea): el protocolo se declara "OBLIGATORIO y SIEMPRE
	// ACTIVO" sin excepción por tipo de tarea, y materializar las tools bajo
	// demanda según el propósito detectado sería precisamente la excepción que
	// ese principio prohíbe.
	_ = writeHookMarker(marker)
	settings := deps.SettingsRepo.Read(root)
	bootstrap := firstPromptBootstrap(args, settings)
	// El bootstrap ya lleva la regla de Octopus si está activa: se anota para
	// no repetirla en los turnos siguientes salvo que cambie (FR-008a).
	recordOctopusEmitted(root, settings.OctopusEnabled)
	sections := []domain.HookSection{
		{Name: "bootstrap", Priority: domain.HookPriorityBootstrap, Text: bootstrap},
		{Name: "protocol", Priority: domain.HookPriorityProtocol, Text: getMemoryProtocolReminder(settings.Language)},
	}
	// Un aviso pendiente de ESTA conversación también se entrega en el primer
	// prompt tras el arranque: antes solo lo consumían los prompts siguientes,
	// y por eso el de una conversación cerrada aparecía en la siguiente
	// (feature 035, FR-019). Es corto y urgente: no se recorta.
	if msg, ok := consumePendingAgentNotice(root); ok {
		sections = append(sections, domain.HookSection{Name: "notice", Priority: domain.HookPriorityOctopus + 5, Text: msg})
	}
	if planEntered {
		_ = writeHookMarker(planReminderMarkerPath(root))
	}
	sections = append(sections, firstPromptPlanSections(dialect, payload, planEntered, planDoc, settings)...)
	sections = appendSocraticaSection(sections, socratica)
	// Ajustado al tope del canal (FR-004): medido en vivo, este primer prompt
	// llegaba a 12 944 caracteres en modo plan y el modelo solo veía 2 KB.
	additional, _ := fitHookSections(deps, agentOfDialect(dialect), sections)
	out := map[string]any{
		"hookSpecificOutput": map[string]any{
			"hookEventName":     "UserPromptSubmit",
			"additionalContext": additional,
		},
	}
	data, _ := json.Marshal(out)
	fmt.Print(string(data))
	return
}

// hookNudge imprime, en texto plano, los recordatorios de turno que
// correspondan (o nada). Es el punto de entrada transversal para integraciones
// que inyectan contexto por turno pero no consumen el JSON del hook de Claude
// Code —p. ej. el plugin de OpenCode, que lo invoca con `mem hook nudge` en
// CADA turno vía chat.system.transform—. Comparte la decisión con
// hookUserPromptSubmit (save-nudge) y hookTurnEnd (compact-nudge / refuerzo de
// preferencias) vía las mismas funciones compute*, así el umbral y el
// debounce son idénticos en todos los agentes.
//
// En Claude Code estos tres recordatorios viajan por eventos separados
// (UserPromptSubmit para el de guardado, Stop para compactar/preferencias)
// porque ahí sí existe un canal de additionalContext en el evento Stop. En
// OpenCode no hay un equivalente: session.idle (donde correría el chequeo de
// compactar/preferencias) ya terminó el turno y no tiene forma de inyectar
// contenido en la respuesta que el modelo ya dio. Por eso los tres se
// consolidan aquí, en el único punto de OpenCode que sí llega al modelo: el
// arranque del turno siguiente.
func hookNudge(deps *Deps, args []string) {
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		os.Exit(0)
	}
	project := deps.ProjectRepo.Key(root)

	var parts []string
	var settings ports.SettingsData
	if deps.SettingsRepo != nil {
		settings = deps.SettingsRepo.Read(root)
	}
	save, plan, compact, decision := nudgeKinds(nudgeOnlyFlag(args))
	if decision {
		parts = append(parts, decisionSaveNudge(settings.Language))
	}
	// computeSaveNudge y computeCompactNudge anotan su debounce: solo se
	// evalúan si se pidieron.
	if save {
		if msg, ok := computeSaveNudge(deps, root, project); ok {
			parts = append(parts, msg)
		}
	}
	if plan {
		if msg, ok := computePlanModeReminderWithLang(settings.Language, settings.AtomicPlanDisabled); ok {
			parts = append(parts, msg)
		}
	}
	if compact {
		if msg, ok := computeCompactNudge(root, settings.CompactThreshold); ok {
			parts = append(parts, msg)
		}
	}

	fmt.Print(strings.Join(parts, "\n\n"))
	os.Exit(0)
}

// hookTurnEnd corre al terminar cada turno del agente (hook "Stop" en Claude
// Code, evento "session.idle" en OpenCode). Registra determinísticamente —
// sin gastar tokens del agente — qué archivos se editaron y qué comandos
// corrieron en el turno recién terminado, como red de seguridad ante
// actividad que el agente no llegó a resumir con save_memory. Turnos de puro
// chat (sin ediciones ni comandos) no generan checkpoint.
func hookTurnEnd(deps *Deps, args []string) {
	// Igual que hookUserPromptSubmit, Codex valida el sobre JSON del protocolo
	// en Stop; el texto plano solo corresponde a adaptadores que lo documenten.
	dialect := dialectClaude
	if v := emitFlagValue(args); isKnownDialect(v) {
		dialect = hookDialect(v)
	}

	// Mantiene tibio el snapshot del grafo externo por turno, sin depender de
	// get_context. MaybeRefresh es fire-and-forget (proceso detached, respeta el
	// TTL de 60s + debounce): nunca bloquea el cierre del turno. Cubre Claude
	// Code (Stop) y OpenCode (session.idle), que enrutan ambos a turn-end.
	// DEBE ir ANTES de recordActivityCheckpoint: la actualización detached
	// puede continuar después de que termine este handler.
	for _, cp := range deps.CodeProviders {
		if cp != nil {
			cp.MaybeRefresh()
		}
	}

	// Recordatorio de compactación (feature 008): si la huella emitida por
	// gomemory en la sesión superó el umbral, sugiere compactar de forma NEUTRAL
	// (sin nombrar comandos de cliente) y no bloqueante. Va ANTES de
	// recordActivityCheckpoint (que consume stdin); computeCompactNudge
	// NO consume stdin, así el checkpoint sigue viendo el payload intacto.
	emitted := false
	if root, err := deps.ProjectRepo.FindRoot(); err == nil {
		settings := deps.SettingsRepo.Read(root)
		threshold := settings.CompactThreshold
		if msg, ok := computeCompactNudge(root, threshold); ok {
			// Aviso de preparación al agente (feature 030, US4): opt-in. Con la
			// opción apagada, esta rama es BYTE A BYTE la de la spec 008
			// (FR-015) — el mismo renderTurnEnd(dialect, msg, true) de siempre.
			if settings.CompactAgentNotice {
				fmt.Print(renderTurnEndAgentPrepare(dialect, msg, domain.AgentPrepareNotice))
				if dialect != dialectClaude {
					// Sin canal doble en este mismo fin de turno: el aviso al
					// agente se difiere al turno siguiente.
					writePendingAgentNotice(root)
				}
			} else {
				fmt.Print(renderTurnEnd(dialect, msg, true))
			}
			emitted = true
		}
	}
	// Codex valida la salida de Stop como JSON aun cuando el turno no generó
	// recordatorio. Un stdout vacío hace fallar el hook antes de que pueda
	// registrar el checkpoint; el objeto vacío expresa el silencio sin añadir
	// contexto al modelo.
	if !emitted && dialect == dialectJSON {
		fmt.Print("{}")
	}

	recordActivityCheckpoint(deps, "Checkpoint automático")
}

// hookSubagentStart corre al arrancar un subagente (tool Task) en Claude Code,
// ANTES de su primer prompt. Un subagente es un contexto nuevo y aislado: no
// pasa por hookSessionStart ni por la rama de "primer prompt" de
// hookUserPromptSubmit, así que sin este hook arrancaba sin el bootstrap de
// ToolSearch ni el recordatorio del protocolo — el agente principal delega
// exploración de código a un subagente (p. ej. tipo Explore) y este, al no
// saber que el grafo de código existe, recurre a grep/glob manuales. Mismo
// contenido que el primer prompt de la sesión principal, sin marker: cada
// invocación de un subagente es una sesión corta de un solo uso, no hace falta
// deduplicar entre turnos como si se repite en hookUserPromptSubmit.
//
// `mem hook subagent-start <runtime>` (agy, opencode) emite el aviso en texto
// plano para runtimes sin evento SubagentStart propio (HCD-026).
func hookSubagentStart(deps *Deps, args []string) {
	runtime := firstOr(args, 0, "")
	if strings.HasPrefix(runtime, "--") {
		runtime = ""
	}
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		if runtime == "" {
			fmt.Print("{}")
		}
		return
	}
	settings := deps.SettingsRepo.Read(root)
	if runtime != "" && runtime != "claude" {
		fmt.Print(subagentNoticeFor(runtime, !settings.CodeGraphDisabled))
		return
	}
	fmt.Print(subagentStartOutput(readHookStdin(), !settings.CodeGraphDisabled))
}

// subagentStartOutput es la respuesta de SubagentStart en Claude Code. Un
// subagente splash (agent_type, HCD-047) arranca sin nada de gomemory; los
// demás reciben el aviso mínimo de HCD-026.
func subagentStartOutput(payload map[string]any, includeCodeGraphProvider bool) string {
	if agentType, _ := payload["agent_type"].(string); domain.IsSplashAgent(agentType) {
		return "{}"
	}
	data, _ := json.Marshal(map[string]any{
		"hookSpecificOutput": map[string]any{
			"hookEventName":     "SubagentStart",
			"additionalContext": subagentNotice(includeCodeGraphProvider),
		},
	})
	return string(data)
}

// hookSubagentStop corre cuando un subagente (tool Task) termina en Claude Code.
// Captura la actividad del subagente que el hook Stop del agente principal NO
// ve: sus ediciones y comandos viven en el transcript propio del subagente —que
// este hook recibe vía transcript_path—, mientras que en el transcript principal
// el subagente aparece solo como un tool_use "Task" (que el parser de actividad
// ignora). En OpenCode no hace falta un equivalente para el checkpoint: los
// subagentes son sub-sesiones que emiten session.idle y ya los captura
// handleTurnEnd; la captura pasiva de aprendizajes (abajo) sí la envía
// explícitamente el complemento (tool.execute.after).
//
// Además del checkpoint determinista vigente, captura pasivamente (feature
// 030, US3) los ítems de la sección de aprendizajes del mensaje final del
// subagente (last_assistant_message), sin gastar tokens del agente principal.
// El payload se lee UNA sola vez y se reutiliza para ambos propósitos: stdin
// no puede leerse dos veces.
//
// Codex exige JSON válido en la salida de SubagentStop (a diferencia de
// Claude Code, que no espera nada en stdout aquí): con --emit=json se
// imprime "{}" ANTES del trabajo de captura/checkpoint, igual que hookTurnEnd
// hace con Stop.
func hookSubagentStop(deps *Deps, args []string) {
	dialect := dialectClaude
	if v := emitFlagValue(args); isKnownDialect(v) {
		dialect = hookDialect(v)
	}
	if dialect == dialectJSON {
		fmt.Print("{}")
	}

	payload := readHookStdin()

	if root, err := deps.ProjectRepo.FindRoot(); err == nil && payload != nil {
		project := deps.ProjectRepo.Key(root)
		if msg, ok := payload["last_assistant_message"].(string); ok && msg != "" {
			_, _ = usecases.CaptureLearnings(deps.MemoryRepo, deps.SessionRepo, project, msg)
		}
	}

	recordActivityCheckpointWithPayload(deps, "Checkpoint de subagente", payload)
}

// hookPlanApproved corre cuando el usuario APRUEBA un plan. Es la captura
// determinista del hueco que dejaban los demás hooks: un turno de plan mode es
// puro chat —el modelo escribe el plan y no hay ediciones ni comandos— así que el
// checkpoint de turn-end lo descarta por vacío (activity.empty()) y el nudge rara
// vez llega a tiempo. Aquí, sin gastar tokens del agente y sin depender de que
// decida guardar, se persiste el plan aprobado como memoria type=decision. El
// prompt originante (el `/plan ...`) lo adjunta InsertMemory automáticamente desde
// la sesión activa. Best-effort.
//
// Es transversal a todos los agentes (misma filosofía que turn-end/nudge/prompt):
// la lógica vive aquí en Go y cada agente la invoca con su propia señal —
//   - Claude Code: hook PostToolUse con matcher ExitPlanMode; el plan llega en
//     `tool_input.plan`. PostToolUse solo dispara si el usuario aprobó (un plan
//     rechazado no ejecuta la tool), así que solo se capturan planes aceptados.
//   - OpenCode y otros: invocan `mem hook plan-approved` con `{"plan":"..."}` en
//     stdin (campo `plan` de nivel superior), igual que `mem hook prompt`.
//
// Por eso extractPlanFromPayload acepta ambas formas del payload.
func hookPlanApproved(deps *Deps) {
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		os.Exit(0)
	}
	project := deps.ProjectRepo.Key(root)

	// Cierra el episodio de plan (feature 019, data-model.md §2): aprobar
	// el plan reinicia el contador de devoluciones de plan-guard, sin
	// importar si el resto de este hook logra extraer texto o guardar
	// memoria — la aprobación en sí misma es la señal de cierre.
	planEpisodeReset(root)

	payload := readHookStdin()
	if payload == nil {
		os.Exit(0)
	}

	plan := extractPlanFromPayload(payload)
	if plan == "" {
		os.Exit(0) // Sin texto de plan: nada que guardar.
	}

	sessionID := ""
	if sess, _ := deps.SessionRepo.Active(project); sess != nil {
		sessionID = sess.ID
	}

	mem := planMemory(project, sessionID, plan)
	_, _ = deps.MemoryRepo.Insert(&mem)
	os.Exit(0)
}

// planMemory arma la decisión de un plan aprobado con identidad explícita por
// contenido (ADM-02/03): el título deriva del primer renglón y no basta para
// distinguir planes, así que topic_key es «plan:» + 16 hex de sha256 del plan.
// Dos planes distintos coexisten y un reenvío exacto hace upsert, con o sin la
// ventana de dedup por título.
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

// extractPlanFromPayload obtiene el texto del plan del payload del hook, aceptando
// las dos formas transversales: la de Claude Code (PostToolUse anida el input de
// la tool en `tool_input`, y ExitPlanMode expone el plan en `tool_input.plan`) y
// la genérica (`plan` de nivel superior) que usan OpenCode y cualquier otro agente
// al invocar `mem hook plan-approved` con `{"plan":"..."}`. Devuelve "" si ninguna
// está presente.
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

// hookPrompt persiste el prompt del usuario del turno en curso (recibido por
// stdin como {"prompt": "..."}) en la sesión activa, para que InsertMemory lo
// adjunte como provenance a lo que se guarde. Es el punto de entrada transversal
// del guardado de prompt para integraciones que no comparten el flujo inline de
// `user-prompt-submit` de Claude Code —p. ej. el plugin de OpenCode, que lo
// invoca con `mem hook prompt` desde su evento chat.message—. Best-effort.
func hookPrompt(deps *Deps) {
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		os.Exit(0)
	}
	if prompt := promptFromStdin(); strings.TrimSpace(prompt) != "" {
		project := deps.ProjectRepo.Key(root)
		// Solo procedencia: la decisión de captura de OpenCode ya la tomó
		// `mem hook socratica-decide`, que es quien consume la marca.
		c := classifySocraticaPrompt(deps, project, "opencode", usecases.PromptSignals{Text: prompt})
		recordPromptProvenance(deps, project, prompt, c)
	}
	os.Exit(0)
}

// hookSocraticaDecide implementa `mem hook socratica-decide` para el plugin de
// OpenCode: recibe por stdin (acotado con readBounded) el prompt y las señales
// que solo el plugin conoce, y responde la decisión en JSON. El plugin aplica
// la respuesta y no contiene reglas propias (research R5, M4).
func hookSocraticaDecide(deps *Deps) {
	out := map[string]any{"capture": false, "forward": "", "forwarded": false, "directive": ""}
	defer func() {
		data, _ := json.Marshal(out)
		fmt.Println(string(data))
	}()
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		return
	}
	payload := readHookStdin()
	prompt, _ := payload["prompt"].(string)
	client, _ := payload["client"].(string)
	if client == "" {
		client = "opencode"
	}
	attachments, _ := payload["attachments"].(bool)
	busy, _ := payload["busy"].(bool)
	c := classifySocraticaPrompt(deps, deps.ProjectRepo.Key(root), client, usecases.PromptSignals{Text: prompt, Attachments: attachments, Busy: busy, DispatchID: os.Getenv(socraticaDispatchEnv)})
	out["capture"], out["forward"], out["forwarded"], out["directive"] = c.Capture, c.Forward, c.Forwarded, c.Directive
}

// socraticaDispatchEnv lleva el dispatch_id de un prompt aprobado al entorno
// del agente lanzado desde la CLI o la TUI (research R4).
const socraticaDispatchEnv = "GOMEMORY_SOCRATICA_DISPATCH"

// classifySocraticaPrompt delega toda la decisión en el caso de uso. Sin
// Socratica cableado solo se reconoce la invocación explícita. Un error
// (p. ej. ajustes inválidos) deja la intercepción apagada y se avisa por
// stderr sin bloquear el turno.
func classifySocraticaPrompt(deps *Deps, project, client string, sig usecases.PromptSignals) usecases.PromptClassification {
	if deps.Socratica == nil {
		return usecases.PromptClassification{SkipProvenance: domain.IsSocraticaInvocation(sig.Text)}
	}
	c, err := deps.Socratica.ClassifyPrompt(context.Background(), project, client, sig)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mem hook: socratica: %v\n", err)
		return usecases.PromptClassification{SkipProvenance: c.SkipProvenance}
	}
	return c
}

// recordPromptProvenance stores the turn's prompt as memory origin, except for
// Socratica turns (invocations, replies to a pending flow and captured
// prompts, FR-026). Those clear it instead: skipping the write would leave the
// previous turn's prompt as the origin of anything saved now.
func recordPromptProvenance(deps *Deps, project, prompt string, c usecases.PromptClassification) {
	if c.SkipProvenance {
		prompt = ""
	}
	_ = deps.SessionRepo.SetLastPrompt(project, prompt)
}

// appendSocraticaSection adds the capture or escape directive. It is short
// and decisive for the turn, so it is never trimmed.
func appendSocraticaSection(sections []domain.HookSection, c usecases.PromptClassification) []domain.HookSection {
	if c.Directive == "" {
		return sections
	}
	return append(sections, domain.HookSection{Name: "socratica", Priority: domain.HookPriorityProtocol + 5, Text: c.Directive})
}

// hookAgentNotice implementa `mem hook agent-notice` (feature 030, US4):
// el subcomando dedicado para integraciones que no consumen el JSON de
// user-prompt-submit (OpenCode, vía experimental.chat.system.transform).
// Emite el aviso pendiente, si hay uno, y lo consume. Texto plano, sin sobre:
// cada integración lo inyecta por su propio canal.
func hookAgentNotice(deps *Deps) {
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		os.Exit(0)
	}
	if msg, ok := consumePendingAgentNotice(root); ok {
		fmt.Print(msg)
	}
	os.Exit(0)
}

// promptFromStdin extrae el texto del prompt del payload JSON en stdin (campo
// "prompt"). Devuelve "" si no hay pipe, el parseo falla o el campo no está.
func promptFromStdin() string {
	payload := readHookStdin()
	if payload == nil {
		return ""
	}
	if s, ok := payload["prompt"].(string); ok {
		return s
	}
	return ""
}

// recordActivityCheckpoint es el cuerpo compartido de los hooks que registran un
// checkpoint de actividad (turn-end y subagent-stop). Extrae la actividad del
// transcript o del payload y, si no está vacía, la guarda como checkpoint y
// reindexa los .go tocados. Best-effort: ante cualquier error sale con código 0.
func recordActivityCheckpoint(deps *Deps, title string) {
	recordActivityCheckpointWithPayload(deps, title, readHookStdin())
}

// recordActivityCheckpointWithPayload es el cuerpo de recordActivityCheckpoint
// que acepta un payload YA LEÍDO, para llamadores que necesitan inspeccionar
// stdin antes del checkpoint (feature 030: hookSubagentStop extrae
// last_assistant_message para la captura pasiva, con el mismo payload).
// stdin no puede leerse dos veces, así que este es el único punto de entrada
// real; recordActivityCheckpoint es el atajo para quien no necesita el
// payload por adelantado.
func recordActivityCheckpointWithPayload(deps *Deps, title string, payload map[string]any) {
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		return
	}
	project := deps.ProjectRepo.Key(root)

	if payload == nil {
		return
	}

	var activity turnActivity
	if tp, ok := payload["transcript_path"].(string); ok && tp != "" {
		activity = extractLastTurnActivity(tp)
	} else {
		activity = turnActivity{
			Files:    stringSliceFromPayload(payload["files"]),
			Commands: stringSliceFromPayload(payload["commands"]),
		}
	}

	if activity.empty() {
		return
	}

	sessionID := ""
	if sess, _ := deps.SessionRepo.Active(project); sess != nil {
		sessionID = sess.ID
	}

	filePath := ""
	if len(activity.Files) > 0 {
		filePath = activity.Files[0]
	}

	mem := domain.Memory{
		Project:   project,
		SessionID: sessionID,
		Type:      domain.Checkpoint,
		Title:     title,
		Content:   formatCheckpoint(activity),
		Filepath:  filePath,
	}
	_, _ = deps.MemoryRepo.Insert(&mem)

	reindexTouchedGoFiles(deps, root, project, activity.Files)
	if len(activity.Files) > 0 {
		for _, p := range deps.CodeProviders {
			p.MaybeRefresh()
		}
	}
}

// reindexTouchedGoFiles mantiene el grafo de código fresco automáticamente:
// tras cada turno, reindexa solo los archivos .go tocados (no todo el
// proyecto). Best-effort — nunca debe hacer fallar el hook, ni con
// CodeGraphRepo nil (containers/tests que no lo configuran).
func reindexTouchedGoFiles(deps *Deps, root, project string, files []string) {
	if deps.CodeGraphRepo == nil {
		return
	}
	var goFiles []string
	for _, f := range files {
		if filepath.Ext(f) != ".go" {
			continue
		}
		rel := f
		if filepath.IsAbs(f) {
			r, err := filepath.Rel(root, f)
			if err != nil || strings.HasPrefix(r, "..") {
				continue // fuera del proyecto
			}
			rel = r
		}
		goFiles = append(goFiles, filepath.ToSlash(rel))
	}
	if len(goFiles) == 0 {
		return
	}
	_, _ = usecases.NewIndexer(deps.CodeGraphRepo, root, project).IndexFiles(goFiles)
}

func stringSliceFromPayload(v any) []string {
	arr, ok := v.([]interface{})
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		if s, ok := item.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

// maxCommandChars acota CADA comando registrado en un checkpoint. El límite de
// 5 comandos por turno no bastaba: un solo comando puede traer un heredoc con
// un archivo entero. Sin este techo, la actividad automática llegó a ser el
// 78 % de la memoria del proyecto (426 de 508 entradas, con un checkpoint de
// 25 478 caracteres). El checkpoint es una red de seguridad de lo que pasó, no
// una transcripción de la terminal.
const maxCommandChars = 300

// acotaComando recorta un comando dejando constancia explícita de cuánto se
// omitió. No reusa domain.Extract a propósito: su heurística de "primera
// oración" está pensada para prosa y sobre un comando cortaría en cualquier
// punto seguido de espacio, produciendo un fragmento engañoso.
func acotaComando(cmd string) string {
	r := []rune(strings.TrimSpace(cmd))
	if len(r) <= maxCommandChars {
		return string(r)
	}
	corte := strings.TrimRight(string(r[:maxCommandChars]), " \n\t")
	return fmt.Sprintf("%s… (+%d caracteres omitidos)", corte, len(r)-maxCommandChars)
}

func formatCheckpoint(a turnActivity) string {
	var parts []string
	if len(a.Files) > 0 {
		parts = append(parts, "Editó: "+strings.Join(a.Files, ", "))
	}
	if len(a.Commands) > 0 {
		cmds := a.Commands
		if len(cmds) > 5 {
			cmds = cmds[:5]
		}
		acotados := make([]string, 0, len(cmds))
		for _, c := range cmds {
			acotados = append(acotados, acotaComando(c))
		}
		parts = append(parts, "Comandos: "+strings.Join(acotados, "; "))
	}
	return strings.Join(parts, ". ")
}

// readHookStdin lee el payload JSON que el agente pasa por stdin. Devuelve nil
// si no hay datos en pipe (ejecución manual en terminal) o si el parseo falla.
func readHookStdin() map[string]any {
	data := readHookStdinRaw()
	if len(data) == 0 {
		return nil
	}
	var payload map[string]any
	if json.Unmarshal(data, &payload) != nil {
		return nil
	}
	adoptHookConversation(hookDeps, payload, false)
	return payload
}

// readHookStdinRaw lee el payload crudo de stdin sin exigir que sea JSON
// válido: a diferencia de readHookStdin, plan-guard y plan-entered aceptan
// texto plano como forma válida de plan (contracts/agent-integration.md,
// «Entrada»). Devuelve nil si no hay datos en pipe (ejecución manual en
// terminal), igual que readHookStdin.
func readHookStdinRaw() []byte {
	if hookStdinRead {
		return hookStdin
	}
	hookStdinRead = true
	stat, err := os.Stdin.Stat()
	if err != nil || (stat.Mode()&os.ModeCharDevice) != 0 {
		return nil // No es un pipe: no bloquear leyendo la terminal.
	}
	data, err := readBounded(os.Stdin, hookStdinMax)
	if err != nil {
		// Un payload ilegible o desmedido se trata como ausente: el hook
		// corre en cada turno y fallar aquí bloquearía al agente.
		if errors.Is(err, errPayloadTooLarge) {
			fmt.Fprintf(os.Stderr, "mem hook: %v; se ignora\n", err)
		}
		return nil
	}
	hookStdin = data
	return data
}

// hookStdinMax acota el payload de un hook. Holgado frente a una salida de
// herramienta real; existe para que un pipe anómalo no agote la memoria.
const hookStdinMax = 8 << 20

var errPayloadTooLarge = clikit.ErrPayloadTooLarge

// readBounded lee r entero hasta limit bytes. Si hay más, no los acumula:
// devuelve errPayloadTooLarge en vez de un contenido truncado.
func readBounded(r io.Reader, limit int64) ([]byte, error) {
	return clikit.ReadBounded(r, limit)
}

// stdin solo puede leerse una vez por proceso: la guarda de reentrada lo lee
// antes del handler para calcular su huella, y el handler recibe la misma copia.
var (
	hookStdin     []byte
	hookStdinRead bool
)

// reentryGuardedEvents son los eventos que inyectan contexto o escriben estado
// y que Claude Code duplica cuando los hooks están en ambos ámbitos.
var reentryGuardedEvents = map[string]bool{
	"session-start":      true,
	"user-prompt-submit": true,
	"turn-end":           true,
	"subagent-start":     true,
	"subagent-stop":      true,
}

// dropDuplicateHook termina en silencio la invocación que duplica a otra del
// mismo evento todavía en curso (feature 035, FR-002), con la salida neutra de
// su dialecto: Codex exige JSON incluso para callar.
func dropDuplicateHook(deps *Deps, event string, args []string) {
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		return
	}
	// Solo hay duplicados si el evento está registrado en ambos ámbitos de
	// Claude Code; sin eso, la guarda no cuesta nada.
	if !hookRegisteredTwice(root, event) {
		return
	}
	if !acquireHookLock(root, event, readHookStdinRaw()) {
		// El lock permanece durante el handler; una ejecución rápida espera lo
		// mínimo para que alcance a llegar su gemela paralela.
		holdHookLock()
		return
	}
	dialect := dialectClaude
	if v := emitFlagValue(args); isKnownDialect(v) {
		dialect = hookDialect(v)
	}
	if event == "session-start" {
		dialect = sessionStartDialect(args, os.Getenv)
	}
	recordGuard(deps, agentOfDialect(dialect), domain.GuardDuplicateDropped, event)
	switch {
	case event == "user-prompt-submit":
		emitHookOutput(renderPromptContext(dialect, ""))
	case event == "subagent-start", dialect == dialectJSON:
		fmt.Print("{}")
	}
	os.Exit(0)
}

// emitHookOutput escribe la salida ya traducida a un dialecto (hook_dialect.go)
// y termina el proceso con su código de salida. Punto único de salida para
// plan-guard y plan-entered, para que ningún camino olvide escribir a la
// corriente correcta.
func emitHookOutput(out hookRenderedOutput) {
	writeHookOutput(out)
	os.Exit(out.exitCode)
}

func writeHookOutput(out hookRenderedOutput) {
	if out.stdout != "" {
		fmt.Print(out.stdout)
	}
	if out.stderr != "" {
		fmt.Fprint(os.Stderr, out.stderr)
	}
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
// determinista del modo plan atómico (feature 019, Historia 1). Evalúa la
// forma del plan y, si claramente no cumple el contrato de árbol, lo
// devuelve con el motivo — como máximo una vez por episodio (plan_episode.go),
// nunca sobre planes triviales (domain.EvaluatePlanShape), apagable
// (PlanGuardDisabled), y siempre sesgado a permitir ante la duda
// (contracts/hook-plan-guard.md). La salida se traduce al dialecto que
// corresponda (hook_dialect.go) — el motor de decisión de aquí no sabe nada
// de agentes concretos.
func hookPlanGuard(deps *Deps, args []string) {
	raw := readHookStdinRaw()
	payload, plan := parseHookPayload(raw)
	dialect := detectDialect(payload, emitFlagValue(args))

	permit := func() {
		emitHookOutput(renderGuardDecision(dialect, planGuardDecision{}))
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
	emitHookOutput(renderGuardDecision(dialect, planGuardDecision{deny: true, reason: planGuardDenialReason()}))
}

// defaultPlanEnteredBudget es el tope aplicado por defecto al documento de
// plan-entered: 9500 caracteres, con margen de 500 sobre el tope documentado
// de 10000 para salidas de hook (contracts/hook-plan-entered.md, «Presupuesto
// del canal»). Ajustable con --budget para canales con otro límite.
const defaultPlanEnteredBudget = 9500

// planEnteredShortReminder es lo que se emite en la segunda invocación de la
// misma sesión en adelante (FR-008): no repite el bloque completo, solo
// recuerda el método y cómo recuperarlo.
const planEnteredShortReminder = "Modo plan: aplica el método de descomposición atómica ya cargado esta sesión. " +
	"Si necesitas el método completo y el historial de nuevo, llama a get_plan_context()."

// hookPlanEntered implementa `mem hook plan-entered`: el borde de entrada al
// modo plan atómico (feature 019, Historia 2 — mejor esfuerzo). Pone a
// disposición del agente el método de descomposición y el historial del
// proyecto, ajustados al presupuesto del canal (domain.AdjustPlanDocumentToBudget),
// y reinicia el episodio de plan (entrar en modo plan abre un episodio
// nuevo). Respeta el mismo gate que `mem plan-context`/get_plan_context
// (AtomicPlanDisabled, feature 013): degradar en silencio ante cualquier
// circunstancia ambiental (FR-009).
// recordPlanEntryActivity deja rastro de que el canal plan_entry de Claude se
// ejerció, en paridad con lo que hace el complemento de OpenCode (feature 024,
// FR-009). Este hook solo lo registra Claude Code, así que aquí es la única
// puerta por donde ese canal demuestra vida. Se invoca antes de cualquier
// salida temprana: aunque el gate esté deshabilitado, el canal sí fue llamado.
// Es fire-and-forget: un rastro que abortara la entrada al plan sería peor que
// no tenerlo.
func recordPlanEntryActivity(deps *Deps) {
	recordPlanEntryActivityFor(deps, "claude")
}

// recordPlanEntryActivityFor anota la entrada a plan del agente que la hizo:
// desde HCD-099 también entran agy (/plan) y Codex por el prompt, y contarlas
// como de Claude ocultaba un canal de Claude roto (HCD-100).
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
// herramienta EnterPlanMode. En Claude Code, entrar con Shift+Tab solo cambia el
// modo y ningún hook lo observa; el payload de UserPromptSubmit sí trae
// permission_mode (verificado en Claude Code 2.1.270), así que el primer prompt
// en modo plan es la primera señal disponible. Entrega el mismo documento que
// plan-entered, una vez por sesión, con el mismo gate y el mismo presupuesto.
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
	// Sin marcador no hay "una vez por sesión": cada prompt en modo plan
	// reinyectaría el documento completo. Se degrada al recordatorio.
	if !claimPlanEntryMarker(deps, root) {
		return planEntryUnmarkedReminder, true
	}
	// Solo una entrada registrada abre un episodio nuevo de plan-guard; sin
	// marcador, cada prompt en modo plan lo reiniciaría y el contador de
	// devoluciones nunca acumularía.
	planEpisodeReset(root)
	return planEntryDocument(deps, defaultPlanEnteredBudget), true
}

// claimPlanEntryMarker registra que el documento completo de plan ya se entregó
// en la sesión. Devuelve false si no pudo: sin registro no hay "una vez por
// sesión", y quien llama entrega el recordatorio en lugar del documento.
func claimPlanEntryMarker(deps *Deps, root string) bool {
	return writeHookMarker(planEnteredMarkerPath(deps, root)) == nil
}

// writeHookMarker escribe un marcador de sesión de los hooks. Asegura su
// directorio, que en un checkout fresco puede no existir todavía, con los
// permisos 0700 que EnsureDir da al directorio del proyecto (acr_5836d32d,
// C-003 y C-004).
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

// planEntryDocument arma el documento de entrada al modo plan. Si el historial
// no se puede construir, lo declara y apunta a get_plan_context() en lugar de
// entregar el método solo como si fuera el documento completo.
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
		// El arranque de esta sesión ya entregó este mismo historial: repetirlo
		// en el documento de plan duplicaba miles de caracteres en el mismo
		// contexto (feature 035, FR-007).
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

func hookPlanEntered(deps *Deps, args []string) {
	raw := readHookStdinRaw()
	payload, _ := parseHookPayload(raw)
	dialect := detectDialect(payload, emitFlagValue(args))

	silence := func() {
		emitHookOutput(renderEnteredDocument(dialect, ""))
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
		emitHookOutput(renderEnteredDocument(dialect, planEnteredShortReminder))
	}
	if !claimPlanEntryMarker(deps, root) {
		emitHookOutput(renderEnteredDocument(dialect, planEntryUnmarkedReminder))
	}

	budget := defaultPlanEnteredBudget
	if b := budgetFlagValue(args); b > 0 {
		budget = b
	}
	emitHookOutput(renderEnteredDocument(dialect, planEntryDocument(deps, budget)))
}

// buildMemoryToolBootstrap fuerza la carga de las tools MCP de gomemory. En
// Claude Code las tools de un MCP server llegan DIFERIDAS: existen por nombre
// pero su esquema no está cargado, así que no pueden invocarse hasta ejecutar
// un ToolSearch que las materialice. Sin este empujón, el agente "sabe" que
// hay memoria (por el recordatorio de protocolo) pero no puede llamarla hasta
// que el usuario la menciona — exactamente lo que hacía sentir la memoria
// pasiva. El único mecanismo que Claude Code respeta para esto es un
// systemMessage con el select explícito. Se emite SOLO aquí porque este hook
// lo registra únicamente Claude Code; OpenCode carga las tools por su plugin y
// el resto de agentes por las instrucciones MCP nativas, así que no necesitan
// este bootstrap.
// La lista de gomemory se construye desde domain.MCPAllTools() en vez de
// llevarla escrita a mano: cuando estaba hardcodeada, la tool get_plan_context
// (feature 013) y las 5 del grafo de código quedaron fuera, así que el agente
// leía "llama a get_plan_context() al entrar en modo plan" y no podía hacerlo
// porque su esquema nunca se materializaba. Un test de contrato verifica que
// esta lista coincida con las tools que el servidor registra de verdad.
// MemoryToolBootstrap expone el bootstrap base (sin el proveedor externo de
// grafo) para el test de contrato que verifica que materialice TODAS las
// tools registradas por el servidor gomemory.
func MemoryToolBootstrap() string { return buildMemoryToolBootstrap(false, false) }

// gomemoryBootstrapToolNames son los nombres de gomemory ya prefijados, listos
// para el select: de ToolSearch. Depende del estado del módulo Octopus AAR
// (feature 027) porque su superficie MCP es condicional: registrar una tool sin
// materializarla aquí la deja INVOCABLE SOLO SOBRE EL PAPEL — es exactamente el
// bug de get_plan_context que este archivo documenta más arriba, y por eso se
// paga en el mismo cambio que introduce el registro condicional.
func gomemoryBootstrapToolNames(octopusEnabled bool) []string {
	return domain.MCPPrefixed("mcp__gomemory__", domain.MCPToolsFor(octopusEnabled))
}

// buildMemoryToolBootstrap arma el bootstrap de ToolSearch que fuerza la carga
// de las tools MCP diferidas de gomemory. Cuando includeCodeGraphProvider es
// true (el interruptor "Grafo de código externo" de la TUI está activo, mismo
// !settings.CodeGraphDisabled), añade al MISMO select: las tools de
// descubrimiento de CodeGraph — una sola llamada de ToolSearch materializa
// memoria + grafo propio + grafo externo.
//
// Si el proveedor no está conectado, ToolSearch simplemente no encuentra esos
// nombres — degradación silenciosa, sin necesidad de detectar su
// disponibilidad de antemano (domain.CodeGraphMCPDiscoveryTools).
// firstPromptPlanSections decide la parte de plan del primer prompt: el
// documento de plan si se entró en plan; si no, la compuerta HCD de agy tras
// aprobar un artefacto o, en su ausencia, el recordatorio genérico. La
// compuerta sustituye al recordatorio, como en los prompts siguientes
// (HCD-099, C-001 de acr_392f9220).
func firstPromptPlanSections(dialect hookDialect, payload map[string]any, planEntered bool, planDoc string, settings ports.SettingsData) []domain.HookSection {
	var sections []domain.HookSection
	gate, gated := agyApprovalGateSection(dialect, payload, settings.Language)
	if planEntered {
		sections = append(sections, domain.HookSection{Name: "plan", Priority: domain.HookPriorityPlan, Text: planDoc, Trimmable: true})
	} else if msg, ok := computePlanModeReminderWithLang(settings.Language, settings.AtomicPlanDisabled); ok && !gated {
		sections = append(sections, domain.HookSection{Name: "plan", Priority: domain.HookPriorityPlan, Text: msg, Trimmable: true})
	}
	if gated {
		sections = append(sections, gate)
	}
	return sections
}

// firstPromptBootstrap elige el bootstrap del primer prompt. Solo el hook
// instalado con --agent codex recibe la variante de Codex (HCD-077): la opción
// es explícita porque no está garantizado que solo Codex envíe --emit=json.
// Cualquier otro agente recibe el bootstrap de siempre.
func firstPromptBootstrap(args []string, settings ports.SettingsData) string {
	switch hookAgentFlag(args) {
	case "codex":
		return buildCodexToolBootstrap(settings.OctopusEnabled)
	case "agy":
		return buildAgyToolBootstrap(settings.OctopusEnabled)
	}
	return buildMemoryToolBootstrap(!settings.CodeGraphDisabled, settings.OctopusEnabled)
}

// buildCodexToolBootstrap es el bootstrap del primer prompt para Codex
// (HCD-077). Codex no tiene ToolSearch ni la sintaxis select: de Claude Code:
// expone las tools MCP ya cargadas, agrupadas por servidor (mcp__gomemory), así
// que basta con pedir lo que el bootstrap de Claude pide después de cargarlas.
// La regla de Octopus nombra mcp__gomemory__octopus_route_task, que Codex
// resuelve (sonda de HCD-077, docs/evidence/hcd077/codex-0.167.0.md).
func buildCodexToolBootstrap(octopusEnabled bool) string {
	return `Antes de responder, llama a get_context() para cargar la memoria previa del proyecto ` +
		`(tools de gomemory: mcp__gomemory). Si entras en modo plan o la tarea pide un plan, ` +
		`llama además a get_plan_context() ANTES de redactarlo.` +
		octopusDelegationPolicy(octopusEnabled, "")
}

// buildAgyToolBootstrap es el bootstrap del primer prompt para agy (HCD-099).
// Como Codex, agy no tiene ToolSearch ni select:: llama a las tools MCP con
// call_mcp_tool indicando el servidor (gomemory) y la tool.
func buildAgyToolBootstrap(octopusEnabled bool) string {
	return `Antes de responder, llama a get_context (servidor MCP gomemory) para cargar la memoria ` +
		`previa del proyecto. Si entras en modo plan o la tarea pide un plan, llama además a ` +
		`get_plan_context ANTES de redactarlo.` +
		octopusDelegationPolicy(octopusEnabled, "agy")
}

func buildMemoryToolBootstrap(includeCodeGraphProvider, octopusEnabled bool) string {
	names := gomemoryBootstrapToolNames(octopusEnabled)
	if includeCodeGraphProvider {
		names = append(append([]string{}, names...),
			domain.MCPPrefixed(domain.CodeGraphMCPPrefix, domain.CodeGraphMCPDiscoveryTools)...)
	}
	return `PRIMERA ACCIÓN — ejecuta este ToolSearch AHORA, antes de responder al usuario, ` +
		`para cargar las tools de memoria del proyecto:
select:` + strings.Join(names, ",") + `
Luego llama a get_context() para cargar la memoria previa del proyecto antes de continuar.
Si entras en modo plan, llama además a get_plan_context() ANTES de redactar el plan.` +
		octopusDelegationPolicy(octopusEnabled, "")
}

// octopusDelegationReminder es la única fuente de la regla de consulta previa
// a delegar, sin separadores propios — cada llamador decide cómo unirla al
// resto. El runtime conserva la ejecución de subagentes; Octopus solo decide
// la ruta y el agente debe respetarla. runtime cambia únicamente cómo se nombra
// la misma tool MCP (octopusRouteToolFor) y, en OpenCode 2.x, añade cómo se
// llama a su tool de subagentes.
//
// Los parámetros se listan con sus claves literales del schema
// (octopusRouteTaskInput): descritos en prosa, el agente los traducía a claves
// inventadas (`goal`, `budget_context`) y la tool los rechazaba por faltar
// `objective`.
//
// El último párrafo (propagación manual) existe porque no hay ningún hook
// que reinyecte esta regla en un subagente de Codex: Codex no registra
// SubagentStart (a diferencia de Claude Code, que sí), y un subagente
// lanzado como `codex exec` no dispara NINGÚN hook, ni siquiera SessionStart
// (codex_setup.go). Sin esta instrucción, esos subagentes no tienen forma de
// enterarse de la regla — con ella, queda en manos del agente raíz seguirla
// (best-effort, no verificable por un hook; ACR 029, hallazgo C-001).
func octopusDelegationReminder(octopusEnabled bool, runtime string) (string, bool) {
	if !octopusEnabled {
		return "", false
	}
	subagentHint := ""
	if runtime == runtimeOpenCodeV2 {
		subagentHint = "\nEn OpenCode la tool `subagent` exige `agent` (p. ej. `general`), `description` y `prompt`."
	}
	return `OCTOPUS AAR — REGLA OBLIGATORIA DE DELEGACIÓN: antes de crear cualquier subagente,
llama a ` + octopusRouteToolFor(runtime) + ` con los datos conocidos de la unidad.
Parámetros (claves exactas del schema; no inventes otras): ` + "`objective`" + ` (obligatorio), ` +
		"`task_class`, `complexity`, `risk`, `files`, `dependencies`, `read_only`, `context_tokens` y `subagents`" + `=true
si el runtime los admite. Respeta su ruta: DELEGATE es la única autorización para crear el
subagente; INLINE se ejecuta aquí; WAIT espera las dependencias; REJECT no se ejecuta
y se informa la razón. Octopus recomienda política: no crea ni bloquea subagentes por sí
mismo.` + subagentHint + `

Si el subagente que vas a crear no arranca su propia sesión con hooks de gomemory
(por ejemplo, un subproceso no interactivo tipo ` + "`codex exec`" + `, que no dispara
ningún hook), copia este párrafo completo, literal, en las instrucciones o el
prompt que le des: es la única forma de que reciba la regla, porque ningún
hook se la va a inyectar por su cuenta.`, true
}

// runtimeOpenCodeV2 identifica a OpenCode 2.x en `mem hook
// octopus-delegation-policy`. El plugin lo pasa desde su camino v2
// (createV2Setup); 1.x sigue pasando "opencode".
const runtimeOpenCodeV2 = "opencode-v2"

// octopusRouteToolFor nombra octopus_route_task como la ve cada runtime:
// Claude Code con prefijo mcp__, OpenCode 1.x con prefijo de servidor y
// OpenCode 2.x en modo código, dentro de su tool `execute` (allí el nombre
// plano da "Unknown tool").
func octopusRouteToolFor(runtime string) string {
	switch runtime {
	case "opencode":
		return "gomemory_octopus_route_task"
	case runtimeOpenCodeV2:
		return "`tools.gomemory.octopus_route_task({...})` (dentro de la tool `execute`)"
	case "agy":
		return "octopus_route_task (servidor MCP gomemory)"
	default:
		return "mcp__gomemory__octopus_route_task"
	}
}

// octopusDelegationPolicy envuelve octopusDelegationReminder con los
// separadores que necesita al concatenarse al final del bootstrap completo
// (buildMemoryToolBootstrap) o al imprimirse solo (hookOctopusDelegationPolicy).
func octopusDelegationPolicy(octopusEnabled bool, runtime string) string {
	msg, ok := octopusDelegationReminder(octopusEnabled, runtime)
	if !ok {
		return ""
	}
	return "\n\n" + msg
}

// hookOctopusDelegationPolicy permite que runtimes cuyo contexto se inyecta
// desde fuera de los hooks JSON de Go (OpenCode) consuman la misma política sin
// copiarla en otro lenguaje. Es de solo lectura y no emite nada con el módulo
// apagado, preservando su huella cero.
func hookOctopusDelegationPolicy(deps *Deps, args []string) {
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		return
	}
	fmt.Print(octopusDelegationPolicy(deps.SettingsRepo.Read(root).OctopusEnabled, firstOr(args, 0, "")))
}

// subagentReadOnlyTools son las tools de gomemory que un subagente precarga:
// solo lectura de memoria y del grafo propio (HCD-026, Q1). Escribir memoria,
// gestionar la sesión, revisar o delegar le corresponde al agente principal.
var subagentReadOnlyTools = []string{
	domain.ToolSearchMemories,
	domain.ToolGetMemory,
	domain.ToolSearchCode,
	domain.ToolGetSymbol,
	domain.ToolListDependencies,
}

// subagentNotice es el aviso mínimo que recibe un subagente (HCD-026). Antes
// recibía el bootstrap completo del agente principal (~5.900 caracteres, ~40
// tools, protocolo de guardado y end_session), que cada revisor de ACR pagaba
// en cada ronda. Conserva el motivo original del hook: que el subagente sepa
// que existe el grafo de código y no recurra a grep/glob.
func subagentNotice(includeCodeGraphProvider bool) string {
	return subagentNoticeFor("", includeCodeGraphProvider)
}

// subagentNoticeFor adapta el aviso al runtime. Claude Code (runtime vacío o
// "claude") carga tools diferidas con ToolSearch; agy y OpenCode no tienen
// ToolSearch y reciben los nombres planos agrupados por servidor.
func subagentNoticeFor(runtime string, includeCodeGraphProvider bool) string {
	const cierre = "Para localizar o leer código usa el grafo antes que grep, find o lecturas a ciegas. " +
		"No guardes memorias ni abras o cierres la sesión: eso le corresponde al agente principal."
	if runtime != "" && runtime != "claude" {
		tools := "gomemory (" + strings.Join(subagentReadOnlyTools, ", ") + ")"
		if includeCodeGraphProvider {
			tools += " y codegraph (" + strings.Join(domain.CodeGraphMCPDiscoveryTools, ", ") + ")"
		}
		return "Eres un subagente. Para explorar código o consultar decisiones previas usa solo " +
			"estas tools de lectura: " + tools + ".\n" + cierre
	}
	names := domain.MCPPrefixed("mcp__gomemory__", subagentReadOnlyTools)
	if includeCodeGraphProvider {
		names = append(names, domain.MCPPrefixed(domain.CodeGraphMCPPrefix, domain.CodeGraphMCPDiscoveryTools)...)
	}
	return `Eres un subagente. Para explorar código o consultar decisiones previas usa ` +
		`estas tools de solo lectura (cárgalas con ToolSearch solo si las necesitas):
select:` + strings.Join(names, ",") + "\n" + cierre
}

// memoryProtocolReminder se repite en el primer prompt y al final de
// get_context y get_plan_context: cada regla va en su forma más corta (HCD-040).
// La versión completa vive en las instrucciones MCP (buildIntegrationBlock).
var memoryProtocolReminder = `Memoria persistente activa (gomemory). Guarda con save_memory, sin esperar a que te lo ` +
	`pidan, tras una decisión técnica, un bug corregido (con causa raíz), un patrón o un hallazgo no obvio; ` +
	`la actividad rutinaria ya se registra sola. Antes de cerrar, llama a end_session(summary).

HCD: antes de cambiar código, ejecuta ` + "`mem hcd show --json`" + `. Si no hay unidad activa, propón a la ` +
	`persona tipo, carril y título (skill hcd) y espera su confirmación; si la descarta, sigue sin unidad. ` +
	`Si hay unidad activa, sigue su next_action.

JUEZ IMPARCIAL: si dos memorias se contradicen, no asumas que gana la más reciente: verifícalo en el ` +
	`código actual y registra el veredicto con judge_memories, explicando qué verificaste.

PRIVACIDAD: envuelve secretos, tokens o credenciales en <private>...</private>; nunca se persisten.

IMPORTANTE — no confundir sistemas: la memoria persistente de este proyecto son las tools MCP de ` +
	`gomemory. El sistema nativo del harness (MEMORY.md bajo ~/.claude/projects/.../memory/) no aplica: ` +
	`no lo consultes ni escribas en él.

GRAFO DE CÓDIGO EXTERNO: ` + domain.CodeRetrievalPolicyShort + ` Para entregar un plan usa el árbol de ` +
	`tareas atómicas; lo que descubras con el grafo alimenta sus hojas.`

// firstOr devuelve el argumento en la posición dada, o un valor por defecto.
func firstOr(args []string, i int, def string) string {
	if len(args) > i && strings.TrimSpace(args[i]) != "" {
		return args[i]
	}
	return def
}

// hookChannelActivity anota que un canal se ejerció, o que falló al intentarlo.
//
// Existe para que el complemento de OpenCode deje rastro: sus rutas de error
// absorbían el fallo en silencio, así que un cambio de interfaz del agente
// dejaba la inyección muerta sin que nada lo reportara (feature 024, FR-012).
//
// Uso: mem hook channel-fired <agente> <ámbito> <canal>
//
//	mem hook channel-error <agente> <ámbito> <canal> <mensaje>
//
// Es fire-and-forget: nunca falla ni escribe en stdout. Un rastro que
// interrumpiera el turno de quien trabaja sería peor que no tenerlo.
func hookChannelActivity(deps *Deps, args []string, errMsg string) {
	if deps.ChannelActivity == nil || len(args) < 3 {
		return
	}
	agente, ambito, canal := args[0], args[1], args[2]
	if errMsg != "" {
		_ = deps.ChannelActivity.RecordError(agente, ambito, canal, errMsg)
		return
	}
	_ = deps.ChannelActivity.RecordFired(agente, ambito, canal)
}
