package main

import (
	"strings"
	"testing"
)

func TestHCDDeps(t *testing.T) {
	const base = "../../infrastructure/templates/"
	t.Run("constitucion", func(t *testing.T) {
		body := readAll(t, base+"speckit-constitution-gen.md")
		policy := requireSection(t, body, "### Política Context7")
		open := requireSection(t, policy, "#### Validación abierta")
		requireAll(t, open, "sin clave", "`ctx7`", "429 o no está disponible",
			"go list -m -u", "npm view", "pip index versions", "mvn versions:display-dependency-updates",
			"HCD-DEPS-01")
	})

	t.Run("playbook", func(t *testing.T) {
		body := readAll(t, base+"hcd/hcd-playbook.md")
		rule := requireSection(t, body, "### HCD-DEPS-01. Vigencia de librerías")
		requireAll(t, body, "| §0 | HCD-DEPS-01 |")
		for field, guards := range map[string][]string{
			"Descripción":  {"dependencia", "§0"},
			"Ámbito":       {"manifiesto", "lockfile"},
			"Comprobación": {"review"},
			"Evidencia":    {"Antecedentes e impacto", "librería", "versión estable", "comando de registro ejecutado", "identificador de Context7", "motivo de indisponibilidad", "429"},
			"Excepción":    {"Política Context7", "§0"},
		} {
			t.Run(field, func(t *testing.T) {
				line := dependencyField(rule, field)
				requireAll(t, line, guards...)
				for _, guard := range guards {
					incomplete := strings.ReplaceAll(line, guard, "")
					mutated := strings.Replace(rule, line, incomplete, 1)
					if strings.Contains(dependencyField(mutated, field), guard) {
						t.Errorf("se aceptó %s sin %q", field, guard)
					}
				}
				without := strings.Replace(rule, line, "", 1)
				if dependencyField(without, field) != "" {
					t.Errorf("se aceptó la regla sin %s", field)
				}
			})
		}
	})

	t.Run("skills", func(t *testing.T) {
		for _, skill := range []string{"hcd-define", "hcd-fusion"} {
			body := readAll(t, base+"hcd/"+skill+"/SKILL.md")
			requireAll(t, body, "HCD-DEPS-01")
			for _, line := range strings.Split(body, "\n") {
				if !strings.Contains(line, "HCD-DEPS-01") || !strings.Contains(line, "Context7") {
					continue
				}
				t.Errorf("%s debe remitir a la regla sin repetir la política", skill)
			}
		}
	})
}

func dependencyField(rule, name string) string {
	for _, line := range strings.Split(rule, "\n") {
		if strings.HasPrefix(line, name+": ") {
			return line
		}
	}
	return ""
}
