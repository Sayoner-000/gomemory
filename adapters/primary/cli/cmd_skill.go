package cli

import (
	"fmt"
	"io"
)

// writeBundledSkill exporta contenido embebido sin abrir la memoria del proyecto.
func writeBundledSkill(args []string, out io.Writer) error {
	if len(args) != 1 || args[0] != "gitlab-release" {
		return fmt.Errorf("uso: mem skill gitlab-release")
	}
	body := embeddedTemplate("gitlab-release/SKILL.md")
	if body == "" {
		return fmt.Errorf("no se encontró la skill embebida gitlab-release")
	}
	_, err := io.WriteString(out, body)
	return err
}
