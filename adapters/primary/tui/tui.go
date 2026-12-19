package tui

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"mem/adapters/primary/console"
	"mem/application/ports"
	"mem/application/usecases"
	"mem/domain"
)

type screen int

const (
	screenList screen = iota
	screenDetail
	screenSave
	screenMaintenance
	screenMaintenanceConfirm
	screenConfig
	screenImport
	screenOptimize
	screenOptimizeDetail
	screenOptimizeConfirm
	screenOptimizeAllConfirm
	screenEditSetting
	// screenUsage se añade AL FINAL, por la convención de este enum (feature
	// 020): benchmark de tokens por sesión (mem usage) + snapshot puntual,
	// absorbe la spec 017.
	screenUsage
	// screenDocs (feature 021): administración de documentos fijados — ver,
	// exportar, importar y restaurar las reglas de trabajo y la constitución.
	screenDocs
	// Socratica (feature 039, US5): lista, detalle/revisión y preguntas.
	screenSocratica
	screenSocraticaDetail
	screenSocraticaQuestions
	screenSpecification
)

// screenModel encapsula el despacho de teclas y renderizado de cada pantalla
// de la TUI, eliminando las cadenas manuales de `if m.screen == ...` en
// Update y renderView.
type screenModel interface {
	Update(m model, msg tea.KeyMsg) (tea.Model, tea.Cmd)
	View(m model) string
	// FullFrame indica que la pantalla ya gestiona su propio ajuste al tamaño
	// de terminal (caso de screenList) sin pasar por fitTerminalView.
	FullFrame() bool
}

type screenAdapter struct {
	update    func(m model, msg tea.KeyMsg) (tea.Model, tea.Cmd)
	view      func(m model) string
	fullFrame bool
}

func (a screenAdapter) Update(m model, msg tea.KeyMsg) (tea.Model, tea.Cmd) { return a.update(m, msg) }
func (a screenAdapter) View(m model) string                                 { return a.view(m) }
func (a screenAdapter) FullFrame() bool                                     { return a.fullFrame }

var screenRegistry = map[screen]screenModel{
	screenList:               screenAdapter{update: (model).updateList, view: (model).listView, fullFrame: true},
	screenDetail:             screenAdapter{update: (model).updateDetail, view: (model).detailView},
	screenSave:               screenAdapter{update: (model).updateSave, view: (model).saveView},
	screenMaintenance:        screenAdapter{update: (model).updateMaintenance, view: (model).maintenanceView},
	screenMaintenanceConfirm: screenAdapter{update: (model).updateMaintenanceConfirm, view: (model).maintenanceConfirmView},
	screenConfig:             screenAdapter{update: (model).updateConfig, view: (model).configView},
	screenDocs:               screenAdapter{update: (model).updateDocs, view: (model).docsView},
	screenSpecification:      screenAdapter{update: (model).updateSpecification, view: (model).specificationView},
	screenImport:             screenAdapter{update: (model).updateImport, view: (model).importView},
	screenOptimize:           screenAdapter{update: (model).updateOptimize, view: (model).optimizeView},
	screenOptimizeDetail:     screenAdapter{update: (model).updateOptimizeDetail, view: (model).optimizeDetailView},
	screenOptimizeConfirm:    screenAdapter{update: (model).updateOptimizeConfirm, view: (model).optimizeConfirmView},
	screenOptimizeAllConfirm: screenAdapter{update: (model).updateOptimizeAllConfirm, view: (model).optimizeAllConfirmView},
	screenEditSetting:        screenAdapter{update: (model).updateEditSetting, view: (model).editSettingView},
	screenUsage:              screenAdapter{update: (model).updateUsage, view: (model).usageView},
	screenSocratica:          screenAdapter{update: (model).updateSocratica, view: (model).socraticaListView},
	screenSocraticaDetail:    screenAdapter{update: (model).updateSocratica, view: (model).socraticaDetailView},
	screenSocraticaQuestions: screenAdapter{update: (model).updateSocratica, view: (model).socraticaQuestionsView},
}

// Config agrupa las dependencias necesarias para arrancar la TUI, sustituyendo
// la firma posicional de 8 argumentos de Run.
type Config struct {
	MemoryRepo      ports.MemoryRepository
	RelationRepo    ports.RelationRepository
	SettingsRepo    ports.SettingsRepository
	MaintenanceRepo ports.MaintenanceRepository
	CodeProvider    ports.CodeGraphProvider
	Root            string
	Project         string
	Usage           UsageDeps
}

// UsageDeps son las dependencias opcionales de uso, Socrática, HCD y grafos.
// Con el valor cero, cada pantalla degrada de forma segura (nil-safe).
type UsageDeps struct {
	HCD           HCDStarter
	Socratica     SocraticaDeps
	CodeProviders []ports.CodeGraphProvider
	SessionRepo   ports.SessionRepository
	UsageRepo     ports.UsageRepository
	TokenCounter  ports.TokenCounter
	Compressor    ports.Compressor
	SpecKitReader ports.SpecKitReader
}

// ─── Model ─────────────────────────────────────────────────────────

type model struct {
	spec            specificationState
	soc             socraticaState
	viewScroll      int
	memRepo         ports.MemoryRepository
	relRepo         ports.RelationRepository
	settingsRepo    ports.SettingsRepository
	maintenanceRepo ports.MaintenanceRepository
	codeProvider    ports.CodeGraphProvider
	codeProviders   []ports.CodeGraphProvider
	root            string
	project         string

	screen   screen
	memories []domain.Memory

	// Filtro
	filterInput textinput.Model
	filtering   bool
	filtered    []domain.Memory
	listCursor  int

	selected      domain.Memory
	detailScroll  int
	deleteTarget  domain.Memory
	deleteConfirm bool
	autoApprove   bool
	statusMsg     string
	statusTimer   int

	saveTitle    textinput.Model
	saveType     textinput.Model
	saveContent  textinput.Model
	saveFilepath textinput.Model
	saveFocus    int
	saveErr      string
	saved        bool

	stats                ports.StorageStats
	maintCursor          int
	maintAction          string
	maintConfirm         textinput.Model
	maintErr             string
	consolidationPreview usecases.ConsolidationReport

	configCursor int
	theme        string
	importPath   textinput.Model
	importErr    string

	// Documentos fijados (feature 021).
	docIndex        int
	docPath         textinput.Model
	docErr          string
	docVista        string
	docScroll       int
	docPendiente    docAction
	docConfirmReset bool
	docTemplates    map[string]string

	reindexInProgress bool

	editSettingField editSettingField
	editSettingInput textinput.Model
	editSettingErr   string

	// Optimizar memorias (detección de duplicados).
	dupGroups       []usecases.DuplicateGroup
	dupCursor       int
	dupGroupIdx     int
	dupKeepIdx      int
	dupMemberCursor int
	dupExclude      map[int64]bool
	dupConfirm      textinput.Model
	dupErr          string

	// Uso (feature 020).
	sessionRepo      ports.SessionRepository
	usageRepo        ports.UsageRepository
	tokenCounter     ports.TokenCounter
	compressor       ports.Compressor
	specKitReader    ports.SpecKitReader
	usageReport      domain.UsageReport
	usageScope       string
	usageTaskInput   textinput.Model
	usageBudgetInput textinput.Model
	usageFocus       int
	usageSnapshot    *domain.ContextPack
	usageSnapshotErr string

	width  int
	height int
	ready  bool
}

func Run(cfg Config) error {
	applyTheme()
	p := tea.NewProgram(initialModel(cfg))
	_, err := p.Run()
	return err
}

func initialModel(cfg Config) model {
	mems, _ := cfg.MemoryRepo.List(cfg.Project, 200)

	ti := textinput.New()
	ti.Placeholder = "Título (opcional)"
	ti.CharLimit = 120
	ti.SetWidth(50)

	ty := textinput.New()
	ty.Placeholder = "learning, decision, architecture, bugfix, pattern, discovery, preference"
	ty.CharLimit = 20
	ty.SetWidth(50)
	ty.SetValue("learning")

	tc := textinput.New()
	tc.Placeholder = "¿Qué aprendiste o decidiste?"
	tc.CharLimit = 500
	tc.SetWidth(50)
	tc.Focus()

	tf := textinput.New()
	tf.Placeholder = "Archivo relacionado (opcional)"
	tf.CharLimit = 200
	tf.SetWidth(50)

	mc := textinput.New()
	mc.Placeholder = "nombre del proyecto"
	mc.CharLimit = 200
	mc.SetWidth(50)

	ip := textinput.New()
	ip.Placeholder = "ruta al archivo .json a importar"
	ip.CharLimit = 400
	ip.SetWidth(50)

	dp := textinput.New()
	dp.Placeholder = "/ruta/al/documento.md"
	dp.CharLimit = 400
	dp.SetWidth(60)

	dc := textinput.New()
	dc.Placeholder = `escribe "si"`
	dc.CharLimit = 10
	dc.SetWidth(20)

	fi := textinput.New()
	fi.Placeholder = "buscar..."
	fi.CharLimit = 80
	fi.SetWidth(40)

	es := textinput.New()
	es.Placeholder = "valor entero"
	es.CharLimit = 20
	es.SetWidth(20)

	ut := textinput.New()
	ut.Placeholder = "descripción de la tarea"
	ut.CharLimit = 200
	ut.SetWidth(50)

	ub := textinput.New()
	ub.Placeholder = "presupuesto en tokens, p. ej. 4000"
	ub.CharLimit = 10
	ub.SetWidth(20)

	settings := cfg.SettingsRepo.Read(cfg.Root)
	applyTheme(settings.Theme)

	var stats ports.StorageStats
	if cfg.MaintenanceRepo != nil {
		stats, _ = cfg.MaintenanceRepo.Stats(cfg.Project)
	}

	return model{
		memRepo:          cfg.MemoryRepo,
		relRepo:          cfg.RelationRepo,
		settingsRepo:     cfg.SettingsRepo,
		maintenanceRepo:  cfg.MaintenanceRepo,
		codeProvider:     cfg.CodeProvider,
		codeProviders:    cfg.Usage.CodeProviders,
		root:             cfg.Root,
		project:          cfg.Project,
		screen:           screenList,
		memories:         mems,
		filtered:         mems,
		filterInput:      fi,
		autoApprove:      settings.AutoApprove,
		theme:            currentPalette.Name,
		saveTitle:        ti,
		saveType:         ty,
		saveContent:      tc,
		saveFilepath:     tf,
		stats:            stats,
		maintConfirm:     mc,
		importPath:       ip,
		docPath:          dp,
		docTemplates:     DocTemplates,
		editSettingInput: es,
		dupConfirm:       dc,
		dupExclude:       make(map[int64]bool),

		sessionRepo:      cfg.Usage.SessionRepo,
		usageRepo:        cfg.Usage.UsageRepo,
		tokenCounter:     cfg.Usage.TokenCounter,
		compressor:       cfg.Usage.Compressor,
		specKitReader:    cfg.Usage.SpecKitReader,
		soc:              newSocraticaState(cfg.Usage.Socratica),
		spec:             newSpecificationState(cfg.Usage.HCD),
		usageTaskInput:   ut,
		usageBudgetInput: ub,
	}
}

// ─── Init ──────────────────────────────────────────────────────────

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

// resizeInputs ajusta todos los textinput del modelo al nuevo ancho de terminal.
func (m *model) resizeInputs(width int) {
	inputWidth := max(1, min(50, width-12))
	for _, input := range []*textinput.Model{
		&m.saveTitle, &m.saveType, &m.saveContent, &m.saveFilepath,
		&m.maintConfirm, &m.importPath, &m.docPath, &m.dupConfirm,
		&m.editSettingInput, &m.usageTaskInput, &m.usageBudgetInput,
	} {
		input.SetWidth(inputWidth)
	}
	m.filterInput.SetWidth(max(1, min(40, width-16)))
}

// ─── Update ────────────────────────────────────────────────────────

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok && m.ready && (m.width < 36 || m.height < 12) {
		if key.String() == "q" || key.String() == "ctrl+c" {
			return m, tea.Quit
		}
		return m, nil
	}
	if key, ok := msg.(tea.KeyMsg); ok && m.screen != screenList && m.screen != screenDetail && m.screen != screenDocs {
		switch key.String() {
		case "pgdown":
			m.viewScroll += max(1, m.height/2)
			return m, nil
		case "pgup":
			m.viewScroll = max(0, m.viewScroll-max(1, m.height/2))
			return m, nil
		default:
			m.viewScroll = 0
		}
	}
	if result, ok := msg.(specificationStartedMsg); ok {
		m.spec.busy = false
		if result.err != nil {
			m.spec.message = result.err.Error()
		} else {
			m.spec.message = result.unit.ID + " creada. Continúa con /hcd o $hcd."
			m.spec.created = true
		}
		return m, nil
	}
	if next, cmd, ok := m.handleSocraticaMsg(msg); ok {
		return next, cmd
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		m.resizeInputs(m.width)
		return m, nil

	case externalReindexDoneMsg:
		m.reindexInProgress = false
		switch {
		case len(msg.results) > 1:
			parts := make([]string, 0, len(msg.results))
			for _, result := range msg.results {
				if result.err != nil {
					parts = append(parts, fmt.Sprintf("%s: %v", result.name, result.err))
				} else {
					parts = append(parts, fmt.Sprintf("%s: %d nodos, %d aristas", result.name, result.nodes, result.edges))
				}
			}
			m.statusMsg = "Grafos externos:\n  " + strings.Join(parts, "\n  ")
		case len(msg.results) == 1 && errors.Is(msg.err, ports.ErrIndexerNotInstalled):
			m.statusMsg = msg.results[0].name + " no disponible"
		case msg.err == nil:
			m.statusMsg = fmt.Sprintf("Grafo externo reindexado: %d nodos, %d aristas", msg.nodes, msg.edges)
		case errors.Is(msg.err, ports.ErrIndexerNotInstalled):
			m.statusMsg = "codegraph no disponible"
		default:
			m.statusMsg = console.Glyph(console.StateWarn) + " grafo externo: " + fmt.Sprint(msg.err)
		}
		m.statusTimer = 80
		return m, nil

	case tea.KeyMsg:
		if m.screen == screenSpecification {
			return screenRegistry[screenSpecification].Update(m, msg)
		}
		if m.statusTimer > 0 {
			m.statusTimer--
		}
		if msg.String() == "ctrl+y" {
			content := m.copyableText()
			if content == "" {
				return m, nil
			}
			m.statusMsg = "Contenido copiado al portapapeles"
			m.statusTimer = 40
			return m, tea.SetClipboard(content)
		}
		if handler, ok := screenRegistry[m.screen]; ok {
			return handler.Update(m, msg)
		}
		return m.updateList(msg)
	}
	if next, cmd, ok := m.updateFocusedInput(msg); ok {
		return next, cmd
	}

	return m, nil
}

// updateFocusedInput entrega al input activo los mensajes que no son de
// teclado (p. ej. tea.PasteMsg y respuestas del portapapeles).
func (m model) updateFocusedInput(msg tea.Msg) (model, tea.Cmd, bool) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch m.screen {
	case screenList:
		if !m.filtering {
			return m, nil, false
		}
		m.filterInput, cmd = m.filterInput.Update(msg)
		cmds = append(cmds, cmd)
		m.applyFilter()

	case screenSave:
		m.saveTitle, cmd = m.saveTitle.Update(msg)
		cmds = append(cmds, cmd)
		m.saveType, cmd = m.saveType.Update(msg)
		cmds = append(cmds, cmd)
		m.saveContent, cmd = m.saveContent.Update(msg)
		cmds = append(cmds, cmd)
		m.saveFilepath, cmd = m.saveFilepath.Update(msg)
		cmds = append(cmds, cmd)

	case screenMaintenanceConfirm:
		m.maintConfirm, cmd = m.maintConfirm.Update(msg)
		cmds = append(cmds, cmd)

	case screenImport:
		m.importPath, cmd = m.importPath.Update(msg)
		cmds = append(cmds, cmd)

	case screenDocs:
		if m.docPendiente == docActionNinguna {
			return m, nil, false
		}
		m.docPath, cmd = m.docPath.Update(msg)
		cmds = append(cmds, cmd)

	case screenEditSetting:
		m.editSettingInput, cmd = m.editSettingInput.Update(msg)
		cmds = append(cmds, cmd)

	case screenOptimizeConfirm, screenOptimizeAllConfirm:
		m.dupConfirm, cmd = m.dupConfirm.Update(msg)
		cmds = append(cmds, cmd)

	case screenUsage:
		m.usageTaskInput, cmd = m.usageTaskInput.Update(msg)
		cmds = append(cmds, cmd)
		m.usageBudgetInput, cmd = m.usageBudgetInput.Update(msg)
		cmds = append(cmds, cmd)

	default:
		return m, nil, false
	}

	return m, tea.Batch(cmds...), true
}

// ─── View ──────────────────────────────────────────────────────────

func (m model) View() tea.View {
	v := tea.NewView(m.renderView())
	v.AltScreen = true
	if os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" {
		palette := themePalette(m.theme)
		v.BackgroundColor = lipgloss.Color(palette.Background)
		v.ForegroundColor = lipgloss.Color(palette.Text)
	}
	return v
}

func (m model) renderView() string {
	if !m.ready {
		return ""
	}
	if m.width < 36 || m.height < 12 {
		return truncate("Amplía la terminal a 36×12 · q/ctrl+c salir", max(1, m.width))
	}
	handler, ok := screenRegistry[m.screen]
	if !ok {
		return ""
	}
	content := handler.View(m)
	if handler.FullFrame() {
		return content
	}
	return m.fitTerminalView(content)
}

func (m model) copyableText() string {
	switch m.screen {
	case screenDetail:
		mem := m.selected
		var b strings.Builder
		fmt.Fprintf(&b, "%s\nTipo: %s\nFecha: %s\n\n%s", memoryDisplayTitle(mem), mem.Type, mem.CreatedAt, mem.Content)
		if mem.Filepath != "" {
			fmt.Fprintf(&b, "\n\nArchivo: %s", mem.Filepath)
		}
		if mem.SessionID != "" {
			fmt.Fprintf(&b, "\nSesión: %s", mem.SessionID)
		}
		return b.String()
	case screenDocs:
		if m.docVista != "" {
			return m.docVista
		}
	}
	return strings.TrimSpace(ansi.Strip(m.renderView()))
}
