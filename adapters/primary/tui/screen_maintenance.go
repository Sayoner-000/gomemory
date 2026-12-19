package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/dustin/go-humanize"

	"mem/adapters/primary/console"
	"mem/application/ports"
	"mem/application/usecases"
	"mem/domain"
)

const gcDefaultOlderThanDays = 90

var maintenanceOptions = []string{
	"Purgar",
	"Compactar",
	"Garbage Collection",
	"Consolidar (topic_key + actividad duplicada)",
	"Optimizar (grafos, relaciones e índices)",
}

func (m model) updateMaintenance(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.screen = screenList
		m.maintErr = ""

	case "j", "down":
		if m.maintCursor < len(maintenanceOptions)-1 {
			m.maintCursor++
		}

	case "k", "up":
		if m.maintCursor > 0 {
			m.maintCursor--
		}

	case "enter":
		switch m.maintCursor {
		case 0: // Purgar
			m.maintAction = "purge"
			m.maintConfirm.SetValue("")
			m.maintConfirm.Focus()
			m.maintErr = ""
			m.screen = screenMaintenanceConfirm

		case 1: // Compactar — no destructivo, se ejecuta directo (FR-006)
			before, after, err := m.maintenanceRepo.Compact()
			if err != nil && !errors.Is(err, domain.ErrLimpiezaPendiente) {
				m.statusMsg = fmt.Sprintf("Error al compactar: %v", err)
			} else {
				m.statusMsg = fmt.Sprintf("Compactado: %s → %s", humanize.Bytes(uint64(before)), humanize.Bytes(uint64(after)))
				if err != nil {
					m.statusMsg = fmt.Sprintf("Sin compactar del todo, con aviso: %v", err)
				}
				m.stats, _ = m.maintenanceRepo.Stats(m.project)
			}
			m.statusTimer = 30

		case 2: // Garbage Collection
			m.maintAction = "gc"
			m.maintConfirm.SetValue("")
			m.maintConfirm.Focus()
			m.maintErr = ""
			m.screen = screenMaintenanceConfirm

		case 3: // Consolidar (feature 020, fase B)
			preview, err := usecases.ConsolidateMemories(m.memRepo, m.project, false)
			if err != nil {
				m.statusMsg = fmt.Sprintf("Error al previsualizar consolidación: %v", err)
				m.statusTimer = 30
				return m, nil
			}
			if len(preview.Groups) == 0 {
				m.statusMsg = "No hay memorias consolidables (ningún grupo por topic_key ni por actividad duplicada)"
				m.statusTimer = 30
				return m, nil
			}
			m.consolidationPreview = preview
			m.maintAction = "consolidate"
			m.maintConfirm.SetValue("")
			m.maintConfirm.Focus()
			m.maintErr = ""
			m.screen = screenMaintenanceConfirm

		case 4: // Optimizar (grafos, relaciones e índices)
			m.maintAction = "optimize"
			m.maintConfirm.SetValue("")
			m.maintConfirm.Focus()
			m.maintErr = ""
			m.screen = screenMaintenanceConfirm
		}
	}
	return m, nil
}

func (m model) updateMaintenanceConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenMaintenance
		m.maintErr = ""
		return m, nil

	case "ctrl+c":
		return m, tea.Quit

	case "enter":
		typed := strings.TrimSpace(m.maintConfirm.Value())
		if typed != m.project {
			m.maintErr = "El nombre no coincide. No se eliminó nada."
			return m, nil
		}

		if m.maintAction == "consolidate" {
			report, err := usecases.ConsolidateMemories(m.memRepo, m.project, true)
			m.statusMsg = conResultadoDeLimpieza(fmt.Sprintf("Consolidación: %d grupo(s), %d fila(s) fundida(s)", len(report.Groups), report.DeletedCount), err)
			m.memories, _ = m.memRepo.List(m.project, 200)
			m.applyFilter()
			m.stats, _ = m.maintenanceRepo.Stats(m.project)
			m.statusTimer = 30
			m.maintErr = ""
			m.screen = screenMaintenance
			return m, nil
		}

		if m.maintAction == "optimize" {
			uc := usecases.NewOptimizeGraph(m.maintenanceRepo, m.externalProviders())
			out, err := uc.Execute(context.Background(), usecases.OptimizeGraphInput{
				Project: m.project,
				DryRun:  false,
				Target:  "all",
			})
			if err != nil {
				m.statusMsg = fmt.Sprintf("Error al optimizar: %v", err)
			} else {
				total := out.StorageReport.TotalCleaned()
				for _, ext := range out.ExternalReports {
					total += int64(ext.SnapshotsCleaned)
				}
				if total == 0 {
					m.statusMsg = "Almacén y grafos ya estaban optimizados (0 huérfanos)"
				} else {
					m.statusMsg = fmt.Sprintf("Optimización: %d elemento(s) saneado(s)", total)
				}
				if m.maintenanceRepo != nil {
					m.stats, _ = m.maintenanceRepo.Stats(m.project)
				}
			}
			m.statusTimer = 30
			m.maintErr = ""
			m.screen = screenMaintenance
			return m, nil
		}

		filter := ports.PurgeFilter{Project: m.project}
		actionLabel := "Purga"
		if m.maintAction == "gc" {
			filter.OlderThanDays = gcDefaultOlderThanDays
			actionLabel = "Garbage collection"
		}

		deleted, err := m.maintenanceRepo.Purge(filter)
		if err != nil && deleted == 0 {
			m.statusMsg = fmt.Sprintf("Error: %v", err)
		} else {
			m.statusMsg = conResultadoDeLimpieza(fmt.Sprintf("%s: %d memoria(s) eliminada(s)", actionLabel, deleted), err)
			m.memories, _ = m.memRepo.List(m.project, 200)
			m.applyFilter()
			m.stats, _ = m.maintenanceRepo.Stats(m.project)
		}
		m.statusTimer = 30
		m.maintErr = ""
		m.screen = screenMaintenance
		return m, nil
	}

	var cmd tea.Cmd
	m.maintConfirm, cmd = m.maintConfirm.Update(msg)
	return m, cmd
}

func conResultadoDeLimpieza(exito string, err error) string {
	switch {
	case err == nil:
		return exito
	case errors.Is(err, domain.ErrLimpiezaPendiente):
		return fmt.Sprintf("%s, con aviso: %v", exito, err)
	}
	return fmt.Sprintf("Error: %v", err)
}

func (m model) maintenanceView() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Mantenimiento de memoria"))
	b.WriteString("\n")
	b.WriteString(subtitleStyle.Render(fmt.Sprintf(
		"%s · %d/%d memorias (proyecto/total) · %s en disco",
		m.project, m.stats.ProjectMemoryCount, m.stats.TotalMemoryCount, humanize.Bytes(uint64(m.stats.FileSizeBytes)),
	)))
	b.WriteString("\n\n")

	for i, label := range maintenanceOptions {
		if i == m.maintCursor {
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
	b.WriteString(renderFooter("  ↑↓ navegar  ·  enter seleccionar  ·  esc volver"))
	return appStyle.Render(b.String())
}

func (m model) maintenanceConfirmView() string {
	var b strings.Builder

	actionLabel := "Purgar"
	switch m.maintAction {
	case "gc":
		actionLabel = "Garbage Collection"
	case "consolidate":
		actionLabel = "Consolidar"
	case "optimize":
		actionLabel = "Optimizar grafos e índices"
	}

	b.WriteString(titleStyle.Render(actionLabel))
	b.WriteString("\n")
	switch m.maintAction {
	case "consolidate":
		b.WriteString(dangerStyle.Render(fmt.Sprintf(
			"Esto fundirá %d grupo(s) en su fila más reciente y eliminará %d fila(s) redundante(s) del proyecto %q. Ningún contenido se pierde: se fusiona antes de eliminar.",
			len(m.consolidationPreview.Groups), m.consolidationPreview.DeletedCount, m.project,
		)))
	case "optimize":
		b.WriteString(dangerStyle.Render(fmt.Sprintf(
			"Esto saneará relaciones huérfanas, duplicados, nodos/aristas huérfanas y optimizará los índices del proyecto %q.",
			m.project,
		)))
	default:
		b.WriteString(dangerStyle.Render(
			fmt.Sprintf("Esto eliminará memorias del proyecto %q permanentemente.", m.project),
		))
	}
	b.WriteString("\n\n")
	b.WriteString(formLabel.Render("Escribe el nombre del proyecto para confirmar:"))
	b.WriteString("\n")
	b.WriteString(m.maintConfirm.View())
	b.WriteString("\n\n")

	if m.maintErr != "" {
		b.WriteString(errorStyle.Render(console.Glyph(console.StateFail) + " " + m.maintErr))
		b.WriteString("\n")
	}

	b.WriteString(renderFooter("  enter confirmar  ·  esc cancelar"))
	return appStyle.Render(b.String())
}
