package console

import (
	"strings"
	"time"

	"mem/assets"
)

// mascotFrameDelay sigue el ritmo del GIF original de la mascota (120 ms).
var mascotFrameDelay = 120 * time.Millisecond

// trueColor detecta terminales con color de 24 bits. Sin pista fiable se
// asume 256 colores, que se ven bien en cualquier terminal moderna.
func trueColor(getenv func(string) string) bool {
	if getenv == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(getenv("COLORTERM"))) {
	case "truecolor", "24bit":
		return true
	}
	if getenv("WT_SESSION") != "" { // Windows Terminal no exporta COLORTERM
		return true
	}
	switch getenv("TERM_PROGRAM") {
	case "iTerm.app", "WezTerm", "vscode", "ghostty":
		return true
	}
	return false
}

// mascot devuelve la mascota estática para el tema y la profundidad de color.
// Matrix usa la versión oscura: la mascota conserva sus colores de marca.
func mascot(e Env, p Palette) []string {
	light := p.Name == "light"
	switch {
	case trueColor(e.Getenv) && light:
		return splitLines(assets.MascotLight)
	case trueColor(e.Getenv):
		return splitLines(assets.MascotDark)
	case light:
		return splitLines(assets.MascotLight256)
	default:
		return splitLines(assets.MascotDark256)
	}
}

// mascotFrames devuelve los fotogramas de la animación. Solo existen en
// truecolor; en 256 colores se muestra la mascota estática.
func mascotFrames(e Env, p Palette) [][]string {
	if !trueColor(e.Getenv) {
		return nil
	}
	anim := assets.MascotDarkAnim
	if p.Name == "light" {
		anim = assets.MascotLightAnim
	}
	var frames [][]string
	for _, frame := range strings.Split(strings.TrimSuffix(anim, "\n"), "\n---\n") {
		frames = append(frames, strings.Split(frame, "\n"))
	}
	return frames
}

func splitLines(s string) []string {
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}
