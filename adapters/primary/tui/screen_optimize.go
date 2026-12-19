package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"mem/adapters/primary/console"
	"mem/application/usecases"
)

func (m model) updateOptimize(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.screen = screenList
		m.dupErr = ""

	case "j", "down":
		if m.dupCursor < len(m.dupGroups)-1 {
			m.dupCursor++
		}

	case "k", "up":
		if m.dupCursor > 0 {
			m.dupCursor--
		}

	case "enter":
		if len(m.dupGroups) == 0 || m.dupCursor >= len(m.dupGroups) {
			return m, nil
		}
		m.dupGroupIdx = m.dupCursor
		m.dupMemberCursor = 0
		m.dupExclude = make(map[int64]bool)
		group := m.dupGroups[m.dupGroupIdx]
		for i, mem := range group.Memories {
			if mem.ID == group.SuggestedKeepID {
				m.dupKeepIdx = i
			}
		}
		m.screen = screenOptimizeDetail

	case "a":
		if len(m.dupGroups) == 0 {
			return m, nil
		}
		m.dupErr = ""
		m.dupConfirm.SetValue("")
		m.dupConfirm.Focus()
		m.screen = screenOptimizeAllConfirm
	}
	return m, nil
}

func (m model) updateOptimizeDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	group := m.dupGroups[m.dupGroupIdx]

	switch msg.String() {
	case "esc":
		m.screen = screenOptimize

	case "j", "down":
		if m.dupMemberCursor < len(group.Memories)-1 {
			m.dupMemberCursor++
		}

	case "k", "up":
		if m.dupMemberCursor > 0 {
			m.dupMemberCursor--
		}

	case "enter":
		m.dupKeepIdx = m.dupMemberCursor

	case "space":
		id := group.Memories[m.dupMemberCursor].ID
		if m.dupMemberCursor != m.dupKeepIdx {
			m.dupExclude[id] = !m.dupExclude[id]
		}

	case "c":
		if m.deletionCandidates(group) == 0 {
			m.dupErr = "No hay nada para borrar: todo el grupo quedó excluido"
			return m, nil
		}
		m.dupErr = ""
		m.dupConfirm.SetValue("")
		m.dupConfirm.Focus()
		m.screen = screenOptimizeConfirm
	}
	return m, nil
}

func (m model) deletionCandidates(group usecases.DuplicateGroup) int {
	n := 0
	for i, mem := range group.Memories {
		if i == m.dupKeepIdx || m.dupExclude[mem.ID] {
			continue
		}
		n++
	}
	return n
}

func (m model) updateOptimizeConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenOptimizeDetail
		m.dupErr = ""
		return m, nil

	case "ctrl+c":
		return m, tea.Quit

	case "enter":
		typed := strings.TrimSpace(m.dupConfirm.Value())
		if !strings.EqualFold(typed, "si") {
			m.dupErr = `Escribe "si" para confirmar. No se eliminó nada.`
			return m, nil
		}

		group := m.dupGroups[m.dupGroupIdx]
		var ids []int64
		for i, mem := range group.Memories {
			if i == m.dupKeepIdx || m.dupExclude[mem.ID] {
				continue
			}
			ids = append(ids, mem.ID)
		}
		deleted, err := m.memRepo.DeleteMany(m.project, ids)
		if err != nil && deleted == 0 {
			m.statusMsg = fmt.Sprintf("Error: %v", err)
			m.statusTimer = 60
			m.dupErr = ""
			m.screen = screenOptimize
			return m, nil
		}

		m.statusMsg = fmt.Sprintf("Grupo optimizado: %d memoria(s) eliminada(s), se conservó #%d", deleted, group.Memories[m.dupKeepIdx].ID)
		m.statusMsg = conResultadoDeLimpieza(m.statusMsg, err)
		m.statusTimer = 60
		m.memories, _ = m.memRepo.List(m.project, 200)
		m.applyFilter()
		if m.maintenanceRepo != nil {
			m.stats, _ = m.maintenanceRepo.Stats(m.project)
		}

		m.dupGroups = append(m.dupGroups[:m.dupGroupIdx], m.dupGroups[m.dupGroupIdx+1:]...)
		if m.dupCursor >= len(m.dupGroups) && m.dupCursor > 0 {
			m.dupCursor--
		}
		m.dupErr = ""
		m.screen = screenOptimize
		return m, nil
	}

	var cmd tea.Cmd
	m.dupConfirm, cmd = m.dupConfirm.Update(msg)
	return m, cmd
}

func (m model) totalDeletionCandidates() int {
	n := 0
	for _, g := range m.dupGroups {
		for _, mem := range g.Memories {
			if mem.ID != g.SuggestedKeepID {
				n++
			}
		}
	}
	return n
}

func (m model) updateOptimizeAllConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenOptimize
		m.dupErr = ""
		return m, nil

	case "ctrl+c":
		return m, tea.Quit

	case "enter":
		typed := strings.TrimSpace(m.dupConfirm.Value())
		if !strings.EqualFold(typed, "si") {
			m.dupErr = `Escribe "si" para confirmar. No se eliminó nada.`
			return m, nil
		}

		var ids []int64
		for _, g := range m.dupGroups {
			for _, mem := range g.Memories {
				if mem.ID != g.SuggestedKeepID {
					ids = append(ids, mem.ID)
				}
			}
		}
		deleted, err := m.memRepo.DeleteMany(m.project, ids)
		if err != nil && deleted == 0 {
			m.statusMsg = fmt.Sprintf("Error: %v", err)
			m.statusTimer = 60
			m.dupErr = ""
			m.screen = screenOptimize
			return m, nil
		}

		m.statusMsg = fmt.Sprintf("Compactación completa: %d memoria(s) eliminada(s) en %d grupo(s)", deleted, len(m.dupGroups))
		m.statusMsg = conResultadoDeLimpieza(m.statusMsg, err)
		m.statusTimer = 60
		m.memories, _ = m.memRepo.List(m.project, 200)
		m.applyFilter()
		if m.maintenanceRepo != nil {
			m.stats, _ = m.maintenanceRepo.Stats(m.project)
		}

		m.dupGroups = nil
		m.dupCursor = 0
		m.dupErr = ""
		m.screen = screenOptimize
		return m, nil
	}

	var cmd tea.Cmd
	m.dupConfirm, cmd = m.dupConfirm.Update(msg)
	return m, cmd
}

func (m model) optimizeAllConfirmView() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Compactar todas las memorias"))
	b.WriteString("\n")
	b.WriteString(dangerStyle.Render(
		fmt.Sprintf("Se aplicará la sugerencia automática en los %d grupo(s) detectados: se eliminarán %d memoria(s) en total.",
			len(m.dupGroups), m.totalDeletionCandidates()),
	))
	b.WriteString("\n\n")
	b.WriteString(formLabel.Render(`Escribe "si" para confirmar:`))
	b.WriteString("\n")
	b.WriteString(m.dupConfirm.View())
	b.WriteString("\n\n")

	if m.dupErr != "" {
		b.WriteString(errorStyle.Render(console.Glyph(console.StateFail) + " " + m.dupErr))
		b.WriteString("\n")
	}

	b.WriteString(renderFooter("  enter confirmar  ·  esc cancelar"))
	return appStyle.Render(b.String())
}

func (m model) optimizeView() string {
	var head strings.Builder

	head.WriteString(titleStyle.Render("Optimizar memorias"))
	head.WriteString("\n")
	head.WriteString(subtitleStyle.Render(fmt.Sprintf("%s · candidatos a duplicado por similitud de contenido", m.project)))
	head.WriteString("\n\n")

	var foot strings.Builder
	foot.WriteString("\n")
	if status := m.statusLine(); status != "" {
		foot.WriteString(status)
		foot.WriteString("\n")
	}
	foot.WriteString(renderFooter("  ↑↓ navegar  ·  enter revisar grupo  ·  a compactar todas  ·  esc volver"))

	var bodyLines []string
	if len(m.dupGroups) == 0 {
		bodyLines = append(bodyLines, lipgloss.NewStyle().Foreground(faint).Render("  No se detectaron duplicados."))
	} else {
		for i, g := range m.dupGroups {
			label := fmt.Sprintf("[%s] %d memorias — %s", typeLabel(string(g.Type)), len(g.Memories), truncate(groupPreview(g), 60))
			if i == m.dupCursor {
				bodyLines = append(bodyLines, itemSelected.Render("▸ "+label))
			} else {
				bodyLines = append(bodyLines, itemNormal.Render("  "+label))
			}
		}
	}

	return appStyle.Render(head.String() + windowLines(bodyLines, m.dupCursor, m.bodyBudget(head.String(), foot.String())) + foot.String())
}

func groupPreview(g usecases.DuplicateGroup) string {
	titles := make([]string, 0, len(g.Memories))
	for _, mem := range g.Memories {
		if mem.Title != "" {
			titles = append(titles, mem.Title)
		}
	}
	return strings.Join(titles, " / ")
}

func (m model) optimizeDetailView() string {
	group := m.dupGroups[m.dupGroupIdx]

	var head strings.Builder
	head.WriteString(backHint())
	head.WriteString("\n\n")
	head.WriteString(subtitleStyle.Render(fmt.Sprintf("%s · %d memorias en este grupo", typeLabel(string(group.Type)), len(group.Memories))))
	head.WriteString("\n\n")

	var foot strings.Builder
	if m.dupErr != "" {
		foot.WriteString(errorStyle.Render(console.Glyph(console.StateFail) + " " + m.dupErr))
		foot.WriteString("\n")
	}
	foot.WriteString(renderFooter("  ↑↓ elegir memoria  ·  enter marcar canónica  ·  space conservar/borrar  ·  c confirmar borrado  ·  esc volver"))

	var bodyLines []string
	cursorLine := 0
	for i, mem := range group.Memories {
		var tag string
		switch {
		case i == m.dupKeepIdx:
			tag = lipgloss.NewStyle().Foreground(green).Bold(true).Render("[CANÓNICA]")
		case m.dupExclude[mem.ID]:
			tag = lipgloss.NewStyle().Foreground(yellow).Render("[conservar]")
		default:
			tag = lipgloss.NewStyle().Foreground(red).Render("[se borra]")
		}

		header := fmt.Sprintf("#%d — %s", mem.ID, mem.CreatedAt)
		body := lipgloss.JoinVertical(lipgloss.Top,
			lipgloss.NewStyle().Bold(true).Foreground(highlight).Render(mem.Title),
			lipgloss.NewStyle().Foreground(faint).Render(header),
			"",
			truncate(mem.Content, 300),
		)

		border := detailBorder
		if i == m.dupMemberCursor {
			border = border.BorderForeground(highlight)
		} else {
			border = border.BorderForeground(faint)
		}

		block := strings.Split(tag+"\n"+border.Render(body), "\n")
		if i == m.dupMemberCursor {
			cursorLine = len(bodyLines) + len(block)/2
		}
		bodyLines = append(bodyLines, block...)
		bodyLines = append(bodyLines, "")
	}

	return appStyle.Render(head.String() + windowLines(bodyLines, cursorLine, m.bodyBudget(head.String(), foot.String())) + foot.String())
}

func (m model) optimizeConfirmView() string {
	group := m.dupGroups[m.dupGroupIdx]
	var b strings.Builder

	b.WriteString(titleStyle.Render("Confirmar optimización"))
	b.WriteString("\n")
	b.WriteString(dangerStyle.Render(
		fmt.Sprintf("Se eliminarán %d memoria(s) de este grupo; se conserva #%d.",
			m.deletionCandidates(group), group.Memories[m.dupKeepIdx].ID),
	))
	b.WriteString("\n\n")
	b.WriteString(formLabel.Render(`Escribe "si" para confirmar:`))
	b.WriteString("\n")
	b.WriteString(m.dupConfirm.View())
	b.WriteString("\n\n")

	if m.dupErr != "" {
		b.WriteString(errorStyle.Render(console.Glyph(console.StateFail) + " " + m.dupErr))
		b.WriteString("\n")
	}

	b.WriteString(renderFooter("  enter confirmar  ·  esc cancelar"))
	return appStyle.Render(b.String())
}
