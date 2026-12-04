package usecases

import (
	"context"
	"encoding/json"
	"fmt"
	"mem/domain"
	"strings"
)

type HCDRectifyRedInput struct {
	ID, EvidenceID, Reason, Quote, Client string
}

// RectifyRed añade una rectificación explícita sin actualizar ni borrar la
// evidencia original. La cita registra la autorización recibida (no la autentica).
func (h *HCD) RectifyRed(ctx context.Context, in HCDRectifyRedInput) (HCDView, domain.Evidence, error) {
	var empty domain.Evidence
	details := domain.RedCorrectionDetails{Reason: domain.ProtectHCDField(in.Reason), Quote: domain.ProtectHCDField(in.Quote), Client: strings.TrimSpace(in.Client)}
	if !details.Valid() || strings.TrimSpace(in.EvidenceID) == "" {
		return HCDView{}, empty, fmt.Errorf("%w: rectificación requiere evidence, reason, quote y client", domain.ErrValidation)
	}
	view, err := h.mutable(ctx, in.ID)
	if err != nil {
		return view, empty, err
	}
	if !verifiable[view.Stage] {
		return view, empty, fmt.Errorf("%w: rectificación solo durante implementación o verificación", domain.ErrNotAllowed)
	}
	var original domain.Evidence
	for _, e := range view.State.Evidence {
		if e.ID == in.EvidenceID {
			original = e
			break
		}
	}
	if original.ID == "" {
		return view, empty, fmt.Errorf("%w: evidencia no encontrada en esta unidad", domain.ErrNotFound)
	}
	if original.Kind != domain.EvidenceCommand || !original.ExpectFail || original.ExitCode != 0 {
		return view, empty, fmt.Errorf("%w: solo se rectifica un intento rojo cuyo comando pasó", domain.ErrNotAllowed)
	}
	// Se lee el documento antes de persistir. Si falló su proyección tras añadir
	// el evento, repetir la solicitud repara el documento sin duplicar el evento.
	data, err := h.ws.ReadDoc(view.Unit.DocPath)
	if err != nil {
		return view, empty, err
	}
	ev, exists := view.State.RedAttemptCorrection(original)
	all := append([]domain.Evidence{}, view.State.Evidence...)
	if !exists {
		raw, err := json.Marshal(details)
		if err != nil {
			return view, empty, err
		}
		ev = domain.Evidence{ID: h.newID(), UnitID: view.Unit.ID, Kind: domain.EvidenceRedCorrection, Command: original.ID, Excerpt: string(raw), Revision: view.WorkRevision, Fingerprint: view.State.Fingerprint, CreatedAt: h.clock.Now()}
		if err = h.store.AddEvidence(ctx, ev); err != nil {
			return view, empty, err
		}
		all = append(all, ev)
	}
	data = domain.ReplaceSection(data, domain.SectionEvidence, renderEvidence(all, view.WorkRevision, view.State.Fingerprint), domain.SectionNext)
	if err = h.ws.WriteDoc(view.Unit.DocPath, data); err != nil {
		return view, ev, err
	}
	next, err := h.Show(ctx, view.Unit.ID)
	return next, ev, err
}
