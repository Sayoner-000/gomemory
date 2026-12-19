package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"mem/adapters/primary/console"
	"mem/application/ports"
	"mem/domain"
)

const configRowAtomicPlan = 6
const configRowReindexGraph = configRowAtomicPlan + 1

const (
	configRowEditBudget           = configRowReindexGraph + 1
	configRowEditCompactThreshold = configRowEditBudget + 1
	configRowEditDedupDays        = configRowEditCompactThreshold + 1
)

const configRowPlanGuard = configRowEditDedupDays + 1
const configRowDocsBase = configRowPlanGuard + 1

var configRowOctopus = configRowDocsBase + len(domain.PinnedDocs)
var configRowCompactAgentNotice = configRowOctopus + 1
var configRowCompressionLevel = configRowCompactAgentNotice + 1
var configRowToolOutput = configRowCompressionLevel + 1
var configRowConcise = configRowToolOutput + 1
var configRowTheme = configRowConcise + 1
var configOptions = configRowTheme + 1

func nextCompressionLevel(current string) string {
	switch current {
	case domain.CompressionLevelNone:
		return domain.CompressionLevelStructural
	case domain.CompressionLevelStructural:
		return domain.CompressionLevelMax
	default:
		return domain.CompressionLevelNone
	}
}

type externalReindexDoneMsg struct {
	nodes, edges int
	err          error
	results      []externalReindexResult
}

type externalReindexResult struct {
	name         string
	nodes, edges int
	err          error
}

func (m model) externalProviders() []ports.CodeGraphProvider {
	if len(m.codeProviders) > 0 {
		return m.codeProviders
	}
	if m.codeProvider != nil {
		return []ports.CodeGraphProvider{m.codeProvider}
	}
	return nil
}

func (m model) hasExternalIndexer() bool {
	for _, provider := range m.externalProviders() {
		if _, ok := provider.(ports.CodeGraphIndexer); ok {
			return true
		}
	}
	return false
}

func (m model) reindexExternalGraphCmd() tea.Cmd {
	return func() tea.Msg {
		done := externalReindexDoneMsg{}
		for _, provider := range m.externalProviders() {
			indexer, ok := provider.(ports.CodeGraphIndexer)
			if !ok {
				continue
			}
			nodes, edges, err := indexer.IndexRepository(context.Background(), "full")
			done.results = append(done.results, externalReindexResult{name: provider.Name(), nodes: nodes, edges: edges, err: err})
			done.nodes += nodes
			done.edges += edges
			if done.err == nil {
				done.err = err
			}
		}
		if len(done.results) == 0 {
			done.err = ports.ErrIndexerNotInstalled
		}
		return done
	}
}

func atomicPlanScope() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	globales := []string{
		filepath.Join(home, ".claude", "skills", "atomic-decomposition", "SKILL.md"),
		filepath.Join(home, ".config", "opencode", "commands", "atomic-decomposition.md"),
	}
	for _, p := range globales {
		if _, err := os.Stat(p); err == nil {
			return "  (también en ámbito global)"
		}
	}
	return ""
}

func (m model) updateConfig(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg.String() {
	case "esc", "q":
		m.screen = screenList

	case "ctrl+c":
		return m, tea.Quit

	case "j", "down":
		if m.configCursor < configOptions-1 {
			m.configCursor++
		}

	case "k", "up":
		if m.configCursor > 0 {
			m.configCursor--
		}

	case "t":
		m.configCursor = configRowTheme
		return m.updateConfig(tea.KeyPressMsg{Code: tea.KeyEnter})
	case "enter", " ":
		switch m.configCursor {
		case configRowTheme:
			s := m.settingsRepo.Read(m.root)
			next := "dark"
			switch m.theme {
			case "dark":
				next = "light"
			case "light":
				next = "matrix"
			case "matrix":
				next = "dark"
			}
			s.Theme = next
			if err := m.settingsRepo.Write(m.root, s); err != nil {
				m.statusMsg = "No se pudo guardar el tema: " + err.Error()
				m.statusTimer = 40
				return m, nil
			}
			m.theme = next
			applyTheme(next)
			m.statusMsg = "Tema guardado: " + themeLabel(next)
			m.statusTimer = 40
		case 0: // Toggle grafo de código externo
			s := m.settingsRepo.Read(m.root)
			s.CodeGraphDisabled = !s.CodeGraphDisabled
			if err := m.settingsRepo.Write(m.root, s); err != nil {
				m.statusMsg = "No se pudo guardar la configuración: " + err.Error()
				m.statusTimer = 40
				return m, nil
			}
			if s.CodeGraphDisabled {
				m.statusMsg = "Grafo externo desactivado (aplica en próximas sesiones)"
			} else {
				m.statusMsg = "Grafo externo activado (aplica en próximas sesiones)"
			}
			m.statusTimer = 40

		case 1: // Toggle auto-approve
			m.autoApprove = !m.autoApprove
			s := m.settingsRepo.Read(m.root)
			s.AutoApprove = m.autoApprove
			if err := m.settingsRepo.Write(m.root, s); err != nil {
				m.statusMsg = "No se pudo guardar auto-approve: " + err.Error()
				m.statusTimer = 40
				return m, nil
			}
			if err := m.settingsRepo.ApplyAutoApprove(m.root, s); err != nil {
				m.statusMsg = "Guardado, pero no se pudo aplicar auto-approve: " + err.Error()
				m.statusTimer = 40
				return m, nil
			}
			if m.autoApprove {
				m.statusMsg = "Auto-approve activado ✓"
			} else {
				m.statusMsg = "Auto-approve desactivado"
			}
			m.statusTimer = 30

		case 2: // Exportar memorias
			path, nMem, nRel, err := m.exportMemories()
			if err != nil {
				m.statusMsg = "Error al exportar: " + err.Error()
			} else {
				m.statusMsg = fmt.Sprintf("Exportadas %d memorias y %d relaciones → %s", nMem, nRel, path)
			}
			m.statusTimer = 80

		case 3: // Importar memorias
			m.screen = screenImport
			m.importPath.SetValue("")
			m.importPath.Focus()
			m.importErr = ""

		case 4: // Toggle sinapsis automática
			s := m.settingsRepo.Read(m.root)
			s.SynapseDisabled = !s.SynapseDisabled
			if err := m.settingsRepo.Write(m.root, s); err != nil {
				m.statusMsg = "No se pudo guardar la configuración: " + err.Error()
				m.statusTimer = 40
				return m, nil
			}
			if s.SynapseDisabled {
				m.statusMsg = "Sinapsis desactivada (ahorra 1-3 queries por save)"
			} else {
				m.statusMsg = "Sinapsis activada (relaciona memorias de la misma sesión)"
			}
			m.statusTimer = 40

		case 5: // Toggle brazo extensor spec-kit
			s := m.settingsRepo.Read(m.root)
			s.SpeckitContextDisabled = !s.SpeckitContextDisabled
			if err := m.settingsRepo.Write(m.root, s); err != nil {
				m.statusMsg = "No se pudo guardar la configuración: " + err.Error()
				m.statusTimer = 40
				return m, nil
			}
			if s.SpeckitContextDisabled {
				m.statusMsg = "Brazo extensor spec-kit desactivado"
			} else {
				m.statusMsg = "Brazo extensor spec-kit activado"
			}
			m.statusTimer = 40

		case configRowAtomicPlan: // Toggle planificación atómica en modo plan
			s := m.settingsRepo.Read(m.root)
			s.AtomicPlanDisabled = !s.AtomicPlanDisabled
			if err := m.settingsRepo.Write(m.root, s); err != nil {
				m.statusMsg = "No se pudo guardar la configuración: " + err.Error()
				m.statusTimer = 40
				return m, nil
			}
			if s.AtomicPlanDisabled {
				m.statusMsg = "Planificación atómica desactivada en este proyecto"
			} else {
				m.statusMsg = "Planificación atómica activada (el agente la carga al entrar en modo plan)"
			}
			m.statusTimer = 40

		case configRowPlanGuard: // Toggle exigencia de forma del plan
			s := m.settingsRepo.Read(m.root)
			s.PlanGuardDisabled = !s.PlanGuardDisabled
			if err := m.settingsRepo.Write(m.root, s); err != nil {
				m.statusMsg = "No se pudo guardar la configuración: " + err.Error()
				m.statusTimer = 40
				return m, nil
			}
			if s.PlanGuardDisabled {
				m.statusMsg = "Exigencia de forma del plan desactivada (todo plan se permite)"
			} else {
				m.statusMsg = "Exigencia de forma del plan activada (un plan sin árbol se devuelve)"
			}
			m.statusTimer = 40

		case configRowOctopus: // Toggle del módulo Octopus AAR
			s := m.settingsRepo.Read(m.root)
			s.OctopusEnabled = !s.OctopusEnabled
			s.AutoApproveTools = domain.MCPAutoApprovableToolsFor(s.OctopusEnabled)
			if err := m.settingsRepo.Write(m.root, s); err != nil {
				m.statusMsg = "No se pudo guardar Octopus AAR: " + err.Error()
				m.statusTimer = 40
				return m, nil
			}
			if err := m.settingsRepo.ApplyAutoApprove(m.root, s); err != nil {
				m.statusMsg = "Guardado, pero no se pudo aplicar auto-approve: " + err.Error()
				m.statusTimer = 40
				return m, nil
			}
			if s.OctopusEnabled {
				m.statusMsg = "Octopus AAR activado (enrutador adaptativo: decide inline o delegar)"
			} else {
				m.statusMsg = "Octopus AAR desactivado (sin huella: ni tools MCP ni telemetría)"
			}
			m.statusTimer = 40

		case configRowCompactAgentNotice: // Toggle del aviso al agente
			s := m.settingsRepo.Read(m.root)
			s.CompactAgentNotice = !s.CompactAgentNotice
			if err := m.settingsRepo.Write(m.root, s); err != nil {
				m.statusMsg = "No se pudo guardar la configuración: " + err.Error()
				m.statusTimer = 40
				return m, nil
			}
			if s.CompactAgentNotice {
				m.statusMsg = "Aviso de compactación al agente activado (junto al recordatorio a la persona)"
			} else {
				m.statusMsg = "Aviso de compactación al agente desactivado"
			}
			m.statusTimer = 40

		case configRowCompressionLevel: // Nivel de compresión
			s := m.settingsRepo.Read(m.root)
			s.ContextCompressionLevel = nextCompressionLevel(domain.ParseCompressionLevel(s.ContextCompressionLevel, s.ContextCompressionDisabled))
			if err := m.settingsRepo.Write(m.root, s); err != nil {
				m.statusMsg = "No se pudo guardar la configuración: " + err.Error()
				m.statusTimer = 40
				return m, nil
			}
			m.statusMsg = "Compresión de contexto: " + s.ContextCompressionLevel + " (se aplica en la próxima sesión del agente)"
			m.statusTimer = 40

		case configRowToolOutput: // Hook de salidas de herramientas
			s := m.settingsRepo.Read(m.root)
			s.ToolOutputCompression = !s.ToolOutputCompression
			if err := m.settingsRepo.Write(m.root, s); err != nil {
				m.statusMsg = "No se pudo guardar la configuración: " + err.Error()
				m.statusTimer = 40
				return m, nil
			}
			if s.ToolOutputCompression {
				m.statusMsg = "Compresión de salidas de herramientas activada: ejecuta `mem install` para registrar el hook"
			} else {
				m.statusMsg = "Compresión de salidas de herramientas desactivada: ejecuta `mem install` para retirar el hook"
			}
			m.statusTimer = 60

		case configRowConcise: // Directiva de respuestas concisas
			s := m.settingsRepo.Read(m.root)
			s.ConciseOutputDirective = !s.ConciseOutputDirective
			if err := m.settingsRepo.Write(m.root, s); err != nil {
				m.statusMsg = "No se pudo guardar la configuración: " + err.Error()
				m.statusTimer = 40
				return m, nil
			}
			m.statusMsg = "Respuestas concisas: " + onOff(s.ConciseOutputDirective)
			m.statusTimer = 40

		case configRowReindexGraph: // Reindexar grafo externo
			if !m.hasExternalIndexer() {
				m.statusMsg = "No hay proveedor de grafo externo disponible"
				m.statusTimer = 40
			} else if m.reindexInProgress {
				m.statusMsg = "Ya hay un reindexado del grafo externo en curso"
				m.statusTimer = 40
			} else {
				m.reindexInProgress = true
				m.statusMsg = console.Glyph(console.StateRunning) + " Indexando grafo externo... (puede tardar, no bloquea la TUI)"
				m.statusTimer = 999
				cmd = m.reindexExternalGraphCmd()
			}

		case configRowEditBudget:
			s := m.settingsRepo.Read(m.root)
			m.editSettingField = editFieldBudget
			m.editSettingInput.SetValue(strconv.Itoa(s.Budget))
			m.editSettingInput.Focus()
			m.editSettingErr = ""
			m.screen = screenEditSetting

		case configRowEditCompactThreshold:
			s := m.settingsRepo.Read(m.root)
			m.editSettingField = editFieldCompactThreshold
			m.editSettingInput.SetValue(strconv.Itoa(s.CompactThreshold))
			m.editSettingInput.Focus()
			m.editSettingErr = ""
			m.screen = screenEditSetting

		case configRowEditDedupDays:
			s := m.settingsRepo.Read(m.root)
			m.editSettingField = editFieldDedupDays
			m.editSettingInput.SetValue(strconv.Itoa(s.DedupWindowDays))
			m.editSettingInput.Focus()
			m.editSettingErr = ""
			m.screen = screenEditSetting

		default:
			if i := m.configCursor - configRowDocsBase; i >= 0 && i < len(domain.PinnedDocs) {
				m.docIndex = i
				m.docVista = ""
				m.docErr = ""
				m.docPendiente = docActionNinguna
				m.docConfirmReset = false
				m.screen = screenDocs
			}
		}
	}
	return m, cmd
}

func onOff(v bool) string {
	if v {
		return lipgloss.NewStyle().Foreground(green).Render("ON")
	}
	return lipgloss.NewStyle().Foreground(faint).Render("OFF")
}

func (m model) configView() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Configuración"))
	b.WriteString("\n")
	b.WriteString(subtitleStyle.Render(m.project))
	b.WriteString("\n\n")

	s := m.settingsRepo.Read(m.root)

	b.WriteString(sectionHeaderStyle.Render("  Grafo de código externo"))
	b.WriteString("\n")
	providers := m.externalProviders()
	if len(providers) == 0 {
		b.WriteString("    Proveedor: " + lipgloss.NewStyle().Foreground(faint).Render("no disponible") + "\n")
	}
	for _, provider := range providers {
		snap := provider.Snapshot()
		provState := lipgloss.NewStyle().Foreground(faint).Render("no disponible")
		if snap.Available {
			det := ""
			if snap.Architecture != nil {
				det = fmt.Sprintf(" · %d nodos, %d relaciones", snap.Architecture.TotalNodes, snap.Architecture.TotalEdges)
			}
			provState = lipgloss.NewStyle().Foreground(green).Render("disponible" + det)
		}
		b.WriteString("    " + provider.Name() + ": " + provState + "\n")
		if !snap.CheckedAt.IsZero() {
			b.WriteString(lipgloss.NewStyle().Foreground(faint).Render("      Última actualización: "+snap.CheckedAt.Format("2006-01-02 15:04:05")) + "\n")
		}
	}
	b.WriteString("\n")

	b.WriteString(sectionHeaderStyle.Render("  Huella de contexto"))
	b.WriteString("\n")
	budgetLabel := fmt.Sprintf("%d caracteres", s.Budget)
	if s.Budget < 0 {
		budgetLabel = "sin límite"
	}
	threshLabel := fmt.Sprintf("%d caracteres", s.CompactThreshold)
	if s.CompactThreshold <= 0 {
		threshLabel = "desactivado"
	}
	dedupLabel := fmt.Sprintf("%d días", s.DedupWindowDays)
	if s.DedupWindowDays <= 0 {
		dedupLabel = "desactivado"
	}
	b.WriteString(lipgloss.NewStyle().Foreground(faint).Render("    Presupuesto get_context: "+budgetLabel) + "\n")
	b.WriteString(lipgloss.NewStyle().Foreground(faint).Render("    Umbral recordatorio compactación: "+threshLabel) + "\n")
	b.WriteString(lipgloss.NewStyle().Foreground(faint).Render("    Ventana dedup por identidad: "+dedupLabel) + "\n")
	b.WriteString(lipgloss.NewStyle().Foreground(faint).Render("    (editable desde el menú de abajo)") + "\n\n")

	reindexLabel := "Reindexar grafo externo: no disponible"
	if m.hasExternalIndexer() {
		reindexLabel = "Reindexar grafo externo (codegraph)"
		if len(providers) > 1 {
			reindexLabel = fmt.Sprintf("Reindexar grafos externos (%d proveedores)", len(providers))
		} else if len(providers) == 1 {
			reindexLabel = "Reindexar grafo externo (" + providers[0].Name() + ")"
		}
	}
	if m.reindexInProgress {
		reindexLabel += " (en curso...)"
	}

	rows := []string{
		"Grafo de código externo: " + onOff(!s.CodeGraphDisabled),
		"Auto-approve MCP: " + onOff(s.AutoApprove),
		"Exportar memorias",
		"Importar memorias",
		"Sinapsis automática: " + onOff(!s.SynapseDisabled),
		"Brazo extensor spec-kit: " + onOff(!s.SpeckitContextDisabled),
		"Planificación atómica: " + onOff(!s.AtomicPlanDisabled) + atomicPlanScope(),
		reindexLabel,
		"Editar presupuesto get_context: " + budgetLabel,
		"Editar umbral recordatorio compactación: " + threshLabel,
		"Editar ventana dedup por identidad: " + dedupLabel,
		"Exigencia de forma del plan: " + onOff(!s.PlanGuardDisabled),
	}
	for _, d := range domain.PinnedDocs {
		rows = append(rows, fmt.Sprintf("Actualizar %s: %s", d.Label, m.docEstado(d).State))
	}
	rows = append(rows, "Octopus AAR: "+onOff(s.OctopusEnabled))
	rows = append(rows, "Aviso de compactación al agente: "+onOff(s.CompactAgentNotice))
	rows = append(rows, "Compresión de contexto: "+domain.ParseCompressionLevel(s.ContextCompressionLevel, s.ContextCompressionDisabled))
	rows = append(rows, "Comprimir salidas de herramientas: "+onOff(s.ToolOutputCompression))
	rows = append(rows, "Respuestas concisas: "+onOff(s.ConciseOutputDirective))
	rows = append(rows, "Tema visual: "+themeLabel(m.theme)+" · enter cambiar")
	for i, label := range rows {
		if i == m.configCursor {
			b.WriteString(itemSelected.Render("▸ " + label))
		} else {
			b.WriteString(itemNormal.Render("  " + label))
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	if status := m.statusLine(); status != "" {
		b.WriteString(status)
		b.WriteString("\n")
	}
	b.WriteString(renderFooter("  ↑↓ navegar  ·  enter activar/ejecutar  ·  t tema  ·  ctrl+y copiar  ·  esc volver"))
	return appStyle.Render(b.String())
}
