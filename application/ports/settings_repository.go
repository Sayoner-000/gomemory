package ports

import "mem/domain"

type SettingsData struct {
	domain.SocraticaSettings
	// Language selecciona el idioma del proyecto (ej: "es", "en"). Vacío = default ("es").
	Language string `json:"language,omitempty"`
	// Theme selecciona la apariencia TUI: dark, light, matrix o auto.
	Theme string `json:"theme,omitempty"`
	// UpdateCheckDisabled, Agents y AgentScope (feature 034): aviso de versión
	// y selección de `mem install`. Deben viajar aquí: Write reconstruye el
	// Settings completo desde esta struct y perdería lo que no esté.
	UpdateCheckDisabled bool     `json:"update_check_disabled,omitempty"`
	Agents              []string `json:"agents,omitempty"`
	AgentScope          string   `json:"agent_scope,omitempty"`

	AutoApprove      bool     `json:"auto_approve"`
	AutoApproveTools []string `json:"auto_approve_tools"`
	// CodeGraphDisabled apaga el grafo de código externo (CodeGraph).
	// Ausente/false = auto-detección activada.
	CodeGraphDisabled bool `json:"code_graph_disabled,omitempty"`
	// CodeGraphCommand apunta a otra ruta del binario de CodeGraph. Vacío = default.
	// Legado: ver CodeGraphProviders (feature 010).
	CodeGraphCommand string `json:"code_graph_command,omitempty"`
	// CodeGraphProviders es la lista ordenada (prioridad) de proveedores de
	// grafo de código candidatos (feature 010, Historia 3).
	CodeGraphProviders []string `json:"code_graph_providers,omitempty"`
	// Budget es el techo blando (en CARACTERES emitidos) de get_context. <=0 =
	// sin límite (opt-in). Reduce la huella persistente del contexto de arranque.
	Budget int `json:"budget,omitempty"`
	// CodexContextBudget es el techo (CARACTERES) del contexto de arranque de
	// Codex (HCD-076). Ausente/0 = sin cambio respecto al de los demás agentes.
	CodexContextBudget int `json:"codex_context_budget,omitempty"`
	// CompactThreshold es la huella (en caracteres emitidos por gomemory en la
	// sesión) a partir de la cual el hook de fin de turno sugiere compactar. <=0 =
	// desactivado.
	CompactThreshold int `json:"compact_threshold,omitempty"`
	// CompactAgentNotice activa el aviso de preparación al agente además del
	// aviso a la persona (feature 030, US4). Ausente/false = apagado (opt-in).
	CompactAgentNotice bool `json:"compact_agent_notice,omitempty"`
	// DedupWindowDays es la ventana (días) para consolidar memorias equivalentes
	// (mismo proyecto+tipo+título) en vez de crear filas nuevas. <=0 = sin dedup
	// por identidad.
	DedupWindowDays int `json:"dedup_window_days,omitempty"`
	// SynapseDisabled apaga la formación automática de sinapsis (aristas de
	// co-activación en sesión). Ausente/false = activada.
	SynapseDisabled bool `json:"synapse_disabled,omitempty"`
	// SpeckitContextDisabled apaga el brazo extensor hacia spec-kit (feature
	// 011, historia 4). Ausente/false = activado.
	SpeckitContextDisabled bool `json:"speckit_context_disabled,omitempty"`
	// AtomicPlanDisabled apaga la planificación atómica en modo plan (feature
	// 013, historia 4): get_plan_context deja de emitir método y contexto.
	// Ausente/false = activada, mismo patrón opt-out que SpeckitContextDisabled.
	AtomicPlanDisabled bool `json:"atomic_plan_disabled,omitempty"`
	// PlanGuardDisabled apaga la exigencia de forma del plan (feature 019,
	// historia 1): `mem hook plan-guard` deja de evaluar y devolver planes sin
	// forma de árbol, permitiendo siempre. Ausente/false = activada, mismo
	// patrón opt-out que AtomicPlanDisabled.
	PlanGuardDisabled bool `json:"plan_guard_disabled,omitempty"`
	// ExpandDisabled es el interruptor de emergencia del módulo expand (feature
	// 040): con true, `mem hook expand` permite siempre sin emitir nada.
	// ExpandOff apaga supertools concretas (rules, shield, flow, instincts).
	// ExpandCompactThreshold es el número de herramientas interceptadas tras el
	// que se sugiere strategic-compact; fuera de 10–1000 se usa el default.
	ExpandDisabled         bool     `json:"expand_disabled,omitempty"`
	ExpandOff              []string `json:"expand_off,omitempty"`
	ExpandCompactThreshold int      `json:"expand_compact_threshold,omitempty"`
	// ContextDefaultBudget es el presupuesto de tokens por defecto para
	// `mem pack build` cuando el ajuste se consulta programáticamente (el CLI
	// exige --max-tokens explícito). Ausente/0 = default de fábrica; negativo
	// no tiene sentido (un presupuesto no puede ser "ilimitado") y se trata
	// como ausente (feature 015).
	ContextDefaultBudget int `json:"context_default_budget,omitempty"`
	// ContextMinRelevance es el umbral mínimo de relevancia (0–1) para que un
	// candidato entre a un ContextPack. Ausente/0 = default de fábrica;
	// negativo = sin filtro de relevancia (opt-out explícito, feature 015).
	ContextMinRelevance float64 `json:"context_min_relevance,omitempty"`
	// ContextMaxItems es el tope de candidatos a considerar antes de rankear.
	// Ausente/0 = default de fábrica; negativo = sin tope (feature 015).
	ContextMaxItems int `json:"context_max_items,omitempty"`
	// ContextCompressionDisabled apaga la compresión estructural de
	// BuildContextPack (Compression=None en vez de Structural). Ausente/false
	// = activada, mismo patrón opt-out que SpeckitContextDisabled
	// (feature 015).
	ContextCompressionDisabled bool `json:"context_compression_disabled,omitempty"`
	// ContextDedupDisabled apaga la deduplicación de BuildContextPack.
	// Ausente/false = activada (feature 015).
	ContextDedupDisabled bool `json:"context_dedup_disabled,omitempty"`
	// UsageWindowTokens es la ventana de referencia (en tokens) contra la que
	// `mem usage` expresa el ahorro como porcentaje. Ausente/0 = sin ventana:
	// esa línea del reporte no se muestra. Es un valor que PROVEE el usuario,
	// nunca una lectura ni un default que presuma la ventana de ningún agente
	// concreto (feature 020, FR-014).
	UsageWindowTokens int `json:"usage_window_tokens,omitempty"`
	// ContextIndexMode activa la emisión de contexto en modo índice: protocolo
	// íntegro + una línea por memoria (id, tipo, título), detalle bajo demanda
	// con get_memory(id). Ausente/false = modo completo, el comportamiento
	// actual (feature 020, FR-034).
	ContextIndexMode bool `json:"context_index_mode,omitempty"`
	// ReviewMaxFixRounds, ReviewAutoFixSeverities y ReviewFixAuthorized son la
	// política de revisión adversarial del proyecto (feature 028, FR-017).
	//
	// Viajan en SettingsData y no solo en el Settings de persistencia por una razón
	// concreta: Write reconstruye el Settings COMPLETO a partir de esta struct, así
	// que un campo que no esté aquí se pierde al guardar cualquier otra preferencia.
	// La política de revisión se estaba borrando así, en silencio.
	ReviewMaxFixRounds      int      `json:"review_max_fix_rounds,omitempty"`
	ReviewAutoFixSeverities []string `json:"review_auto_fix_severities,omitempty"`
	// ReviewFixAuthorized es un puntero porque un bool JSON no distingue "ausente"
	// de "false", y aquí la diferencia decide si una revisión puede corregir.
	ReviewFixAuthorized *bool `json:"review_fix_authorized,omitempty"`
	// OctopusEnabled activa el módulo Octopus AAR: el enrutador adaptativo que
	// decide si una unidad de trabajo se ejecuta inline o se delega a un
	// subagente (feature 027). Ausente/false = APAGADO.
	//
	// Polaridad en POSITIVO, a diferencia de los ajustes vecinos `...Disabled`:
	// aquellos refinan un flujo que ya existe y debe seguir activo sin que nadie
	// opte por él; Octopus es un flujo nuevo completo y grande, y apagado debe
	// significar huella observable cero (INV-AAR-019). Mismo patrón opt-in que
	// CompactAgentNotice.
	OctopusEnabled bool `json:"octopus_enabled,omitempty"`
	// --- Octopus AAR: topes y reparto del presupuesto (feature 027) ---
	//
	// Misma semántica de ausencia que Budget/CompactThreshold: 0 o ausente = el
	// valor de fábrica que declara el dominio. No se repiten aquí las cifras;
	// la única fuente son las constantes de domain/octopus_policy.go y
	// domain/octopus_budget.go.
	OctopusMaxSubagents int `json:"octopus_max_subagents,omitempty"`
	OctopusMaxParallel  int `json:"octopus_max_parallel,omitempty"`
	OctopusMaxDepth     int `json:"octopus_max_depth,omitempty"`
	OctopusMaxRetries   int `json:"octopus_max_retries,omitempty"`
	// Reparto porcentual de la sesión. Si los tres no suman 100, el dominio cae
	// al reparto de fábrica en vez de producir un presupuesto roto.
	OctopusMainAgentPct  int `json:"octopus_main_agent_pct,omitempty"`
	OctopusDelegationPct int `json:"octopus_delegation_pct,omitempty"`
	OctopusValidationPct int `json:"octopus_validation_pct,omitempty"`
	// --- Compresión nativa (feature 033) ---
	//
	// ContextCompressionLevel: "none" | "structural" | "max". Ausente = el
	// comportamiento de la v2.25.0 ("structural", o "none" si el heredado
	// ContextCompressionDisabled está a true); domain.ParseCompressionLevel
	// resuelve la precedencia. `mem install` escribe "max" solo en proyectos sin
	// ajustes previos.
	ContextCompressionLevel string `json:"context_compression_level,omitempty"`
	// ToolOutputCompression activa el hook que comprime la salida de las
	// herramientas del agente. Opt-in: reescribe lo que el modelo ve de
	// herramientas ajenas a gomemory (research.md R11).
	ToolOutputCompression bool `json:"tool_output_compression,omitempty"`
	// ConciseOutputDirective añade la directiva de respuestas concisas a la zona
	// volátil del contexto (FR-032). Opt-in.
	ConciseOutputDirective bool `json:"concise_output_directive,omitempty"`
	// Topes del motor. 0 o ausente = el valor de fábrica de
	// domain/compression_policy.go, la única fuente de las cifras.
	CompressionMinTokens            int `json:"compression_min_tokens,omitempty"`
	CompressionOriginalsTTLDays     int `json:"compression_originals_ttl_days,omitempty"`
	CompressionOriginalsMaxMB       int `json:"compression_originals_max_mb,omitempty"`
	CompressionAdaptiveThresholdPct int `json:"compression_adaptive_threshold_pct,omitempty"`
	// ProtectedBranches: ramas protegidas de la ceremonia HCD (HCD-089).
	// Vacía = domain.DefaultProtectedBranches.
	ProtectedBranches []string `json:"protected_branches,omitempty"`
	// HCDGitFlow: política de consejos Git de la ceremonia HCD (HCD-107):
	// "off" (por defecto), "batch" o "per-unit".
	HCDGitFlow string `json:"hcd_git_flow,omitempty"`
}

type SettingsRepository interface {
	Read(root string) SettingsData
	Write(root string, s SettingsData) error
	ApplyAutoApprove(root string, s SettingsData) error
}
