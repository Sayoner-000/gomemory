package usecases

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"mem/application/ports"
	"mem/domain"
)

type HCDClarifyInput struct {
	ID       string
	Ask      string
	Question string
	Answer   string
}

// Clarify abre una pregunta (Ask) o resuelve una abierta (Question + Answer)
// en el documento. La respuesta se refleja como decisión (FR-010).
func (h *HCD) Clarify(ctx context.Context, in HCDClarifyInput) (HCDView, string, error) {
	view, err := h.mutable(ctx, in.ID)
	if err != nil {
		return HCDView{}, "", err
	}
	data, err := h.ws.ReadDoc(view.Unit.DocPath)
	if err != nil {
		return view, "", err
	}
	ask, answer := domain.ProtectHCDField(in.Ask), domain.ProtectHCDField(in.Answer)
	var qid string
	switch {
	case ask != "" && in.Question == "" && answer == "":
		data, qid = domain.AddClarification(data, view.State.Doc, ask)
	case ask == "" && in.Question != "" && answer != "":
		if err = domain.ValidClarificationAnswer(answer); err != nil {
			return view, "", err
		}
		qid = in.Question
		if data, err = domain.AnswerClarification(data, qid, answer); err != nil {
			return view, "", err
		}
	default:
		return view, "", fmt.Errorf("%w: usa --ask \"pregunta\", o --id Qn con --answer \"respuesta\"", domain.ErrValidation)
	}
	if err = h.ws.WriteDoc(view.Unit.DocPath, data); err != nil {
		return view, "", err
	}
	next, err := h.reshow(ctx, view)
	if answer != "" {
		next, err = h.recorded(next, err)
	}
	return next, qid, err
}

type HCDApproveInput struct {
	ID, Quote, Client string
}

// Approve registra la aprobación de la revisión exacta de la definición
// (FR-011). Solo existe en el carril completo; la Vía rápida aprueba al cierre.
func (h *HCD) Approve(ctx context.Context, in HCDApproveInput) (HCDView, error) {
	view, err := h.mutable(ctx, in.ID)
	if err != nil {
		return HCDView{}, err
	}
	if view.Unit.Lane != domain.LaneFull {
		return view, fmt.Errorf("%w: la Vía rápida no aprueba la definición; se aprueba al cerrar", domain.ErrNotAllowed)
	}
	// También se reaprueba si las normas cambiaron desde la última aprobación,
	// pero nunca con faltantes ni aclaraciones abiertas: se aprobaría una
	// definición incompleta (ACR C-001).
	switch {
	case view.Stage == domain.StageDefine || view.Stage == domain.StageClarify:
		return view, fmt.Errorf("%w: la unidad está en %s: %s", domain.ErrNotAllowed, view.Stage, view.Next.Why)
	case view.Stage != domain.StageApprove && !view.State.NormsChanged():
		return view, fmt.Errorf("%w: la unidad está en %s: %s", domain.ErrNotAllowed, view.Stage, view.Next.Why)
	}
	if !domain.ValidQuote(in.Quote, view.DefinitionRevision) {
		return view, domain.ErrInvalidQuote
	}
	if err = h.approve(ctx, view, domain.ApprovalApprove, view.DefinitionRevision, in.Quote, in.Client); err != nil {
		return view, err
	}
	return h.recorded(h.reshow(ctx, view))
}

type HCDCloseInput struct {
	ID, Quote, Client string
}

// Close aplica el gate de cierre: paso close, ningún hallazgo critical y la
// cita del Implementador sobre la revisión de trabajo actual (FR-018).
func (h *HCD) Close(ctx context.Context, in HCDCloseInput) (HCDView, error) {
	view, err := h.mutable(ctx, in.ID)
	if err != nil {
		return HCDView{}, err
	}
	if view.Stage != domain.StageClose {
		return view, fmt.Errorf("%w: la unidad está en %s: %s", domain.ErrNotAllowed, view.Stage, view.Next.Why)
	}
	if findings := view.State.Analyze(); domain.HasCritical(findings) {
		return view, fmt.Errorf("%w: analyze tiene hallazgos critical: %s", domain.ErrNotAllowed, criticalSummary(findings))
	}
	if !domain.ValidQuote(in.Quote, view.WorkRevision) {
		return view, domain.ErrInvalidQuote
	}
	if err = h.approve(ctx, view, domain.ApprovalClose, view.WorkRevision, in.Quote, in.Client); err != nil {
		return view, err
	}
	view.Unit.State = domain.UnitClosed
	view, err = h.finish(ctx, view, "Cerrada con aprobación sobre la revisión "+view.WorkRevision+".")
	if err != nil {
		return view, err
	}
	return h.closeAdvice(ctx, view), nil
}

func (h *HCD) Cancel(ctx context.Context, in HCDCloseInput) (HCDView, error) {
	view, err := h.mutable(ctx, in.ID)
	if err != nil {
		return HCDView{}, err
	}
	if domain.ProtectHCDField(in.Quote) == "" {
		return view, domain.ErrInvalidQuote
	}
	if err = h.approve(ctx, view, domain.ApprovalCancel, view.WorkRevision, in.Quote, in.Client); err != nil {
		return view, err
	}
	view.Unit.State = domain.UnitCancelled
	return h.finish(ctx, view, "Cancelada: "+domain.ProtectHCDField(in.Quote))
}

// Promote pasa una unidad de la Vía rápida a la ceremonia completa sin
// reiniciar (FR-020): añade Historias y Slices y conserva la evidencia.
func (h *HCD) Promote(ctx context.Context, id string) (HCDView, error) {
	view, err := h.mutable(ctx, id)
	if err != nil {
		return HCDView{}, err
	}
	if view.Unit.Lane == domain.LaneFull {
		return view, fmt.Errorf("%w: la unidad ya está en el carril completo", domain.ErrNotAllowed)
	}
	data, err := h.ws.ReadDoc(view.Unit.DocPath)
	if err != nil {
		return view, err
	}
	if _, ok := view.State.Doc.Sections[domain.SectionStories]; !ok {
		data = domain.ReplaceSection(data, domain.SectionStories, domain.FullSectionsTemplate, domain.SectionClarifications)
	}
	if _, ok := view.State.Doc.Sections[domain.SectionSlices]; !ok {
		data = domain.ReplaceSection(data, domain.SectionSlices, "<!-- ### VS-01. comportamiento entregable\nTareas: 1\nCriterios: C-01 -->", domain.SectionChecklist)
	}
	if err = h.ws.WriteDoc(view.Unit.DocPath, data); err != nil {
		return view, err
	}
	view.Unit.Lane, view.Unit.UpdatedAt = domain.LaneFull, h.clock.Now()
	if err = h.store.Save(ctx, view.Unit); err != nil {
		return view, err
	}
	return h.recorded(h.reshow(ctx, view))
}

type HCDRenameInput struct {
	ID, Title string
}

// Rename cambia el título de una unidad en cualquier estado (HCD-058): título,
// slug, ruta y nombre del documento y su línea `# título`. No cambia el foco,
// el estado, la evidencia ni las aprobaciones (el título no forma parte de
// las revisiones). La ficha del historial y las memorias que citaban la ruta
// vieja quedan apuntando a la nueva.
func (h *HCD) Rename(ctx context.Context, in HCDRenameInput) (HCDView, error) {
	single := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(in.Title)
	title := strings.Join(strings.Fields(domain.ProtectHCDField(single)), " ")
	if title == "" {
		return HCDView{}, fmt.Errorf("%w: el nuevo título no puede estar vacío", domain.ErrValidation)
	}
	view, err := h.Show(ctx, in.ID)
	if err != nil {
		return HCDView{}, err
	}
	unit, oldPath := view.Unit, view.Unit.DocPath
	slug := domain.Slugify(title)
	newPath := domain.UnitDocPath(unit.ID, slug)
	if title == unit.Title && newPath == oldPath {
		return view, nil
	}
	original, err := h.ws.ReadDoc(oldPath)
	if err != nil {
		return view, err
	}
	if newPath != oldPath {
		if err = h.ws.MoveDoc(oldPath, newPath); err != nil {
			return view, err
		}
	}
	undo := func() {
		if newPath != oldPath {
			_ = h.ws.MoveDoc(newPath, oldPath)
		}
		_ = h.ws.WriteDoc(oldPath, original)
	}
	if err = h.ws.WriteDoc(newPath, domain.ReplaceUnitTitle(original, title)); err != nil {
		undo()
		return view, err
	}
	unit.Title, unit.Slug, unit.DocPath, unit.UpdatedAt = title, slug, newPath, h.clock.Now()
	_, queueRetarget := h.history.(ports.PathRetargeter)
	if err = h.store.SaveMetadata(ctx, unit, oldPath, queueRetarget); err != nil {
		undo()
		return view, err
	}
	if _, err = h.recoverRetarget(ctx, unit.ID); err != nil {
		return view, fmt.Errorf("unidad renombrada a %s, pero falló el reapunte de memorias: %w", newPath, err)
	}
	return h.recorded(h.reshow(ctx, view))
}

// loadDoc lee el documento de la unidad y reconcilia lo hecho a mano
// (HCD-058): si no está en DocPath lo busca por su ID, y si la línea
// `# título` cambió adopta el título del documento. Persiste solo si hubo
// divergencia.
func (h *HCD) loadDoc(ctx context.Context, unit domain.Unit) (domain.Unit, []byte, bool, error) {
	if err := domain.ValidateMemoryMetadata(unit.DocPath, unit.Slug); err != nil {
		return domain.Unit{}, nil, false, err
	}
	oldPath, changed := unit.DocPath, false
	data, err := h.ws.ReadDoc(unit.DocPath)
	if errors.Is(err, os.ErrNotExist) {
		found, ferr := h.findDoc(unit.ID)
		if ferr != nil {
			return unit, nil, false, ferr
		}
		if found == "" {
			return unit, nil, false, err
		}
		if data, err = h.ws.ReadDoc(found); err != nil {
			return unit, nil, false, err
		}
		unit.DocPath, changed = found, true
		if slug := domain.SlugFromDocPath(unit.ID, found); slug != "" {
			unit.Slug = slug
		}
	}
	if err != nil {
		return unit, nil, false, err
	}
	doc, _ := domain.ParseUnitDoc(data, unit.Kind, unit.Lane)
	if t := domain.ProtectHCDField(doc.Title); t != "" && t != unit.Title {
		unit.Title, changed = t, true
	}
	if !changed {
		return unit, data, false, nil
	}
	unit.UpdatedAt = h.clock.Now()
	_, queueRetarget := h.history.(ports.PathRetargeter)
	if err = h.store.SaveMetadata(ctx, unit, oldPath, queueRetarget); err != nil {
		return unit, nil, false, err
	}
	if _, err = h.recoverRetarget(ctx, unit.ID); err != nil {
		return unit, data, true, fmt.Errorf("documento reconciliado en %s, pero falló el reapunte de memorias: %w", unit.DocPath, err)
	}
	return unit, data, true, nil
}

// findDoc busca hcd/<ID>-*.md. Sin candidatos devuelve ""; con varios no
// adivina y lo informa.
func (h *HCD) findDoc(id string) (string, error) {
	paths, err := h.ws.UnitDocs()
	if err != nil {
		return "", err
	}
	var found []string
	for _, p := range paths {
		if strings.HasPrefix(p, "hcd/"+id+"-") && strings.HasSuffix(p, ".md") {
			if err := domain.ValidateMemoryMetadata(p, ""); err != nil {
				return "", err
			}
			found = append(found, p)
		}
	}
	switch len(found) {
	case 0:
		return "", nil
	case 1:
		return found[0], nil
	}
	return "", fmt.Errorf("%w: la unidad %s tiene varios documentos (%s); deja uno solo", domain.ErrNotAllowed, id, strings.Join(found, ", "))
}

// El pendiente se elimina solo después de completar el reapunte idempotente.
// Un fallo al borrarlo también se propaga: el próximo proceso lo repetirá.
func (h *HCD) recoverRetarget(ctx context.Context, id string) (bool, error) {
	from, to, err := h.store.PendingRetarget(ctx, id)
	if err != nil || from == "" {
		return false, err
	}
	if err := domain.ValidateMemoryMetadata(from, to); err != nil {
		return false, err
	}
	retargeter, ok := h.history.(ports.PathRetargeter)
	if !ok {
		return false, fmt.Errorf("%w: historial no disponible para reapuntar %s", domain.ErrNotAllowed, id)
	}
	if err = retargeter.RetargetPath(h.project, from, to); err != nil {
		return false, err
	}
	return true, h.store.CompleteRetarget(ctx, id, from, to)
}

func (h *HCD) unit(ctx context.Context, id string) (domain.Unit, error) {
	if id != "" {
		return h.store.Get(ctx, id)
	}
	unit, ok, err := h.store.Active(ctx)
	if err != nil {
		return domain.Unit{}, err
	}
	if !ok {
		return domain.Unit{}, fmt.Errorf("%w: no hay unidad HCD activa", domain.ErrNotFound)
	}
	return unit, nil
}

// mutable carga una unidad activa y la deja como la unidad en foco.
func (h *HCD) mutable(ctx context.Context, id string) (HCDView, error) {
	view, err := h.Show(ctx, id)
	if err != nil {
		return HCDView{}, err
	}
	if view.Unit.State != domain.UnitActive {
		return view, fmt.Errorf("%w: la unidad %s está %s", domain.ErrNotAllowed, view.Unit.ID, view.Unit.State)
	}
	if !view.Unit.Active {
		if err = h.store.Activate(ctx, view.Unit.ID); err != nil {
			return view, err
		}
		view.Unit.Active = true
	}
	return view, nil
}

func (h *HCD) approve(ctx context.Context, view HCDView, action, revision, quote, client string) error {
	origin := "conversation"
	if client == "" || client == "terminal" {
		client, origin = "terminal", "terminal"
	}
	approval := domain.Approval{ID: h.newID(), UnitID: view.Unit.ID, Action: action, Revision: revision, Fingerprint: view.State.Fingerprint, Origin: origin, Client: client, Quote: domain.ProtectHCDField(quote), ConstitutionRev: view.State.ConstitutionRev, PlaybookRev: view.State.PlaybookRev, CreatedAt: h.clock.Now()}
	if action != domain.ApprovalApprove {
		return h.store.AddApproval(ctx, approval)
	}
	if h.reviews == nil {
		return fmt.Errorf("%w: definition review repository is unavailable", domain.ErrNotAllowed)
	}
	if !view.State.HasSocraticExam() {
		return fmt.Errorf("%w: socratic examination required before approval", domain.ErrNotAllowed)
	}
	if satisfied, reason := view.State.SplashSatisfied(); !satisfied {
		return fmt.Errorf("%w: %s", domain.ErrNotAllowed, reason)
	}
	var last domain.HCDReviewOperationID
	for _, e := range view.State.ReviewEvents {
		if string(e.Revision) == revision {
			last = e.OperationID
		}
	}
	if last == "" {
		return fmt.Errorf("%w: socratic examination required before approval", domain.ErrNotAllowed)
	}
	return h.reviews.AddReviewedApproval(ctx, approval, last)
}

func (h *HCD) finish(ctx context.Context, view HCDView, next string) (HCDView, error) {
	view.Unit.Active, view.Unit.UpdatedAt = false, h.clock.Now()
	if err := h.store.Save(ctx, view.Unit); err != nil {
		return view, err
	}
	if data, err := h.ws.ReadDoc(view.Unit.DocPath); err == nil {
		_ = h.ws.WriteDoc(view.Unit.DocPath, domain.ReplaceSection(data, domain.SectionNext, next, ""))
	}
	return h.recorded(h.reshow(ctx, view))
}

// recorded actualiza la ficha de la unidad con la vista recién leída y la
// devuelve tal cual. Un fallo del historial no revierte la operación HCD, que
// ya está confirmada: la ficha se regenera en el siguiente paso o con
// `mem hcd index --apply`.
func (h *HCD) recorded(view HCDView, err error) (HCDView, error) {
	if err != nil || h.history == nil {
		return view, err
	}
	entry := h.historyEntry(view.Unit, view.State.Doc, view.State.Approvals)
	_, _ = h.history.UpsertDigest(&entry.Memory, entry.Files, false)
	return view, nil
}

func criticalSummary(findings []domain.HCDFinding) string {
	var parts []string
	for _, f := range findings {
		if f.Severity == domain.SeverityCritical {
			parts = append(parts, f.Message)
		}
	}
	return strings.Join(parts, "; ")
}
