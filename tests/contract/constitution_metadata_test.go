package main

import (
	"strings"
	"testing"
)

func TestConstitutionMetadata(t *testing.T) {
	body := readAll(t, "../../infrastructure/templates/speckit-constitution-gen.md")
	requireAll(t, body, "**Versión:** 2.4.0")
	lower := strings.ToLower(body)
	for _, banned := range []string{"fecha de corte", "última enmienda"} {
		if strings.Contains(lower, banned) {
			t.Errorf("la plantilla no debe contener %q", banned)
		}
	}
}
