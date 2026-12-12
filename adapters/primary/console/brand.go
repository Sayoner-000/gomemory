package console

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
)

// PrintBrand presenta la identidad del comando solo en terminales humanas.
func PrintBrand(command string) {
	printBrand(os.Stdout, DetectEnv(), command)
}

func visualTerminal(e Env) bool {
	return e.StdoutTTY && e.Getenv != nil && e.Getenv("CI") == ""
}

func animatedTerminal(e Env) bool {
	return styledTerminal(e) && e.Width >= minRichWidth && e.Getenv("GOMEMORY_NO_MOTION") == "" && e.Getenv("GOMEMORY_REDUCED_MOTION") == ""
}

func styledTerminal(e Env) bool {
	return visualTerminal(e) && e.Getenv("TERM") != "dumb" && e.Getenv("NO_COLOR") == "" && e.Width >= 40
}

func printBrand(out io.Writer, e Env, command string) {
	if !visualTerminal(e) {
		return
	}
	layout := NewLayout(e)
	if !styledTerminal(e) || e.Width < 78 || (command != "help" && command != "install" && command != "welcome") {
		_, _ = fmt.Fprintln(out, "\n"+layout.Banner(command)+"\n")
		return
	}
	palette := Theme(e.Getenv)
	_, _ = fmt.Fprintln(out)
	lines := mascot(e, palette)
	// La animación acompaña solo a los momentos de bienvenida; la ayuda no espera.
	var frames [][]string
	if animatedTerminal(e) && (command == "install" || command == "welcome") {
		frames = mascotFrames(e, palette)
	}
	if len(frames) > 0 {
		lines = frames[0]
	}
	markWidth := 0
	for _, set := range append(frames, lines) {
		for _, line := range set {
			markWidth = max(markWidth, ansi.StringWidth(line))
		}
	}
	draw := func(lines []string, clear string) {
		// El texto acompaña al centro vertical de la mascota.
		headerRow := max(len(lines)/2-1, 0)
		for i, line := range lines {
			text := ""
			switch i {
			case headerRow:
				text = layout.Header("Memoria persistente")
			case headerRow + 2:
				text = layout.Muted("Para agentes de código")
			}
			_, _ = fmt.Fprintln(out, clear+"  "+line+"\x1b[0m"+strings.Repeat(" ", markWidth-ansi.StringWidth(line)+4)+text)
		}
	}
	draw(lines, "")
	// Una vuelta completa que termina en la pose inicial.
	for i := 1; i <= len(frames) && len(frames) > 1; i++ {
		time.Sleep(mascotFrameDelay)
		frame := frames[i%len(frames)]
		_, _ = fmt.Fprintf(out, "\x1b[%dA", len(frame))
		draw(frame, "\r\x1b[2K")
	}
	_, _ = fmt.Fprintln(out, "\n"+layout.Banner(command)+"\n")
}
