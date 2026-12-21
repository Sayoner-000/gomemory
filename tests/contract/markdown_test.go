package main

import (
	"strings"
	"testing"
)

func requireAll(t *testing.T, body string, guards ...string) {
	t.Helper()
	for _, guard := range guards {
		if !strings.Contains(body, guard) {
			t.Errorf("falta %q", guard)
		}
	}
}

// Templates use ATX headings. Keep nested sections, never the next peer.
func requireSection(t *testing.T, body, heading string) string {
	t.Helper()
	level := strings.IndexByte(heading, ' ')
	lines := strings.Split(body, "\n")
	start := -1
	for i, line := range lines {
		if start < 0 {
			if line == heading || strings.HasPrefix(line, heading+" ") {
				start = i + 1
			}
			continue
		}
		depth := len(line) - len(strings.TrimLeft(line, "#"))
		if depth > 0 && depth <= level && strings.HasPrefix(line[depth:], " ") {
			return strings.Join(lines[start:i], "\n")
		}
	}
	if start < 0 {
		t.Fatalf("falta la sección %q", heading)
	}
	return strings.Join(lines[start:], "\n")
}

func TestRequireSection(t *testing.T) {
	body := "### 10. Otra\n### 1. Inicio\n#### Hija\ndato\n### 2. Vecina\nfuera"
	if got := requireSection(t, body, "### 1."); got != "#### Hija\ndato" {
		t.Fatalf("sección incorrecta: %q", got)
	}
}
