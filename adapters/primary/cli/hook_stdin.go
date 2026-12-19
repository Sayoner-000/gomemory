package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"mem/adapters/primary/cli/clikit"
	"mem/application/usecases"
	"mem/domain"
)

// hookStdinMax acota el payload de un hook. Holgado frente a una salida de
// herramienta real; existe para que un pipe anómalo no agote la memoria.
const hookStdinMax = 8 << 20

var errPayloadTooLarge = clikit.ErrPayloadTooLarge

// readBounded lee r entero hasta limit bytes. Si hay más, no los acumula:
// devuelve errPayloadTooLarge en vez de un contenido truncado.
func readBounded(r io.Reader, limit int64) ([]byte, error) {
	return clikit.ReadBounded(r, limit)
}

// readStdin lee el payload JSON que el agente pasa por stdin. Devuelve nil si
// no hay datos en pipe (ejecución manual en terminal) o si el parseo falla.
func (hc *hookContext) readStdin() map[string]any {
	data := hc.readStdinRaw()
	if len(data) == 0 {
		return nil
	}
	var payload map[string]any
	if json.Unmarshal(data, &payload) != nil {
		return nil
	}
	adoptHookConversation(hc.deps, payload, false)
	return payload
}

// readStdinRaw lee el payload crudo de stdin sin exigir que sea JSON válido: a
// diferencia de readStdin, plan-guard y plan-entered aceptan texto plano como
// forma válida de plan (contracts/agent-integration.md, «Entrada»). Devuelve
// nil si no hay datos en pipe (ejecución manual en terminal).
func (hc *hookContext) readStdinRaw() []byte {
	if hc.stdinRead {
		return hc.stdin
	}
	hc.stdinRead = true

	var src io.Reader = hc.stdinSrc
	if src == nil {
		stat, err := os.Stdin.Stat()
		if err != nil || (stat.Mode()&os.ModeCharDevice) != 0 {
			return nil // No es un pipe: no bloquear leyendo la terminal.
		}
		src = os.Stdin
	}

	data, err := readBounded(src, hookStdinMax)
	if err != nil {
		// Un payload ilegible o desmedido se trata como ausente: el hook
		// corre en cada turno y fallar aquí bloquearía al agente.
		if errors.Is(err, errPayloadTooLarge) {
			fmt.Fprintf(os.Stderr, "mem hook: %v; se ignora\n", err)
		}
		return nil
	}
	hc.stdin = data
	return data
}

// promptFromStdin extrae el texto del prompt del payload JSON en stdin (campo
// "prompt"). Devuelve "" si no hay pipe, el parseo falla o el campo no está.
func (hc *hookContext) promptFromStdin() string {
	payload := hc.readStdin()
	if payload == nil {
		return ""
	}
	if s, ok := payload["prompt"].(string); ok {
		return s
	}
	return ""
}

// adoptHookConversation fija la conversación del proceso con el session_id del
// payload (HCD-036). publish la enlaza además con su host: solo SessionStart,
// que es cuando el host abre, reanuda o limpia una conversación.
func adoptHookConversation(deps *Deps, payload map[string]any, publish bool) {
	id, _ := payload["session_id"].(string)
	if deps == nil || strings.TrimSpace(id) == "" {
		return
	}
	if deps.Conversation != nil {
		deps.Conversation.Adopt(id)
	}
	if publish && deps.HostBinding != nil {
		_ = deps.HostBinding.Publish(id)
	}
}

// recordActivityCheckpoint es el cuerpo compartido de los hooks que registran
// un checkpoint de actividad (turn-end y subagent-stop). Extrae la actividad
// del transcript o del payload y, si no está vacía, la guarda como checkpoint
// y reindexa los .go tocados. Best-effort: ante cualquier error sale con
// código 0.
func (hc *hookContext) recordActivityCheckpoint(title string) {
	recordActivityCheckpointWithPayload(hc.deps, title, hc.readStdin())
}

// recordActivityCheckpointWithPayload es el cuerpo de recordActivityCheckpoint
// que acepta un payload YA LEÍDO, para llamadores que necesitan inspeccionar
// stdin antes del checkpoint (feature 030: hookSubagentStop extrae
// last_assistant_message para la captura pasiva, con el mismo payload).
func recordActivityCheckpointWithPayload(deps *Deps, title string, payload map[string]any) {
	root, err := deps.ProjectRepo.FindRoot()
	if err != nil {
		return
	}
	project := deps.ProjectRepo.Key(root)

	if payload == nil {
		return
	}

	var activity turnActivity
	if tp, ok := payload["transcript_path"].(string); ok && tp != "" {
		activity = extractLastTurnActivity(tp)
	} else {
		activity = turnActivity{
			Files:    stringSliceFromPayload(payload["files"]),
			Commands: stringSliceFromPayload(payload["commands"]),
		}
	}

	if activity.empty() {
		return
	}

	sessionID := ""
	if sess, _ := deps.SessionRepo.Active(project); sess != nil {
		sessionID = sess.ID
	}

	filePath := ""
	if len(activity.Files) > 0 {
		filePath = activity.Files[0]
	}

	mem := domain.Memory{
		Project:   project,
		SessionID: sessionID,
		Type:      domain.Checkpoint,
		Title:     title,
		Content:   formatCheckpoint(activity),
		Filepath:  filePath,
	}
	_, _ = deps.MemoryRepo.Insert(&mem)

	reindexTouchedGoFiles(deps, root, project, activity.Files)
	if len(activity.Files) > 0 {
		for _, p := range deps.CodeProviders {
			p.MaybeRefresh()
		}
	}
}

// reindexTouchedGoFiles mantiene el grafo de código fresco automáticamente:
// tras cada turno, reindexa solo los archivos .go tocados (no todo el
// proyecto). Best-effort — nunca debe hacer fallar el hook, ni con
// CodeGraphRepo nil (containers/tests que no lo configuran).
func reindexTouchedGoFiles(deps *Deps, root, project string, files []string) {
	if deps.CodeGraphRepo == nil {
		return
	}
	var goFiles []string
	for _, f := range files {
		if filepath.Ext(f) != ".go" {
			continue
		}
		rel := filepath.Clean(f)
		if filepath.IsAbs(rel) {
			r, err := filepath.Rel(root, rel)
			if err != nil {
				continue // fuera del proyecto
			}
			rel = r
		}
		if !filepath.IsLocal(rel) {
			continue // fuera del proyecto (incluye rutas relativas con ..)
		}
		goFiles = append(goFiles, filepath.ToSlash(rel))
	}
	if len(goFiles) == 0 {
		return
	}
	_, _ = usecases.NewIndexer(deps.CodeGraphRepo, root, project).IndexFiles(goFiles)
}

func stringSliceFromPayload(v any) []string {
	arr, ok := v.([]interface{})
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		if s, ok := item.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

// maxCommandChars acota CADA comando registrado en un checkpoint. El límite de
// 5 comandos por turno no bastaba: un solo comando puede traer un heredoc con
// un archivo entero. Sin este techo, la actividad automática llegó a ser el
// 78 % de la memoria del proyecto (426 de 508 entradas, con un checkpoint de
// 25 478 caracteres). El checkpoint es una red de seguridad de lo que pasó, no
// una transcripción de la terminal.
const maxCommandChars = 300

// acotaComando recorta un comando dejando constancia explícita de cuánto se
// omitió. No reusa domain.Extract a propósito: su heurística de "primera
// oración" está pensada para prosa y sobre un comando cortaría en cualquier
// punto seguido de espacio, produciendo un fragmento engañoso.
func acotaComando(cmd string) string {
	r := []rune(strings.TrimSpace(cmd))
	if len(r) <= maxCommandChars {
		return string(r)
	}
	corte := strings.TrimRight(string(r[:maxCommandChars]), " \n\t")
	return fmt.Sprintf("%s… (+%d caracteres omitidos)", corte, len(r)-maxCommandChars)
}

func formatCheckpoint(a turnActivity) string {
	var parts []string
	if len(a.Files) > 0 {
		parts = append(parts, "Editó: "+strings.Join(a.Files, ", "))
	}
	if len(a.Commands) > 0 {
		cmds := a.Commands
		if len(cmds) > 5 {
			cmds = cmds[:5]
		}
		acotados := make([]string, 0, len(cmds))
		for _, c := range cmds {
			acotados = append(acotados, acotaComando(c))
		}
		parts = append(parts, "Comandos: "+strings.Join(acotados, "; "))
	}
	return strings.Join(parts, ". ")
}
