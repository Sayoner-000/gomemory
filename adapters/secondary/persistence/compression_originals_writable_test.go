package persistence

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// HCD-086: CheckWritable comprueba la escritura sin cambiar filas.
func TestOriginalStore_CheckWritable(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, err := Init(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	clk := &fakeClock{now: time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)}
	store := NewOriginalStoreRepository(db, clk, 7, 0)
	if _, err := store.Put(ctx, "p", "original sintético", "log", "log"); err != nil {
		t.Fatal(err)
	}
	// Caducado: la sonda no debe purgarlo.
	clk.now = clk.now.Add(30 * 24 * time.Hour)

	if err := store.CheckWritable(ctx); err != nil {
		t.Fatalf("base escribible: CheckWritable = %v", err)
	}
	if _, n, err := store.Usage(ctx); err != nil || n != 1 {
		t.Fatalf("la sonda cambió filas: refs=%d err=%v", n, err)
	}

	ro, err := sql.Open("sqlite", sqliteReadOnlyDSN(DbPath(root), false))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ro.Close() })
	roStore := NewOriginalStoreRepository(ro, clk, 7, 0)
	if err := roStore.CheckWritable(ctx); err == nil {
		t.Error("una base abierta en solo lectura debe rechazar la sonda")
	}
	if _, n, err := store.Usage(ctx); err != nil || n != 1 {
		t.Fatalf("la sonda en solo lectura cambió filas: refs=%d err=%v", n, err)
	}
}
