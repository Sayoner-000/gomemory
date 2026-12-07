package cli

import (
	"context"
	"fmt"

	"mem/adapters/primary/console"
	"mem/domain"
)

// doctorSearchIndexJSON es la clave "search_index" de `mem doctor --json`: las
// memorias del proyecto sin fila en el índice de búsqueda o con la fila
// desfasada (HCD-087). Esas memorias no aparecen en mem search, así que una
// cuenta mayor que cero es un problema (Q2).
type doctorSearchIndexJSON struct {
	Divergent int64  `json:"divergent"`
	Error     string `json:"error,omitempty"`
}

const searchIndexFixCommand = "reparar el índice de búsqueda de memorias (como mem optimize)"

// withSearchIndex añade al diagnóstico el estado del índice de búsqueda. Solo
// cuenta: no escribe nada (HCD-086).
func withSearchIndex(st doctorState, deps *Deps) doctorState {
	if deps == nil || deps.MaintenanceRepo == nil {
		return st
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*domain.StoreTimeout)
	defer cancel()
	n, err := deps.MaintenanceRepo.ReconcileSearchIndex(ctx, deps.Project, true)
	s := &doctorSearchIndexJSON{Divergent: n}
	if err != nil {
		s.Error = domain.StripTerminalControls(err.Error())
	}
	st.searchIndex = s
	if err != nil || n > 0 {
		st.problems++
	}
	return st
}

// searchIndexFixStep es la acción de --fix que repara el índice en proceso.
func searchIndexFixStep(st doctorState) (fixStep, bool) {
	if st.searchIndex == nil || st.searchIndex.Error != "" || st.searchIndex.Divergent == 0 || st.deps == nil || st.deps.MaintenanceRepo == nil {
		return fixStep{}, false
	}
	deps := st.deps
	return fixStep{
		accion: domain.FixAction{
			Comando: searchIndexFixCommand,
			Ambito:  domain.ScopeProject,
			Motivos: []string{fmt.Sprintf("%d memoria(s) fuera del índice de búsqueda o desfasadas: mem search no las encuentra", st.searchIndex.Divergent)},
		},
		run: func(ctx context.Context) error {
			_, err := deps.MaintenanceRepo.ReconcileSearchIndex(ctx, deps.Project, false)
			return err
		},
	}, true
}

func printDoctorSearchIndex(s *doctorSearchIndexJSON) {
	if s == nil {
		return
	}
	switch {
	case s.Error != "":
		humanf("\n%s índice de búsqueda de memorias: no se pudo comprobar (%s)\n", console.Mark(console.StateWarn), s.Error)
	case s.Divergent > 0:
		humanf("\n%s índice de búsqueda de memorias: %d memoria(s) que mem search no encuentra o encuentra por un texto antiguo; repáralo con mem optimize o mem doctor --fix\n", console.Mark(console.StateFail), s.Divergent)
	default:
		humanf("\n%s índice de búsqueda de memorias: al día\n", console.Mark(console.StateDone))
	}
}
