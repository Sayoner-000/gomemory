package persistence

import (
	"database/sql"
	"errors"
	"testing"
)

// HCD-081 (VS-01): cerrar una sesión retira sus entregas sin bloquear el cierre.

func sembrarEntregas(t *testing.T, db *sql.DB, sessionID string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO delivered_blocks (session_id, block_hash, delivered_at) VALUES (?, 'h1', '2026-12-06T00:00:00Z'), (?, 'h2', '2026-12-06T00:00:00Z')`, sessionID, sessionID); err != nil {
		t.Fatalf("sembrar delivered_blocks: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO context_deliveries (session_id, kind, content_hash) VALUES (?, 'context', 'x')`, sessionID); err != nil {
		t.Fatalf("sembrar context_deliveries: %v", err)
	}
}

func contarEntregas(t *testing.T, db *sql.DB, sessionID string) int {
	t.Helper()
	var a, b int
	if err := db.QueryRow(`SELECT COUNT(*) FROM delivered_blocks WHERE session_id = ?`, sessionID).Scan(&a); err != nil {
		t.Fatalf("contar delivered_blocks: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM context_deliveries WHERE session_id = ?`, sessionID).Scan(&b); err != nil {
		t.Fatalf("contar context_deliveries: %v", err)
	}
	return a + b
}

func sesionCerrada(t *testing.T, db *sql.DB, id string) bool {
	t.Helper()
	var ended sql.NullString
	if err := db.QueryRow(`SELECT ended_at FROM sessions WHERE id = ?`, id).Scan(&ended); err != nil {
		t.Fatalf("leer sesión: %v", err)
	}
	return ended.Valid
}

// C-01
func TestEndSession_RetiraEntregas(t *testing.T) {
	db := openTestDB(t)
	cerrar, err := StartSession(db, "proj")
	if err != nil {
		t.Fatal(err)
	}
	abierta, err := StartSession(db, "proj")
	if err != nil {
		t.Fatal(err)
	}
	sembrarEntregas(t, db, cerrar.ID)
	sembrarEntregas(t, db, abierta.ID)

	if err := EndSession(db, cerrar.ID, "fin"); err != nil {
		t.Fatalf("EndSession: %v", err)
	}
	if n := contarEntregas(t, db, cerrar.ID); n != 0 {
		t.Errorf("quedan %d entregas de la sesión cerrada, se esperaban 0", n)
	}
	if n := contarEntregas(t, db, abierta.ID); n != 3 {
		t.Errorf("la sesión abierta tiene %d entregas, se esperaban 3 intactas", n)
	}
	if !sesionCerrada(t, db, cerrar.ID) {
		t.Error("la sesión debía quedar cerrada")
	}
}

// C-02
func TestEndSession_SesionCerradaNoBorraEntregas(t *testing.T) {
	db := openTestDB(t)
	s, err := StartSession(db, "proj")
	if err != nil {
		t.Fatal(err)
	}
	if err := EndSession(db, s.ID, "fin"); err != nil {
		t.Fatal(err)
	}
	// Entregas que llegan tras el cierre (carrera con Mark): las recoge el barrido.
	sembrarEntregas(t, db, s.ID)
	err = EndSession(db, s.ID, "otra vez")
	if err == nil || err.Error() != "session "+s.ID+" not found or already ended" {
		t.Fatalf("error = %v, se esperaba el de hoy", err)
	}
	if n := contarEntregas(t, db, s.ID); n != 3 {
		t.Errorf("quedan %d entregas, se esperaban 3 sin tocar", n)
	}
	if err := EndSession(db, "no-existe", "x"); err == nil {
		t.Fatal("una sesión inexistente debía devolver error")
	}
}

// C-13
func TestEndSession_CierraAunqueFalleLaLimpieza(t *testing.T) {
	t.Run("falla el borrado", func(t *testing.T) {
		db := openTestDB(t)
		s, err := StartSession(db, "proj")
		if err != nil {
			t.Fatal(err)
		}
		sembrarEntregas(t, db, s.ID)
		if _, err := db.Exec(`CREATE TRIGGER no_borrar BEFORE DELETE ON delivered_blocks BEGIN SELECT RAISE(ABORT, 'inyectado'); END`); err != nil {
			t.Fatal(err)
		}
		if err := EndSession(db, s.ID, "fin"); err != nil {
			t.Fatalf("EndSession debía cerrar aunque falle el borrado: %v", err)
		}
		if !sesionCerrada(t, db, s.ID) {
			t.Fatal("la sesión debía quedar cerrada")
		}
		if n := contarEntregas(t, db, s.ID); n == 0 {
			t.Fatal("con el borrado fallido, las entregas debían seguir ahí")
		}
		if _, err := db.Exec(`DROP TRIGGER no_borrar`); err != nil {
			t.Fatal(err)
		}
		if _, err := OptimizeStorage(t.Context(), db, "proj", false); err != nil {
			t.Fatalf("OptimizeStorage: %v", err)
		}
		if n := contarEntregas(t, db, s.ID); n != 0 {
			t.Errorf("tras el barrido quedan %d entregas, se esperaban 0", n)
		}
	})
	t.Run("falla la apertura de la transacción", func(t *testing.T) {
		db := openTestDB(t)
		s, err := StartSession(db, "proj")
		if err != nil {
			t.Fatal(err)
		}
		orig := beginEndSessionTx
		beginEndSessionTx = func(*sql.DB) (*sql.Tx, error) { return nil, errors.New("inyectado") }
		t.Cleanup(func() { beginEndSessionTx = orig })
		if err := EndSession(db, s.ID, "fin"); err != nil {
			t.Fatalf("EndSession debía cerrar con el UPDATE de reserva: %v", err)
		}
		if !sesionCerrada(t, db, s.ID) {
			t.Fatal("la sesión debía quedar cerrada")
		}
	})
}
