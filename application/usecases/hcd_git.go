package usecases

import (
	"context"

	"mem/domain"
)

func (h *HCD) effectiveGitFlow() domain.HCDGitFlow {
	return domain.ParseHCDGitFlow(string(h.gitFlow))
}

// HCDGitInfo expone el estado Git del espacio de trabajo como dato pasivo en
// data.git sin emitir instrucciones imperativas (HCD-107).
type HCDGitInfo struct {
	Flow            domain.HCDGitFlow `json:"flow"`
	Repo            bool              `json:"repo"`
	Branch          string            `json:"branch,omitempty"`
	Protected       bool              `json:"protected"`
	Dirty           bool              `json:"dirty"`
	SuggestedBranch string            `json:"suggested_branch,omitempty"`
}

func (h *HCD) attachGitInfo(ctx context.Context, view HCDView) HCDView {
	info := &HCDGitInfo{Flow: h.effectiveGitFlow()}
	if h.ws != nil {
		if g, err := h.ws.GitState(ctx); err == nil {
			info.Repo = g.Repo
			if domain.IsSafeBranchName(g.Branch) {
				info.Branch = g.Branch
			}
			info.Protected = g.Repo && domain.IsProtectedBranch(g.Branch, h.protected)
			info.Dirty = g.Dirty
			if g.Repo && view.Unit.ID != "" {
				info.SuggestedBranch = domain.SuggestedBranch(view.Unit)
			}
		}
	}
	view.Git = info
	return view
}

// startGitAdvice añade una sola vez al iniciar la unidad el aviso de rama
// protegida (o git init sin repo) únicamente en modo opt-in per-unit (HCD-107).
func (h *HCD) startGitAdvice(ctx context.Context, view HCDView) HCDView {
	if h.effectiveGitFlow() != domain.HCDGitFlowPerUnit || view.Unit.State != domain.UnitActive || h.ws == nil {
		return view
	}
	g, err := h.ws.GitState(ctx)
	if err != nil {
		return view
	}
	if !g.Repo {
		for i, w := range view.Warnings {
			if w == domain.HCDNoGitInfo {
				view.Warnings[i] = domain.HCDNoGitWarning
				return view
			}
		}
		view.Warnings = append(view.Warnings, domain.HCDNoGitWarning)
		return view
	}
	if w := domain.BranchWarning(view.Unit, g, h.protected); w != "" {
		view.Warnings = append(view.Warnings, w)
	}
	return view
}

// closeAdvice añade al cierre la nota o sugerencia según la política Git del
// proyecto (HCD-107): off no emite avisos; batch delega el lote a
// gitlab-release sin comandos git; per-unit sugiere commit selectivo y push.
func (h *HCD) closeAdvice(ctx context.Context, view HCDView) HCDView {
	if h.ws == nil || view.Unit.State != domain.UnitClosed {
		return view
	}
	switch h.effectiveGitFlow() {
	case domain.HCDGitFlowOff:
		return view
	case domain.HCDGitFlowBatch:
		view.Warnings = append(view.Warnings, domain.HCDCloseBatchNotice)
		return view
	case domain.HCDGitFlowPerUnit:
		g, err := h.ws.GitState(ctx)
		if err != nil {
			return view
		}
		if a := domain.CloseCommitAdvice(view.Unit, g, h.protected); a != "" {
			view.Warnings = append(view.Warnings, a)
		}
		return view
	default:
		return view
	}
}
