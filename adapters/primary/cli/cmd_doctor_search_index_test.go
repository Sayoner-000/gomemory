package cli

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"mem/adapters/secondary/persistence"
	"mem/application/ports"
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

type indiceNoVerificable struct {
	ports.MaintenanceRepository
	writeAttempts int
}

func (r *indiceNoVerificable) ReconcileSearchIndex(_ context.Context, _ string, dryRun bool) (int64, error) {
	if !dryRun {
		r.writeAttempts++
	}
	return 0, errors.New("SYNTH-DB-LOCK")
}

func doctorConErrorDeIndice(t *testing.T, root string) (*Deps, *indiceNoVerificable) {
	t.Helper()
	repo := &indiceNoVerificable{}
	orig := collectDoctor
	collectDoctor = func(d *Deps, r string) doctorState {
		return withSearchIndex(doctorState{deps: d, root: r}, d)
	}
	t.Cleanup(func() { collectDoctor = orig })
	return &Deps{Root: root, Project: "proj", MaintenanceRepo: repo}, repo
}

func TestDoctorStrict_IndiceNoVerificable(t *testing.T) {
	const childEnv = "TEST_DOCTOR_STRICT_INDEX_ROOT"
	if root := os.Getenv(childEnv); root != "" {
		deps, _ := doctorConErrorDeIndice(t, root)
		CmdDoctor(deps, []string{"--strict", "--json"})
		return
	}
	root := t.TempDir()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "-test.run=^TestDoctorStrict_IndiceNoVerificable$")
	cmd.Env = append(os.Environ(), childEnv+"="+root, "GOMEMORY_DATA_HOME="+t.TempDir())
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("--strict: se esperaba código 1, error=%v, salida:\n%s", err, out)
	}
	var report doctorReportJSON
	if err := json.Unmarshal(out, &report); err != nil {
		t.Fatalf("JSON inválido: %v\n%s", err, out)
	}
	if report.Problems != 1 || report.SearchIndex == nil || report.SearchIndex.Error != "SYNTH-DB-LOCK" || report.SearchIndex.Divergent != 0 {
		t.Fatalf("se esperaba un problema sin divergencia demostrada:\n%s", out)
	}
}

func TestDoctorFix_IndiceNoVerificable(t *testing.T) {
	t.Setenv("GOMEMORY_DATA_HOME", t.TempDir())
	deps, repo := doctorConErrorDeIndice(t, t.TempDir())
	out := captureStdout(t, func() { CmdDoctor(deps, []string{"--fix", "--yes", "--json"}) })
	var report doctorReportJSON
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("JSON inválido: %v\n%s", err, out)
	}
	if report.Problems != 1 || report.SearchIndex == nil || report.SearchIndex.Error != "SYNTH-DB-LOCK" ||
		report.Fixes == nil || report.Fixes.ProblemasAntes != 1 || report.Fixes.ProblemasDespues != 1 || len(report.Fixes.Acciones) != 0 || repo.writeAttempts != 0 {
		t.Fatalf("--fix debe conservar el problema sin intentar escribir (%d intentos):\n%s", repo.writeAttempts, out)
	}
	out = captureStdout(t, func() { CmdDoctor(deps, []string{"--fix", "--yes"}) })
	if !strings.Contains(out, "no se pudo comprobar") || !strings.Contains(out, "SYNTH-DB-LOCK") || strings.Contains(out, "nada que reparar") || repo.writeAttempts != 0 {
		t.Fatalf("--fix debe mostrar el fallo sin anunciar que no hay nada que reparar:\n%s", out)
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
