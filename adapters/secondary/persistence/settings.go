package persistence

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"mem/adapters/secondary/configpath"
	"mem/domain"
)

type Settings struct {
	domain.SocraticaSettings
	// Language selecciona el idioma del proyecto (ej: "es", "en"). Vacío = default ("es").
	Language string `json:"language,omitempty"`
	// Theme selecciona la apariencia TUI: dark, light, matrix o auto.
	Theme            string   `json:"theme,omitempty"`
	AutoApprove      bool     `json:"auto_approve"`
	AutoApproveTools []string `json:"auto_approve_tools"`
	// CodeGraphDisabled apaga el grafo de código EXTERNO (CodeGraph).
	// Ausente/false = auto-detección activada.
	CodeGraphDisabled bool `json:"code_graph_disabled,omitempty"`
	// CodeGraphCommand permite apuntar a otra ruta del binario de CodeGraph.
	// Vacío = se busca "codegraph" en el PATH. Campo LEGADO: se conserva por
	// compatibilidad, pero ReadSettings lo normaliza a CodeGraphProviders
	// cuando esta lista viene vacía (feature 010).
	CodeGraphCommand string `json:"code_graph_command,omitempty"`
	// CodeGraphProviders es la lista ordenada de rutas o nombres del binario de
	// CodeGraph. ReadSettings descarta lo que no sea CodeGraph (HCD-065).
	// Vacía ⇒ se usa CodeGraphCommand legado o la autodetección en PATH.
	CodeGraphProviders []string `json:"code_graph_providers,omitempty"`
	// Budget: techo blando (CARACTERES) de get_context. Semántica normalizada en
	// ReadSettings: ausente/0 → default; negativo → sin límite (opt-out).
	Budget int `json:"budget,omitempty"`
	// CodexContextBudget: techo (CARACTERES) del contexto de arranque que recibe
	// Codex (HCD-076). Solo se aplica al arranque identificado como Codex;
	// ausente/0 = sin cambio. Ajuste del proyecto, sin capa global (Q3).
	CodexContextBudget int `json:"codex_context_budget,omitempty"`
	// CompactThreshold: huella (caracteres emitidos/sesión) que dispara el
	// recordatorio de compactación. Ausente/0 → default; negativo → desactivado.
	CompactThreshold int `json:"compact_threshold,omitempty"`
	// CompactAgentNotice activa el aviso de preparación AL AGENTE (feature 030,
	// US4), además del aviso a la persona que ya emite computeCompactNudge.
	// Ausente/false = apagado (opt-in): con la opción apagada, la salida del
	// fin de turno es idéntica a la de la spec 008 en cualquier cliente.
	CompactAgentNotice bool `json:"compact_agent_notice,omitempty"`
	// DedupWindowDays: ventana (días) del dedup por identidad. Ausente/0 →
	// default; negativo → sin dedup por identidad.
	DedupWindowDays int `json:"dedup_window_days,omitempty"`
	// SynapseDisabled apaga la formación automática de sinapsis (aristas de
	// co-activación en sesión) al guardar una memoria. Ausente/false = activada
	// (misma lógica opt-out que SpeckitContextDisabled).
	SynapseDisabled bool `json:"synapse_disabled,omitempty"`
	// SpeckitContextDisabled apaga el brazo extensor hacia spec-kit (feature
	// 011): el hook before_specify de la extensión gomemory-context deja de
	// incorporar el resumen de mem context. Ausente/false = activado, mismo
	// patrón opt-out que CodeGraphDisabled. Se lee directo de este JSON desde
	// el script del hook (sin pasar por mem settings), así el gate no depende
	// de que la CLI/TUI ya lo expongan.
	SpeckitContextDisabled bool `json:"speckit_context_disabled,omitempty"`
	// UpdateCheckDisabled apaga en este proyecto la consulta de versión nueva y
	// su aviso (feature 034, FR-031). GOMEMORY_NO_UPDATE_CHECK=1 lo apaga en
	// todo el usuario y tiene prioridad.
	UpdateCheckDisabled bool `json:"update_check_disabled,omitempty"`
	// Agents y AgentScope son la selección de `mem install` (feature 034,
	// FR-023): qué agentes se configuran y en qué alcance ("project" o
	// "global"). Ausente = los detectados. Las reinstalaciones, incluida la
	// de `mem update`, la reutilizan sin preguntar.
	Agents     []string `json:"agents,omitempty"`
	AgentScope string   `json:"agent_scope,omitempty"`
	// ReviewMaxFixRounds: presupuesto de rondas de corrección de la revisión
	// adversarial (feature 027, INV-009). Ausente/0 → default. A diferencia de
	// los tunables de huella, un valor negativo NO significa «sin límite»:
	// applyReviewDefaults lo normaliza al defecto, porque una revisión sin
	// techo de rondas es exactamente el bucle infinito que la invariante existe
	// para impedir.
	ReviewMaxFixRounds int `json:"review_max_fix_rounds,omitempty"`
	// ReviewAutoFixSeverities: severidades que pueden corregirse sin
	// autorización explícita caso a caso. Ausente/vacía → CRITICAL y HIGH.
	// Una lista vacía nunca se interpreta como «todas»: convertiría un hallazgo
	// informativo en material corregible automáticamente.
	ReviewAutoFixSeverities []string `json:"review_auto_fix_severities,omitempty"`
	// ReviewFixAuthorized declara si las revisiones del proyecto pueden corregir
	// hallazgos confirmados o son de solo lectura (feature 028, FR-018). Puntero
	// a propósito: un bool JSON no distingue "ausente" de "false", y ausente debe
	// significar autorizado —el comportamiento de todas las revisiones anteriores—
	// mientras que un false explícito debe respetarse.
	ReviewFixAuthorized *bool `json:"review_fix_authorized,omitempty"`
	// AtomicPlanDisabled apaga la planificación atómica en modo plan (feature
	// 013): `mem plan-context` / get_plan_context terminan sin salida. Ausente/
	// false = activada, mismo patrón opt-out que SpeckitContextDisabled. Un
	// bool JSON no distingue "ausente" de "false", y la funcionalidad debe
	// quedar ON sin que el usuario tenga que optar por ella.
	AtomicPlanDisabled bool `json:"atomic_plan_disabled,omitempty"`
	// PlanGuardDisabled apaga la exigencia de forma del plan (feature 019):
	// `mem hook plan-guard` deja de evaluar y devolver planes sin forma de
	// árbol, permitiendo siempre. Ausente/false = activada, mismo patrón
	// opt-out que AtomicPlanDisabled.
	PlanGuardDisabled bool `json:"plan_guard_disabled,omitempty"`
	// ExpandDisabled es el interruptor de emergencia del módulo expand (feature
	// 040): con true, `mem hook expand` permite siempre sin emitir nada.
	// ExpandOff apaga supertools concretas (rules, shield, flow, instincts).
	// ExpandCompactThreshold es el número de herramientas interceptadas tras el
	// que se sugiere strategic-compact; fuera de 10–1000 se usa el default.
	ExpandDisabled         bool     `json:"expand_disabled,omitempty"`
	ExpandOff              []string `json:"expand_off,omitempty"`
	ExpandCompactThreshold int      `json:"expand_compact_threshold,omitempty"`
	// ContextDefaultBudget/ContextMinRelevance/ContextMaxItems/
	// ContextCompressionDisabled/ContextDedupDisabled: ajustes de
	// BuildContextPack (feature 015). Mismo patrón que Budget/CompactThreshold
	// (0 → default, negativo → opt-out explícito) para los numéricos, y mismo
	// patrón opt-out `...Disabled` que SpeckitContextDisabled/AtomicPlanDisabled
	// para los booleanos.
	ContextDefaultBudget       int     `json:"context_default_budget,omitempty"`
	ContextMinRelevance        float64 `json:"context_min_relevance,omitempty"`
	ContextMaxItems            int     `json:"context_max_items,omitempty"`
	ContextCompressionDisabled bool    `json:"context_compression_disabled,omitempty"`
	ContextDedupDisabled       bool    `json:"context_dedup_disabled,omitempty"`
	// UsageWindowTokens: ventana de referencia (tokens) para `mem usage`.
	// Ausente/0 = SIN ventana — a diferencia de Budget/ContextDefaultBudget,
	// 0 NO se normaliza a ningún default: ningún valor por defecto puede
	// corresponder a la ventana de un agente concreto (feature 020, FR-014).
	UsageWindowTokens int `json:"usage_window_tokens,omitempty"`
	// ContextIndexMode: emisión de contexto en modo índice. Ausente/false =
	// modo completo, el comportamiento actual (feature 020, FR-034).
	ContextIndexMode bool `json:"context_index_mode,omitempty"`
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
	// ProtectedBranches son las ramas en las que la ceremonia HCD sugiere no
	// trabajar una unidad (HCD-089). Ausente/vacía = domain.DefaultProtectedBranches.
	ProtectedBranches []string `json:"protected_branches,omitempty"`
	// HCDGitFlow controla la política Git de la ceremonia HCD (HCD-107):
	// "off" (por defecto), "batch" o "per-unit".
	HCDGitFlow string `json:"hcd_git_flow,omitempty"`
}

// Defaults de la huella de contexto (feature 008). En CARACTERES emitidos salvo
// DedupWindowDays (días). ~24k chars ≈ 6k tokens; ~48k chars ≈ 12k tokens.
const (
	DefaultBudget           = 24000
	DefaultCompactThreshold = 48000
	DefaultDedupWindowDays  = 7
)

// Defaults del Context Optimization Engine (feature 015). ContextMinRelevance
// en escala 0–1; el resto en tokens/cantidad de items.
const (
	DefaultContextBudget       = 4000
	DefaultContextMinRelevance = 0.65
	DefaultContextMaxItems     = 20
)

func DefaultSettings() Settings {
	return Settings{
		Language:    "es",
		AutoApprove: false,
		// Derivado de domain: son las tools que ApplyAutoApprove escribe como
		// `autoApprove` para Cursor. Cuando esta lista estaba
		// escrita a mano se quedó sin get_plan_context ni las 5 del grafo, así que
		// esos agentes pedían permiso justo en la acción que debía ser automática.
		// forget_memory queda fuera por destructiva (MCPAutoApprovableTools).
		AutoApproveTools:     domain.MCPAutoApprovableTools(),
		Budget:               DefaultBudget,
		CompactThreshold:     DefaultCompactThreshold,
		DedupWindowDays:      DefaultDedupWindowDays,
		ContextDefaultBudget: DefaultContextBudget,
		ContextMinRelevance:  DefaultContextMinRelevance,
		ContextMaxItems:      DefaultContextMaxItems,

		ExpandCompactThreshold: domain.ExpandDefaultCompactThreshold,

		ReviewMaxFixRounds:      domain.DefaultMaxFixRounds,
		ReviewAutoFixSeverities: defaultReviewAutoFixSeverities(),
	}
}

// defaultReviewAutoFixSeverities deriva la política por defecto del dominio en
// vez de escribir ["CRITICAL","HIGH"] a mano: si mañana cambia qué cuenta como
// severo, este defecto lo sigue solo. Es el mismo motivo por el que
// AutoApproveTools se deriva de domain.MCPAutoApprovableTools().
func defaultReviewAutoFixSeverities() []string {
	severas := []domain.Severity{domain.SeverityCritical, domain.SeverityHigh}
	out := make([]string, 0, len(severas))
	for _, s := range severas {
		out = append(out, string(s))
	}
	return out
}

// applyReviewDefaults normaliza la política de revisión tras leer un
// settings.json que puede no traer las claves nuevas.
//
// Nota deliberada: aquí un valor negativo NO se conserva como opt-out, al
// revés que en applyFootprintDefaults. Allí «sin límite» es una elección
// razonable sobre cuánto contexto emitir; aquí sería una revisión que puede
// corregir indefinidamente sin escalar nunca.
func applyReviewDefaults(s *Settings) {
	if s.ReviewMaxFixRounds <= 0 {
		s.ReviewMaxFixRounds = domain.DefaultMaxFixRounds
	}
	if len(s.ReviewAutoFixSeverities) == 0 {
		s.ReviewAutoFixSeverities = defaultReviewAutoFixSeverities()
	}
}

// applyFootprintDefaults normaliza los tunables de la feature 008 tras leer un
// settings.json que puede no traer las claves nuevas: valor 0 (ausente) toma el
// default; un valor negativo se conserva (opt-out explícito). Así la reducción
// de huella queda activa por defecto para bases previas sin romper el opt-out.
func applyFootprintDefaults(s *Settings) {
	if s.Budget == 0 {
		s.Budget = DefaultBudget
	}
	if s.CompactThreshold == 0 {
		s.CompactThreshold = DefaultCompactThreshold
	}
	if s.DedupWindowDays == 0 {
		s.DedupWindowDays = DefaultDedupWindowDays
	}
}

// applyContextDefaults normaliza los ajustes de BuildContextPack (feature
// 015) tras leer un settings.json que puede no traer las claves nuevas:
// ausente/0 toma el default; negativo se conserva tal cual (opt-out
// explícito que el caso de uso interpreta como "sin filtro"/"sin tope").
func applyContextDefaults(s *Settings) {
	if s.ContextDefaultBudget == 0 {
		s.ContextDefaultBudget = DefaultContextBudget
	}
	if s.ContextMinRelevance == 0 {
		s.ContextMinRelevance = DefaultContextMinRelevance
	}
	if s.ContextMaxItems == 0 {
		s.ContextMaxItems = DefaultContextMaxItems
	}
}

func SettingsPath(root string) string {
	return filepath.Join(root, MemDir, "settings.json")
}

func ReadSettings(root string) Settings {
	path := SettingsPath(root)
	data, err := os.ReadFile(path)
	if err != nil {
		return DefaultSettings()
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return DefaultSettings()
	}
	normalizeSettings(&s)
	return s
}

// normalizeSettings aplica los valores por defecto y las correcciones de
// lectura. WriteSettings la reutiliza para saber qué cambió el comando.
func normalizeSettings(s *Settings) {
	applyFootprintDefaults(s)
	applyCodeGraphProvidersDefault(s)
	applyContextDefaults(s)
	applyReviewDefaults(s)
	applyExpandDefaults(s)
	applyLanguageDefaults(s)
}

var languageValidatorMu sync.RWMutex
var languageValidator func(string) bool

// SetLanguageValidator registra el validador de códigos de idioma descubiertos
// por el catálogo i18n (HCD-056, Tarea 4).
func SetLanguageValidator(fn func(string) bool) {
	languageValidatorMu.Lock()
	defer languageValidatorMu.Unlock()
	languageValidator = fn
}

func applyLanguageDefaults(s *Settings) {
	lang := strings.ToLower(strings.TrimSpace(s.Language))
	if lang == "" || strings.ContainsAny(lang, "/\\.") {
		s.Language = "es"
		return
	}
	languageValidatorMu.RLock()
	validator := languageValidator
	languageValidatorMu.RUnlock()
	if validator != nil && !validator(lang) {
		s.Language = "es"
		return
	}
	s.Language = lang
}

// applyExpandDefaults normaliza el umbral de strategic-compact (feature 040):
// ausente o fuera de 10–1000 toma el default, para que un valor absurdo no
// convierta la sugerencia en ruido ni la anule.
func applyExpandDefaults(s *Settings) {
	if s.ExpandCompactThreshold < domain.ExpandMinCompactThreshold || s.ExpandCompactThreshold > domain.ExpandMaxCompactThreshold {
		s.ExpandCompactThreshold = domain.ExpandDefaultCompactThreshold
	}
}

// applyCodeGraphProvidersDefault normaliza el campo legado CodeGraphCommand
// (singular) a CodeGraphProviders (lista) cuando esta última no viene
// explícita en el settings.json — así una base existente que solo conoce el
// campo viejo sigue funcionando sin migración manual (feature 010).
//
// Solo CodeGraph es proveedor (HCD-065): lo demás que nombre un settings.json
// heredado se descarta, y una lista vacía vuelve a la autodetección.
func applyCodeGraphProvidersDefault(s *Settings) {
	if !domain.IsCodeGraphCommand(s.CodeGraphCommand) {
		s.CodeGraphCommand = ""
	}
	kept := s.CodeGraphProviders[:0]
	for _, p := range s.CodeGraphProviders {
		if domain.IsCodeGraphCommand(p) {
			kept = append(kept, p)
		}
	}
	s.CodeGraphProviders = kept
	if len(s.CodeGraphProviders) == 0 && s.CodeGraphCommand != "" {
		s.CodeGraphProviders = []string{s.CodeGraphCommand}
	}
	if len(s.CodeGraphProviders) == 0 {
		s.CodeGraphProviders = nil
	}
}

// WriteSettings guarda los ajustes del proyecto. Sobre un archivo existente
// escribe solo las claves que el comando cambió respecto a la lectura
// normalizada del archivo y conserva el resto tal cual, incluidas las claves
// que este binario no conoce: así un binario de otra versión no borra ajustes
// ajenos (HCD-079, Q5 y Q6). Sin archivo previo escribe el struct completo.
func WriteSettings(root string, s Settings) error {
	path := SettingsPath(root)
	if err := EnsureDir(root); err != nil {
		return err
	}
	data, err := settingsContent(path, s)
	if err != nil {
		return err
	}
	return writeSettingsFileAtomic(path, data)
}

// escribirContenidoAjustes escribe el contenido en el temporal. Es una variable
// para que las pruebas simulen un fallo a mitad de escritura (HCD-079 C-05).
var escribirContenidoAjustes = func(f *os.File, data []byte) error {
	_, err := f.Write(data)
	return err
}

// writeSettingsFileAtomic sustituye el archivo de forma atómica: temporal en el
// mismo directorio, fsync, renombrado y fsync del directorio. Un fallo deja el
// archivo anterior completo y retira el temporal. Si settings.json es un enlace,
// se escribe su destino y el enlace se conserva. Modo 0600: preferencias y
// rutas del proyecto solo para su dueño (H-05).
func writeSettingsFileAtomic(path string, data []byte) (err error) {
	destino := path
	if info, e := os.Lstat(path); e == nil && info.Mode()&os.ModeSymlink != 0 {
		if destino, err = filepath.EvalSymlinks(path); err != nil {
			return err
		}
	}
	dir := filepath.Dir(destino)
	tmp, err := os.CreateTemp(dir, ".settings-*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	if err = tmp.Chmod(0o600); err != nil {
		return err
	}
	if err = escribirContenidoAjustes(tmp, data); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmp.Name(), destino); err != nil {
		return err
	}
	if d, e := os.Open(dir); e == nil {
		_ = d.Sync() // mejor esfuerzo: no todos los sistemas admiten fsync de directorio
		_ = d.Close()
	}
	return nil
}

// settingsContent calcula el JSON que se guarda en path para s.
func settingsContent(path string, s Settings) ([]byte, error) {
	actual, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return json.MarshalIndent(s, "", "  ")
	}
	if err != nil {
		return nil, err
	}
	var archivo map[string]json.RawMessage
	var base Settings
	// Un archivo que no se puede leer completo no se sobrescribe (HCD-079 Q4):
	// ReadSettings habría devuelto los valores de fábrica y guardarlos
	// borraría todos los ajustes de la persona.
	err = json.Unmarshal(actual, &archivo)
	if err == nil {
		err = json.Unmarshal(actual, &base)
	}
	if err != nil {
		return nil, fmt.Errorf("%s no se puede leer completo (%v): corrígelo o bórralo y vuelve a intentarlo; gomemory no lo sobrescribe para no perder ajustes", path, err)
	}
	normalizeSettings(&base)
	for _, clave := range ajustesRetirados {
		delete(archivo, clave)
	}
	nuevo, err := settingsFields(s)
	if err != nil {
		return nil, err
	}
	leido, err := settingsFields(base)
	if err != nil {
		return nil, err
	}
	for clave := range union(nuevo, leido) {
		valor, enNuevo := nuevo[clave]
		previo, enLeido := leido[clave]
		if enNuevo == enLeido && bytes.Equal(valor, previo) {
			continue // el comando no lo cambió: se conserva lo que había
		}
		if enNuevo {
			archivo[clave] = valor
		} else {
			delete(archivo, clave)
		}
	}
	return json.MarshalIndent(archivo, "", "  ")
}

// ajustesRetirados son claves que gomemory dejó de usar y purga al guardar.
// No son desconocidas: este binario sabe que se retiraron (HCD-069, HCD-079 Q7).
// Cada retirada futura añade aquí su clave.
var ajustesRetirados = []string{"adr_sync_enabled", "code_impact_annotation_disabled"}

// settingsFields serializa s como mapa de clave a valor JSON canónico.
func settingsFields(s Settings) (map[string]json.RawMessage, error) {
	data, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	var m map[string]json.RawMessage
	return m, json.Unmarshal(data, &m)
}

func union(a, b map[string]json.RawMessage) map[string]bool {
	claves := make(map[string]bool, len(a)+len(b))
	for k := range a {
		claves[k] = true
	}
	for k := range b {
		claves[k] = true
	}
	return claves
}

// ApplyAutoApprove escribe (o, con AutoApprove apagado, retira) la lista
// autoApprove de la entrada gomemory en los .mcp.json del proyecto. Un archivo
// ausente o sin entrada gomemory no es de gomemory y se deja intacto; un JSON
// ilegible o una escritura fallida se informan en vez de dar falso éxito. Se
// reemplaza de forma atómica conservando el modo del archivo, que suele ser
// compartido con el repositorio. El reemplazo con rename sustituiría un enlace
// simbólico por un archivo normal: en un proyecto se rechaza cualquier tramo
// enlazado y en el HOME se escribe en el destino (configpath.ForRoot).
func ApplyAutoApprove(root string, s Settings) error {
	if s.AutoApprove && len(s.AutoApproveTools) == 0 {
		return nil
	}
	for _, rel := range [][]string{{".mcp.json"}, {".cursor", "mcp.json"}} {
		path, err := configpath.ForRoot(root, rel...)
		if err != nil {
			return err
		}
		if err := applyAutoApproveFile(path, s); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	return nil
}

func applyAutoApproveFile(path string, s Settings) error {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var cfg map[string]interface{}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return err
	}
	ms, ok := cfg["mcpServers"].(map[string]interface{})
	if !ok {
		return nil
	}
	entry, ok := ms["gomemory"].(map[string]interface{})
	if !ok {
		return nil
	}
	if s.AutoApprove {
		entry["autoApprove"] = s.AutoApproveTools
	} else {
		if _, had := entry["autoApprove"]; !had {
			return nil
		}
		delete(entry, "autoApprove")
	}
	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, out, info.Mode().Perm())
}

// ReviewPolicy traduce los ajustes del proyecto a la política que consume el dominio.
//
// Existe para que StartReview no tenga que conocer la forma del settings.json ni
// reimplantar defectos: hasta la funcionalidad 028 los reimplantaba a mano y la
// configuración del proyecto no tenía ningún efecto observable (FR-017).
func (s Settings) ReviewPolicy() domain.ReviewPolicy {
	severidades := make([]domain.Severity, 0, len(s.ReviewAutoFixSeverities))
	for _, severidad := range s.ReviewAutoFixSeverities {
		severidades = append(severidades, domain.Severity(severidad))
	}
	politica := domain.ReviewPolicy{
		FixAuthorized:     true,
		MaxFixRounds:      s.ReviewMaxFixRounds,
		AutoFixSeverities: severidades,
	}
	if s.ReviewFixAuthorized != nil {
		politica.FixAuthorized = *s.ReviewFixAuthorized
	}
	return politica
}
