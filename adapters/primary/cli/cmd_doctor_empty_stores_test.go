package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"mem/adapters/secondary/persistence"
)

// HCD-081 (C-10): mem doctor informa los stores retirables sin contarlos como
// problema ni borrarlos.
func TestDoctorEmptyStores(t *testing.T) {
	t.Setenv("GOMEMORY_DATA_HOME", t.TempDir())
	t.Setenv("NO_COLOR", "1")
	orig := collectDoctor
	collectDoctor = func(*Deps, string) doctorState { return doctorState{} }
	t.Cleanup(func() { collectDoctor = orig })
	root := t.TempDir()
	deps := &Deps{Root: root}

	jsonDoctor := func() map[string]json.RawMessage {
		t.Helper()
		out := captureStdout(t, func() { CmdDoctor(deps, []string{"--json"}) })
		var m map[string]json.RawMessage
		if err := json.Unmarshal([]byte(out), &m); err != nil {
			t.Fatalf("JSON inválido: %v\n%s", err, out)
		}
		return m
	}

	// Sin stores retirables: ni fila ni clave.
	if _, ok := jsonDoctor()["empty_stores"]; ok {
		t.Error("sin stores retirables no debe aparecer empty_stores")
	}
	if out := captureStdout(t, func() { CmdDoctor(deps, nil) }); strings.Contains(out, "--empty-stores") {
		t.Errorf("sin stores retirables no debe aparecer la fila:\n%s", out)
	}

	vacio := storeDeProyecto(t, 8*24*time.Hour, "")
	dir, err := persistence.GlobalProjectDir(vacio)
	if err != nil {
		t.Fatal(err)
	}
	db := dir + "/" + persistence.DbName
	antes, err := os.Stat(db)
	if err != nil {
		t.Fatal(err)
	}

	m := jsonDoctor()
	var es struct {
		Count int   `json:"count"`
		Bytes int64 `json:"bytes"`
	}
	if err := json.Unmarshal(m["empty_stores"], &es); err != nil || es.Count != 1 || es.Bytes <= 0 {
		t.Errorf("empty_stores = %s (%v), se esperaba count 1 y bytes > 0", m["empty_stores"], err)
	}
	if string(m["problems"]) != "0" {
		t.Errorf("problems = %s; los stores retirables no son problema", m["problems"])
	}

	out := captureStdout(t, func() { CmdDoctor(deps, nil) })
	if !strings.Contains(out, "mem gc --empty-stores") || !strings.Contains(out, "1 store") {
		t.Errorf("falta la fila de stores retirables:\n%s", out)
	}
	// --strict no sale con error (os.Exit mataría la prueba) y --fix no borra.
	captureStdout(t, func() { CmdDoctor(deps, []string{"--strict"}) })
	captureStdout(t, func() { CmdDoctor(deps, []string{"--fix", "--yes"}) })
	despues, err := os.Stat(db)
	if err != nil {
		t.Fatalf("mem doctor borró el store: %v", err)
	}
	if !despues.ModTime().Equal(antes.ModTime()) || despues.Size() != antes.Size() {
		t.Error("mem doctor modificó mem.db")
	}
}
