package clikit

import (
	"io"

	"mem/application/ports"
	"mem/application/usecases"
)

// CoreDeps expone el núcleo de repositorios y contexto del proyecto.
type CoreDeps struct {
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
	CodeProviders   []ports.CodeGraphProvider
	CodeRelations   ports.CodeRelations
	TUIProvider     ports.CodeGraphProvider
	TUIProviders    []ports.CodeGraphProvider
	ReleasePort     ports.ReleasePort
	UpdateCheckRepo ports.UpdateCheckRepository
	Sanitizer       ports.PrivacySanitizer
}

// HookDeps expone las dependencias de hooks, conversación y compactación.
type HookDeps struct {
	Root                  string
	Project               string
	DeliveryLog           ports.DeliveryLog
	ChannelActivity       ports.ChannelActivityLog
	EditContext           ports.EditContextSource
	Conversation          ports.ConversationResolver
	HostBinding           ports.HostBinding
	SessionSummaries      ports.SessionSummaryUpdater
	SessionMemories       ports.SessionMemoryLister
	CompactContextBuilder ports.ContextBuilder
}

// ReviewDeps expone las dependencias del subsistema de revisiones (ACR).
type ReviewDeps struct {
	Root          string
	Project       string
	ReviewRepo    ports.ReviewRepository
	ConsensusRepo ports.ConsensusRepository
	RevisionDiff  ports.RevisionDiff
	RevisionFiles ports.RevisionFiles
}

// CompressionDeps expone las dependencias del motor de compresión y pack_*.
type CompressionDeps struct {
	Compressor                   ports.Compressor
	TokenCounter                 ports.TokenCounter
	SpecKitReader                ports.SpecKitReader
	CompressionLevel             ports.CompressionLevel
	CompressionCoverage          *ports.CompressionCoverageSnapshot
	OriginalStore                ports.OriginalStoreRepository
	AutomaticOriginalGrants      ports.AutomaticOriginalGrantsRepository
	DeliveredBlocks              ports.DeliveredBlocksRepository
	CompressionStats             ports.CompressionStatsRepository
	CompressionTuning            ports.CompressionTuningRepository
	CompressionAdaptiveThreshold float64
}

// ExpandDeps expone las dependencias del subsistema expand / instincts.
type ExpandDeps struct {
	Root                string
	Project             string
	ExpandQueue         ports.ObservationQueueRepository
	ExpandCommandOrigin func() string
	ShieldState         ports.ShieldStateRepository
	ExpandFull          func() (*Deps, error)
	RuleSource          ports.RuleSourcePort
	AgentConfig         ports.AgentConfigReaderPort
	Instincts           *usecases.Instincts
	InstinctGlobalErr   error
}

// SocraticaDeps expone las dependencias del flujo Socrática.
type SocraticaDeps struct {
	Root      string
	Project   string
	Flow      *usecases.SocraticaFlow
	Exec      ports.AgentLauncher
	Print     func(w io.Writer, raw bool) ports.AgentLauncher
	UsageRepo ports.UsageRepository
}

// HCDDeps expone las dependencias del motor HCD y el historial de decisiones.
type HCDDeps struct {
	Root         string
	Project      string
	HCD          *usecases.HCD
	HistoryIndex *usecases.IndexHistory
	HistoryQuery *usecases.HistoryQuery
}

// Core proyecta la vista CoreDeps desde Deps (segura ante receptor nil).
func (d *Deps) Core() CoreDeps {
	if d == nil {
		return CoreDeps{}
	}
	return CoreDeps{
		Root:            d.Root,
		Project:         d.Project,
		MemoryRepo:      d.MemoryRepo,
		SessionRepo:     d.SessionRepo,
		RelationRepo:    d.RelationRepo,
		SettingsRepo:    d.SettingsRepo,
		ProjectRepo:     d.ProjectRepo,
		ContextBuilder:  d.ContextBuilder,
		MaintenanceRepo: d.MaintenanceRepo,
		CodeGraphRepo:   d.CodeGraphRepo,
		CodeProviders:   d.CodeProviders,
		CodeRelations:   d.CodeRelations,
		TUIProvider:     d.TUIProvider,
		TUIProviders:    d.TUIProviders,
		ReleasePort:     d.ReleasePort,
		UpdateCheckRepo: d.UpdateCheckRepo,
		Sanitizer:       d.Sanitizer,
	}
}

// Hooks proyecta la vista HookDeps desde Deps (segura ante receptor nil).
func (d *Deps) Hooks() HookDeps {
	if d == nil {
		return HookDeps{}
	}
	return HookDeps{
		Root:                  d.Root,
		Project:               d.Project,
		DeliveryLog:           d.DeliveryLog,
		ChannelActivity:       d.ChannelActivity,
		EditContext:           d.EditContext,
		Conversation:          d.Conversation,
		HostBinding:           d.HostBinding,
		SessionSummaries:      d.SessionSummaries,
		SessionMemories:       d.SessionMemories,
		CompactContextBuilder: d.CompactContextBuilder,
	}
}

// Review proyecta la vista ReviewDeps desde Deps (segura ante receptor nil).
func (d *Deps) Review() ReviewDeps {
	if d == nil {
		return ReviewDeps{}
	}
	return ReviewDeps{
		Root:          d.Root,
		Project:       d.Project,
		ReviewRepo:    d.ReviewRepo,
		ConsensusRepo: d.ConsensusRepo,
		RevisionDiff:  d.RevisionDiff,
		RevisionFiles: d.RevisionFiles,
	}
}

// Compression proyecta la vista CompressionDeps desde Deps (segura ante receptor nil).
func (d *Deps) Compression() CompressionDeps {
	if d == nil {
		return CompressionDeps{}
	}
	return CompressionDeps{
		Compressor:                   d.Compressor,
		TokenCounter:                 d.TokenCounter,
		SpecKitReader:                d.SpecKitReader,
		CompressionLevel:             d.CompressionLevel,
		CompressionCoverage:          d.CompressionCoverage,
		OriginalStore:                d.OriginalStore,
		AutomaticOriginalGrants:      d.AutomaticOriginalGrants,
		DeliveredBlocks:              d.DeliveredBlocks,
		CompressionStats:             d.CompressionStats,
		CompressionTuning:            d.CompressionTuning,
		CompressionAdaptiveThreshold: d.CompressionAdaptiveThreshold,
	}
}

// Expand proyecta la vista ExpandDeps desde Deps (segura ante receptor nil).
func (d *Deps) Expand() ExpandDeps {
	if d == nil {
		return ExpandDeps{}
	}
	return ExpandDeps{
		Root:                d.Root,
		Project:             d.Project,
		ExpandQueue:         d.ExpandQueue,
		ExpandCommandOrigin: d.ExpandCommandOrigin,
		ShieldState:         d.ShieldState,
		ExpandFull:          d.ExpandFull,
		RuleSource:          d.RuleSource,
		AgentConfig:         d.AgentConfig,
		Instincts:           d.Instincts,
		InstinctGlobalErr:   d.InstinctGlobalErr,
	}
}

// SocraticaView proyecta la vista SocraticaDeps desde Deps (segura ante receptor nil).
func (d *Deps) SocraticaView() SocraticaDeps {
	if d == nil {
		return SocraticaDeps{}
	}
	return SocraticaDeps{
		Root:      d.Root,
		Project:   d.Project,
		Flow:      d.Socratica,
		Exec:      d.SocraticaExec,
		Print:     d.SocraticaPrint,
		UsageRepo: d.UsageRepo,
	}
}

// HCDView proyecta la vista HCDDeps desde Deps (segura ante receptor nil).
func (d *Deps) HCDView() HCDDeps {
	if d == nil {
		return HCDDeps{}
	}
	return HCDDeps{
		Root:         d.Root,
		Project:      d.Project,
		HCD:          d.HCD,
		HistoryIndex: d.HistoryIndex,
		HistoryQuery: d.HistoryQuery,
	}
}
