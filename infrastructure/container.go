package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"mem/adapters/secondary/gitdiff"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/google/uuid"

	"mem/adapters/primary/cli"
	"mem/adapters/primary/tui"
	"mem/adapters/secondary/agentconfig"
	"mem/adapters/secondary/clock"
	"mem/adapters/secondary/codegraph"
	"mem/adapters/secondary/compression/native"
	"mem/adapters/secondary/expandstate"
	"mem/adapters/secondary/generator"
	"mem/adapters/secondary/hcdfiles"
	"mem/adapters/secondary/hostbind"
	"mem/adapters/secondary/launcher"
	"mem/adapters/secondary/persistence"
	"mem/adapters/secondary/rulesfs"
	"mem/adapters/secondary/speckit"
	"mem/adapters/secondary/tokens"
	"mem/adapters/secondary/usage"
	"mem/application/ports"
	"mem/application/usecases"
	"mem/domain"
)

type Container struct {
	Instincts *usecases.Instincts
	// InstinctGlobalErr es el motivo por el que instincts.db no abrió; nil
	// si el store global está disponible. mem doctor lo informa.
	InstinctGlobalErr error
	instinctGlobal    *persistence.InstinctGlobalStore
	Socratica         *usecases.SocraticaFlow
	HCD               *usecases.HCD
	HistoryIndex      *usecases.IndexHistory
	HistoryQuery      *usecases.HistoryQuery
	Root              string
	Project           string
	db                *sql.DB
	channel           string
	// settings es la lectura única de settings.json hecha en NewContainer; el
	// resto del Container la reutiliza para no ver dos versiones del archivo.
	settings persistence.Settings

	MemoryRepo      ports.MemoryRepository
	SessionRepo     ports.SessionRepository
	RelationRepo    ports.RelationRepository
	ReviewRepo      ports.ReviewRepository
	ConsensusRepo   ports.ConsensusRepository
	SettingsRepo    ports.SettingsRepository
	ProjectRepo     ports.ProjectRepository
	ContextBuilder  ports.ContextBuilder
	DeliveryLog     ports.DeliveryLog
	ChannelActivity ports.ChannelActivityLog
	MaintenanceRepo ports.MaintenanceRepository
	CodeGraphRepo   ports.CodeGraphRepository
	// EditContext da el contexto de la ruta editada (HCD-028).
	EditContext ports.EditContextSource
	// RevisionDiff da el delta git de una revisión enlazada (HCD-032).
	RevisionDiff ports.RevisionDiff
	// RevisionFiles lee el alcance en una revisión para medir el ahorro (HCD-035).
	RevisionFiles ports.RevisionFiles
	// Conversation y HostBinding: la conversación de agente del proceso y su
	// enlace con el host (HCD-036).
	Conversation  ports.ConversationResolver
	HostBinding   ports.HostBinding
	CodeProviders []ports.CodeGraphProvider
	CodeRelations ports.CodeRelations
	Compressor    ports.Compressor
	TokenCounter  ports.TokenCounter
	// CompressionLevel: nivel efectivo de compresión (feature 033).
	CompressionLevel ports.CompressionLevel
	// OriginalStore guarda los originales que el motor nativo omite, para
	// pack_retrieve / mem pack retrieve (feature 033).
	OriginalStore           ports.OriginalStoreRepository
	AutomaticOriginalGrants ports.AutomaticOriginalGrantsRepository
	// DeliveredBlocks: registro por bloques de lo entregado en la sesión.
	DeliveredBlocks ports.DeliveredBlocksRepository
	// CompressionStats/CompressionTuning: estadísticas y ajuste adaptativo.
	CompressionStats  ports.CompressionStatsRepository
	CompressionTuning ports.CompressionTuningRepository
	// CompressionAdaptiveThreshold: umbral del ajuste (0 = de fábrica).
	CompressionAdaptiveThreshold float64
	SpecKitReader                ports.SpecKitReader
	// UsageRepo/UsageRecorder (feature 020): opcionales — admiten nil sin que
	// ningún emisor se entere. La etiqueta de canal viaja SOLO en la
	// construcción de UsageRecorder (research.md §1); este es el ÚNICO lugar
	// del proyecto donde se nombra un canal.
	UsageRepo     ports.UsageRepository
	OctopusRepo   ports.OctopusRepository
	UsageRecorder ports.UsageRecorder

	// SessionSummaries/SessionMemories/CompactContextBuilder (feature 030):
	// ver cli.Deps para el porqué de cada uno.
	SessionSummaries      ports.SessionSummaryUpdater
	SessionMemories       ports.SessionMemoryLister
	CompactContextBuilder ports.ContextBuilder
	// Sanitizer (spec 037, US2): saneamiento histórico del proyecto actual.
	Sanitizer ports.PrivacySanitizer

	// Estado de expand en archivos (feature 040, research R16).
	ExpandQueue ports.ObservationQueueRepository
	ShieldState ports.ShieldStateRepository
	RuleSource  ports.RuleSourcePort
	AgentConfig ports.AgentConfigReaderPort
}

// NewContainer construye el composition root. channel es la etiqueta del
// canal por el que este proceso emite ("mcp", "cli" o "tui") — un dato de
// construcción, no una autorización: un valor no reconocido se acepta igual
// (feature 020, FR-004).
func NewContainer(root, channel string) (*Container, error) {
	settings := persistence.ReadSettings(root)
	validatedSocratica, socraticaErr := persistence.ReadSocraticaSettings(root)
	if socraticaErr != nil && channel != "mcp" && channel != "hook" {
		return nil, socraticaErr
	}
	db, err := persistence.Open(root)
	if err != nil {
		return nil, err
	}

	project := persistence.ProjectKey(root)

	memRepo := persistence.NewMemoryRepository(db)
	// Cada conversación de agente tiene su sesión, sus entregas y su estado por
	// turno (HCD-036): el proceso la resuelve por hook, enlace del host o canal.
	conversation, hostBinding := conversationFor(channel, project)
	var sessRepo ports.SessionRepository = persistence.NewSessionRepository(db).(*persistence.SessionRepository).WithConversation(conversation)
	relRepo := persistence.NewRelationRepository(db)
	reviewRepo := persistence.NewReviewRepository(db)
	consensusRepo := persistence.NewConsensusRepository(db)
	codeGraphRepo := persistence.NewCodeGraphRepository(db)

	// Dedup en la fuente (feature 008): la ventana de identidad se toma de settings
	// (singleton de proceso). <=0 desactiva el dedup por identidad.
	persistence.SetDedupWindowDays(settings.DedupWindowDays)
	// Sinapsis (aristas de co-activación): ON por defecto; se desactiva con
	// synapse_disabled en settings.json para reducir queries por save.
	persistence.SetSynapseEnabled(!settings.SynapseDisabled)
	instinctRepo := persistence.NewInstinctRepository(db, project)
	// El store global de instincts es auxiliar: si no abre, el contenedor
	// sigue sin él (H-04). La interfaz se asigna solo con un store real para
	// no crear un nil tipado.
	instinctGlobal, instinctGlobalErr := openInstinctGlobal()
	var instinctGlobalPort ports.InstinctGlobalRepository = persistence.UnavailableInstinctGlobal{Err: instinctGlobalErr}
	if instinctGlobalErr == nil {
		instinctGlobalPort = instinctGlobal
	}
	instinctUC := &usecases.Instincts{Queue: expandstate.NewQueue(filepath.Join(root, persistence.MemDir)), Repo: instinctRepo, Global: instinctGlobalPort, Project: project, CommandOrigin: instinctCommandOrigin(root), Ephemeral: underTempDir(root, os.TempDir()), Memories: memRepo}
	contextBuilder := usecases.New(memRepo, sessRepo, relRepo, root, project)
	unitTemplate, err := templatesFS.ReadFile("templates/hcd/unit/unit.md")
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	hcdUC := usecases.NewHCD(persistence.NewHCDStore(db, project), hcdfiles.Workspace{Root: root}, clock.SystemClock{}, func() string { return uuid.Must(uuid.NewV7()).String() }, string(unitTemplate))
	hcdUC.ConfigureDefinitionReviews(persistence.NewHCDStore(db, project))
	hcdUC.ConfigureBranches(settings.ProtectedBranches)
	hcdUC.ConfigureGitFlow(domain.ParseHCDGitFlow(settings.HCDGitFlow))
	historyRepo := persistence.NewDecisionHistoryRepository(db)
	hcdUC.ConfigureDecisions(historyRepo, project)
	// Historial de decisiones (HCD-046): backfill y consulta de las fichas.
	var historyIndex *usecases.IndexHistory
	if memories, ok := memRepo.(ports.HistoryMemories); ok {
		historyIndex = &usecases.IndexHistory{Units: hcdUC, Audits: hcdfiles.Workspace{Root: root}, Memories: memories, History: historyRepo, Project: project}
	}
	historyQuery := &usecases.HistoryQuery{Reader: historyRepo, Project: project}
	// El historial se pone al día al consultarlo (HCD-082): solo crea y
	// actualiza fichas; retirar memorias de pasos sigue en mem hcd index --apply.
	if historyIndex != nil {
		historyQuery.Refresher = historyIndex
	}
	if topics, ok := memRepo.(ports.MemoryTopicQuerier); ok {
		constitutionDefault, _ := templatesFS.ReadFile("templates/speckit-constitution-gen.md")
		playbookDefault, _ := templatesFS.ReadFile("templates/hcd/hcd-playbook.md")
		hcdUC.ConfigureNorms(topics, project, string(constitutionDefault), string(playbookDefault))
	}
	contextBuilder.HCD = hcdUC
	contextBuilder.Instincts = instinctRepo
	if instinctGlobalErr == nil {
		contextBuilder.InstinctGlobal = instinctGlobal
	}
	contextBuilder.ExpandSettings = persistence.NewSettingsRepository()
	contextBuilder.Catalog = cli.GetCatalog()
	contextBuilder.Graph = codeGraphRepo
	contextBuilder.Files = codeGraphRepo
	// Resolución por clave de tópico (feature 021): habilita la sección de
	// reglas fijadas. Se obtiene por aserción de tipo para no ensanchar
	// ports.MemoryRepository con una capacidad que solo necesitan el contexto y
	// los documentos fijados.
	if topics, ok := memRepo.(ports.MemoryTopicQuerier); ok {
		contextBuilder.Topics = topics
	}
	// Respaldo del baseline universal para proyectos sin su semilla: una
	// plantilla ausente solo omite la sección.
	if data, err := templatesFS.ReadFile("templates/universal-agent-instructions.md"); err == nil {
		contextBuilder.BaselineDefault = string(data)
	}
	// Presupuesto de contexto (feature 008): techo blando de get_context para no
	// inflar la ventana del agente. Normalizado en ReadSettings (default si 0).
	contextBuilder.Budget = settings.Budget
	// Modo índice (feature 020, fase C): ausente/false = modo completo, el
	// comportamiento histórico (FR-034).
	contextBuilder.IndexMode = settings.ContextIndexMode
	// Proveedor(es) EXTERNO(s) de grafo, opcionales y agnósticos al agente.
	// Enchufable por settings (code_graph_disabled / code_graph_command). Si está
	// deshabilitado, el binario no está o el repo no está indexado: degrada en
	// silencio y el contexto se arma igual con el grafo propio.
	var codeProviders []ports.CodeGraphProvider
	if !settings.CodeGraphDisabled {
		codeProviders = buildCodeProviders(root, settings)
	}
	contextBuilder.CodeProviders = codeProviders
	hcdUC.ConfigureImpactAnalyzer(usecases.NewCompositeImpactAnalyzer(
		firstCodeImpact(codeProviders),
		usecases.NewGoGraphImpactAnalyzer(codeGraphRepo, project),
	))

	// Registro de uso (feature 020): el repositorio y el grabador son
	// opcionales en toda dependencia que los reciba. sessRepo.Active se
	// resuelve EN EL MOMENTO de registrar (no aquí), porque la sesión puede
	// empezar después de construir el Container.
	usageRepo := persistence.NewUsageRepository(db)
	octopusRepo := persistence.NewOctopusRepository(db)
	usageRecorder := usage.NewRecorder(usageRepo, project, channel, func() string {
		if sess, _ := sessRepo.Active(project); sess != nil {
			return sess.ID
		}
		return ""
	})
	// get_context es el único emisor que va DENTRO de Build() (T027):
	// ports.ContextBuilder solo expone Build()/WriteFile(), así que el
	// registro vive en el propio Builder concreto, no en un método nuevo del
	// puerto.
	// Un solo contador de tokens para todo el proceso: el contexto, el motor de
	// compresión y BuildContextPack miden con la misma regla (C-002 de
	// acr_0814de3a).
	tokenCounter := tokens.ApproximateTokenCounter{}
	contextBuilder.Counter = tokenCounter
	contextBuilder.Recorder = usageRecorder

	// CompactContextBuilder (feature 030, US1): copia de contextBuilder con
	// IndexMode forzado a true, independiente del ajuste context_index_mode
	// del proyecto. El texto que se entrega tras compactar nunca debe llevar
	// contenido íntegro de memorias, sea cual sea el modo configurado para
	// get_context.
	compactContextBuilder := *contextBuilder
	compactContextBuilder.IndexMode = true

	// SessionSummaries/SessionMemories (feature 030): puertos estrechos que el
	// mismo repositorio concreto ya implementa (repositories.go). La aserción
	// de tipo sigue el mismo patrón que contextBuilder.Topics más arriba: no
	// ensanchar SessionRepository/MemoryRepository por una capacidad que solo
	// necesita esta feature.
	sessionSummaries, _ := sessRepo.(ports.SessionSummaryUpdater)
	sessionMemories, _ := memRepo.(ports.SessionMemoryLister)

	// Motor nativo de compresión (feature 033). Sustituye a la compresión
	// estructural como ports.Compressor: con los niveles none y structural
	// delega en ella (salida idéntica a la v2.25.0) y solo con max aplica el
	// motor completo, con estadísticas por compresor y ajuste adaptativo.
	originalStore := persistence.NewOriginalStoreRepository(db, clock.SystemClock{}, settings.CompressionOriginalsTTLDays, domain.EffectiveOriginalsMaxMB(settings.CompressionOriginalsMaxMB))
	compressionStats := persistence.NewCompressionStatsRepository(db, clock.SystemClock{})
	compressionTuning := persistence.NewCompressionTuningRepository(db, clock.SystemClock{})
	engine := native.NewEngine(originalStore, compressionStats, compressionTuning, project)
	engine.MinTokens = settings.CompressionMinTokens
	engine.Counter = tokenCounter
	// Orden estable → volátil del contexto (feature 033): solo en max, para que
	// structural siga idéntico a la v2.25.0 (SC-008).
	contextBuilder.ConciseDirective = settings.ConciseOutputDirective
	compactContextBuilder.ConciseDirective = settings.ConciseOutputDirective
	if domain.ParseCompressionLevel(settings.ContextCompressionLevel, settings.ContextCompressionDisabled) == domain.CompressionLevelMax {
		contextBuilder.StableOrder = true
		compactContextBuilder.StableOrder = true
	}

	c := &Container{
		HCD:               hcdUC,
		HistoryIndex:      historyIndex,
		HistoryQuery:      historyQuery,
		Instincts:         instinctUC,
		InstinctGlobalErr: instinctGlobalErr,
		instinctGlobal:    instinctGlobal,
		Root:              root,
		Project:           project,
		db:                db,
		channel:           channel,
		settings:          settings,

		MemoryRepo:                   memRepo,
		SessionRepo:                  sessRepo,
		RelationRepo:                 relRepo,
		ReviewRepo:                   reviewRepo,
		ConsensusRepo:                consensusRepo,
		SettingsRepo:                 persistence.NewSettingsRepository(),
		ExpandQueue:                  expandstate.NewQueue(filepath.Join(root, persistence.MemDir)),
		ShieldState:                  expandstate.NewShieldState(filepath.Join(root, persistence.MemDir)),
		RuleSource:                   rulesfs.New(),
		AgentConfig:                  agentconfig.New(agentHome(), root),
		ProjectRepo:                  persistence.NewProjectRepository(),
		ContextBuilder:               contextBuilder,
		DeliveryLog:                  persistence.NewDeliveryLogRepository(db, project).WithConversation(conversation),
		Conversation:                 conversation,
		HostBinding:                  hostBinding,
		ChannelActivity:              persistence.NewChannelActivityRepository(db, project),
		MaintenanceRepo:              persistence.NewMaintenanceRepository(db, persistence.DbPath(root)),
		CodeGraphRepo:                codeGraphRepo,
		EditContext:                  persistence.NewEditContextRepository(db),
		RevisionDiff:                 gitdiff.New(root),
		RevisionFiles:                gitdiff.New(root),
		CodeProviders:                codeProviders,
		CodeRelations:                firstCodeRelations(codeProviders),
		Compressor:                   engine,
		OriginalStore:                originalStore,
		AutomaticOriginalGrants:      persistence.NewAutomaticOriginalGrantsRepository(db),
		DeliveredBlocks:              persistence.NewDeliveredBlocksRepository(db, project, clock.SystemClock{}).WithConversation(conversation),
		CompressionStats:             compressionStats,
		CompressionTuning:            compressionTuning,
		CompressionAdaptiveThreshold: float64(settings.CompressionAdaptiveThresholdPct) / 100,
		CompressionLevel: ports.CompressionLevelFromSetting(
			domain.ParseCompressionLevel(settings.ContextCompressionLevel, settings.ContextCompressionDisabled)),
		TokenCounter:  tokenCounter,
		SpecKitReader: speckit.Reader{},
		UsageRepo:     usageRepo,
		OctopusRepo:   octopusRepo,
		UsageRecorder: usageRecorder,

		SessionSummaries:      sessionSummaries,
		SessionMemories:       sessionMemories,
		CompactContextBuilder: &compactContextBuilder,
	}
	queryTimeout := domain.DefaultQueryTimeout
	if socraticaErr == nil {
		queryTimeout = time.Duration(*validatedSocratica.QueryTimeoutMS) * time.Millisecond
	}
	// One ephemeral payload store per process: a private specify flow keeps its
	// texts in this instance's memory and only a reservation in SQLite.
	socraticaRepo := persistence.NewEphemeralSocraticaStore(persistence.NewSocraticaStore(db, queryTimeout))
	c.Socratica = &usecases.SocraticaFlow{Repo: socraticaRepo, UOW: socraticaRepo, Lock: persistence.NewSocraticaDispatchLock(root), Generator: socraticaGenerators(validatedSocratica, socraticaErr), Clock: clock.SystemClock{}, NewID: func() string { return uuid.Must(uuid.NewV7()).String() }, Settings: settings.SocraticaSettings, SettingsError: socraticaErr}
	if dataHome, err := persistence.DataHome(); err == nil {
		store := persistence.NewPrivacyMaintenanceStore(db)
		c.Sanitizer = &usecases.SanitizeProject{
			InstinctQueue:  c.ExpandQueue,
			InstinctGlobal: instinctGlobalPort,
			Repo:           store,
			UoW:            store,
			Artifacts:      persistence.NewPrivacyArtifacts(dataHome, project, filepath.Join(root, persistence.MemDir, "context.md")),
			Context:        contextBuilder,
			Clock:          clock.SystemClock{},
			NewRunID:       newSanitizeRunID,
		}
	}

	return c, nil
}

func instinctCommandOrigin(root string) string {
	if isInstinctTemporaryRoot(root) {
		return ""
	}
	common, ok := persistence.InstinctGitCommonDir(root)
	if !ok {
		return ""
	}
	// Worktrees retain separate local identities but share one opaque Git key.
	digest := sha256.Sum256([]byte(common))
	return "git:" + hex.EncodeToString(digest[:])
}

// isInstinctTemporaryRoot includes platform locations even when the agent
// overrides the process temp directory. It affects command promotion only.
func isInstinctTemporaryRoot(root string) bool {
	if underTempDir(root, os.TempDir()) {
		return true
	}
	if runtime.GOOS != "windows" {
		return underTempDir(root, "/tmp") || underTempDir(root, "/var/tmp")
	}
	for _, key := range []string{"LOCALAPPDATA", "SystemRoot"} {
		if base := os.Getenv(key); base != "" && underTempDir(root, filepath.Join(base, "Temp")) {
			return true
		}
	}
	return false
}

// underTempDir indica si root está dentro de tmp. Resuelve los enlaces de
// ambos lados porque en macOS os.TempDir() cuelga de /var y la raíz ya
// resuelta de /private/var.
func underTempDir(root, tmp string) bool {
	if tmp == "" {
		return false
	}
	resolve := func(p string) string {
		if r, err := filepath.EvalSymlinks(p); err == nil {
			return r
		}
		return filepath.Clean(p)
	}
	rel, err := filepath.Rel(resolve(tmp), resolve(root))
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// conversationFor arma la resolución de la conversación del proceso (HCD-036).
// Sin id del hook ni enlace del host, todos los canales comparten la sesión
// del proyecto sin conversación y nunca toman la de un agente identificado.
// La CLI y la TUI solo tienen identidad propia si la fija GOMEMORY_TERMINAL;
// el TTY ya no cuenta, porque el MCP y los hooks no lo tienen (HCD-048).
// Los enlaces viven en el directorio del proyecto: un host solo atiende una
// conversación por proyecto y no la filtra a otros.
func conversationFor(channel, project string) (ports.ConversationResolver, ports.HostBinding) {
	var binding ports.HostBinding
	if dir, err := persistence.GlobalProjectDir(project); err == nil {
		binding = hostbind.New(filepath.Join(dir, "hostbind"))
	}
	var local func() string
	switch channel {
	case "cli", "tui":
		id := hostbind.TerminalID()
		local = func() string { return id }
	}
	return hostbind.NewResolver(binding, local), binding
}

// openInstinctGlobal abre instincts.db en el directorio de datos del usuario.
func openInstinctGlobal() (*persistence.InstinctGlobalStore, error) {
	dataHome, err := persistence.DataHome()
	if err != nil {
		return nil, err
	}
	return persistence.OpenInstinctGlobal(dataHome)
}

func (c *Container) Close() error {
	if c.db == nil {
		return nil
	}
	var globalErr error
	if c.instinctGlobal != nil {
		globalErr = c.instinctGlobal.Close()
	}
	// Los hooks llegan por defer closeContainer de main y tienen un plazo de 2 s.
	if c.channel != "hook" {
		_, _ = c.db.Exec("PRAGMA analysis_limit=400; PRAGMA optimize;")
	}
	return errors.Join(c.db.Close(), globalErr)
}

// socraticaGenerators builds the ordered list from socratica_generators
// with the configured timeout. Requests route by the flow's explicit client;
// order is retained only for compatibility with existing settings.
func socraticaGenerators(s domain.SocraticaSettings, settingsErr error) ports.SocraticGenerator {
	if settingsErr != nil {
		return generator.NewFirstAvailable(nil)
	}
	timeout := time.Duration(*s.GeneratorTimeoutSeconds) * time.Second
	var list []ports.SocraticGenerator
	for _, name := range s.Generators {
		switch name {
		case "claude":
			list = append(list, generator.NewClaude(timeout))
		case "codex":
			list = append(list, generator.NewCodex(timeout))
		case "opencode":
			list = append(list, generator.NewOpenCode(timeout))
		}
	}
	return generator.NewFirstAvailable(list)
}

func (c *Container) ToDeps() *cli.Deps {
	return &cli.Deps{
		Socratica:                    c.Socratica,
		HCD:                          c.HCD,
		HistoryIndex:                 c.HistoryIndex,
		HistoryQuery:                 c.HistoryQuery,
		SocraticaExec:                launcher.NewExec(nil, nil, nil),
		SocraticaPrint:               func(w io.Writer, raw bool) ports.AgentLauncher { return launcher.NewPrint(w, raw) },
		ReleasePort:                  cli.NewReleasePort(),
		UpdateCheckRepo:              persistence.UpdateCheckRepository{},
		Root:                         c.Root,
		Project:                      c.Project,
		MemoryRepo:                   c.MemoryRepo,
		SessionRepo:                  c.SessionRepo,
		RelationRepo:                 c.RelationRepo,
		ReviewRepo:                   c.ReviewRepo,
		ConsensusRepo:                c.ConsensusRepo,
		SettingsRepo:                 c.SettingsRepo,
		ProjectRepo:                  c.ProjectRepo,
		ContextBuilder:               c.ContextBuilder,
		DeliveryLog:                  c.DeliveryLog,
		ChannelActivity:              c.ChannelActivity,
		MaintenanceRepo:              c.MaintenanceRepo,
		CodeGraphRepo:                c.CodeGraphRepo,
		EditContext:                  c.EditContext,
		RevisionDiff:                 c.RevisionDiff,
		RevisionFiles:                c.RevisionFiles,
		Conversation:                 c.Conversation,
		HostBinding:                  c.HostBinding,
		CodeProviders:                c.CodeProviders,
		CodeRelations:                c.CodeRelations,
		TUIProvider:                  c.tuiProvider(),
		TUIProviders:                 c.tuiProviders(),
		Compressor:                   c.Compressor,
		TokenCounter:                 c.TokenCounter,
		SpecKitReader:                c.SpecKitReader,
		CompressionLevel:             c.CompressionLevel,
		OriginalStore:                c.OriginalStore,
		AutomaticOriginalGrants:      c.AutomaticOriginalGrants,
		DeliveredBlocks:              c.DeliveredBlocks,
		CompressionStats:             c.CompressionStats,
		CompressionTuning:            c.CompressionTuning,
		CompressionAdaptiveThreshold: c.CompressionAdaptiveThreshold,
		UsageRepo:                    c.UsageRepo,
		OctopusRepo:                  c.OctopusRepo,
		UsageRecorder:                c.UsageRecorder,

		SessionSummaries:      c.SessionSummaries,
		SessionMemories:       c.SessionMemories,
		CompactContextBuilder: c.CompactContextBuilder,
		Sanitizer:             c.Sanitizer,
		ExpandQueue:           c.ExpandQueue,
		ShieldState:           c.ShieldState,
		RuleSource:            c.RuleSource,
		AgentConfig:           c.AgentConfig,
		Instincts:             c.Instincts,
		InstinctGlobalErr:     c.InstinctGlobalErr,
	}
}

// tuiProvider construye el proveedor de grafo externo para la TUI. Se construye
// SIEMPRE (independiente del toggle), para poder mostrar el estado del grafo
// externo aunque esté desactivado. Snapshot() solo lee el archivo cacheado:
// nunca bloquea. Con varios candidatos configurados (Historia 3), muestra el
// primero disponible — si ninguno lo está, el primero de la lista (para que
// la TUI tenga algo que mostrar como "no disponible" en vez de nada).
func (c *Container) tuiProvider() ports.CodeGraphProvider {
	providers := c.tuiProviders()
	if active := usecases.FirstAvailable(providers); active != nil {
		return active
	}
	if len(providers) > 0 {
		return providers[0]
	}
	return nil
}

func (c *Container) tuiProviders() []ports.CodeGraphProvider {
	if len(c.CodeProviders) > 0 {
		return c.CodeProviders
	}
	return buildCodeProviders(c.Root, c.settings)
}

// buildCodeProviders construye un CodeGraphProvider por cada comando
// candidato en settings.CodeGraphProviders (ya normalizada por ReadSettings,
// que incluye el legado CodeGraphCommand cuando la lista viene vacía). Sin
// ningún candidato configurado, arma el único proveedor por defecto
// (autodetección en PATH) — mismo comportamiento que antes de Historia 3.
func firstCodeRelations(providers []ports.CodeGraphProvider) ports.CodeRelations {
	for _, p := range providers {
		if r, ok := p.(ports.CodeRelations); ok {
			return r
		}
	}
	return nil
}

func firstCodeImpact(providers []ports.CodeGraphProvider) ports.CodeImpactAnalyzer {
	for _, p := range providers {
		if a, ok := p.(ports.CodeImpactAnalyzer); ok {
			return a
		}
	}
	return nil
}

func buildCodeProviders(root string, settings persistence.Settings) []ports.CodeGraphProvider {
	memDir := filepath.Join(root, persistence.MemDir)
	return codegraph.NewProviders(root, memDir, settings.CodeGraphProviders)
}

func (c *Container) RunTUI() error {
	return tui.Run(c.MemoryRepo, c.RelationRepo, c.SettingsRepo, c.MaintenanceRepo, c.tuiProvider(), c.Root, c.Project, tui.UsageDeps{
		Socratica:     tui.SocraticaDeps{Flow: c.Socratica, Launcher: launcher.NewExec(nil, nil, nil)},
		CodeProviders: c.tuiProviders(),
		SessionRepo:   c.SessionRepo,
		UsageRepo:     c.UsageRepo,
		TokenCounter:  c.TokenCounter,
		Compressor:    c.Compressor,
		SpecKitReader: c.SpecKitReader,
	})
}

// newSanitizeRunID identifica una ejecución de mem sanitize --apply: fecha
// UTC ordenable más un sufijo aleatorio, sin contenido del proyecto.
func newSanitizeRunID() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return time.Now().UTC().Format("20060102T150405Z") + "-" + hex.EncodeToString(b[:])
}

func agentHome() string { home, _ := os.UserHomeDir(); return home }
