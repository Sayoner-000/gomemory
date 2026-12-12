package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"mem/adapters/secondary/persistence"
	"mem/domain"
)

// agyHookBudget deja margen dentro del timeout que declara cada hook de agy.
const agyHookBudget = 8 * time.Second

// agyTranscriptMax acota la lectura del transcript en cada cierre de turno.
const agyTranscriptMax = 16 << 20

// agyToolNames traduce las herramientas de agy a la clasificación de expand.
var agyToolNames = map[string]string{
	"run_command":     "Bash",
	"write_file":      "Write",
	"edit_file":       "Edit",
	"invoke_subagent": "Agent",
}

type agyEvent struct {
	ConversationID string   `json:"conversationId"`
	WorkspacePaths []string `json:"workspacePaths"`
	TranscriptPath string   `json:"transcriptPath"`
	LastUserInput  string   `json:"lastUserInput"`
	InvocationNum  int      `json:"invocationNum"`
	FullyIdle      bool     `json:"fullyIdle"`
	ToolCall       struct {
		Name string `json:"name"`
		Args struct {
			CommandLine string `json:"CommandLine"`
			Path        string `json:"Path"`
			Content     string `json:"Content"`
			Replacement string `json:"Replacement"`
			// TypeName es el tipo de subagente de invoke_subagent (HCD-047).
			TypeName string `json:"TypeName"`
		} `json:"args"`
	} `json:"toolCall"`
}

// agyStep es la parte usada de una línea de transcript_full.jsonl.
type agyStep struct {
	Type      string `json:"type"`
	Error     string `json:"error"`
	ToolCalls []struct {
		Name string `json:"name"`
		Args struct {
			CommandLine string `json:"CommandLine"`
			Path        string `json:"Path"`
		} `json:"args"`
	} `json:"tool_calls"`
}

// agyCall es una invocación de `mem hook` con su payload neutral.
type agyCall struct {
	args  []string
	stdin []byte
}

type agyPlan struct {
	dir   string
	calls []agyCall
}

// agyRunner ejecuta una llamada en el proyecto dir y devuelve su stdout.
type agyRunner func(dir string, call agyCall) (string, error)

func agyHookCall(payload map[string]any, args ...string) agyCall {
	stdin, _ := json.Marshal(payload)
	return agyCall{args: append(args, "--emit="+string(dialectAgy)), stdin: stdin}
}

// agySubagentWindow es cuánto vale el marcador que deja invoke_subagent: el
// SessionStart del hijo llega en el mismo segundo en el sondeo real.
const agySubagentWindow = 2 * time.Minute

// agySubagentSessionsMax acota el registro de conversaciones hijas.
const agySubagentSessionsMax = 64

func agySubagentPendingPath(dir string) string {
	return filepath.Join(dir, persistence.MemDir, ".agy-subagent-pending")
}

func agySubagentSessionsPath(dir string) string {
	return filepath.Join(dir, persistence.MemDir, ".agy-subagent-sessions")
}

// agySplashSessionsPath anota las conversaciones hijas de tipo splash
// (HCD-047): arrancan sin nada de gomemory.
func agySplashSessionsPath(dir string) string {
	return filepath.Join(dir, persistence.MemDir, ".agy-splash-sessions")
}

// agySplashMark es el sufijo del marcador de invoke_subagent cuyo TypeName es
// splash.
const agySplashMark = " splash"

// isAgySplashSession dice si la conversación es un hijo splash ya anotado.
func isAgySplashSession(dir, conversationID string) bool {
	for _, id := range readLines(agySplashSessionsPath(dir)) {
		if id == conversationID {
			return true
		}
	}
	return false
}

func readLines(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var out []string
	for _, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func writeLines(path string, lines []string) {
	if len(lines) == 0 {
		_ = os.Remove(path)
		return
	}
	_ = os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
}

// classifyAgySubagent dice si el evento pertenece a un subagente (HCD-026).
// agy no marca al hijo: su SessionStart llega con conversación nueva y prompt
// vacío, sin campo de padre (sondeo real, agy 1.5.0). Por eso cada
// PreToolUse(invoke_subagent) del raíz deja un marcador que consume un único
// SessionStart con prompt vacío dentro de la ventana; la conversación hija
// queda anotada para sus PreInvocation y Stop. Sin marcador, la sesión es raíz:
// ante la duda se conserva el comportamiento anterior.
func classifyAgySubagent(event string, raw []byte, now time.Time) bool {
	var ev agyEvent
	if json.Unmarshal(raw, &ev) != nil || len(ev.WorkspacePaths) == 0 || ev.ConversationID == "" {
		return false
	}
	dir := ev.WorkspacePaths[0]
	if _, err := os.Stat(filepath.Join(dir, persistence.MemDir)); err != nil {
		return false
	}
	switch event {
	case "PreToolUse":
		if ev.ToolCall.Name == "invoke_subagent" {
			mark := strconv.FormatInt(now.UnixNano(), 10)
			if domain.IsSplashAgent(ev.ToolCall.Args.TypeName) {
				mark += agySplashMark
			}
			pending := append(readLines(agySubagentPendingPath(dir)), mark)
			writeLines(agySubagentPendingPath(dir), pending)
		}
		return false
	case "SessionStart":
		if strings.TrimSpace(ev.LastUserInput) != "" {
			return false
		}
		var vigentes []string
		for _, l := range readLines(agySubagentPendingPath(dir)) {
			stamp := strings.TrimSuffix(l, agySplashMark)
			if ns, err := strconv.ParseInt(stamp, 10, 64); err == nil && now.Sub(time.Unix(0, ns)) <= agySubagentWindow {
				vigentes = append(vigentes, l)
			}
		}
		if len(vigentes) == 0 {
			writeLines(agySubagentPendingPath(dir), nil)
			return false
		}
		writeLines(agySubagentPendingPath(dir), vigentes[1:])
		if strings.HasSuffix(vigentes[0], agySplashMark) {
			splash := append(readLines(agySplashSessionsPath(dir)), ev.ConversationID)
			if len(splash) > agySubagentSessionsMax {
				splash = splash[len(splash)-agySubagentSessionsMax:]
			}
			writeLines(agySplashSessionsPath(dir), splash)
		}
		sessions := append(readLines(agySubagentSessionsPath(dir)), ev.ConversationID)
		if len(sessions) > agySubagentSessionsMax {
			sessions = sessions[len(sessions)-agySubagentSessionsMax:]
		}
		writeLines(agySubagentSessionsPath(dir), sessions)
		return true
	default:
		for _, id := range readLines(agySubagentSessionsPath(dir)) {
			if id == ev.ConversationID {
				return true
			}
		}
		return false
	}
}

// planAgyHook traduce un evento de agy a las llamadas neutrales de `mem hook`.
// Un evento ilegible o desconocido no produce ninguna llamada.
func planAgyHook(event string, raw []byte) agyPlan {
	return planAgyHookFor(event, raw, false)
}

// planAgyHookFor es planAgyHook sabiendo si el evento es de un subagente: este
// recibe solo el aviso mínimo, sin session-start (que vaciaba el registro de
// entregas del raíz) ni el bootstrap del primer prompt.
func planAgyHookFor(event string, raw []byte, subagent bool) agyPlan {
	var ev agyEvent
	if json.Unmarshal(raw, &ev) != nil {
		return agyPlan{}
	}
	plan := agyPlan{}
	if len(ev.WorkspacePaths) > 0 {
		plan.dir = ev.WorkspacePaths[0]
	}
	session := map[string]any{"session_id": ev.ConversationID}
	if subagent {
		switch event {
		case "SessionStart":
			// El hijo splash (HCD-047) arranca sin nada de gomemory.
			if plan.dir != "" && isAgySplashSession(plan.dir, ev.ConversationID) {
				return plan
			}
			plan.calls = []agyCall{agyHookCall(session, "subagent-start", "agy")}
			return plan
		case "PreInvocation":
			return plan
		}
	}
	switch event {
	case "SessionStart":
		plan.calls = []agyCall{agyHookCall(session, "session-start"), agyHookCall(session, "expand", "session-start")}
	case "PreInvocation":
		// agy lo repite en cada llamada al modelo; el prompt solo llega una vez.
		if ev.InvocationNum == 0 {
			session["prompt"] = ev.LastUserInput
			// agy no envía permission_mode: /plan es su única señal de entrada a
			// plan (HCD-099), y user-prompt-submit la trata como la de Claude.
			if agyPlanCommand.MatchString(ev.LastUserInput) {
				session["permission_mode"] = "plan"
			}
			// La aprobación nativa de un artefacto (/artifact) llega como
			// «[Approved] implementation_plan.md» y agy la toma como orden de
			// implementar: user-prompt-submit añade la compuerta HCD (HCD-099).
			if strings.HasPrefix(strings.TrimSpace(ev.LastUserInput), "[Approved]") {
				session[agyArtifactApprovedKey] = true
			}
			// --agent agy elige el bootstrap sin ToolSearch (HCD-099).
			plan.calls = []agyCall{agyHookCall(session, "user-prompt-submit", "--agent", "agy"), agyHookCall(session, "expand", "prompt")}
		} else {
			// Un turno autónomo de agy encadena muchas llamadas al modelo tras un
			// solo prompt: el recordatorio de guardado se evalúa también aquí,
			// con su umbral y su debounce (HCD-099).
			plan.calls = []agyCall{agyHookCall(session, "nudge", "--only=save")}
		}
	case "PreToolUse", "PostToolUse":
		if ev.ToolCall.Name == "ask_question" {
			// El aviso queda en la cola y llega en el PreInvocation que sigue a
			// la respuesta de la persona (HCD-099).
			if event == "PreToolUse" {
				plan.calls = []agyCall{agyHookCall(session, "nudge", "--only=decision")}
			}
			break
		}
		plan.calls = []agyCall{agyHookCall(agyToolPayload(event, ev), "expand", agyExpandToolEvent(event))}
	case "Stop":
		if ev.FullyIdle {
			// turn-end interpreta transcript_path con el formato de Claude; aquí
			// recibe ya la actividad, como el plugin de OpenCode.
			session["files"], session["commands"] = agyTurnActivity(ev.TranscriptPath)
			plan.calls = []agyCall{agyHookCall(session, "turn-end"), agyHookCall(session, "expand", "stop")}
		}
	}
	return plan
}

// agyArtifactApprovedKey marca en el payload de user-prompt-submit que el
// prompt es la aprobación nativa de un artefacto de agy (HCD-099).
const agyArtifactApprovedKey = "agy_artifact_approved"

// agyApprovalGateSection es la compuerta HCD que recibe agy al aprobar un
// artefacto: antes de implementar, unidad activa o propuesta confirmada.
// Solo existe en el dialecto agy (HCD-099).
func agyApprovalGateSection(dialect hookDialect, payload map[string]any, lang string) (domain.HookSection, bool) {
	if dialect != dialectAgy || payload[agyArtifactApprovedKey] != true {
		return domain.HookSection{}, false
	}
	return domain.HookSection{Name: "hcd_gate", Priority: domain.HookPriorityPlan, Text: ResolveHint(lang, "agy_plan_approved_gate")}, true
}

// agyPlanCommand reconoce /plan (o /grill-me) solo como comando inicial del
// prompt, como lo escribe agy (lastUserInput empieza por /plan). Una ruta
// como /plan.md o una mención en medio del texto consumían la entrega única
// del método de plan (HCD-101, Q1).
var agyPlanCommand = regexp.MustCompile(`(?i)^\s*/(?:plan|grill-me)(?:$|\s)`)

func cleanAgyArg(s string) string {
	return strings.Trim(strings.TrimSpace(s), "\"")
}

// agyTurnActivity extrae del transcript los archivos y comandos del último
// turno. Una llamada denegada o fallida no cuenta como actividad realizada.
func agyTurnActivity(path string) (files, commands []string) {
	files, commands = []string{}, []string{}
	file, err := os.Open(path)
	if err != nil {
		return files, commands
	}
	defer func() { _ = file.Close() }()
	var pending *agyStep
	apply := func() {
		if pending == nil {
			return
		}
		for _, call := range pending.ToolCalls {
			switch {
			case call.Name == "run_command" && call.Args.CommandLine != "":
				if cmd := cleanAgyArg(call.Args.CommandLine); cmd != "" {
					commands = append(commands, cmd)
				}
			case call.Args.Path != "":
				if p := cleanAgyArg(call.Args.Path); p != "" {
					files = append(files, p)
				}
			}
		}
		pending = nil
	}
	decoder := json.NewDecoder(io.LimitReader(file, agyTranscriptMax))
	for {
		var step agyStep
		if decoder.Decode(&step) != nil {
			apply()
			return files, commands
		}
		switch {
		case step.Type == "USER_INPUT":
			pending, files, commands = nil, []string{}, []string{}
		case len(step.ToolCalls) > 0:
			apply()
			current := step
			pending = &current
		case step.Error != "":
			pending = nil
		default:
			apply()
		}
	}
}

func agyExpandToolEvent(event string) string {
	if event == "PreToolUse" {
		return "pre-tool"
	}
	return "post-tool"
}

func agyToolPayload(event string, ev agyEvent) map[string]any {
	tool, ok := agyToolNames[ev.ToolCall.Name]
	if !ok {
		tool = ev.ToolCall.Name
	}
	content := ev.ToolCall.Args.Content
	if content == "" {
		content = ev.ToolCall.Args.Replacement
	}
	return map[string]any{
		"hook_event_name": event,
		"session_id":      ev.ConversationID,
		"tool_name":       tool,
		"tool_input": map[string]any{
			"command":   cleanAgyArg(ev.ToolCall.Args.CommandLine),
			"file_path": cleanAgyArg(ev.ToolCall.Args.Path),
			"content":   content,
		},
	}
}

// agyDefaultResponse es la respuesta que nunca bloquea: PreToolUse exige
// `decision`, y `allow` conserva la confirmación de permisos del host.
func agyDefaultResponse(event string) []byte {
	if event == "PreToolUse" {
		return []byte(`{"decision":"allow"}`)
	}
	return []byte(`{}`)
}

// agyHookResponse ejecuta el plan y traduce el resultado. Regla de oro de los
// hooks: ante cualquier fallo, responde sin bloquear al agente.
func agyHookResponse(event string, raw []byte, run agyRunner) (response []byte) {
	return agyHookResponseFor(event, raw, false, run)
}

func agyHookResponseFor(event string, raw []byte, subagent bool, run agyRunner) (response []byte) {
	return agyHookResponseWith(event, raw, subagent, run, agyPendingStore{})
}

// agyHookResponseWith es agyHookResponseFor con la cola de contexto
// pendiente. agy no admite texto en PreToolUse: lo que expand aporta ahí (el
// contexto de edición de HCD-028, un aviso) se guarda por conversación y se
// entrega en su siguiente PreInvocation, como hace el plugin de OpenCode.
func agyHookResponseWith(event string, raw []byte, subagent bool, run agyRunner, pending agyPendingStore) (response []byte) {
	response = agyDefaultResponse(event)
	defer func() {
		if recover() != nil {
			response = agyDefaultResponse(event)
		}
	}()
	plan := planAgyHookFor(event, raw, subagent)
	var texts []string
	for _, call := range plan.calls {
		out, err := run(plan.dir, call)
		if err != nil {
			continue
		}
		if text := agyPlainText(out); text != "" {
			texts = append(texts, text)
		}
	}
	var ev agyEvent
	_ = json.Unmarshal(raw, &ev)
	switch event {
	case "PreToolUse":
		for _, text := range texts {
			if !strings.HasPrefix(text, "BLOCK: ") {
				pending.push(plan.dir, ev.ConversationID, text)
			}
		}
	case "PreInvocation":
		texts = append(pending.pop(plan.dir, ev.ConversationID), texts...)
	}
	return renderAgyResponse(event, texts)
}

// agyPendingStore guarda en .memory/ el texto pendiente de cada conversación
// de agy. Best-effort: sin directorio o sin conversación no guarda nada.
type agyPendingStore struct{}

const agyPendingSep = "\n\x1e\n"

func (agyPendingStore) path(dir, conv string) string {
	if dir == "" || conv == "" {
		return ""
	}
	if _, err := os.Stat(filepath.Join(dir, persistence.MemDir)); err != nil {
		return ""
	}
	return filepath.Join(dir, persistence.MemDir, ".agy-pending-"+expandSessionKey(conv))
}

// push añade text a la cola salvo que ya esté: varias ask_question en un
// turno piden el mismo aviso y agy lo recibía repetido (HCD-101, H-02).
func (s agyPendingStore) push(dir, conv, text string) {
	p := s.path(dir, conv)
	if p == "" {
		return
	}
	if data, err := os.ReadFile(p); err == nil {
		for _, queued := range strings.Split(string(data), agyPendingSep) {
			if queued == text {
				return
			}
		}
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	_, _ = f.WriteString(text + agyPendingSep)
	_ = f.Close()
}

func (s agyPendingStore) pop(dir, conv string) []string {
	p := s.path(dir, conv)
	if p == "" {
		return nil
	}
	data, err := os.ReadFile(p)
	_ = os.Remove(p)
	if err != nil {
		return nil
	}
	var out []string
	for _, t := range strings.Split(string(data), agyPendingSep) {
		if t = strings.TrimSpace(t); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// agyPlainText quita el sobre JSON que el primer prompt emite en cualquier
// dialecto: agy solo debe recibir el contexto.
func agyPlainText(out string) string {
	text := strings.TrimSpace(out)
	var envelope struct {
		HookSpecificOutput struct {
			AdditionalContext string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if strings.HasPrefix(text, "{") && json.Unmarshal([]byte(text), &envelope) == nil {
		return strings.TrimSpace(envelope.HookSpecificOutput.AdditionalContext)
	}
	return text
}

func renderAgyResponse(event string, texts []string) []byte {
	switch event {
	case "PreToolUse":
		for _, text := range texts {
			if reason, blocked := strings.CutPrefix(text, "BLOCK: "); blocked {
				out, _ := json.Marshal(map[string]string{"decision": "deny", "reason": reason})
				return out
			}
		}
	case "SessionStart", "PreInvocation":
		if len(texts) == 0 {
			break
		}
		text := strings.Join(texts, "\n\n")
		// En SessionStart, agy 1.4.12 ignora systemMessage si es una cadena.
		step := map[string]any{"ephemeralMessage": text}
		if event == "SessionStart" {
			step = map[string]any{"systemMessage": map[string]string{"systemMessage": text}}
		}
		out, err := json.Marshal(map[string]any{"injectSteps": []any{step}})
		if err == nil {
			return out
		}
	}
	return agyDefaultResponse(event)
}

// runAgyCall relanza este binario en el proyecto: los manejadores de hook
// resuelven la raíz desde el directorio de trabajo y terminan el proceso.
func runAgyCall(ctx context.Context, binary, dir string, call agyCall) (string, error) {
	cmd := exec.CommandContext(ctx, binary, append([]string{"hook"}, call.args...)...)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(call.stdin)
	out, err := cmd.Output()
	return string(out), err
}

// hookAgy implementa `mem hook agy <evento>`.
func hookAgy(args []string) {
	if len(args) == 0 {
		os.Exit(0)
	}
	event := args[0]
	raw, _ := io.ReadAll(io.LimitReader(os.Stdin, expandStdinMax))
	binary, err := os.Executable()
	if err != nil {
		_, _ = os.Stdout.Write(agyDefaultResponse(event))
		os.Exit(0)
	}
	ctx, cancel := context.WithTimeout(context.Background(), agyHookBudget)
	defer cancel()
	subagent := classifyAgySubagent(event, raw, time.Now())
	_, _ = os.Stdout.Write(agyHookResponseFor(event, raw, subagent, func(dir string, call agyCall) (string, error) {
		return runAgyCall(ctx, binary, dir, call)
	}))
}
