package usecases

import (
	"context"
	"fmt"
	"strings"

	"mem/domain"
)

type HCDVerifyInput struct {
	ID         string
	Tasks      []string
	Stale      bool
	Command    string
	Manual     string
	ExpectFail bool
}

// verifiable son los pasos en los que ya hay tareas autorizadas que comprobar.
var verifiable = map[domain.Stage]bool{domain.StageImplement: true, domain.StageVerify: true, domain.StageClose: true}

// Verify ejecuta la comprobación y registra la evidencia con la revisión de
// trabajo y la huella del código evaluado (FR-013). Reescribe el bloque
// Evidencia y marca las tareas que pasaron.
func (h *HCD) Verify(ctx context.Context, in HCDVerifyInput) (HCDView, domain.Evidence, error) {
	view, err := h.mutable(ctx, in.ID)
	if err != nil {
		return HCDView{}, domain.Evidence{}, err
	}
	if !verifiable[view.Stage] {
		return view, domain.Evidence{}, fmt.Errorf("%w: la unidad está en %s: %s", domain.ErrNotAllowed, view.Stage, view.Next.Why)
	}
	known := map[string]bool{}
	for _, t := range view.Tasks {
		known[t.ID] = true
	}
	if in.Stale {
		if len(in.Tasks) > 0 {
			return view, domain.Evidence{}, fmt.Errorf("%w: usa --task o --stale, no ambos", domain.ErrValidation)
		}
		if in.ExpectFail {
			return view, domain.Evidence{}, fmt.Errorf("%w: --stale solo aplica a revalidación en verde, no a --expect-fail", domain.ErrValidation)
		}
		in.Tasks = view.State.Stale()
		if len(in.Tasks) == 0 {
			return view, domain.Evidence{}, fmt.Errorf("%w: no hay tareas caducadas que revalidar", domain.ErrValidation)
		}
		if strings.TrimSpace(in.Command) == "" && strings.TrimSpace(in.Manual) == "" {
			return h.verifyStaleEach(ctx, in, view)
		}
	}
	if len(in.Tasks) == 0 {
		return view, domain.Evidence{}, fmt.Errorf("%w: indica la tarea con --task o usa --stale", domain.ErrValidation)
	}
	for _, id := range in.Tasks {
		if !known[id] {
			return view, domain.Evidence{}, fmt.Errorf("%w: la tarea %s no existe", domain.ErrValidation, id)
		}
	}
	command, manual := strings.TrimSpace(in.Command), domain.ProtectHCDField(in.Manual)
	if (command == "") == (manual == "") {
		return view, domain.Evidence{}, fmt.Errorf("%w: usa un comando o --manual, no ambos", domain.ErrValidation)
	}
	if in.ExpectFail && command == "" {
		return view, domain.Evidence{}, fmt.Errorf("%w: el rojo solo se observa ejecutando un comando", domain.ErrValidation)
	}
	ev := domain.Evidence{ID: h.newID(), UnitID: view.Unit.ID, Tasks: in.Tasks, ExpectFail: in.ExpectFail, Revision: view.WorkRevision, Fingerprint: view.State.Fingerprint, CreatedAt: h.clock.Now()}
	if command != "" {
		ev.Kind, ev.Command = domain.EvidenceCommand, domain.ProtectText(command)
		exit, excerpt, err := h.ws.Run(ctx, command)
		if err != nil {
			return view, domain.Evidence{}, err
		}
		ev.ExitCode, ev.Excerpt = exit, domain.ProtectText(excerpt)
	} else {
		ev.Kind, ev.Excerpt = domain.EvidenceManual, manual
	}
	if err = h.store.AddEvidence(ctx, ev); err != nil {
		return view, domain.Evidence{}, err
	}
	data, err := h.ws.ReadDoc(view.Unit.DocPath)
	if err != nil {
		return view, ev, err
	}
	if ev.Passed() {
		data = domain.MarkTasksDone(data, ev.Tasks)
	}
	all := append(append([]domain.Evidence{}, view.State.Evidence...), ev)
	data = domain.ReplaceSection(data, domain.SectionEvidence, renderEvidence(all, view.WorkRevision, view.State.Fingerprint), domain.SectionNext)
	if err = h.ws.WriteDoc(view.Unit.DocPath, data); err != nil {
		return view, ev, err
	}
	next, err := h.Show(ctx, view.Unit.ID)
	return next, ev, err
}

// verifyStaleEach reejecuta, para cada tarea caducada, el último comando con
// el que pasó (HCD-064). Las tareas que comparten comando se agrupan en una
// sola evidencia. Las que solo pasaron con evidencia manual quedan caducadas:
// hay que volver a observarlas con --manual. Devuelve la última evidencia.
func (h *HCD) verifyStaleEach(ctx context.Context, in HCDVerifyInput, view HCDView) (HCDView, domain.Evidence, error) {
	lastGreen := map[string]domain.Evidence{}
	for _, e := range view.State.Evidence {
		if e.ExpectFail || !e.Passed() {
			continue
		}
		for _, id := range e.Tasks {
			if prev, ok := lastGreen[id]; !ok || !e.CreatedAt.Before(prev.CreatedAt) {
				lastGreen[id] = e
			}
		}
	}
	var order []string
	groups := map[string][]string{}
	var manual []string
	for _, id := range in.Tasks {
		e, ok := lastGreen[id]
		if !ok || e.Kind != domain.EvidenceCommand || strings.TrimSpace(e.Command) == "" {
			manual = append(manual, id)
			continue
		}
		if _, seen := groups[e.Command]; !seen {
			order = append(order, e.Command)
		}
		groups[e.Command] = append(groups[e.Command], id)
	}
	// HCD-070: fail-closed antes de ejecutar nada. Revalidar solo el grupo con
	// comando y devolver éxito dejaría las tareas manuales caducadas sin aviso.
	if len(manual) > 0 {
		return view, domain.Evidence{}, fmt.Errorf("%w: las tareas caducadas %s solo pasaron con evidencia manual: vuelve a observarlas con --task N --manual", domain.ErrValidation, strings.Join(manual, ", "))
	}
	if len(order) == 0 {
		return view, domain.Evidence{}, fmt.Errorf("%w: no hay tareas caducadas reejecutables", domain.ErrValidation)
	}
	var last domain.Evidence
	for _, command := range order {
		next, ev, err := h.Verify(ctx, HCDVerifyInput{ID: in.ID, Tasks: groups[command], Command: command})
		if err != nil {
			return next, ev, err
		}
		view, last = next, ev
	}
	return view, last, nil
}

func renderEvidence(all []domain.Evidence, revision, fingerprint string) string {
	var b strings.Builder
	b.WriteString("<!-- La escribe `mem hcd verify`. Lo escrito a mano aquí no cuenta. -->\n")
	for _, e := range all {
		result := "verde"
		switch {
		case e.ExpectFail && e.RedObserved():
			result = "rojo observado"
		case e.ExpectFail:
			result = "rojo NO observado (el comando pasó)"
		case e.Kind == domain.EvidenceManual:
			result = "manual"
		case e.Kind == domain.EvidenceRedCorrection:
			result = "rectificación de intento rojo " + e.Command
		case !e.Passed():
			result = "falló"
		}
		vigencia := "vigente"
		if !e.Fresh(revision, fingerprint) {
			vigencia = "caducada"
		}
		// Hora del host con su desfase (HCD-021): en UTC sin zona, un registro
		// de las 19:42 en UTC-5 se leía como las 00:42 del día siguiente.
		fmt.Fprintf(&b, "- %s · tarea %s · %s · %s", e.CreatedAt.Local().Format("2006-01-02 15:04 -07:00"), strings.Join(e.Tasks, ","), result, vigencia)
		if e.Kind == domain.EvidenceCommand {
			fmt.Fprintf(&b, " · `%s` (salida %d)", strings.ReplaceAll(e.Command, "`", "'"), e.ExitCode)
		}
		b.WriteString("\n")
		// Sangrado: ninguna línea de salida puede abrir una sección `## `.
		for _, line := range strings.Split(strings.TrimRight(e.Excerpt, "\n"), "\n") {
			if strings.TrimSpace(line) != "" {
				b.WriteString("      " + line + "\n")
			}
		}
	}
	return b.String()
}
