package cli

import (
	"database/sql"
	"encoding/json"
	"strings"
	"testing"

	"mem/adapters/secondary/persistence"
	"mem/domain"
)

// HCD-087 (Q2): mem doctor cuenta la divergencia del índice de búsqueda como
// problema y --fix la repara.

func doctorConIndiceRoto(t *testing.T) (*Deps, *sql.DB) {
	t.Helper()
	root := t.TempDir()
	db, err := persistence.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	id, err := persistence.InsertMemory(db, &domain.Memory{Project: "proj", Type: domain.Decision, Title: "Sintética", Content: "termdoctorqx"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM memory_search WHERE rowid = ?`, id); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOMEMORY_DATA_HOME", t.TempDir())
	t.Setenv("NO_COLOR", "1")
	orig := collectDoctor
	collectDoctor = func(d *Deps, r string) doctorState {
		return withSearchIndex(doctorState{deps: d, root: r}, d)
	}
	t.Cleanup(func() { collectDoctor = orig })
	return &Deps{Root: root, Project: "proj", MaintenanceRepo: persistence.NewMaintenanceRepository(db, persistence.DbPath(root))}, db
}

func encontrada(t *testing.T, db *sql.DB) bool {
	t.Helper()
	mems, err := persistence.SearchMemories(db, "proj", "termdoctorqx", 5)
	if err != nil {
		t.Fatal(err)
	}
	return len(mems) == 1
}

func TestDoctorSearchIndex(t *testing.T) {
	deps, db := doctorConIndiceRoto(t)
	for range 2 { // el diagnóstico no repara: la segunda vez ve lo mismo
		out := captureStdout(t, func() { CmdDoctor(deps, []string{"--json"}) })
		var m struct {
			Problems    int `json:"problems"`
			SearchIndex struct {
				Divergent int64 `json:"divergent"`
			} `json:"search_index"`
		}
		if err := json.Unmarshal([]byte(out), &m); err != nil {
			t.Fatalf("JSON inválido: %v\n%s", err, out)
		}
		if m.SearchIndex.Divergent != 1 || m.Problems != 1 {
			t.Fatalf("search_index.divergent=%d problems=%d, se esperaban 1 y 1:\n%s", m.SearchIndex.Divergent, m.Problems, out)
		}
	}
	if encontrada(t, db) {
		t.Error("el diagnóstico no debe reparar el índice")
	}
	if out := captureStdout(t, func() { CmdDoctor(deps, nil) }); !strings.Contains(out, "índice de búsqueda") {
		t.Errorf("falta la fila del índice de búsqueda:\n%s", out)
	}
}

func TestDoctorFix_ReparaIndiceDeBusqueda(t *testing.T) {
	deps, db := doctorConIndiceRoto(t)
	out := captureStdout(t, func() { CmdDoctor(deps, []string{"--fix", "--yes", "--json"}) })
	var m struct {
		Fixes struct {
			Acciones []struct {
				Comando   string `json:"comando"`
				Resultado string `json:"resultado"`
			} `json:"acciones"`
			ProblemasDespues int `json:"problemas_despues"`
		} `json:"fixes"`
	}
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatalf("JSON inválido: %v\n%s", err, out)
	}
	if len(m.Fixes.Acciones) != 1 || m.Fixes.Acciones[0].Resultado != fixApplied || m.Fixes.ProblemasDespues != 0 {
		t.Fatalf("--fix debía reparar el índice y dejar 0 problemas:\n%s", out)
	}
	if !encontrada(t, db) {
		t.Error("tras --fix la memoria debía encontrarse")
	}
}
