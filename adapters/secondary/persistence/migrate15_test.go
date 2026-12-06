package persistence

import (
	"path/filepath"
	"testing"
)

// HCD-081 (VS-02, C-03): al subir a schema 15, la migración barre una vez las
// entregas de sesiones cerradas o inexistentes y conserva las de sesiones
// abiertas.
func TestMigrate15_BarreEntregasHuerfanas(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mem.db")
	db, err := openDBFile(path)
	if err != nil {
		t.Fatal(err)
	}
	abierta, err := StartSession(db, "proj")
	if err != nil {
		t.Fatal(err)
	}
	cerrada, err := StartSession(db, "proj")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE sessions SET ended_at = '2026-12-01 00:00:00' WHERE id = ?`, cerrada.ID); err != nil {
		t.Fatal(err)
	}
	sembrarEntregas(t, db, abierta.ID)
	sembrarEntregas(t, db, cerrada.ID)
	sembrarEntregas(t, db, "sesion-inexistente")
	if _, err := db.Exec(`PRAGMA user_version = 14`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = openDBFile(path)
	if err != nil {
		t.Fatalf("reabrir: %v", err)
	}
	defer db.Close()
	if v := userVersion(t, db); v < 15 {
		t.Fatalf("user_version = %d, se esperaba al menos 15", v)
	}
	if n := contarEntregas(t, db, cerrada.ID) + contarEntregas(t, db, "sesion-inexistente"); n != 0 {
		t.Errorf("tras migrar quedan %d entregas huérfanas", n)
	}
	if n := contarEntregas(t, db, abierta.ID); n != 3 {
		t.Errorf("la sesión abierta tiene %d entregas, se esperaban 3", n)
	}
}
