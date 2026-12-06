package persistence

import (
	"testing"
)

// HCD-081 (VS-02, C-03): el barrido retira las entregas de sesiones cerradas o
// inexistentes y conserva las de sesiones abiertas.

func TestOptimizeStorage_BarreEntregasHuerfanas(t *testing.T) {
	db := openTestDB(t)
	abierta, err := StartSession(db, "proj")
	if err != nil {
		t.Fatal(err)
	}
	cerrada, err := StartSession(db, "proj")
	if err != nil {
		t.Fatal(err)
	}
	// Se cierra sin pasar por EndSession, como un binario anterior.
	if _, err := db.Exec(`UPDATE sessions SET ended_at = '2026-12-01 00:00:00' WHERE id = ?`, cerrada.ID); err != nil {
		t.Fatal(err)
	}
	sembrarEntregas(t, db, abierta.ID)
	sembrarEntregas(t, db, cerrada.ID)
	sembrarEntregas(t, db, "sesion-inexistente")

	rep, err := OptimizeStorage(t.Context(), db, "proj", true)
	if err != nil {
		t.Fatalf("dry-run: %v", err)
	}
	if rep.OrphanDeliveriesCleaned != 6 {
		t.Errorf("dry-run informa %d entregas huérfanas, se esperaban 6", rep.OrphanDeliveriesCleaned)
	}
	if n := contarEntregas(t, db, cerrada.ID) + contarEntregas(t, db, "sesion-inexistente"); n != 6 {
		t.Fatalf("dry-run borró entregas: quedan %d de 6", n)
	}

	rep, err = OptimizeStorage(t.Context(), db, "proj", false)
	if err != nil {
		t.Fatalf("optimize: %v", err)
	}
	if rep.OrphanDeliveriesCleaned != 6 {
		t.Errorf("optimize informa %d entregas retiradas, se esperaban 6", rep.OrphanDeliveriesCleaned)
	}
	if rep.TotalCleaned() < 6 {
		t.Errorf("TotalCleaned = %d, debía incluir las entregas", rep.TotalCleaned())
	}
	if n := contarEntregas(t, db, cerrada.ID) + contarEntregas(t, db, "sesion-inexistente"); n != 0 {
		t.Errorf("quedan %d entregas huérfanas", n)
	}
	if n := contarEntregas(t, db, abierta.ID); n != 3 {
		t.Errorf("la sesión abierta tiene %d entregas, se esperaban 3", n)
	}
}
