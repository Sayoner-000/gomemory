package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mem/adapters/secondary/persistence"
)

// HCD-081 (C-06, C-07, C-11): mem gc --empty-stores.

func storeDeProyecto(t *testing.T, edad time.Duration, sembrar string) string {
	t.Helper()
	root := t.TempDir()
	db, err := persistence.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if sembrar != "" {
		if _, err := db.Exec(sembrar); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	key := persistence.ProjectKey(root)
	dir, err := persistence.GlobalProjectDir(key)
	if err != nil {
		t.Fatal(err)
	}
	cuando := time.Now().Add(-edad)
	for _, f := range []string{persistence.DbName, persistence.DbName + "-wal"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
			if err := os.Chtimes(filepath.Join(dir, f), cuando, cuando); err != nil {
				t.Fatal(err)
			}
		}
	}
	return key
}

func existeStore(t *testing.T, key string) bool {
	t.Helper()
	dir, err := persistence.GlobalProjectDir(key)
	if err != nil {
		t.Fatal(err)
	}
	_, err = os.Stat(filepath.Join(dir, persistence.DbName))
	return err == nil
}

func TestCmdGCEmptyStores(t *testing.T) {
	t.Setenv("GOMEMORY_DATA_HOME", t.TempDir())
	t.Setenv("NO_COLOR", "1")
	semana := 8 * 24 * time.Hour
	vacio := storeDeProyecto(t, semana, "")
	conDatos := storeDeProyecto(t, semana, `INSERT INTO memories (project, content) VALUES ('p','x')`)
	reciente := storeDeProyecto(t, time.Hour, "")
	actualRoot := t.TempDir()
	t.Chdir(actualRoot)
	deps := &Deps{ProjectRepo: persistence.NewProjectRepository()}
	actual := persistence.ProjectKey(actualRoot)
	db, err := persistence.Open(actualRoot)
	if err != nil {
		t.Fatal(err)
	}
	_ = db.Close()

	// C-11: las opciones de memorias no se combinan con --empty-stores.
	for _, extra := range [][]string{{"--older-than-days", "3"}, {"--project", "x"}, {"--all"}, {"--type", "decision"}} {
		args := append([]string{"--empty-stores", "--yes"}, extra...)
		if code := runExpectingExit(t, func() { CmdGC(deps, args) }); code != 2 {
			t.Errorf("mem gc %v: código %d, se esperaba 2", args, code)
		}
		if !existeStore(t, vacio) {
			t.Fatalf("mem gc %v borró un store", args)
		}
	}

	// C-06: responder distinto de «sí» lista y no borra.
	confirmStdin = strings.NewReader("no\n")
	t.Cleanup(func() { confirmStdin = os.Stdin })
	out := captureStdout(t, func() { CmdGC(deps, []string{"--empty-stores"}) })
	if !strings.Contains(out, vacio) {
		t.Errorf("la lista no incluye el store vacío %s:\n%s", vacio, out)
	}
	for _, k := range []string{conDatos, reciente, actual} {
		if strings.Contains(out, k) {
			t.Errorf("la lista incluye %s, que no es retirable:\n%s", k, out)
		}
	}
	if !existeStore(t, vacio) {
		t.Fatal("sin confirmación no debía borrarse nada")
	}

	// C-07: con --yes se retira solo el vacío antiguo.
	out = captureStdout(t, func() { CmdGC(deps, []string{"--empty-stores", "--yes"}) })
	if existeStore(t, vacio) {
		t.Errorf("el store vacío debía retirarse:\n%s", out)
	}
	for _, k := range []string{conDatos, reciente, actual} {
		if !existeStore(t, k) {
			t.Errorf("el store %s debía seguir intacto", k)
		}
	}
	if !strings.Contains(out, "1 store") {
		t.Errorf("la salida debía informar 1 store retirado:\n%s", out)
	}
}
