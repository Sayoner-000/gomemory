package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"mem/adapters/primary/setup"
	"mem/adapters/secondary/persistence"
	"mem/application/ports"
	"mem/application/usecases"
	"mem/domain"
)

// backupKeepEnvOverride permite ajustar cuántos snapshots automáticos de
// backup se retienen por proyecto (specs/009-mitigacion-riesgos, Historia de
// Usuario 1). Mismo patrón que dataHomeEnvOverride en globalstore.go: una
// constante + os.Getenv leída en el punto de uso, sin struct de config nueva.
const backupKeepEnvOverride = "GOMEMORY_BACKUP_KEEP"
const defaultBackupKeep = 10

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
func (hc *hookContext) hookSessionStart(args []string) {
	deps := hc.deps
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		return // No se pudo resolver el directorio de trabajo: nada que hacer.
	}
	project := deps.ProjectRepo.Key(root)

	// Conversación nueva (session_id distinto) → estado por turno desde cero y
	// rotación de la sesión inactiva; una reanudación no reinicia nada (feature
	// 035, FR-016/FR-017). Los matchers del host ya separan la compactación,
	// que va a post-compact.
	payload := hc.readStdin()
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
		defer mark.release()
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
}

// duplicateHooksNotice es el aviso a la persona cuando los hooks de gomemory
// están registrados en ambos ámbitos de Claude Code.
func duplicateHooksNotice(subs []string) string {
	return "gomemory: hooks duplicados en usuario y proyecto (cada evento corre dos veces: " +
		strings.Join(subs, ", ") + "). Corrígelo con: mem update"
}

type pendingUpdateNotice struct {
	domain.UpdateNotice
	notice  string
	release func()
}

// updateNoticeForSession decide el aviso de versión nueva de esta sesión
// (FR-028…FR-031) y, si la caché venció, lanza la consulta en segundo plano:
// session-start nunca espera a la red (SC-006). Desactivado, ni consulta ni
// avisa (SC-008).
func updateNoticeForSession(deps *Deps, root, sessionID string) *pendingUpdateNotice {
	d := cachedUpdateNotice(deps, root, sessionID, readUpdateNotice(root), spawnUpdateCheck)
	if d.Notice == "" || d.Mark == nil {
		return nil
	}
	release := claimUpdateNotice(root, *d.Mark)
	if release == nil {
		return nil
	}
	return &pendingUpdateNotice{UpdateNotice: *d.Mark, notice: d.Notice, release: release}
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
func (hc *hookContext) hookSessionEnd() {
	deps := hc.deps
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		return
	}
	project := deps.ProjectRepo.Key(root)
	// El payload va primero: trae la conversación que se cierra (HCD-036).
	payload := hc.readStdin()

	// Best-effort defensivo: cubre compactación/cierre sin un session-start
	// intermedio, para que el próximo primer prompt vuelva a inyectar el
	// recordatorio del protocolo.
	_ = os.Remove(sessionMarkerPath(deps, root))
	endConversation(root)

	if endOwnSession(deps, project, payload) {
		backupSessionSnapshot(deps, project)
	}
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

// hookTurnEnd corre al terminar cada turno del agente (hook "Stop" en Claude
// Code, evento "session.idle" en OpenCode). Registra determinísticamente —
// sin gastar tokens del agente — qué archivos se editaron y qué comandos
// corrieron en el turno recién terminado, como red de seguridad ante
// actividad que el agente no llegó a resumir con save_memory. Turnos de puro
// chat (sin ediciones ni comandos) no generan checkpoint.
func (hc *hookContext) hookTurnEnd(args []string) {
	deps := hc.deps
	// Igual que hookUserPromptSubmit, Codex valida el sobre JSON del protocolo
	// en Stop; el texto plano solo corresponde a adaptadores que lo documenten.
	dialect := dialectClaude
	if v := emitFlagValue(args); isKnownDialect(v) {
		dialect = hookDialect(v)
	}
	// El payload se lee antes que cualquier estado por conversación: readStdin
	// adopta su session_id. Sin eso, un host que no enlazó su proceso (agy -p
	// al reanudar) leía la huella de otra conversación y nunca dejaba el aviso
	// pendiente (HCD-130). hookContext guarda stdin: el checkpoint lo relee.
	hc.readStdin()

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
	// (sin nombrar comandos de cliente) y no bloqueante.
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

	hc.recordActivityCheckpoint("Checkpoint automático")
}

// hookSubagentStart corre al arrancar un subagente (tool Task) en Claude Code,
// ANTES de su primer prompt.
// `mem hook subagent-start <runtime>` (agy, opencode) emite el aviso en texto
// plano para runtimes sin evento SubagentStart propio (HCD-026).
func (hc *hookContext) hookSubagentStart(args []string) {
	deps := hc.deps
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
	fmt.Print(subagentStartOutput(hc.readStdin(), !settings.CodeGraphDisabled))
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
// Captura la actividad del subagente y, además, los ítems de la sección de
// aprendizajes del mensaje final (last_assistant_message, feature 030 US3).
func (hc *hookContext) hookSubagentStop(args []string) {
	deps := hc.deps
	dialect := dialectClaude
	if v := emitFlagValue(args); isKnownDialect(v) {
		dialect = hookDialect(v)
	}
	if dialect == dialectJSON {
		fmt.Print("{}")
	}

	payload := hc.readStdin()

	if root, err := deps.ProjectRepo.FindRoot(); err == nil && payload != nil {
		project := deps.ProjectRepo.Key(root)
		if msg, ok := payload["last_assistant_message"].(string); ok && msg != "" {
			_, _ = usecases.CaptureLearnings(deps.MemoryRepo, deps.SessionRepo, project, msg)
		}
	}

	recordActivityCheckpointWithPayload(deps, "Checkpoint de subagente", payload)
}

// hookChannelActivity anota que un canal se ejerció, o que falló al intentarlo.
//
// Uso: mem hook channel-fired <agente> <ámbito> <canal>
//
//	mem hook channel-error <agente> <ámbito> <canal> <mensaje>
//
// Es fire-and-forget: nunca falla ni escribe en stdout.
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
