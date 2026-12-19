package socratica

import (
	"bufio"
	"bytes"
	"context"
	"flag"
	"os"
	"strings"

	"github.com/charmbracelet/x/term"

	"mem/adapters/primary/cli/clikit"
	"mem/adapters/primary/console"
	"mem/application/ports"
	"mem/application/usecases"
	"mem/domain"
)

// socraticaPromptMax acota el prompt leído por stdin con `refine -`.
const socraticaPromptMax = 1 << 20

// Exit codes of `mem socratica` (contracts/cli.md).
const (
	socraticaExitOK          = 0
	socraticaExitUsage       = 1
	socraticaExitNoGenerator = 2
	socraticaExitStorage     = 3
)

// socraticaIO is the terminal of one invocation; tests inject it. Without a

// Run implements one `mem socratica` invocation and returns its process code.
func Run(deps *clikit.Deps, args []string) int {
	tty := term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd())
	sio := socraticaIO{in: bufio.NewReader(os.Stdin), out: os.Stdout, err: os.Stderr, tty: tty, richIn: os.Stdin,
		outScreen: term.IsTerminal(os.Stdout.Fd()), errScreen: term.IsTerminal(os.Stderr.Fd())}
	env := console.DetectEnv()
	sio.env = &env
	switch console.DetectMode(env, false) {
	case console.ModeRich:
		sio.ui = console.NewRich(os.Stdin, sio.out)
	case console.ModePlain:
		sio.ui = console.NewPlain(sio.in, sio.out)
	}
	return runSocratica(deps, args, sio)
}

func runSocratica(deps *clikit.Deps, args []string, sio socraticaIO) int {
	if deps.Socratica == nil {
		sio.errorf("Socratica no está disponible: el proyecto no tiene memoria inicializada (mem init).\n")
		return socraticaExitStorage
	}
	// Invalid settings fail before touching the database or a generator.
	if _, err := deps.Socratica.ValidatedSettings(); err != nil {
		sio.errorf("Error: %v\n", err)
		return socraticaExitUsage
	}
	if len(args) == 0 {
		sio.errorf("Uso: mem socratica refine|history|on|off|status|pending|private\n")
		return socraticaExitUsage
	}
	c := &socraticaCmd{deps: deps, u: deps.Socratica, sio: sio, ctx: context.Background()}
	// Reuse the report panels for short human-facing actions. Streaming flows
	// and machine output keep their own writers and terminal ownership.
	if sio.tty && sio.env != nil && args[0] != "refine" {
		report := true
		for _, a := range args[1:] {
			if a == "--json" || strings.HasPrefix(a, "--json=") || a == "--resume" || a == "--cancel" || a == "--show" || strings.HasPrefix(a, "--resume=") || strings.HasPrefix(a, "--cancel=") || strings.HasPrefix(a, "--show=") {
				report = false
			}
		}
		if report {
			var body bytes.Buffer
			c.sio.out = &body
			defer func() {
				layout := console.NewLayout(*sio.env)
				// body was written through printf, so its content is already safe.
				sio.printf("%s\n", rendered(layout.Panel("Socratica · "+domain.StripTerminalControls(args[0]), "", "", strings.Split(strings.TrimSpace(body.String()), "\n"))))
			}()
		}
	}
	switch args[0] {
	case "refine":
		return c.refine(args[1:])
	case "history":
		return c.history(args[1:])
	case "on", "off":
		return c.toggle(args[0] == "on", args[1:])
	case "status":
		return c.status()
	case "pending":
		return c.pending(args[1:])
	case "private":
		return c.private(args[1:])
	}
	sio.errorf("Error: subcomando desconocido %q\n", args[0])
	return socraticaExitUsage
}

type socraticaCmd struct {
	deps *clikit.Deps
	u    *usecases.SocraticaFlow
	sio  socraticaIO
	ctx  context.Context
	// launcher is ExecLauncher, or PrintLauncher with --print.
	launcher  ports.AgentLauncher
	printOnly bool
}

func (c *socraticaCmd) flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet("mem socratica "+name, flag.ContinueOnError)
	fs.SetOutput(c.sio.err)
	return fs
}
