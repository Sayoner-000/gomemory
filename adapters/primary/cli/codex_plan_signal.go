package cli

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"mem/adapters/primary/setup"
)

// Señal de entrada a plan en Codex (HCD-077). La rama «con señal» trata a
// Codex como a Claude Code (permission_mode "plan"); la rama «sin señal» usa
// palabras clave del prompt. Solo actúa con señal una versión verificada por
// la sonda; ante cualquier duda, sin señal.

// Puntos de sustitución para las pruebas (la consulta de versión,
// codexInstalledVersion, es la que ya comparte mem doctor).
var (
	codexPlanSignalSupported = setup.CodexPlanSignalVersionSupported
	codexPlanSignalAny       = setup.CodexPlanSignalAny
)

// codexVersionMarkerPath guarda la versión de Codex consultada en esta
// conversación, para no lanzar `codex --version` (hasta 500 ms) en cada prompt.
func codexVersionMarkerPath(root string) string {
	return perConversationPath(root, ".codex-version")
}

// codexPlanSignal reporta si la versión de Codex de esta conversación tiene la
// señal de entrada a plan verificada. Con la lista vacía no consulta nada.
// Riesgo aceptado (HCD-077): la versión es la de `codex` en el PATH del hook,
// que podría no ser la del proceso que lo lanzó; el payload no trae otra.
func codexPlanSignal(root string) bool {
	if !codexPlanSignalAny() {
		return false
	}
	path := codexVersionMarkerPath(root)
	if raw, err := os.ReadFile(path); err == nil {
		return codexPlanSignalSupported(strings.TrimSpace(string(raw)))
	}
	version := codexInstalledVersion()
	if version != "" {
		_ = os.MkdirAll(filepath.Dir(path), 0o700)
		_ = writeFileAtomic(path, []byte(version), 0o600)
	}
	return codexPlanSignalSupported(version)
}

// planEntryPayloadFor devuelve el payload que ve planEntryFromPrompt. En Codex
// sin señal verificada, permission_mode refleja la política de aprobación y no
// el modo Plan (sonda de HCD-077): se ignora para no entregar el documento de
// plan fuera de modo Plan. Claude Code y Codex con señal lo conservan.
func planEntryPayloadFor(root string, codex bool, payload map[string]any) map[string]any {
	if !codex || codexPlanSignal(root) {
		return payload
	}
	if _, ok := payload["permission_mode"]; !ok {
		return payload
	}
	out := make(map[string]any, len(payload))
	for k, v := range payload {
		if k != "permission_mode" {
			out[k] = v
		}
	}
	return out
}

// subsequentPlanReminder decide si un prompt posterior al primero lleva el
// recordatorio de modo plan:
//   - Claude Code y Codex con señal: una vez por episodio, al llegar
//     permission_mode "plan" (feature 035, FR-008).
//   - Codex sin señal: por palabra clave del prompt, con una ventana de
//     planKeywordWindow prompts sin repetirlo (HCD-077, Q4 y Q5).
//   - El resto de dialectos sin señal (agy): en cada turno, como siempre.
func subsequentPlanReminder(root string, dialect hookDialect, codex bool, payload map[string]any, prompt string) bool {
	switch {
	case codex && codexPlanSignal(root):
		return claimPlanReminder(root, payload)
	case codex:
		return claimKeywordPlanReminder(root, prompt)
	case dialect != dialectClaude:
		return true
	default:
		return claimPlanReminder(root, payload)
	}
}

// planKeywordWindow es el número de prompts, tras un recordatorio emitido por
// palabra clave, en los que otra palabra clave no lo repite.
const planKeywordWindow = 10

// planKeywordWindowPath guarda cuántos prompts quedan en la ventana. Lo borran
// la compactación y el inicio de una conversación.
func planKeywordWindowPath(root string) string {
	return perConversationPath(root, ".plan-keyword-window")
}

// claimKeywordPlanReminder consume un prompt de la ventana abierta, si la hay;
// si no, emite el recordatorio cuando el prompt pide un plan y abre la ventana.
func claimKeywordPlanReminder(root, prompt string) bool {
	path := planKeywordWindowPath(root)
	if raw, err := os.ReadFile(path); err == nil {
		if left, err := strconv.Atoi(strings.TrimSpace(string(raw))); err == nil && left > 0 {
			_ = writeFileAtomic(path, []byte(strconv.Itoa(left-1)), 0o600)
			return false
		}
	}
	if !codexPlanKeyword(prompt) {
		return false
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o700)
	_ = writeFileAtomic(path, []byte(strconv.Itoa(planKeywordWindow)), 0o600)
	return true
}

// planKeywords son las palabras, ya sin tildes y en minúsculas, que piden un
// plan (HCD-077, alcance). Coinciden como palabra completa: «explanation»,
// «planta» o «planeta» no cuentan.
var planKeywords = map[string]bool{
	"plan": true, "planes": true, "planear": true, "planea": true, "planeemos": true,
	"planifica": true, "planificar": true, "planificacion": true, "planifiquemos": true,
	"planning": true, "enfoque": true, "estrategia": true, "approach": true, "strategy": true,
}

// codexPlanKeyword reporta si el prompt pide un plan: empieza por /plan o
// contiene una palabra clave completa, sin distinguir mayúsculas ni tildes.
func codexPlanKeyword(prompt string) bool {
	folded := foldAccents(strings.ToLower(prompt))
	if strings.HasPrefix(strings.TrimSpace(folded), "/plan") {
		return true
	}
	for _, w := range strings.FieldsFunc(folded, func(r rune) bool { return !unicode.IsLetter(r) }) {
		if planKeywords[w] {
			return true
		}
	}
	return false
}

// accentFold quita las tildes del español (sin dependencias nuevas): basta
// para comparar con planKeywords, que no las llevan.
var accentFold = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u")

func foldAccents(s string) string { return accentFold.Replace(s) }
