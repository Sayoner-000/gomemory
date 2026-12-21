package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// Claves de tópico canónicas de las memorias que gomemory siembra al usarse por
// primera vez en un proyecto (feature 021).
//
// Son CONTRATO, no configuración: cambiarlas convertiría en huérfanas las
// semillas ya creadas en proyectos existentes y provocaría una segunda siembra
// duplicada. Si alguna vez hay que versionarlas, la migración debe ser
// explícita — nunca un cambio de constante (data-model.md §1).
//
// El prefijo "gomemory:" distingue una fila sembrada por el producto de una
// agrupación que la persona haya creado con su propio topic_key al guardar.
const (
	TopicWorkRules    = "gomemory:work-rules"
	TopicConstitution = "gomemory:constitution"
	TopicHCDPlaybook  = "gomemory:hcd-playbook"
	// TopicUniversalBaseline es el baseline de agente que llega en el contexto
	// de sesión, sin depender de archivos de instrucciones del usuario.
	TopicUniversalBaseline = "gomemory:universal-baseline"
)

// PinnedDoc describe un documento fijado: la misma fila que la siembra crea,
// vista desde la perspectiva de quien la administra. Como semilla, la
// herramienta la crea si falta; como documento fijado, la persona la exporta,
// la edita y la reimporta.
//
// El catálogo es table-driven a propósito: la CLI y la TUI lo RECORREN en vez
// de enumerarlo, así que añadir un documento nuevo es una entrada más y nunca
// un comando ni una pantalla nueva. Si alguna vez hace falta tocar cmd_docs.go
// o tui_docs.go para sumar un documento, el diseño se rompió.
type PinnedDoc struct {
	// Alias es lo que teclea la persona: "rules", "constitution".
	Alias string
	// TopicKey es la identidad de la memoria en la base de datos.
	TopicKey string
	// Type clasifica la memoria. Determina en qué sección del contexto aparece
	// y, para Architecture/Decision, si sería exportable a ADR — de ahí que la
	// siembra y la importación usen SIEMPRE la vía inerte (research.md §R4).
	Type MemoryType
	// Title es el título de la memoria guardada.
	Title string
	// Label es el rótulo legible en la TUI.
	Label string
	// Template es el nombre del archivo embebido bajo templates/ que aporta el
	// contenido por defecto y el punto de retorno de una restauración.
	Template string
	// DefaultSHA256 es la huella (ContentFingerprint) de la plantilla que trae
	// este binario. Un test la compara con el archivo embebido: editar la
	// plantilla obliga a mover la huella vieja a PreviousDefaultSHA256.
	DefaultSHA256 string
	// PreviousDefaultSHA256 son las huellas de las plantillas que distribuyeron
	// versiones anteriores. Una semilla cuyo contenido coincide con una de
	// ellas nunca la editó nadie: la siembra puede llevarla a la plantilla
	// actual sin pisar el trabajo de ningún equipo.
	PreviousDefaultSHA256 []string
}

// ContentFingerprint es la huella con la que se reconoce una plantilla: SHA-256
// del contenido sin espacios en los extremos, el mismo criterio que usa
// PinnedDocState para decidir si un documento sigue "por defecto".
func ContentFingerprint(content string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(content)))
	return hex.EncodeToString(sum[:])
}

// IsPreviousDefault informa si content es, intacta, una plantilla que
// distribuyó una versión anterior del binario.
func (d PinnedDoc) IsPreviousDefault(content string) bool {
	h := ContentFingerprint(content)
	for _, previa := range d.PreviousDefaultSHA256 {
		if previa == h {
			return true
		}
	}
	return false
}

// PinnedDocs es el catálogo de documentos fijados que gomemory conoce por su
// nombre. No es un límite: la importación admite cualquier clave de tópico,
// dentro o fuera de esta lista (FR-042). El catálogo es una comodidad.
var PinnedDocs = []PinnedDoc{
	{
		Alias:    "rules",
		TopicKey: TopicWorkRules,
		Type:     Preference,
		Title:    "Reglas de trabajo del proyecto",
		Label:    "Reglas IA",
		Template: "agent-preamble.md",
		// workrules-v4: el grafo antes de editar y de buscar, edición nativa
		// también de archivos de texto y recuperación de decisiones previas
		// (HCD-067). Las anteriores son la v3 (v2.54.0–v2.59.0), la v2 y, por
		// commit, 8edbddd y d7b63ae.
		DefaultSHA256: "0e8658c9591ae8cbc91d40609fc76aa19390f589bd5381639d9603a0e9511129",
		PreviousDefaultSHA256: []string{
			"1df6c4d17e30be814e41f4fdedfcf5f5a33f808c50f63aa3b8700c7e13991f59",
			"9dc0258d753c3b77fc16ee69a654a9eb96513205e1b6c4797e1a22b048003b8a",
			"d742e66f6593cd7d60ac6b59cdc7e046371f6ab570f67742dc4f432aba78b669",
			"aaf5312676b94b034a6923b0e01dddb9b091c7035eee54d6fd75b5f7298d807e",
		},
	},
	{
		Alias:         "baseline",
		TopicKey:      TopicUniversalBaseline,
		Type:          Preference,
		Title:         "Baseline universal de agente",
		Label:         "Baseline",
		Template:      "universal-agent-instructions.md",
		DefaultSHA256: "2bb2a759e96ebb57caf5e312e005e58b2fc4bf87aa6b90bafcd63edc55fff958",
	},
	{
		Alias:    "constitution",
		TopicKey: TopicConstitution,
		Type:     Architecture,
		Title:    "Constitución del proyecto (spec-kit)",
		Label:    "Constitución",
		Template: "speckit-constitution-gen.md",
		// Constitución técnica 2.4.0 (validación abierta de librerías en la
		// Política Context7, HCD-122). Las anteriores son la 2.3.1 (sin fecha de
		// corte ni última enmienda, HCD-121), la 2.3.0 (§16.1: diseño mantenible,
		// HCD-120), la 2.2.0 (§3.1: principios SOLID), la 2.1.1 (§18: artefacto HCD único), la 2.1.0 (§18
		// por enfoque Spec Kit/HCD), la 2.0.0 y,
		// por commit, 8edbddd, a873463, 77a1a11 y 4514061.
		DefaultSHA256: "c6817f49005cbfc38b3ae76a71af41153cb27f9d2646f2036f7c88dcb03af22a",
		PreviousDefaultSHA256: []string{
			"3f571b67a652fec11130e91abed0ae0a5840027839ddb20eb274cb59e9f11958",
			"b1ba8bb4d6a2a845d7cd54174e232c63b1acc134bc4b414a8e7061542eecfd06",
			"e4a52d5ce2e06a32391815f59e6ac0607b0eb38c24b93502d2e88c6ddeb3c839",
			"6a8f82da75b80de481922392980921f1b0f9e04205755b877c7823a9e60866ef",
			"f2444b759902f13c92ab2c65b9584fc0ad4933147b5998e305bec122654aeedc",
			"6903740dcb4f1f631c14954b7f54a337dac37da62169bbd0d5a8cf719bdcc3f7",
			"7acc79bc12fe8351afcc8a02e0aa933996b0606b439f4710fcafafa0c6e50a79",
			"ce0774314fe7d124325e7716a7b024b95e4f826dd567138b815a1bef2d635759",
			"ca5b8802e8e427f67c657ddb2bb41a4abf391f09259a8cd4178302e225ba03f0",
			"25cce48ee8896714d4a740b35f045f388f0aeaf6592995d21787d088232d279c",
		},
	},
	{
		Alias:    "playbook",
		TopicKey: TopicHCDPlaybook,
		Type:     Architecture,
		Title:    "Playbook HCD del proyecto",
		Label:    "Playbook HCD",
		Template: "hcd/hcd-playbook.md",
		// HCD-123: evidencia de indisponibilidad. Anteriores: HCD-DEPS-01 (HCD-122), v2
		// con HCD-QUALITY-01..07 (HCD-120), la v2 sin reglas de calidad y la v1
		// de la rama 045, nunca publicada.
		DefaultSHA256: "7b71397043def5ecd3b9e9a4beebee7a4322250e65ed37f7e95adcc7f1bc6737",
		PreviousDefaultSHA256: []string{
			"2ba21b93b89dc8f659645d9269f6463f9daa7e42cd9237e1e46ed6d84b4475c4",
			"8bda95f63d4cb759d2fbd1571186c65dfe462ca479d1908c375bc98ab349b352",
			"fd576035ef3f94b8c8f075998a06d9cf385b0d5433d2251f58d8fc8dc6a17cbe",
			"a95745faa018d6114b7a85e74c9b3dcb119aa8a30a8e99ac782f38ed1f437cea",
		},
	},
}

// PinnedDocByAlias resuelve un documento fijado por el alias que teclea la
// persona. El segundo valor es false si el alias no está en el catálogo — no es
// un error, es una consulta que no encontró nada (constitución, manejo de
// errores).
func PinnedDocByAlias(alias string) (PinnedDoc, bool) {
	for _, d := range PinnedDocs {
		if d.Alias == alias {
			return d, true
		}
	}
	return PinnedDoc{}, false
}

// PinnedDocByTopicKey resuelve un documento fijado por su clave de tópico. Lo
// usa el constructor de contexto para saber si una memoria listada es una
// semilla que ya emitió aparte y no debe repetir.
func PinnedDocByTopicKey(topicKey string) (PinnedDoc, bool) {
	for _, d := range PinnedDocs {
		if d.TopicKey == topicKey {
			return d, true
		}
	}
	return PinnedDoc{}, false
}

// PinnedDocAliases devuelve los alias válidos, en el orden del catálogo, para
// poder listarlos cuando alguien teclea uno que no existe.
func PinnedDocAliases() []string {
	out := make([]string, 0, len(PinnedDocs))
	for _, d := range PinnedDocs {
		out = append(out, d.Alias)
	}
	return out
}
