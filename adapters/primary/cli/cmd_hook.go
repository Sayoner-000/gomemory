package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"mem/domain"
)

// hookContext encapsula el estado de una sola invocación de `mem hook`
// (dependencias, buffer de stdin leído una sola vez y código de salida) para
// eliminar variables globales mutables y llamadas a os.Exit dentro de los
// handlers (HCD-114).
type hookContext struct {
	deps      *Deps
	stdinSrc  io.Reader // nil => os.Stdin (solo cuando llega por pipe)
	stdin     []byte
	stdinRead bool
	exitCode  int
}

func newHookContext(deps *Deps) *hookContext {
	return &hookContext{deps: deps}
}

// CmdHook es el entrypoint portable de los hooks de agentes.
//
// Reemplaza los scripts bash + curl (session-start.sh, session-stop.sh,
// post-compaction.sh, user-prompt-submit.sh) por un único binario que habla
// directo a los repositorios, sin servidor HTTP ni dependencias de shell.
// Funciona igual en Linux, macOS y Windows.
//
// Regla de oro: un hook NUNCA debe abortar el arranque del agente. Ante
// cualquier error se sale con código 0 y, como mucho, sin salida.
func CmdHook(deps *Deps, args []string) {
	if code := newHookContext(deps).dispatch(args); code != 0 {
		os.Exit(code)
	}
}

func (hc *hookContext) dispatch(args []string) int {
	if len(args) == 0 {
		// Sin evento: no romper nada.
		return 0
	}

	if reentryGuardedEvents[args[0]] {
		if hc.dropDuplicate(args[0], args[1:]) {
			return hc.exitCode
		}
		// Los handlers protegidos retornan a dispatch: publicamos el recibo solo
		// tras completarlos y liberamos el lock al salir.
		defer func() { releaseHookLockForEvent(hc.deps, args[0], hc.readStdinRaw()) }()
	}

	switch args[0] {
	case "session-start":
		hc.hookSessionStart(args[1:])
	case "session-end":
		hc.hookSessionEnd()
	case "pre-compact":
		hc.hookPreCompact()
	case "post-compact":
		hc.hookPostCompact()
	case "compaction-context":
		hc.hookCompactionContext()
	case "compact-summary":
		hc.hookCompactSummary(args[1:])
	case "user-prompt-submit":
		hc.hookUserPromptSubmit(args[1:])
	case "nudge":
		hc.hookNudge(args[1:])
	case "octopus-delegation-policy":
		hookOctopusDelegationPolicy(hc.deps, args[1:])
	case "channel-fired":
		hookChannelActivity(hc.deps, args[1:], "")
	case "channel-error":
		hookChannelActivity(hc.deps, args[1:], firstOr(args, 4, "fallo sin descripción"))
	case "turn-end":
		hc.hookTurnEnd(args[1:])
	case "subagent-start":
		hc.hookSubagentStart(args[1:])
	case "subagent-stop":
		hc.hookSubagentStop(args[1:])
	case "plan-approved":
		hc.hookPlanApproved()
	case "plan-guard":
		hc.hookPlanGuard(args[1:])
	case "plan-entered":
		hc.hookPlanEntered(args[1:])
	case "socratica-decide":
		hc.hookSocraticaDecide()
	case "prompt":
		hc.hookPrompt()
	case "agent-notice":
		hc.hookAgentNotice()
	case "tool-output":
		hookToolOutput(hc.deps, args[1:])
	case "expand":
		hookExpand(hc.deps, args[1:])
	case "agy":
		hookAgy(args[1:])
	default:
		// Evento desconocido: salida vacía, sin error.
		return 0
	}
	if reentryGuardedEvents[args[0]] {
		markHookCompletedForEvent(hc.deps, args[0], hc.readStdinRaw())
	}
	return hc.exitCode
}

// reentryGuardedEvents son los eventos que inyectan contexto o escriben estado
// y que Claude Code duplica cuando los hooks están en ambos ámbitos.
var reentryGuardedEvents = map[string]bool{
	"session-start":      true,
	"user-prompt-submit": true,
	"turn-end":           true,
	"subagent-start":     true,
	"subagent-stop":      true,
}

// dropDuplicate termina en silencio la invocación que duplica a otra del mismo
// evento todavía en curso (feature 035, FR-002), con la salida neutra de su
// dialecto: Codex exige JSON incluso para callar.
func (hc *hookContext) dropDuplicate(event string, args []string) bool {
	root, err := hc.deps.ProjectRepo.FindRoot()
	if err != nil {
		return false
	}
	// Solo hay duplicados si el evento está registrado en ambos ámbitos de
	// Claude Code; sin eso, la guarda no cuesta nada.
	if !hookRegisteredTwice(root, event) {
		return false
	}
	if !acquireHookLock(root, event, hc.readStdinRaw()) {
		// El lock permanece durante el handler; una ejecución rápida espera lo
		// mínimo para que alcance a llegar su gemela paralela.
		holdHookLock()
		return false
	}
	dialect := dialectClaude
	if v := emitFlagValue(args); isKnownDialect(v) {
		dialect = hookDialect(v)
	}
	if event == "session-start" {
		dialect = sessionStartDialect(args, os.Getenv)
	}
	recordGuard(hc.deps, agentOfDialect(dialect), domain.GuardDuplicateDropped, event)
	switch {
	case event == "user-prompt-submit":
		hc.emit(renderPromptContext(dialect, ""))
	case event == "subagent-start", dialect == dialectJSON:
		fmt.Print("{}")
	}
	return true
}

// emit escribe la salida ya traducida a un dialecto (hook_dialect.go) y anota
// el código de salida en el contexto del hook para que CmdHook lo aplique al
// volver.
func (hc *hookContext) emit(out hookRenderedOutput) {
	writeHookOutput(out)
	hc.exitCode = out.exitCode
}

func writeHookOutput(out hookRenderedOutput) {
	if out.stdout != "" {
		fmt.Print(out.stdout)
	}
	if out.stderr != "" {
		fmt.Fprint(os.Stderr, out.stderr)
	}
}

// firstOr devuelve el argumento en la posición dada, o un valor por defecto.
func firstOr(args []string, i int, def string) string {
	if len(args) > i && strings.TrimSpace(args[i]) != "" {
		return args[i]
	}
	return def
}
