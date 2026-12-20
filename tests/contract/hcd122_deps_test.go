package main

import (
	"strings"
	"testing"
)

// HCD-122: every new or updated dependency is validated openly, without an API
// key: anonymous Context7 plus the public registry command of its ecosystem.
// The Constitution declares it, the Playbook turns it into HCD-DEPS-01, and
// /hcd-define and /hcd-fusion apply it.
func TestHCDDeps(t *testing.T) {
	const base = "../../infrastructure/templates/"
	require := func(t *testing.T, body string, guards ...string) {
		t.Helper()
		for _, guard := range guards {
			if !strings.Contains(body, guard) {
				t.Errorf("falta %q", guard)
			}
		}
	}
	section := func(t *testing.T, body, start, end string) string {
		t.Helper()
		_, rest, found := strings.Cut(body, start)
		if !found {
			t.Fatalf("falta la sección %q", start)
		}
		rest, _, _ = strings.Cut(rest, end)
		return rest
	}

	t.Run("constitucion", func(t *testing.T) {
		body := readAll(t, base+"speckit-constitution-gen.md")
		require(t, body, "**Versión:** 2.4.0")
		policy := section(t, body, "### Política Context7", "\n### Cadencia")
		require(t, policy, "#### Validación abierta", "sin clave", "`ctx7`", "429",
			"go list -m -u", "npm view", "pip index versions", "mvn versions:display-dependency-updates",
			"HCD-DEPS-01")
	})

	t.Run("playbook", func(t *testing.T) {
		body := readAll(t, base+"hcd/hcd-playbook.md")
		rule := section(t, body, "### HCD-DEPS-01. Vigencia de librerías", "\n## ")
		require(t, rule, "Context7", "sin clave", "registro", "manifiesto", "lockfile", "§0")
		require(t, body, "| §0 | HCD-DEPS-01 |")
	})

	t.Run("skills", func(t *testing.T) {
		require(t, readAll(t, base+"hcd/hcd-define/SKILL.md"), "HCD-DEPS-01", "Context7")
		require(t, readAll(t, base+"hcd/hcd-fusion/SKILL.md"), "HCD-DEPS-01")
	})
}
