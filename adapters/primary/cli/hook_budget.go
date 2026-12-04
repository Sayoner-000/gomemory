package cli

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"mem/domain"
)

// fitHookSections ajusta una salida de hook al tope del canal
// (domain.FitHookOutput) y registra cada recorte como evento de guarda
// (FR-028), para que una regresión de tamaño se vea en mem doctor y no solo
// cuando el agente ya trabajó con una vista previa truncada.
func fitHookSections(deps *Deps, agent string, sections []domain.HookSection) (string, bool) {
	return fitHookSectionsLimit(deps, agent, sections, domain.HookInlineContextMaxChars)
}

// fitHookSectionsLimit es fitHookSections con un tope propio, nunca mayor que
// el del canal (HCD-076: presupuesto de arranque de Codex).
func fitHookSectionsLimit(deps *Deps, agent string, sections []domain.HookSection, limit int) (string, bool) {
	if limit <= 0 || limit > domain.HookInlineContextMaxChars {
		limit = domain.HookInlineContextMaxChars
	}
	out, trims := domain.FitHookOutput(sections, limit)
	for _, tr := range trims {
		recordGuard(deps, agent, domain.GuardBudgetTrimmed, fmt.Sprintf("%s orig=%d,emit=%d", tr.Name, tr.OrigRunes, tr.EmitRunes))
	}
	return out, len(trims) > 0
}

// hookAgentFlag devuelve el valor de --agent en los argumentos del hook.
func hookAgentFlag(args []string) string {
	for i, a := range args {
		if v, ok := strings.CutPrefix(a, "--agent="); ok {
			return v
		}
		if a == "--agent" && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

// sessionStartLimit es el tope del contexto de arranque: el del canal, salvo en
// el arranque identificado como Codex con codex_context_budget positivo y menor
// (HCD-076, C-05). Sin ajuste o para otros agentes la salida no cambia.
func sessionStartLimit(deps *Deps, root string, args []string) int {
	limit := domain.HookInlineContextMaxChars
	if hookAgentFlag(args) != "codex" || deps == nil || deps.SettingsRepo == nil {
		return limit
	}
	if b := deps.SettingsRepo.Read(root).CodexContextBudget; b > 0 && b < limit {
		return b
	}
	return limit
}

// fitPromptSections cuenta también el sobre JSON y sus escapes: el límite del
// host se aplica a stdout completo, no solo a additionalContext.
func fitPromptSections(deps *Deps, dialect hookDialect, sections []domain.HookSection) string {
	budget := domain.HookInlineContextMaxChars
	for budget > 0 {
		out, trims := domain.FitHookOutput(sections, budget)
		size := utf8.RuneCountInString(renderPromptContext(dialect, out).stdout)
		if size <= domain.HookInlineContextMaxChars {
			for _, tr := range trims {
				recordGuard(deps, agentOfDialect(dialect), domain.GuardBudgetTrimmed,
					fmt.Sprintf("%s orig=%d,emit=%d", tr.Name, tr.OrigRunes, tr.EmitRunes))
			}
			return out
		}
		budget -= size - domain.HookInlineContextMaxChars + 64
	}
	return domain.HookTrimNotice
}
