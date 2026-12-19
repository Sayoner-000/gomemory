package clikit

import (
	"io"

	"mem/application/ports"
	"mem/application/usecases"
)

// Deps agrupa las dependencias que recibe la capa CLI desde el composition
// root (`infrastructure.Container`). Sus campos se mantienen planos para
// preservar compatibilidad con literales en pruebas, pero se organizan por
// capacidad y se proyectan mediante vistas estrechas en `views.go`
// (`Core()`, `Hooks()`, `Review()`, `Compression()`, `Expand()`,
// `SocraticaView()`, `HCDView()`).
type Deps struct {
	// --- Core (obligatorios en operación completa salvo los marcados nil) ---
	// Root y Project son la raíz y el identificador de proyecto ya resueltos
	// por el composition root (infrastructure.NewContainer).
	Root            string
	Project         string
	MemoryRepo      ports.MemoryRepository
	SessionRepo     ports.SessionRepository
	RelationRepo    ports.RelationRepository
	SettingsRepo    ports.SettingsRepository
	ProjectRepo     ports.ProjectRepository
	ContextBuilder  ports.ContextBuilder
	MaintenanceRepo ports.MaintenanceRepository
	CodeGraphRepo   ports.CodeGraphRepository
	// Opcionales de grafo externo y actualizaciones (admiten nil):
	CodeProviders   []ports.CodeGraphProvider
	CodeRelations   ports.CodeRelations
	TUIProvider     ports.CodeGraphProvider
	TUIProviders    []ports.CodeGraphProvider
	ReleasePort     ports.ReleasePort
	UpdateCheckRepo ports.UpdateCheckRepository
	Sanitizer       ports.PrivacySanitizer

	// --- Hooks y estado de conversación (opcionales, admiten nil) ---
	DeliveryLog           ports.DeliveryLog
	ChannelActivity       ports.ChannelActivityLog
	EditContext           ports.EditContextSource
	Conversation          ports.ConversationResolver
	HostBinding           ports.HostBinding
	SessionSummaries      ports.SessionSummaryUpdater
	SessionMemories       ports.SessionMemoryLister
	CompactContextBuilder ports.ContextBuilder

	// --- Review / ACR (opcionales fuera de review, admiten nil) ---
	ReviewRepo    ports.ReviewRepository
	ConsensusRepo ports.ConsensusRepository
	RevisionDiff  ports.RevisionDiff
	RevisionFiles ports.RevisionFiles

	// --- Compresión y empaquetado de contexto ---
	// Obligatorios en operación completa (cómputo local sin I/O externo):
	Compressor    ports.Compressor
	TokenCounter  ports.TokenCounter
	SpecKitReader ports.SpecKitReader
	// Configuración y almacenes opcionales (admiten nil):
	CompressionLevel             ports.CompressionLevel
	CompressionCoverage          *ports.CompressionCoverageSnapshot
	OriginalStore                ports.OriginalStoreRepository
	AutomaticOriginalGrants      ports.AutomaticOriginalGrantsRepository
	DeliveredBlocks              ports.DeliveredBlocksRepository
	CompressionStats             ports.CompressionStatsRepository
	CompressionTuning            ports.CompressionTuningRepository
	CompressionAdaptiveThreshold float64

	// --- Telemetría y enrutamiento (opcionales, admiten nil) ---
	UsageRepo     ports.UsageRepository
	OctopusRepo   ports.OctopusRepository
	UsageRecorder ports.UsageRecorder

	// --- Expand e Instincts (opcionales / carga perezosa, admiten nil) ---
	ExpandQueue         ports.ObservationQueueRepository
	ExpandCommandOrigin func() string
	ShieldState         ports.ShieldStateRepository
	ExpandFull          func() (*Deps, error)
	RuleSource          ports.RuleSourcePort
	AgentConfig         ports.AgentConfigReaderPort
	Instincts           *usecases.Instincts
	InstinctGlobalErr   error

	// --- Flujos HCD y Socrática (opcionales, admiten nil) ---
	HCD            *usecases.HCD
	HistoryIndex   *usecases.IndexHistory
	HistoryQuery   *usecases.HistoryQuery
	Socratica      *usecases.SocraticaFlow
	SocraticaExec  ports.AgentLauncher
	SocraticaPrint func(w io.Writer, raw bool) ports.AgentLauncher
}
