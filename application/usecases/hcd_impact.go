package usecases

import (
	"context"
	"errors"
	"strings"
	"time"

	"mem/application/ports"
	"mem/domain"
)

const hcdImpactBudget = 4 * time.Second

// HCDImpactInput parametriza `mem hcd impact` (HCD-108).
type HCDImpactInput struct {
	ID            string
	Files         []string
	Symbol        string
	File          string
	Depth         int
	IncludeCycles bool
}

// Impact mide tests afectados, impacto de símbolo y/o ciclos en solo lectura.
// Si no hay unidad activa y no se pasó ID explícito, devuelve igual el reporte
// sin fallar, para permitir usarlo antes de abrir o después de cerrar una unidad.
func (h *HCD) Impact(ctx context.Context, in HCDImpactInput) (HCDView, domain.HCDImpactReport, error) {
	view, err := h.Show(ctx, in.ID)
	if err != nil {
		if in.ID != "" || !errors.Is(err, domain.ErrNotFound) {
			return HCDView{}, domain.HCDImpactReport{}, err
		}
		view = HCDView{}
	}
	rep := h.computeImpact(ctx, in)
	view.Impact = &rep
	return view, rep, nil
}

func (h *HCD) computeImpact(ctx context.Context, in HCDImpactInput) domain.HCDImpactReport {
	rep := domain.HCDImpactReport{
		Source:   domain.CodeImpactSourceNone,
		Coverage: domain.CodeImpactCoverageUnavailable,
	}
	if h.impact == nil {
		rep.Warning = "sin analizador de impacto configurado"
		return rep
	}

	cctx, cancel := context.WithTimeout(ctx, hcdImpactBudget)
	defer cancel()

	files, _, _ := domain.CapImpactList(in.Files, 0)
	symbol := strings.TrimSpace(in.Symbol)
	if len(files) == 0 && symbol == "" && h.ws != nil {
		if reader, ok := h.ws.(ports.HCDChangedFilesReader); ok {
			if changed, err := reader.ChangedFiles(cctx); err == nil {
				files = changed
			}
		}
	}
	rep.ChangedFiles = files

	setMeta := func(src domain.CodeImpactSource, cov domain.CodeImpactCoverage, stale bool, warn string) {
		if rep.Source == domain.CodeImpactSourceNone && src != "" {
			rep.Source = src
		}
		if rep.Coverage == domain.CodeImpactCoverageUnavailable && cov != "" {
			rep.Coverage = cov
		}
		if stale {
			rep.Stale = true
		}
		if rep.Warning == "" && warn != "" {
			rep.Warning = warn
		}
	}

	if len(files) > 0 {
		if aff, err := h.impact.AffectedTests(cctx, files, in.Depth); err == nil {
			setMeta(aff.Source, aff.Coverage, aff.Stale, aff.Warning)
			rep.AffectedTests = aff.AffectedTests
			rep.TotalAffectedTests = aff.TotalAffectedTests
			rep.AffectedTestsTruncated = aff.Truncated
			rep.SuggestedCommands = domain.SuggestTestCommands(aff.AffectedTests)
		}
	}

	if symbol != "" {
		if imp, err := h.impact.SymbolImpact(cctx, symbol, in.File, in.Depth); err == nil {
			setMeta(imp.Source, imp.Coverage, imp.Stale, imp.Warning)
			rep.SymbolImpact = &imp
		}
	}

	if in.IncludeCycles {
		if cyc, err := h.impact.Cycles(cctx); err == nil {
			setMeta(cyc.Source, cyc.Coverage, cyc.Stale, cyc.Warning)
			rep.Cycles = &cyc
		}
	}

	return rep
}
