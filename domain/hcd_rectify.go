package domain

import (
	"encoding/json"
	"strings"
)

// EvidenceRedCorrection es un evento de auditoría, nunca una comprobación.
// Command referencia el ID original, Excerpt contiene los detalles estructurados.
// Tasks permanece vacío para que lectores antiguos tampoco lo cuenten como verde.
const EvidenceRedCorrection = "red_attempt_correction"

type RedCorrectionDetails struct {
	Reason string `json:"reason"`
	Quote  string `json:"quote"`
	Client string `json:"client"`
}

func (d RedCorrectionDetails) Valid() bool {
	return strings.TrimSpace(d.Reason) != "" && strings.TrimSpace(d.Quote) != "" && strings.TrimSpace(d.Client) != ""
}

// Solo rectifica intentos de rojo que pasaron. No borra un rojo observado ni
// exime el requisito intrínseco de la tarea1 de un fix.
func (s HCDState) RedAttemptCorrection(original Evidence) (Evidence, bool) {
	if original.ID == "" || original.Kind != EvidenceCommand || !original.ExpectFail || original.ExitCode != 0 {
		return Evidence{}, false
	}
	for _, e := range s.Evidence {
		var d RedCorrectionDetails
		if e.Kind == EvidenceRedCorrection && !e.ExpectFail && e.Command == original.ID && e.UnitID == original.UnitID && !e.CreatedAt.Before(original.CreatedAt) && (len(e.Tasks) == 0 || len(e.Tasks) == 1 && e.Tasks[0] == "") && json.Unmarshal([]byte(e.Excerpt), &d) == nil && d.Valid() {
			return e, true
		}
	}
	return Evidence{}, false
}
