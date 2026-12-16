package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestHCD110Skills(t *testing.T) {
	paths, err := filepath.Glob("../../infrastructure/templates/hcd/*/SKILL.md")
	if err != nil || len(paths) < 10 {
		t.Fatalf("skills: %v (%d)", err, len(paths))
	}
	var chars, common int
	for _, path := range paths {
		body := readAll(t, path)
		chars += utf8.RuneCountInString(body)
		common += strings.Count(body, "## Reglas comunes")
		name := filepath.Base(filepath.Dir(path))
		t.Run(name, func(t *testing.T) {
			if strings.Contains(body, "Al empezar, ejecuta `mem hcd show") {
				t.Error("consulta incondicional al entrar")
			}
			guards := []string{"Reglas comunes", "`hcd`", "si no están en contexto"}
			switch name {
			case "hcd":
				guards = []string{"respuesta vigente", "cambios externos", "tres bloques", "sin saltar estados"}
			case "hcd-close":
				guards = append(guards, "análisis vigente", "work_revision", "CRITICAL", "--quote")
			case "hcd-verify":
				guards = append(guards, "--stale", "sigue con `/hcd-close`")
			}
			for _, guard := range guards {
				if !strings.Contains(body, guard) {
					t.Errorf("falta %q", guard)
				}
			}
		})
	}
	t.Logf("%d caracteres, %d bloques comunes", chars, common)
	if common != 1 {
		t.Errorf("se esperaba una sola definición de reglas comunes, hay %d", common)
	}
}

func TestHCD110Release(t *testing.T) {
	body := readAll(t, "../../skills/gitlab-release/SKILL.md")
	if body != readAll(t, "../../infrastructure/templates/gitlab-release/SKILL.md") {
		t.Fatal("copia distribuida distinta")
	}
	for _, guard := range []string{"Solo si la base", "política efectiva", "mismo contenido", "mismo entorno", "no sustituye el CI", "Resumen por excepciones", "cierre vigente"} {
		if !strings.Contains(body, guard) {
			t.Errorf("falta %q", guard)
		}
	}
	for name, steps := range map[string][]string{
		"integrar": {"Consulta temprana de CI", "Cierre antes del commit", "--match-head-commit", "Si solo se pidió integrar, termina"},
		"publicar": {"Prepara la versión antes del primer push", "Cierre antes del commit", "gh pr checks", "--match-head-commit", "push a la rama destino para ese SHA", "autorización explícita para publicar", "git tag -a", "Verifica los bytes publicados"},
	} {
		t.Run(name, func(t *testing.T) {
			rest := body
			for _, step := range steps {
				_, after, ok := strings.Cut(rest, step)
				if !ok {
					t.Fatalf("paso ausente o desordenado: %s", step)
				}
				rest = after
			}
		})
	}
}

// Replay the historical sample without running any commands from the documents.
func TestHCD110Evidence(t *testing.T) {
	paths, err := filepath.Glob("../../hcd/HCD-10[3-9]-*.md")
	if err != nil || len(paths) != 7 {
		t.Fatalf("muestra histórica: %v (%d)", err, len(paths))
	}
	var current, repeated, changed int
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		final := map[string]string{}
		lines := strings.Split(string(data), "\n")
		for i := len(lines) - 1; i >= 0; i-- {
			fields := strings.SplitN(lines[i], " · ", 5)
			if len(fields) != 5 || fields[2] != "verde" {
				continue
			}
			cmd, _, _ := strings.Cut(fields[4], "` (salida")
			switch fields[3] {
			case "vigente":
				current++
				final[fields[1]] = cmd
			case "caducada":
				if final[fields[1]] == cmd {
					repeated++
				} else {
					changed++
				}
			}
		}
	}
	t.Logf("vigentes=%d caducadas con mismo comando=%d con cambio=%d", current, repeated, changed)
	if current != 32 || repeated != 27 || changed != 1 {
		t.Fatal("revisar la clasificación de la muestra")
	}
}

// Test-only experiment: compare a cached green with a full check after a change.
// Only an explicitly disjoint edit can keep the cached result.
func TestHCD110Selective(t *testing.T) {
	for _, tc := range []struct {
		name, modified                  string
		complete, sameInputs, wantRerun bool
	}{
		{"directo", "source", true, true, true},
		{"transitivo", "dependency", true, true, true},
		{"cambio global", "go.mod", true, true, true},
		{"cobertura parcial", "docs", false, true, true},
		{"otro entorno", "docs", true, false, true},
		{"desconocido", "generator", true, true, true},
		{"independiente", "docs", true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"source": "v1", "dependency": "v1", "go.mod": "v1", "docs": "v1"}
			check := func() bool {
				return files["source"] == files["dependency"] && files["go.mod"] == "v1" && tc.sameInputs
			}
			cached := true // baseline with the original environment
			files[tc.modified] = "v2"
			rerun := !tc.complete || !tc.sameInputs || tc.modified != "docs"
			if rerun {
				cached = check()
			}
			if cached != check() {
				t.Fatal("el resultado selectivo difiere de la comprobación completa")
			}
			if rerun != tc.wantRerun {
				t.Fatalf("revalidar=%t", rerun)
			}
		})
	}
}
