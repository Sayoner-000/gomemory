package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"mem/adapters/primary/console"
	"mem/domain"
)

func (m model) updateSave(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenList
		m.saved = false
		m.saveErr = ""
		return m, nil

	case "ctrl+c":
		return m, tea.Quit

	case "tab", "shift+tab", "up", "down":
		if msg.String() == "tab" || msg.String() == "down" {
			m.saveFocus = (m.saveFocus + 1) % 4
		} else {
			m.saveFocus = (m.saveFocus - 1 + 4) % 4
		}
		m.updateFocus()
		return m, nil

	case "enter":
		return m.saveAndReturn()
	}

	cmds := make([]tea.Cmd, 0, 4)
	var cmd tea.Cmd

	m.saveTitle, cmd = m.saveTitle.Update(msg)
	cmds = append(cmds, cmd)
	m.saveType, cmd = m.saveType.Update(msg)
	cmds = append(cmds, cmd)
	m.saveContent, cmd = m.saveContent.Update(msg)
	cmds = append(cmds, cmd)
	m.saveFilepath, cmd = m.saveFilepath.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *model) updateFocus() {
	m.saveTitle.Blur()
	m.saveType.Blur()
	m.saveContent.Blur()
	m.saveFilepath.Blur()

	switch m.saveFocus {
	case 0:
		m.saveTitle.Focus()
	case 1:
		m.saveType.Focus()
	case 2:
		m.saveContent.Focus()
	case 3:
		m.saveFilepath.Focus()
	}
}

func (m model) saveAndReturn() (tea.Model, tea.Cmd) {
	content := strings.TrimSpace(m.saveContent.Value())
	if content == "" {
		m.saveErr = "El contenido es obligatorio"
		return m, nil
	}

	mtype := domain.ValidMemoryType(strings.TrimSpace(m.saveType.Value()))
	mem := domain.Memory{
		Project:  m.project,
		Type:     mtype,
		Title:    strings.TrimSpace(m.saveTitle.Value()),
		Content:  content,
		Filepath: strings.TrimSpace(m.saveFilepath.Value()),
	}

	_, err := m.memRepo.Insert(&mem)
	if err != nil {
		m.saveErr = fmt.Sprintf("Error al guardar: %v", err)
		return m, nil
	}

	m.saveErr = ""
	m.saved = true
	m.screen = screenList
	m.memories, _ = m.memRepo.List(m.project, 200)
	m.applyFilter()
	m.saveTitle.SetValue("")
	m.saveType.SetValue("learning")
	m.saveContent.SetValue("")
	m.saveFilepath.SetValue("")
	m.saveFocus = 2
	m.updateFocus()
	return m, nil
}

func (m model) saveView() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Guardar aprendizaje"))
	b.WriteString("\n")

	b.WriteString(formStyle.Render(
		lipgloss.JoinVertical(lipgloss.Top,
			m.renderField("Título", &m.saveTitle),
			m.renderField("Tipo", &m.saveType),
			m.renderField("Contenido", &m.saveContent),
			m.renderField("Archivo", &m.saveFilepath),
		),
	))
	b.WriteString("\n")

	if m.saveErr != "" {
		b.WriteString(errorStyle.Render(console.Glyph(console.StateFail) + " " + m.saveErr))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(lipgloss.NewStyle().Foreground(faint).Render("  tab · siguiente campo    enter · guardar    esc · cancelar"))

	return appStyle.Render(b.String())
}

func (m model) renderField(label string, input *textinput.Model) string {
	style := formInput
	if m.saveFocus == 2 {
		style = formInput.MarginBottom(0)
	}
	return style.Render(
		lipgloss.JoinHorizontal(lipgloss.Top,
			formLabel.Render(label+":"),
			input.View(),
		),
	)
}
