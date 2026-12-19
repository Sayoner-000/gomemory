package socratica

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"mem/adapters/primary/console"
	"mem/domain"
)

type socraticaIO struct {
	in       *bufio.Reader
	out, err io.Writer
	tty      bool
	// outScreen/errScreen: out/err is a terminal. Only then is text painted,
	// and stripped of control sequences; a pipe gets the exact bytes, since
	// the original or the approved prompt may be the deliverable (FR-016).
	outScreen, errScreen bool
	ui                   console.UI
	env                  *console.Env
	richIn               io.Reader // retain the terminal fd so Bubble Tea can enable raw mode
}

func (s socraticaIO) printf(format string, args ...any) {
	_, _ = fmt.Fprint(s.out, domain.ProtectText(fmt.Sprintf(format, displayArgs(s.outScreen, args)...)))
}
func (s socraticaIO) errorf(format string, args ...any) {
	_, _ = fmt.Fprint(s.err, domain.ProtectText(fmt.Sprintf(format, displayArgs(s.errScreen, args)...)))
}

// rendered marks text this command already styled (panels), which printf
// passes through. Every other string or error argument is stored, generated or
// provider text and loses its control sequences before reaching the terminal
// (CWE-150); a panel left unmarked only loses its style.
type rendered string

func displayArgs(screen bool, args []any) []any {
	if !screen {
		return args
	}
	out := make([]any, len(args))
	for i, a := range args {
		switch v := a.(type) {
		case rendered:
			out[i] = string(v)
		case string:
			out[i] = domain.StripTerminalControls(v)
		case error:
			out[i] = domain.StripTerminalControls(v.Error())
		default:
			out[i] = a
		}
	}
	return out
}

// readLine returns the next line without its line break; io.EOF ends input.
func (s socraticaIO) readLine() (string, error) {
	line, err := s.in.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func truncateRunes(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
