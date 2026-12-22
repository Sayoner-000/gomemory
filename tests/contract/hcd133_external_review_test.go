package main

import (
	"strings"
	"testing"

	"mem/domain"
)

// HCD-133: al terminar, /hcd-fusion ofrece una revisión externa que nunca se
// lanza sin confirmación ni condiciona el cierre.
func TestHCD133ExternalReview(t *testing.T) {
	body := readAll(t, "../../infrastructure/templates/hcd/hcd-fusion/SKILL.md")

	t.Run("oferta", func(t *testing.T) {
		offer := requireSection(t, body, "## 4. Revisión externa")
		requireAll(t, offer,
			"solo si la fusión se ejecutó", "No (por defecto)", "una sola vez",
			"`defensive-qa-audit`", "`adversarial-consensus-review`",
			"secuencial", "`degraded`", "sin aplicar correcciones",
			"no disponible", "tarea nueva", "rechazo justificado", "no la exige")
	})

	t.Run("nota", func(t *testing.T) {
		// Lo que ve la persona es el bloque citado: debe entenderse sin conocer las siglas.
		var question strings.Builder
		for _, line := range strings.Split(requireSection(t, body, "## 4. Revisión externa"), "\n") {
			if strings.HasPrefix(line, ">") {
				question.WriteString(line + "\n")
			}
		}
		requireAll(t, question.String(), "Nota",
			"Auditoría Defensiva Multilenguaje", "Revisión Adversarial por Consenso",
			"fugas", "sin ver las conclusiones del otro", "uno después de otro",
			"independencia degradada", "No corrigen código")
	})

	t.Run("informe", func(t *testing.T) {
		// Hasta el final: el ejemplo contiene «## Fusión» y requireSection cortaría ahí.
		_, report, _ := strings.Cut(body, "## 5. Informe")
		requireAll(t, report, "Revisión externa: <")
		if strings.Contains(body, "(paso 4)") {
			t.Error("la omisión sin señales debe remitir al paso 5, el del informe")
		}
	})

	t.Run("motor", func(t *testing.T) {
		const doc = "# HCD-999 · x\n\n## Fusión\nwork_revision: abc123abc123\nResultado: sin hallazgos\n"
		plain, _ := domain.ParseUnitDoc([]byte(doc), domain.KindEvolution, domain.LaneFull)
		with, _ := domain.ParseUnitDoc([]byte(doc+"Revisión externa: omitida\n"), domain.KindEvolution, domain.LaneFull)
		if plain.ParseFusion() != with.ParseFusion() {
			t.Errorf("la línea «Revisión externa» altera la puerta: %+v → %+v", plain.ParseFusion(), with.ParseFusion())
		}
	})
}
