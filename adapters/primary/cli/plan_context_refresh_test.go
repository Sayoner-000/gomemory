package cli

import (
	"context"
	"errors"
	"testing"

	"mem/application/usecases"
)

// HCD-082: get_plan_context y mem plan-context ponen al día el historial antes
// de armar el documento; un fallo del refresco no interrumpe el modo plan.

type refrescoEspia struct {
	llamadas int
	err      error
}

func (r *refrescoEspia) Refresh(context.Context) (usecases.HistoryIndexReport, error) {
	r.llamadas++
	return usecases.HistoryIndexReport{}, r.err
}

func TestPlanContext_RefrescaElHistorial(t *testing.T) {
	SetPlanMethod("# Método\n\ncontenido del método")
	defer SetPlanMethod("")
	for _, falla := range []bool{false, true} {
		espia := &refrescoEspia{}
		if falla {
			espia.err = errors.New("inyectado")
		}
		deps := &Deps{
			Root:           t.TempDir(),
			SettingsRepo:   fakeSettingsRepo{},
			ContextBuilder: planCtxStub{out: "# Memoria del Proyecto\n\nhistorial"},
			HistoryQuery:   &usecases.HistoryQuery{Refresher: espia},
		}
		doc, err := buildPlanContextDocFull(deps, false)
		if err != nil || doc == "" {
			t.Fatalf("falla=%v: documento %q, error %v", falla, doc, err)
		}
		if espia.llamadas != 1 {
			t.Errorf("falla=%v: el historial se refrescó %d veces, se esperaba 1", falla, espia.llamadas)
		}
	}
}
