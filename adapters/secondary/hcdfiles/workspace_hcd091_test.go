package hcdfiles

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// HCD-091 (H-03): con --porcelain -z un renombrado ocupa dos registros, el
// destino con su estado XY y el origen sin prefijo. GitState debe evaluarlos
// juntos.
func TestHCD091GitStateRenombrados(t *testing.T) {
	cases := []struct {
		name, from, to string
		dirty          bool
	}{
		{"dentro de hcd", "hcd/HCD-001-a.md", "hcd/HCD-001-zz-nuevo.md", false},
		{"código", "src/main.go", "src/main-old.go", true},
		{"de hcd a código", "hcd/HCD-001-a.md", "src/a.md", true},
		{"de código a hcd", "src/main.go", "hcd/main.go", true},
		{"origen corto", "hcd/b", "hcd/HCD-002-b.md", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := gitRepo(t)
			write(t, root, c.from, "contenido idéntico para que git detecte el renombrado\n")
			run(t, root, "git", "add", "-A")
			run(t, root, "git", "commit", "-qm", "base")
			if err := os.MkdirAll(filepath.Dir(filepath.Join(root, c.to)), 0o755); err != nil {
				t.Fatal(err)
			}
			run(t, root, "git", "mv", c.from, c.to)
			st, err := Workspace{Root: root}.GitState(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if st.Dirty != c.dirty {
				t.Fatalf("%s → %s: Dirty=%v, want %v", c.from, c.to, st.Dirty, c.dirty)
			}
		})
	}
}
