package domain

// AgentLevel es una capacidad que un agente puede sostener respecto al modo
// plan atómico (feature 019, contracts/agent-integration.md). Un agente pide
// lo que puede sostener: ninguno es obligatorio salvo AgentLevelTextFloor.
type AgentLevel string

const (
	// AgentLevelGuard (nivel 1): el agente puede invocar un comando ANTES de
	// presentar el plan y respetar la decisión que recibe. Da la garantía de
	// forma determinista (Historia 1).
	AgentLevelGuard AgentLevel = "guard"
	// AgentLevelEntry (nivel 2): el agente puede inyectar texto en el contexto
	// del modelo al entrar en modo plan. Da el método y el historial antes de
	// redactar (Historia 2).
	AgentLevelEntry AgentLevel = "entry"
	// AgentLevelTextFloor (nivel 3): el agente puede leer un archivo de
	// instrucciones. Obligatorio en toda entrada del registro (FR-A5).
	AgentLevelTextFloor AgentLevel = "text_floor"
)

// AgentDialect es la traducción de salida del contrato neutral
// (contracts/agent-integration.md) para un agente concreto. Describe una
// TRADUCCIÓN, nunca la definición de la capacidad (INV-6): ante cualquier
// duda sobre qué dialecto usar, el que manda es DialectNeutral.
type AgentDialect string

const (
	DialectNeutral AgentDialect = "neutral"
	DialectJSON    AgentDialect = "json"
	DialectClaude  AgentDialect = "claude"
	DialectText    AgentDialect = "text"
)

// AgentScope es un ámbito de configuración donde un agente puede recibir la
// capacidad: por proyecto o de una vez por máquina (usuario).
type AgentScope string

const (
	ScopeProject AgentScope = "project"
	ScopeUser    AgentScope = "user"
)

// AgentCapability es la fila del registro ÚNICO de capacidades por agente
// (data-model.md §5). Añadir un agente es añadir una entrada aquí; el reporte
// de cobertura (`mem doctor`) y la verificación de regresión se alimentan de
// esta tabla en vez de listas propias, así que un agente nuevo aparece en
// ambos sin tocarlos (FR-A4, SC-A2).
//
// Un agente AUSENTE de este registro no queda sin soporte: si invoca el
// contrato neutral, obtiene la garantía igual (FR-A3, INV-6). El registro
// sirve para instalar y reportar, no para autorizar.
//
// Alcance declarado (research.md §13.3): este registro nace como fuente
// única de lo que introduce la feature 019 — niveles, dialectos, reporte.
// Las tablas por agente que ya existen dispersas en el instalador
// (globalScopeAgents, atomicPlanWrappers, agentFiles) no se migran aquí
// todavía.
//
// Codex entró al registro después: estaba dentro del alcance del proyecto y
// recibía instalación real (registro MCP global, migración de hooks), pero al
// no figurar aquí no producía NI UNA fila en `mem doctor`, que cerraba con
// «Sin problemas» mientras el agente corría sobre un solo canal de cinco. Un
// agente que se instala pero no se observa es justo el punto ciego
// «presencia contra actividad» que el reporte existe para cerrar.
type AgentCapability struct {
	Name    string
	Dialect AgentDialect
	Levels  map[AgentLevel]bool
	Scopes  map[AgentScope]bool
	// GuardUnavailableReason explica, en una frase, por qué este agente no
	// declara AgentLevelGuard — vacío si sí lo declara. Vive en el registro
	// (no en el inspector) para que la degradación reportada en `mem doctor`
	// sea consecuencia de esta fila, nunca un caso especial escrito a mano en
	// el adaptador (FR-017, T049).
	GuardUnavailableReason string

	// EntryUnavailableReason es el equivalente para AgentLevelEntry. Existe por
	// el mismo motivo que su hermano: sin él, un agente que no declara el nivel
	// simplemente no producía fila alguna en `mem doctor`, y una ausencia sin
	// motivo es indistinguible de un olvido. Una degradación declarada es
	// información; un hueco silencioso es el defecto que este registro existe
	// para impedir.
	EntryUnavailableReason string

	// Compaction declara qué capacidades de compactación (feature 030,
	// CompactionCapability) aprovecha la integración de gomemory para este
	// agente. CompactionUnavailable es su espejo: el motivo de cada capacidad
	// que NO se usa, sea porque el cliente no la ofrece o porque se decidió no
	// usarla (INV-C1, verificado por tests/contract/compaction_capabilities_test.go).
	// Ambos mapas son obligatorios juntos: cada una de AllCompactionCapabilities()
	// debe aparecer en uno de los dos, nunca en ninguno ni en ambos.
	Compaction            map[CompactionCapability]bool
	CompactionUnavailable map[CompactionCapability]string
}

// HasLevel reporta si esta capacidad declara el nivel dado.
func (c AgentCapability) HasLevel(l AgentLevel) bool {
	return c.Levels[l]
}

// KnownAgents es el registro único de capacidades (data-model.md §5). Toda
// entrada DEBE declarar AgentLevelTextFloor (FR-A5). AgentLevelGuard solo se
// declara para agentes que puedan invocar un comando ANTES de presentar el
// plan y respetar su decisión — declararlo sin esa capacidad produciría un
// fallo silencioso.
var KnownAgents = []AgentCapability{
	{
		Name:    "claude",
		Dialect: DialectClaude,
		Levels: map[AgentLevel]bool{
			AgentLevelGuard:     true,
			AgentLevelEntry:     true,
			AgentLevelTextFloor: true,
		},
		Scopes: map[AgentScope]bool{
			ScopeProject: true,
			ScopeUser:    true,
		},
		// Compactación (feature 030, research.md R1/R12): documentación oficial
		// de hooks — PostCompact.compact_summary (C6) y SubagentStop.
		// last_assistant_message (C3) llegan tal cual. C1 (PreCompact.
		// newCustomInstructions) SÍ lo ofrece el cliente, pero la integración NO
		// lo usa: C2+C6 cubren la misma necesidad sin reabrir PreCompact, que
		// esta base de código retiró deliberadamente porque su salida no
		// sobrevive a la compactación (claude_code_hooks_test.go).
		Compaction: map[CompactionCapability]bool{
			CompactionPostCompactChannel: true,
			CompactionSubagentFinalText:  true,
			CompactionAgentTurnChannel:   true,
			CompactionHumanChannel:       true,
			CompactionSummaryInput:       true,
		},
		CompactionUnavailable: map[CompactionCapability]string{
			CompactionPreCompactInput: "el cliente ofrece PreCompact.newCustomInstructions, pero no se usa: " +
				"SessionStart(compact) (C2) y PostCompact.compact_summary (C6) ya cubren la memoria de la " +
				"sesión sin reabrir un hook que esta base de código retiró por decisión previa",
		},
	},
	{
		Name:    "opencode",
		Dialect: DialectText,
		Levels: map[AgentLevel]bool{
			// Sin AgentLevelGuard: su ciclo no ofrece un punto de decisión
			// antes de presentar el plan — degradación declarada
			// (research.md §11), no cobertura oculta.
			AgentLevelEntry:     true,
			AgentLevelTextFloor: true,
		},
		Scopes: map[AgentScope]bool{
			ScopeProject: true,
			ScopeUser:    true,
		},
		GuardUnavailableReason: "el ciclo del agente no ofrece un punto de decisión antes de presentar el plan",
		// Compactación (feature 030, research.md R1): tipos instalados de
		// @opencode-ai/plugin y @opencode-ai/sdk — experimental.session.compacting
		// (C1), el evento session.compacted (C2/C6), tool.execute.after (C3) y
		// tui.showToast (C5). C4 lo entrega experimental.chat.system.transform,
		// en el turno siguiente (no en el mismo fin de turno).
		Compaction: map[CompactionCapability]bool{
			CompactionPreCompactInput:    true,
			CompactionPostCompactChannel: true,
			CompactionSubagentFinalText:  true,
			CompactionAgentTurnChannel:   true,
			CompactionHumanChannel:       true,
			CompactionSummaryInput:       true,
		},
		CompactionUnavailable: map[CompactionCapability]string{},
	},
	{
		Name:    "codex",
		Dialect: DialectText,
		Levels: map[AgentLevel]bool{
			// Entry SÍ, Guard no. La distinción se comprobó en sesión
			// interactiva (Codex 0.151.0): el evento UserPromptSubmit dispara y
			// su stdout llega al modelo como contexto, que es todo lo que la
			// entrada al modo plan necesita — el mismo canal por el que la
			// resuelve Claude Code. Lo que sigue sin existir es un borde de
			// SALIDA: ninguna llamada a herramienta marca «estoy presentando el
			// plan», así que no hay dónde enganchar un guardián.
			//
			// Esta entrada dijo durante varias versiones que Codex tampoco
			// sostenía Entry. Era falso, y sobrevivió porque una capacidad
			// declarada ausente no la vuelve a comprobar nadie.
			AgentLevelEntry:     true,
			AgentLevelTextFloor: true,
		},
		Scopes: map[AgentScope]bool{
			// Solo usuario: Codex registra su configuración una vez por máquina
			// en ~/.codex/config.toml, sin equivalente por proyecto.
			ScopeUser: true,
		},
		GuardUnavailableReason: "el agente no expone una llamada a herramienta que marque «estoy presentando el plan», que es lo que hace interceptable el borde de salida en Claude Code (ExitPlanMode)",
		// Compactación (feature 030, research.md R1): documentación oficial
		// de hooks (learn.chatgpt.com/docs/hooks) + inspección del binario
		// instalado (0.154.0, strings): SubagentStop.last_assistant_message
		// (C3) y systemMessage (C5) existen; UserPromptSubmit entrega C4 en
		// el turno siguiente (Stop no acepta additionalContext). PreCompact
		// y PostCompact NO reciben ni aceptan el resumen compactado — sin C1
		// ni C6.
		Compaction: map[CompactionCapability]bool{
			CompactionSubagentFinalText: true,
			CompactionAgentTurnChannel:  true,
			CompactionHumanChannel:      true,
		},
		CompactionUnavailable: map[CompactionCapability]string{
			CompactionPreCompactInput: "PreCompact no admite salida que aporte contenido al resumen " +
				"compactado (solo continue/stopReason/systemMessage)",
			CompactionPostCompactChannel: "cubierta por CompactionAgentTurnChannel vía UserPromptSubmit " +
				"(Stop no acepta additionalContext en este cliente)",
			CompactionSummaryInput: "PostCompact no recibe el resumen compactado en su payload de entrada",
		},
	},
	{
		Name:    "agy",
		Dialect: DialectText,
		Levels: map[AgentLevel]bool{
			AgentLevelEntry:     true,
			AgentLevelTextFloor: true,
		},
		Scopes: map[AgentScope]bool{
			// Solo usuario: se registra en ~/.gemini/config, común a todos los
			// proyectos (docs/evidence/hcd015/agy-native.md).
			ScopeUser: true,
		},
		GuardUnavailableReason: "no se observó ninguna llamada a herramienta que marque «estoy presentando el plan»",
		// Sin evento de compactación en agy 1.4.12: gomemory no se entera de que
		// ocurrió ni recibe el resumen. El aviso que deja Stop (turn-end) llega
		// al turno siguiente como SYSTEM_MESSAGE por injectSteps de
		// PreInvocation: C4, comprobado en agy 1.6.1 y de punta a punta en 1.6.2
		// (docs/evidence/hcd129, requiere HCD-130).
		Compaction: map[CompactionCapability]bool{
			CompactionAgentTurnChannel: true,
		},
		CompactionUnavailable: map[CompactionCapability]string{
			CompactionPreCompactInput:    "agy 1.4.12 no ofrece evento de compactación",
			CompactionPostCompactChannel: "agy 1.4.12 no ofrece evento de compactación ni aviso tras compactar",
			CompactionSubagentFinalText:  "los hooks de agy 1.4.12 no entregan el texto final del subagente",
			CompactionHumanChannel: "en agy 1.6.1 con -p, systemMessage de Stop o PostInvocation no llega " +
				"a la persona; en sesión interactiva no se comprobó",
			CompactionSummaryInput: "ningún hook de agy 1.4.12 recibe el resumen compactado",
		},
	},
}

// AgentByName busca una entrada del registro por nombre. ok=false significa
// que el agente no está declarado — NO que no pueda usar el contrato neutral
// (FR-A3): solo que no hay instalación dirigida ni entrada en el reporte para
// él todavía.
func AgentByName(name string) (AgentCapability, bool) {
	for _, a := range KnownAgents {
		if a.Name == name {
			return a, true
		}
	}
	return AgentCapability{}, false
}
