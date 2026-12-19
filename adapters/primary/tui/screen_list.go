package tui

import (
	"fmt"
	"os"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dustin/go-humanize"

	"mem/adapters/primary/console"
	"mem/application/usecases"
	"mem/domain"
)

// memoryDisplayTitle da un título de respaldo a memorias sin título (por
// ejemplo checkpoints antiguos), para no dejar la primera línea de la fila en
// blanco.
func memoryDisplayTitle(m domain.Memory) string {
	if strings.TrimSpace(m.Title) != "" {
		return m.Title
	}
	return "(sin título)"
}

// listRowLines arma las 2 líneas de una memoria en la lista principal: icono
// + tipo + título en la primera, una vista previa del contenido en la segunda.
func listRowLines(m domain.Memory, selected bool, width int) []string {
	icon := lipgloss.NewStyle().Foreground(typeColor(string(m.Type))).Bold(true).
		Render(typeIcon(string(m.Type)) + " " + typeLabel(string(m.Type)))

	titleBudget := max(0, width-itemNormal.GetHorizontalFrameSize()-4-lipgloss.Width(icon))
	contentBudget := max(0, width-itemNormal.GetHorizontalFrameSize()-4)

	title := lipgloss.NewStyle().Bold(true).Render(truncate(memoryDisplayTitle(m), titleBudget))
	preview := lipgloss.NewStyle().Foreground(faint).Render(truncate(strings.ReplaceAll(m.Content, "\n", " "), contentBudget))

	prefix := "  "
	style := itemNormal
	if selected {
		prefix = "▸ "
		style = itemSelected
	}

	line1 := lipgloss.JoinHorizontal(lipgloss.Top, icon, "  ", title)
	block := style.Render(prefix + line1 + "\n    " + preview)
	return strings.Split(block, "\n")
}

func (m model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.deleteConfirm {
		return m.updateDeleteConfirm(msg)
	}

	if m.filtering {
		switch msg.String() {
		case "esc":
			m.filtering = false
			m.filterInput.Blur()
			m.filterInput.SetValue("")
			m.applyFilter()
			return m, nil
		case "enter":
			m.filtering = false
			m.filterInput.Blur()
			m.applyFilter()
			return m, nil
		default:
			var cmd tea.Cmd
			m.filterInput, cmd = m.filterInput.Update(msg)
			m.applyFilter()
			return m, cmd
		}
	}

	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "/":
		m.filtering = true
		m.filterInput.Focus()
		m.filterInput.SetValue("")
		return m, textinput.Blink

	case "j", "down":
		if m.listCursor < len(m.filtered)-1 {
			m.listCursor++
		}

	case "k", "up":
		if m.listCursor > 0 {
			m.listCursor--
		}

	case "enter":
		if m.listCursor >= 0 && m.listCursor < len(m.filtered) {
			m.selected = m.filtered[m.listCursor]
			m.detailScroll = 0
			m.screen = screenDetail
		}

	case "d":
		if m.listCursor >= 0 && m.listCursor < len(m.filtered) {
			m.deleteTarget = m.filtered[m.listCursor]
			m.deleteConfirm = true
		}

	case "s":
		if m.ready {
			m.screen = screenSave
			m.saveFocus = 2
			m.updateFocus()
		}

	case "a":
		m.autoApprove = !m.autoApprove
		settings := m.settingsRepo.Read(m.root)
		settings.AutoApprove = m.autoApprove
		if err := m.settingsRepo.Write(m.root, settings); err != nil {
			m.statusMsg = "No se pudo guardar auto-approve: " + err.Error()
			m.statusTimer = 40
			return m, nil
		}
		if err := m.settingsRepo.ApplyAutoApprove(m.root, settings); err != nil {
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

	case "m":
		if m.ready && m.maintenanceRepo != nil {
			m.screen = screenMaintenance
			m.maintCursor = 0
			m.maintErr = ""
			m.stats, _ = m.maintenanceRepo.Stats(m.project)
		}

	case "c":
		if m.ready {
			m.screen = screenConfig
			m.configCursor = 0
			m.statusMsg = ""
		}

	case "o":
		if m.ready {
			m.screen = screenOptimize
			m.dupCursor = 0
			m.dupErr = ""
			m.dupGroups, _ = usecases.DetectProjectDuplicates(m.memRepo, m.project)
		}

	case "p":
		if m.ready {
			return m.openSocratica()
		}
	case "h":
		if m.ready {
			m.screen = screenSpecification
			m.spec = newSpecificationState(m.spec.flow)
		}

	case "u":
		if m.ready {
			m.screen = screenUsage
			m.usageReport, m.usageScope = m.buildUsageReport()
			m.usageSnapshot = nil
			m.usageSnapshotErr = ""
			m.usageTaskInput.SetValue("")
			m.usageBudgetInput.SetValue("")
			m.usageFocus = 0
			m.updateUsageFocus()
		}
	}

	return m, nil
}

func (m model) updateDeleteConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit

	case "n", "esc":
		m.deleteConfirm = false
		m.statusMsg = "Eliminación cancelada"
		m.statusTimer = 30
		return m, nil

	case "s":
		deleted, err := m.memRepo.Delete(m.project, m.deleteTarget.ID)
		m.deleteConfirm = false
		m.statusTimer = 30
		if err != nil && !deleted {
			m.statusMsg = fmt.Sprintf("Error al eliminar la memoria: %v", err)
			return m, nil
		}
		if !deleted {
			m.statusMsg = fmt.Sprintf("La memoria %d ya no existe", m.deleteTarget.ID)
			return m, nil
		}

		m.memories, _ = m.memRepo.List(m.project, 200)
		m.applyFilter()
		m.statusMsg = conResultadoDeLimpieza(fmt.Sprintf("Memoria %d eliminada", m.deleteTarget.ID), err)
		return m, nil
	}

	return m, nil
}

func (m *model) applyFilter() {
	query := strings.ToLower(strings.TrimSpace(m.filterInput.Value()))
	if query == "" {
		m.filtered = m.memories
	} else {
		m.filtered = nil
		for _, mem := range m.memories {
			if strings.Contains(strings.ToLower(mem.Title), query) ||
				strings.Contains(strings.ToLower(mem.Content), query) ||
				strings.Contains(strings.ToLower(string(mem.Type)), query) {
				m.filtered = append(m.filtered, mem)
			}
		}
	}
	if m.listCursor >= len(m.filtered) {
		m.listCursor = len(m.filtered) - 1
	}
	if m.listCursor < 0 {
		m.listCursor = 0
	}
}

func (m model) listView() string {
	sizeInfo := ""
	if m.maintenanceRepo != nil {
		sizeInfo = fmt.Sprintf(" · %s en disco", humanize.Bytes(uint64(m.stats.FileSizeBytes)))
	}
	contentWidth := max(1, m.width-appStyle.GetHorizontalFrameSize())
	summary := fmt.Sprintf(" · %d memorias%s", len(m.filtered), sizeInfo)
	layout := console.NewLayout(console.Env{StdoutTTY: true, Width: contentWidth, Getenv: func(key string) string {
		if key == "GOMEMORY_THEME" {
			return currentPalette.Name
		}
		return os.Getenv(key)
	}})
	header := lipgloss.NewStyle().Bold(true).Render(truncate(layout.Header(m.project)+layout.Muted(summary), contentWidth))

	filterBar := ""
	if m.filtering {
		filterBar = formLabel.Render("buscar:") + " " + m.filterInput.View()
	} else {
		filterBar = lipgloss.NewStyle().Foreground(faint).Render("  / buscar")
	}

	help := "↑↓ navegar · / buscar · enter detalle · d eliminar · ctrl+y copiar · s guardar · c config · m mantenimiento · o optimizar · u uso · p socratica · h especificación · q salir"
	if m.height < 18 {
		help = "↑↓ · / buscar · enter · q salir"
	}
	footer := helpStyle.Width(contentWidth).Render(wrapShortcuts(help, contentWidth))
	if m.deleteConfirm {
		footer = errorStyle.Render(truncate(fmt.Sprintf("Eliminar «%s»: irreversible", truncate(m.deleteTarget.Title, max(1, contentWidth-25))), contentWidth)) +
			"\n" + helpStyle.Width(contentWidth).Render(ansi.Wrap("s confirmar · n/esc cancelar", contentWidth, ""))
	}
	if status := m.statusLine(); status != "" {
		footer = truncate(status, contentWidth) + "\n" + footer
	}

	head := lipgloss.JoinVertical(lipgloss.Top, header, filterBar, "")
	budget := max(0, m.height-appStyle.GetVerticalFrameSize()-lipgloss.Height(head)-lipgloss.Height(footer)-listBorder.GetVerticalFrameSize())
	var inner string
	switch {
	case len(m.filtered) > 0:
		bodyLines, cursorLine := m.listBodyLines()
		inner = windowLines(bodyLines, cursorLine, budget)
	case strings.TrimSpace(m.filterInput.Value()) != "":
		inner = m.emptyListState(fmt.Sprintf("Sin resultados para «%s»\nesc limpiar filtro", m.filterInput.Value()), budget)
	default:
		inner = m.emptyListState("Sin memorias en este proyecto\ns guardar tu primer aprendizaje", budget)
	}
	body := listBorder.Render(inner)

	return appStyle.Render(lipgloss.JoinVertical(lipgloss.Top, header, filterBar, "", body, footer))
}

func (m model) emptyListState(message string, budget int) string {
	width := max(1, m.width-appStyle.GetHorizontalFrameSize()-listBorder.GetHorizontalFrameSize())
	lines := strings.Split(ansi.Wrap(message, width, ""), "\n")
	return lipgloss.NewStyle().Foreground(faint).Render(windowLines(lines, 0, budget))
}

func wrapShortcuts(help string, width int) string {
	var rows []string
	row := ""
	for _, shortcut := range strings.Split(help, " · ") {
		candidate := shortcut
		if row != "" {
			candidate = row + " · " + shortcut
		}
		if lipgloss.Width(candidate) > width && row != "" {
			rows = append(rows, row)
			row = shortcut
		} else {
			row = candidate
		}
	}
	return strings.Join(append(rows, row), "\n")
}

func (m model) listBodyLines() ([]string, int) {
	innerWidth := max(1, m.width-appStyle.GetHorizontalFrameSize()-listBorder.GetHorizontalFrameSize())

	var lines []string
	cursorLine := 0
	for i, mem := range m.filtered {
		if i == m.listCursor {
			cursorLine = len(lines)
		}
		lines = append(lines, listRowLines(mem, i == m.listCursor, innerWidth)...)
		lines = append(lines, "")
	}
	if len(lines) > 0 {
		lines = lines[:len(lines)-1]
	}
	return lines, cursorLine
}

func (m model) listBodyBudget(head, foot string) int {
	b := m.bodyBudget(head, foot) - 2
	if b < 0 {
		return 0
	}
	return b
}

// ─── Detail screen ─────────────────────────────────────────────────

func (m model) updateDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q", "enter":
		m.screen = screenList
	case "j", "down":
		if m.detailScroll < m.detailLastLine() {
			m.detailScroll++
		}
	case "k", "up":
		if m.detailScroll > 0 {
			m.detailScroll--
		}
	case "pgdown", "ctrl+f":
		m.detailScroll += max(1, m.detailBodyBudget()-2)
		if m.detailScroll > m.detailLastLine() {
			m.detailScroll = m.detailLastLine()
		}
	case "pgup", "ctrl+b":
		m.detailScroll -= max(1, m.detailBodyBudget()-2)
		if m.detailScroll < 0 {
			m.detailScroll = 0
		}
	case "home", "g":
		m.detailScroll = 0
	case "end", "G":
		m.detailScroll = m.detailLastLine()
	}
	return m, nil
}

func (m model) detailContentLines() []string {
	width := m.width - 14
	if width < 20 {
		width = 20
	}
	return strings.Split(ansi.Wrap(m.selected.Content, width, ""), "\n")
}

func (m model) detailBodyBudget() int {
	budget := m.height - 13
	if budget < 3 {
		return 3
	}
	return budget
}

func (m model) detailLastLine() int {
	return max(0, len(m.detailContentLines())-1)
}

func (m model) detailView() string {
	mem := m.selected
	var b strings.Builder
	content := windowLines(m.detailContentLines(), m.detailScroll, m.detailBodyBudget())
	sessionID := mem.SessionID
	if len(sessionID) > 8 {
		sessionID = sessionID[:8]
	}

	b.WriteString(backHint())
	b.WriteString("\n\n")
	width := max(1, m.width-appStyle.GetHorizontalFrameSize()-detailBorder.GetHorizontalFrameSize())
	b.WriteString(detailBorder.Width(width + detailBorder.GetHorizontalPadding()).Render(
		lipgloss.JoinVertical(lipgloss.Top,
			lipgloss.NewStyle().Bold(true).Foreground(highlight).Render(truncate(mem.Title, width)),
			"",
			truncate(typeTag(string(mem.Type))+"  "+lipgloss.NewStyle().Foreground(faint).Render(mem.CreatedAt), width),
			"",
			content,
			func() string {
				if mem.Filepath != "" {
					return "\n" + lipgloss.NewStyle().Foreground(faint).Italic(true).Render(truncate(mem.Filepath, width))
				}
				return ""
			}(),
			func() string {
				if mem.SessionID != "" {
					return "\n" + lipgloss.NewStyle().Foreground(faint).Render("Sesión: "+sessionID)
				}
				return ""
			}(),
		),
	))

	return appStyle.Render(b.String())
}
