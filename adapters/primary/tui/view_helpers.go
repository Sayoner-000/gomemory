package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Separador de metadatos interno: no ocupa columnas y se elimina en fitTerminalView.
const footerBoundary = "\x00"

func renderFooter(text string) string {
	return footerBoundary + helpStyle.Render(text)
}

func backHint() string {
	return footerBoundary + backHintStyle.Render("  ← esc para volver  ·  ↑/↓ scroll  ·  ctrl+y copiar")
}

func (m model) statusLine() string {
	if m.statusTimer <= 0 {
		return ""
	}
	return statusLineStyle.Render("  " + m.statusMsg)
}

// Acota las pantallas secundarias y conserva su pie de acciones. Los menús
// siguen la fila seleccionada; pgup/pgdown permiten leer pantallas largas.
func (m model) fitTerminalView(content string) string {
	bodyText, footerText, hasFooter := content, "", false
	if boundary := strings.LastIndex(content, footerBoundary); boundary >= 0 {
		bodyText, footerText, hasFooter = content[:boundary], content[boundary+len(footerBoundary):], true
	}
	bodyText = strings.ReplaceAll(bodyText, footerBoundary, "")
	wrap := func(text string) []string {
		return strings.Split(ansi.Hardwrap(ansi.Wrap(text, max(1, m.width), ""), max(1, m.width), false), "\n")
	}
	lines := wrap(bodyText + footerText)
	if len(lines) <= m.height {
		return strings.Join(lines, "\n")
	}
	footerStart := len(lines)
	if hasFooter {
		bodyLines := wrap(bodyText)
		footerStart = max(0, len(bodyLines)-1)
	}
	footer := lines[footerStart:]
	if len(footer) > m.height/2 {
		footer = footer[len(footer)-m.height/2:]
	}
	body := lines[:footerStart]
	budget := max(1, m.height-len(footer)-1)
	offset := min(m.viewScroll, max(0, len(body)-budget))
	if m.viewScroll == 0 {
		anchor := "▸"
		if m.screen == screenSave {
			labels := []string{"Título:", "Tipo:", "Contenido:", "Archivo:"}
			anchor = labels[min(max(0, m.saveFocus), len(labels)-1)]
		}
		for i, line := range body {
			if strings.Contains(ansi.Strip(line), anchor) {
				offset = max(0, min(i-budget/2, len(body)-budget))
				break
			}
		}
	}
	end := min(len(body), offset+budget)
	visible := append([]string{}, body[offset:end]...)
	visible = append(visible, truncate(fmt.Sprintf("  %d–%d/%d · pg↑/pg↓ desplazar", offset+1, end, len(body)), m.width))
	visible = append(visible, footer...)
	return strings.Join(visible, "\n")
}

func (m model) bodyBudget(head, foot string) int {
	if !m.ready || m.height <= 0 {
		return 0
	}
	const appStyleVerticalPadding = 2
	used := appStyleVerticalPadding + strings.Count(head, "\n") + strings.Count(foot, "\n") + 3
	budget := m.height - used
	if budget < 3 {
		return 0
	}
	return budget
}

func windowLines(lines []string, cursorLine, budget int) string {
	if budget <= 0 {
		return ""
	}
	if len(lines) <= budget {
		return strings.Join(lines, "\n")
	}
	if budget < 3 {
		start := max(0, min(cursorLine, len(lines)-budget))
		return strings.Join(lines[start:start+budget], "\n")
	}

	inner := budget - 2
	if inner < 1 {
		inner = 1
	}
	if cursorLine < 0 {
		cursorLine = 0
	}

	offset := cursorLine - inner/2
	maxOffset := len(lines) - inner
	if offset > maxOffset {
		offset = maxOffset
	}
	if offset < 0 {
		offset = 0
	}
	end := offset + inner
	if end > len(lines) {
		end = len(lines)
	}

	var b strings.Builder
	if offset > 0 {
		b.WriteString(lipgloss.NewStyle().Foreground(faint).Render(fmt.Sprintf("  ↑ %d más arriba", offset)))
		b.WriteString("\n")
	}
	b.WriteString(strings.Join(lines[offset:end], "\n"))
	if hidden := len(lines) - end; hidden > 0 {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(lipgloss.NewStyle().Foreground(faint).Render(fmt.Sprintf("  ↓ %d más abajo", hidden)))
	}
	return b.String()
}

func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	return ansi.Truncate(s, n, strings.Repeat(".", min(n, 3)))
}

func themeLabel(name string) string {
	switch name {
	case "light":
		return "goMemory claro"
	case "matrix":
		return "Matrix"
	case "dark":
		return "goMemory oscuro"
	default:
		return "Automático"
	}
}
