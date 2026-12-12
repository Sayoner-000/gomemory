package console

import (
	"bytes"
	"strconv"
	"strings"
	"testing"

	"mem/assets"

	"github.com/charmbracelet/x/ansi"
)

func mascotEnv(width int, env map[string]string) Env {
	return Env{StdoutTTY: true, Width: width, Getenv: func(k string) string { return env[k] }}
}

func TestMascotaSegunTemaYProfundidadDeColor(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  map[string]string
		want string
	}{
		{"oscuro truecolor", map[string]string{"COLORTERM": "truecolor"}, assets.MascotDark},
		{"claro truecolor", map[string]string{"COLORTERM": "24bit", "GOMEMORY_THEME": "light"}, assets.MascotLight},
		{"windows terminal", map[string]string{"WT_SESSION": "1"}, assets.MascotDark},
		{"oscuro 256", nil, assets.MascotDark256},
		{"claro 256", map[string]string{"GOMEMORY_THEME": "light"}, assets.MascotLight256},
		{"matrix usa la oscura", map[string]string{"GOMEMORY_THEME": "matrix", "COLORTERM": "truecolor"}, assets.MascotDark},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := mascotEnv(90, tc.env)
			got := strings.Join(mascot(e, Theme(e.Getenv)), "\n")
			if got != strings.TrimSuffix(tc.want, "\n") {
				t.Fatalf("mascota inesperada para %s", tc.name)
			}
		})
	}
}

func TestMascotaSinEmojisYConPaletaCorrecta(t *testing.T) {
	for name, art := range map[string]string{"dark": assets.MascotDark, "light": assets.MascotLight} {
		if !strings.Contains(art, "\x1b[38;2;") || strings.Contains(art, "\x1b[38;5;") {
			t.Errorf("%s: la versión truecolor no usa color de 24 bits", name)
		}
		for _, r := range ansi.Strip(art) {
			if r != ' ' && r != '\n' && r != '▀' && r != '▄' && r != '█' {
				t.Fatalf("%s: carácter fuera de los medios bloques: %q", name, r)
			}
		}
	}
	if !strings.Contains(assets.MascotDark256, "\x1b[38;5;") || strings.Contains(assets.MascotDark256, "\x1b[38;2;") {
		t.Error("la variante 256 usa color de 24 bits")
	}
}

func TestFotogramasConMismaAlturaYAncho(t *testing.T) {
	for _, theme := range []string{"dark", "light"} {
		e := mascotEnv(90, map[string]string{"COLORTERM": "truecolor", "GOMEMORY_THEME": theme})
		frames := mascotFrames(e, Theme(e.Getenv))
		if len(frames) != 9 {
			t.Fatalf("%s: %d fotogramas, se esperaban 9", theme, len(frames))
		}
		for i, f := range frames {
			if len(f) != len(frames[0]) {
				t.Errorf("%s: el fotograma %d tiene %d filas y el primero %d", theme, i, len(f), len(frames[0]))
			}
		}
	}
	if mascotFrames(mascotEnv(90, nil), Theme(func(string) string { return "" })) != nil {
		t.Error("en 256 colores no debe animarse")
	}
}

func TestAnimacionDeBienvenidaCabeYVuelveALaPoseInicial(t *testing.T) {
	previous := mascotFrameDelay
	defer func() { mascotFrameDelay = previous }()
	mascotFrameDelay = 0
	e := mascotEnv(80, map[string]string{"COLORTERM": "truecolor"})
	var out bytes.Buffer
	printBrand(&out, e, "welcome")
	frames := mascotFrames(e, Theme(e.Getenv))
	up := "\x1b[" + strconv.Itoa(len(frames[0])) + "A"
	if n := strings.Count(out.String(), up); n != len(frames) {
		t.Fatalf("se redibujaron %d fotogramas, se esperaban %d", n, len(frames))
	}
	for _, line := range strings.Split(out.String(), "\n") {
		if ansi.StringWidth(line) > 80 {
			t.Errorf("línea desbordada: %q", ansi.Strip(line))
		}
	}
	last := out.String()[strings.LastIndex(out.String(), up)+len(up):]
	if !strings.Contains(last, frames[0][len(frames[0])/2]) {
		t.Error("la animación no termina en la pose inicial")
	}
	if !strings.Contains(ansi.Strip(out.String()), "Memoria persistente") {
		t.Error("falta el texto junto a la mascota")
	}
}

func TestAyudaNoAnima(t *testing.T) {
	e := mascotEnv(80, map[string]string{"COLORTERM": "truecolor"})
	var out bytes.Buffer
	printBrand(&out, e, "help")
	if strings.Contains(out.String(), "\x1b[2K") {
		t.Fatal("la ayuda no debe esperar a una animación")
	}
}
