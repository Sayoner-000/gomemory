package clikit

import (
	"io"

	"mem/application/ports"
	"mem/application/usecases"
)

type Deps struct {
	Socratica *usecases.SocraticaFlow
	HCD       *usecases.HCD
	// HistoryIndex y HistoryQuery son el backfill y la consulta del historial
	// de decisiones (HCD-046). Pueden ser nil: los comandos responden internal.
	HistoryIndex *usecases.IndexHistory
	HistoryQuery *usecases.HistoryQuery
	// SocraticaExec lanza el agente destino con el prompt aprobado y
	// SocraticaPrint construye el lanzador de --print (feature 039, R4).
	SocraticaExec  ports.AgentLauncher
	SocraticaPrint func(w io.Writer, raw bool) ports.AgentLauncher
	// Root y Project son la raíz y el identificador de proyecto ya resueltos
	// por el composition root (infrastructure.NewContainer) antes de
	// construir el resto de repos — la única fuente de verdad para "a qué
	// proyecto pertenece esta invocación", en vez de que cada comando los
	// recalcule por su cuenta.
	Root    string
	Project string

	MemoryRepo     ports.MemoryRepository
	SessionRepo    ports.SessionRepository
	RelationRepo   ports.RelationRepository
	ReviewRepo     ports.ReviewRepository
	ConsensusRepo  ports.ConsensusRepository
	SettingsRepo   ports.SettingsRepository
	ProjectRepo    ports.ProjectRepository
	ContextBuilder ports.ContextBuilder
	// DeliveryLog registra qué material ya recibió el agente en la sesión en
	// curso, para no reenviarlo. Puede ser nil: sin él, los casos de uso
	// entregan el documento completo.
	DeliveryLog ports.DeliveryLog
	// ChannelActivity registra si cada canal de inyección sigue vivo. Puede
	// ser nil: sin él, el informe no reporta vitalidad.
	ChannelActivity ports.ChannelActivityLog
	MaintenanceRepo ports.MaintenanceRepository
	CodeGraphRepo   ports.CodeGraphRepository
	// EditContext da el contexto de la ruta editada (HCD-028). Puede ser nil.
	EditContext ports.EditContextSource
	// RevisionDiff calcula con git el delta de una revisión enlazada (HCD-032).
	// Puede ser nil: la revisión usa entonces el scope declarado.
	RevisionDiff ports.RevisionDiff
	// Conversation dice a qué conversación de agente pertenece el proceso y
	// HostBinding la enlaza con su host (HCD-036). Pueden ser nil: sin ellos se
	// conserva una sesión por proyecto, como antes.
	Conversation ports.ConversationResolver
	HostBinding  ports.HostBinding
	// RevisionFiles lee el alcance en una revisión para medir el ahorro de una
	// revisión enlazada (HCD-035). Puede ser nil: el ahorro sale no medible.
	RevisionFiles ports.RevisionFiles
	// CodeProviders son los proveedores EXTERNOS de grafo (opcionales). Los
	// hooks los usan para refrescar el snapshot por turno sin bloquear
	// (MaybeRefresh es fire-and-forget). Vacío si están deshabilitados.
	CodeProviders []ports.CodeGraphProvider
	// CodeRelations es el puerto síncrono y acotado de consulta de símbolos y
	// relaciones sobre el grafo externo (HCD-096, S4). Solo lo usan search_code
	// y get_symbol; puede ser nil si el grafo externo está desactivado.
	CodeRelations ports.CodeRelations
	// TUIProvider es el proveedor de grafo externo para la TUI. Se construye
	// SIEMPRE (independiente del toggle) para poder mostrar el estado del grafo
	// aunque esté desactivado; Snapshot() solo lee el cache y nunca bloquea.
	TUIProvider ports.CodeGraphProvider
	// TUIProviders incluye todos los candidatos configurados incluso cuando el
	// grafo está desactivado, para mostrar su estado en Configuración.
	TUIProviders []ports.CodeGraphProvider
	// Compressor/TokenCounter (feature 015): dependencias del Context
	// Optimization Engine (`mem pack ...` y las tools MCP pack_*). Siempre
	// construidos (sin toggle) porque son puro cómputo local, sin I/O externo.
	Compressor    ports.Compressor
	TokenCounter  ports.TokenCounter
	SpecKitReader ports.SpecKitReader
	// ReleasePort y UpdateCheckRepo (feature 034): releases publicadas y caché
	// del aviso de versión. Los cablea el composition root; pueden ser nil en
	// pruebas que construyen un Deps mínimo (se usa el adaptador por defecto).
	ReleasePort     ports.ReleasePort
	UpdateCheckRepo ports.UpdateCheckRepository
	// CompressionLevel es el nivel efectivo del proyecto (feature 033), ya
	// resuelto en el composition root a partir de context_compression_level y
	// del heredado context_compression_disabled.
	CompressionLevel ports.CompressionLevel
	// CompressionCoverage es una captura ya disponible, nunca una sonda que
	// doctor ejecute implícitamente. Sin ella la cobertura queda no verificada.
	CompressionCoverage *ports.CompressionCoverageSnapshot
	// OriginalStore devuelve los originales omitidos por el motor nativo
	// (pack_retrieve). Puede ser nil: la recuperación responde «no encontrada».
	OriginalStore           ports.OriginalStoreRepository
	AutomaticOriginalGrants ports.AutomaticOriginalGrantsRepository
	// DeliveredBlocks registra qué entradas recibió ya el agente en la sesión,
	// para el delta del nivel max (feature 033, FR-018). Puede ser nil.
	DeliveredBlocks ports.DeliveredBlocksRepository
	// CompressionStats/CompressionTuning: estadísticas por compresor y ajuste
	// adaptativo (feature 033, FR-026/FR-027). Pueden ser nil.
	CompressionStats             ports.CompressionStatsRepository
	CompressionTuning            ports.CompressionTuningRepository
	CompressionAdaptiveThreshold float64
	// UsageRepo/UsageRecorder (feature 020): opcionales, admiten nil.
	UsageRepo ports.UsageRepository
	// OctopusRepo (feature 027): telemetría del enrutador adaptativo. Admite
	// nil — sin él, Octopus enruta igual, solo que sin memoria de lo ocurrido
	// (INV-AAR-015). Nunca se consulta con el módulo apagado.
	OctopusRepo   ports.OctopusRepository
	UsageRecorder ports.UsageRecorder

	// SessionSummaries persiste el resumen compactado sin cerrar la sesión
	// (feature 030, US2). Puerto estrecho — ver ports.SessionSummaryUpdater.
	SessionSummaries ports.SessionSummaryUpdater
	// SessionMemories lista las memorias de una sesión concreta (feature 030,
	// US1). Puerto estrecho — ver ports.SessionMemoryLister.
	SessionMemories ports.SessionMemoryLister
	// CompactContextBuilder es una copia de ContextBuilder con IndexMode
	// forzado a true (feature 030, US1): el contexto de proyecto que se
	// entrega tras compactar va en modo índice, nunca con contenido íntegro.
	CompactContextBuilder ports.ContextBuilder
	// Sanitizer sanea la información histórica protegida del proyecto
	// (spec 037, US2). nil = comando no disponible.
	Sanitizer ports.PrivacySanitizer

	// Expand (feature 040). ExpandQueue y ShieldState guardan en archivos el
	// estado de los casos de uso de expand, sin base de datos. ExpandFull abre
	// de forma perezosa el Deps completo cuando `hook expand` arrancó por la
	// ruta ligera y necesita la base (registrar una activación, plegar
	// instincts); es nil cuando este Deps ya es el completo. Devuelve el
	// error de apertura para que quien lo necesite lo registre (H-01).
	ExpandQueue         ports.ObservationQueueRepository
	ExpandCommandOrigin func() string
	ShieldState         ports.ShieldStateRepository
	ExpandFull          func() (*Deps, error)
	// RuleSource carga las reglas de expand (US1).
	RuleSource  ports.RuleSourcePort
	AgentConfig ports.AgentConfigReaderPort
	Instincts   *usecases.Instincts
	// InstinctGlobalErr: instincts.db no abrió y el contenedor siguió sin él (H-04).
	InstinctGlobalErr error
}
