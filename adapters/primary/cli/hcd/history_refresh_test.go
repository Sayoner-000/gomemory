package hcd

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"mem/application/usecases"
)

// HCD-082: mem hcd history pone al día las fichas antes de leer, sin retirar
// memorias de pasos y sin bloquear la lectura si el refresco falla.

type refrescoQueFalla struct{}

func (refrescoQueFalla) Refresh(context.Context) (usecases.HistoryIndexReport, error) {
	return usecases.HistoryIndexReport{}, errors.New("inyectado")
}

func TestHistory_SeRefrescaAlConsultar(t *testing.T) {
	deps := newHistoryDeps(t)
	deps.HistoryQuery.Refresher = deps.HistoryIndex

	// Sin mem hcd index --apply previo.
	code, r := call(t, deps, "history")
	if items := historyItems(t, r); code != 0 || len(items) != 2 {
		t.Fatalf("history sin indexar = %d %+v, se esperaban 2 fichas", code, items)
	}
	// La memoria de paso sigue ahí: la vista previa aún la retiraría.
	if _, r := call(t, deps, "index"); r.Data["deleted"] != float64(1) || r.Data["created"] != float64(0) {
		t.Fatalf("tras history: %+v; la memoria de paso debía seguir y las fichas existir", r.Data)
	}

	fallido := newHistoryDeps(t)
	fallido.HistoryQuery.Refresher = refrescoQueFalla{}
	if code, r := call(t, fallido, "history"); code != 0 || !r.OK {
		t.Fatalf("un refresco fallido no debe impedir leer: %d %+v", code, r)
	}
}

// El mensaje de historial vacío no pide indexar a mano.
func TestHistory_VacioNoPideIndexar(t *testing.T) {
	deps := newHistoryDeps(t)
	var out, errOut bytes.Buffer
	if code := run(deps, []string{"history", "--file", "no-existe.go"}, &out, &errOut); code != 0 {
		t.Fatalf("history = %d %q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Sin fichas") || strings.Contains(out.String(), "index") {
		t.Fatalf("mensaje vacío = %q", out.String())
	}
}
