package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"mem/adapters/primary/console"
	"mem/application/usecases"
	"mem/domain"
)

// editSettingField identifica cuál de los tres ajustes de huella de contexto
// está editando screenEditSetting (feature 016).
type editSettingField int

const (
	editFieldBudget editSettingField = iota
	editFieldCompactThreshold
	editFieldDedupDays
)

func (m model) exportMemories() (string, int, int, error) {
	bundle, err := usecases.ExportProject(m.memRepo, m.relRepo, m.project)
	if err != nil {
		return "", 0, 0, err
	}
	path := filepath.Join(m.root, fmt.Sprintf("gomemory-export-%s-%s.json", m.project, time.Now().Format("20060102")))
	f, err := os.Create(path)
	if err != nil {
		return "", 0, 0, err
	}
	if err := usecases.EncodeBundle(f, bundle); err != nil {
		if closeErr := f.Close(); closeErr != nil {
			return "", 0, 0, fmt.Errorf("exportar memorias: escribir bundle: %w; cerrar archivo: %v", err, closeErr)
		}
		return "", 0, 0, err
	}
	if err := f.Close(); err != nil {
		return "", 0, 0, err
	}
	return path, len(bundle.Memories), len(bundle.Relations), nil
}

func editSettingLabel(f editSettingField) string {
	switch f {
	case editFieldBudget:
		return "Presupuesto get_context"
	case editFieldCompactThreshold:
		return "Umbral recordatorio compactación"
	case editFieldDedupDays:
		return "Ventana dedup por identidad"
	default:
		return ""
	}
}

func (m model) updateEditSetting(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenConfig
		m.editSettingErr = ""
		return m, nil

	case "ctrl+c":
		return m, tea.Quit

	case "enter":
		raw := strings.TrimSpace(m.editSettingInput.Value())
		val, err := strconv.Atoi(raw)
		if err != nil {
			m.editSettingErr = "Debe ser un número entero"
			return m, nil
		}
		s := m.settingsRepo.Read(m.root)
		switch m.editSettingField {
		case editFieldBudget:
			s.Budget = val
		case editFieldCompactThreshold:
			s.CompactThreshold = val
		case editFieldDedupDays:
			s.DedupWindowDays = val
		}
		if err := m.settingsRepo.Write(m.root, s); err != nil {
			m.editSettingErr = "No se pudo guardar: " + err.Error()
			return m, nil
		}
		m.statusMsg = fmt.Sprintf("%s actualizado: %d", editSettingLabel(m.editSettingField), val)
		m.statusTimer = 40
		m.editSettingErr = ""
		m.screen = screenConfig
		return m, nil
	}

	var cmd tea.Cmd
	m.editSettingInput, cmd = m.editSettingInput.Update(msg)
	return m, cmd
}

func (m model) updateImport(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenConfig
		m.importErr = ""
		return m, nil

	case "ctrl+c":
		return m, tea.Quit

	case "enter":
		path := strings.TrimSpace(m.importPath.Value())
		if path == "" {
			m.importErr = "Indica una ruta de archivo"
			return m, nil
		}
		rep, err := m.importMemories(path)
		if err != nil {
			m.importErr = err.Error()
			return m, nil
		}
		m.memories, _ = m.memRepo.List(m.project, 200)
		m.applyFilter()
		m.statusMsg = fmt.Sprintf("Import: %d memorias nuevas (%d omitidas), %d relaciones nuevas (%d omitidas)",
			rep.MemoriesImported, rep.MemoriesSkipped, rep.RelationsImported, rep.RelationsSkipped)
		m.statusTimer = 80
		m.importErr = ""
		m.screen = screenConfig
		return m, nil
	}

	var cmd tea.Cmd
	m.importPath, cmd = m.importPath.Update(msg)
	return m, cmd
}

func (m model) importMemories(path string) (domain.ImportReport, error) {
	f, err := os.Open(path)
	if err != nil {
		return domain.ImportReport{}, err
	}
	defer func() { _ = f.Close() }()
	bundle, err := usecases.DecodeBundle(f)
	if err != nil {
		return domain.ImportReport{}, err
	}
	return usecases.ImportBundle(m.memRepo, m.relRepo, m.project, bundle)
}

func (m model) importView() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Importar memorias"))
	b.WriteString("\n")
	b.WriteString(subtitleStyle.Render("Append con dedup por contenido · preserva timestamps · remapea al proyecto"))
	b.WriteString("\n\n")
	b.WriteString(formLabel.Render("Ruta del archivo .json a importar:"))
	b.WriteString("\n")
	b.WriteString(m.importPath.View())
	b.WriteString("\n\n")

	if m.importErr != "" {
		b.WriteString(errorStyle.Render(console.Glyph(console.StateFail) + " " + m.importErr))
		b.WriteString("\n")
	}

	b.WriteString(renderFooter("  enter importar  ·  esc volver"))
	return appStyle.Render(b.String())
}

func (m model) editSettingView() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Editar: " + editSettingLabel(m.editSettingField)))
	b.WriteString("\n")
	b.WriteString(subtitleStyle.Render("Entero: positivo, 0 (valor por defecto) o negativo (desactiva el límite)"))
	b.WriteString("\n\n")
	b.WriteString(formLabel.Render("Nuevo valor:"))
	b.WriteString("\n")
	b.WriteString(m.editSettingInput.View())
	b.WriteString("\n\n")

	if m.editSettingErr != "" {
		b.WriteString(errorStyle.Render(console.Glyph(console.StateFail) + " " + m.editSettingErr))
		b.WriteString("\n")
	}

	b.WriteString(renderFooter("  enter guardar  ·  esc cancelar"))
	return appStyle.Render(b.String())
}
