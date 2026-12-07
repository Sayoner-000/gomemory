package domain

import "testing"

func TestInstinctCanonicalCommandKey(t *testing.T) {
	for _, tt := range []struct{ command, key, label string }{
		{"cp borrador destino", "cmd:cp", "cp"},
		{"cp otro destino", "cmd:cp", "cp"},
		{"go test /tmp/private-fixture -run sentinel", "cmd:go-test", "go test"},
		{"go confidential-package", "cmd:go", "go"},
		{"git confidential-argument", "cmd:git", "git"},
	} {
		if got := ObservationKey(tt.command); got != tt.key {
			t.Errorf("key for %q = %q, want %q", tt.command, got, tt.key)
		}
		if got := ObservationLabel(tt.command); got != tt.label {
			t.Errorf("label for %q = %q, want %q", tt.command, got, tt.label)
		}
	}
}
