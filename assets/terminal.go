// Package assets contiene los recursos visuales que viajan con el binario.
package assets

import _ "embed"

// Mascota de gomemory en medios bloques (▀ ▄ █) con color propio por píxel.
// Se genera desde el pixel art 48×48 de la mascota; los píxeles vacíos no
// llevan color, así que respeta el fondo de la terminal. Cada archivo .ans
// ya incluye sus secuencias ANSI: se imprime tal cual.
//
// MascotDark y MascotLight usan color de 24 bits; las variantes 256 sirven a
// terminales sin truecolor. Las animaciones separan fotogramas con "---".
var (
	//go:embed terminal/mascota-dark.ans
	MascotDark string
	//go:embed terminal/mascota-light.ans
	MascotLight string
	//go:embed terminal/mascota-dark-256.ans
	MascotDark256 string
	//go:embed terminal/mascota-light-256.ans
	MascotLight256 string
	//go:embed terminal/mascota-dark-anim.ans
	MascotDarkAnim string
	//go:embed terminal/mascota-light-anim.ans
	MascotLightAnim string
)

// ConsoleThemes es la fuente de roles visuales compartida con el instalador TS.
//
//go:embed console-themes.json
var ConsoleThemes []byte
