package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"mem/application/ports"
	"mem/application/usecases"
	"mem/domain"
)

// hookUserPromptSubmit corre en cada prompt del usuario. En el primer prompt
// de la sesión inyecta el bootstrap de tools y un recordatorio del protocolo
// de memoria; en los siguientes es pasivo para no agregar overhead.
func (hc *hookContext) hookUserPromptSubmit(args []string) {
	deps := hc.deps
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
		hc.emit(renderPromptContext(dialect, ""))
		return
	}
	project := deps.ProjectRepo.Key(root)

	// Provenance: persistir el prompt de este turno en la sesión activa para que
	// InsertMemory lo adjunte a lo que se guarde. Transversal con OpenCode, que
	// hace lo mismo vía `mem hook prompt` desde su evento chat.message.
	//
	// El payload se lee una sola vez: además del prompt trae permission_mode, la
	// única señal de una entrada a plan hecha con Shift+Tab.
	payload := hc.readStdin()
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
		var sections []domain.HookSection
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
		if msg, ok := computePlanModeReminderWithLang(deps.SettingsRepo.Read(root).Language, deps.SettingsRepo.Read(root).AtomicPlanDisabled); ok && !planEntered && !gated {
			if subsequentPlanReminder(root, dialect, codex, payload, prompt) {
				sections = append(sections, domain.HookSection{Name: "plan_reminder", Priority: domain.HookPriorityPlan, Text: msg})
			}
		} else if planEntered {
			_ = writeHookMarker(planReminderMarkerPath(root))
		}
		if msg, ok := octopusDelegationReminderOnChange(root, deps.SettingsRepo.Read(root).OctopusEnabled); ok {
			sections = append(sections, domain.HookSection{Name: "octopus", Priority: domain.HookPriorityOctopus, Text: msg})
		}
		sections = appendSocraticaSection(sections, socratica)

		hc.emit(renderPromptContext(dialect, fitPromptSections(deps, dialect, sections)))
		return
	}

	// Primer prompt de la sesión: forzar la carga de las tools MCP diferidas y
	// el recordatorio del protocolo, ambos en additionalContext.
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
	if msg, ok := consumePendingAgentNotice(root); ok {
		sections = append(sections, domain.HookSection{Name: "notice", Priority: domain.HookPriorityOctopus + 5, Text: msg})
	}
	if planEntered {
		_ = writeHookMarker(planReminderMarkerPath(root))
	}
	sections = append(sections, firstPromptPlanSections(dialect, payload, planEntered, planDoc, settings)...)
	sections = appendSocraticaSection(sections, socratica)
	additional, _ := fitHookSections(deps, agentOfDialect(dialect), sections)
	hc.emit(renderPromptContext(dialect, additional))
}

// hookNudge imprime, en texto plano, los recordatorios de turno que
// correspondan (o nada). Es el punto de entrada transversal para integraciones
// que inyectan contexto por turno pero no consumen el JSON del hook de Claude
// Code —p. ej. el plugin de OpenCode, que lo invoca con `mem hook nudge`.
func (hc *hookContext) hookNudge(args []string) {
	deps := hc.deps
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		return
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
}

// hookPrompt persiste el prompt del usuario del turno en curso (recibido por
// stdin como {"prompt": "..."}) en la sesión activa, para que InsertMemory lo
// adjunte como provenance a lo que se guarde.
func (hc *hookContext) hookPrompt() {
	deps := hc.deps
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		return
	}
	if prompt := hc.promptFromStdin(); strings.TrimSpace(prompt) != "" {
		project := deps.ProjectRepo.Key(root)
		// Solo procedencia: la decisión de captura de OpenCode ya la tomó
		// `mem hook socratica-decide`, que es quien consume la marca.
		c := classifySocraticaPrompt(deps, project, "opencode", usecases.PromptSignals{Text: prompt})
		recordPromptProvenance(deps, project, prompt, c)
	}
}

// hookSocraticaDecide implementa `mem hook socratica-decide` para el plugin de
// OpenCode: recibe por stdin (acotado con readBounded) el prompt y las señales
// que solo el plugin conoce, y responde la decisión en JSON.
func (hc *hookContext) hookSocraticaDecide() {
	deps := hc.deps
	out := map[string]any{"capture": false, "forward": "", "forwarded": false, "directive": ""}
	defer func() {
		data, _ := json.Marshal(out)
		fmt.Println(string(data))
	}()
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		return
	}
	payload := hc.readStdin()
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
// Emite el aviso pendiente, si hay uno, y lo consume.
func (hc *hookContext) hookAgentNotice() {
	root, err := hc.deps.ProjectRepo.FindRoot()
	if err != nil {
		return
	}
	if msg, ok := consumePendingAgentNotice(root); ok {
		fmt.Print(msg)
	}
}

// MemoryToolBootstrap expone el bootstrap base (sin el proveedor externo de
// grafo) para el test de contrato que verifica que materialice TODAS las
// tools registradas por el servidor gomemory.
func MemoryToolBootstrap() string { return buildMemoryToolBootstrap(false, false) }

// gomemoryBootstrapToolNames son los nombres de gomemory ya prefijados, listos
// para el select: de ToolSearch.
func gomemoryBootstrapToolNames(octopusEnabled bool) []string {
	return domain.MCPPrefixed("mcp__gomemory__", domain.MCPToolsFor(octopusEnabled))
}

// firstPromptPlanSections decide la parte de plan del primer prompt: el
// documento de plan si se entró en plan; si no, la compuerta HCD de agy tras
// aprobar un artefacto o, en su ausencia, el recordatorio genérico.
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

// firstPromptBootstrap elige el bootstrap del primer prompt.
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
// (HCD-077).
func buildCodexToolBootstrap(octopusEnabled bool) string {
	return `Antes de responder, llama a get_context() para cargar la memoria previa del proyecto ` +
		`(tools de gomemory: mcp__gomemory). Si entras en modo plan o la tarea pide un plan, ` +
		`llama además a get_plan_context() ANTES de redactarlo.` +
		octopusDelegationPolicy(octopusEnabled, "")
}

// buildAgyToolBootstrap es el bootstrap del primer prompt para agy (HCD-099).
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
// a delegar, sin separadores propios.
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
// octopus-delegation-policy`.
const runtimeOpenCodeV2 = "opencode-v2"

// octopusRouteToolFor nombra octopus_route_task como la ve cada runtime.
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
// separadores que necesita al concatenarse al final del bootstrap completo.
func octopusDelegationPolicy(octopusEnabled bool, runtime string) string {
	msg, ok := octopusDelegationReminder(octopusEnabled, runtime)
	if !ok {
		return ""
	}
	return "\n\n" + msg
}

// hookOctopusDelegationPolicy permite que runtimes cuyo contexto se inyecta
// desde fuera de los hooks JSON de Go (OpenCode) consuman la misma política sin
// copiarla en otro lenguaje.
func hookOctopusDelegationPolicy(deps *Deps, args []string) {
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		return
	}
	fmt.Print(octopusDelegationPolicy(deps.SettingsRepo.Read(root).OctopusEnabled, firstOr(args, 0, "")))
}

// subagentReadOnlyTools son las tools de gomemory que un subagente precarga:
// solo lectura de memoria y del grafo propio (HCD-026, Q1).
var subagentReadOnlyTools = []string{
	domain.ToolSearchMemories,
	domain.ToolGetMemory,
	domain.ToolSearchCode,
	domain.ToolGetSymbol,
	domain.ToolListDependencies,
}

// subagentNotice es el aviso mínimo que recibe un subagente (HCD-026).
func subagentNotice(includeCodeGraphProvider bool) string {
	return subagentNoticeFor("", includeCodeGraphProvider)
}

// subagentNoticeFor adapta el aviso al runtime.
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
var memoryProtocolReminder = `Memoria persistente activa (gomemory). Guarda con save_memory, sin esperar a que te lo ` +
	`pidan, tras una decisión técnica, un bug corregido (con causa raíz), un patrón o un hallazgo no obvio; ` +
	`la actividad rutinaria ya se registra sola. Antes de cerrar, llama a end_session(summary).

HCD: antes de editar, ejecuta ` + "`mem hcd show --json`" + `. Sin unidad, propón tipo/carril/título (skill hcd: preflight Git antes de start; ` +
	`con plan aprobado usa ` + "`--from-plan`" + `) o sigue sin ella; con unidad, aplica el preflight Git de hcd antes de editar y sigue next_action.

JUEZ IMPARCIAL: si dos memorias se contradicen, no asumas que gana la más reciente: verifícalo en el ` +
	`código actual y registra el veredicto con judge_memories, explicando qué verificaste.

PRIVACIDAD: envuelve secretos, tokens o credenciales en <private>...</private>; nunca se persisten.

IMPORTANTE — no confundir sistemas: la memoria persistente de este proyecto son las tools MCP de ` +
	`gomemory. El sistema nativo del harness (MEMORY.md bajo ~/.claude/projects/.../memory/) no aplica: ` +
	`no lo consultes ni escribas en él.

GRAFO DE CÓDIGO EXTERNO: ` + domain.CodeRetrievalPolicyShort + ` Para entregar un plan usa el árbol de ` +
	`tareas atómicas; lo que descubras con el grafo alimenta sus hojas.`
