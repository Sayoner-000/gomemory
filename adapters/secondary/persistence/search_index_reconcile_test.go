package persistence

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"mem/domain"
)

// HCD-087: el índice de búsqueda de memorias se detecta y se repara.

func buscarIDs(t *testing.T, db *sql.DB, query string) []int64 {
	t.Helper()
	mems, err := SearchMemories(db, "proj", query, 20)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for _, m := range mems {
		ids = append(ids, m.ID)
	}
	return ids
}

// Tarea 1: un fallo del índice al guardar no bloquea el guardado (Q1) y
// mem optimize lo repara.
func TestSearchIndex_FalloAlGuardarSeReparaEnOptimize(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	orig := writeMemorySearchTx
	writeMemorySearchTx = func(*sql.Tx, int64, string, string) error { return errors.New("inyectado: índice dañado") }
	id := insertarMemoria(t, db, domain.Decision, "Decisión sintética", "palabraunicazx para buscar")
	writeMemorySearchTx = orig

	if got := buscarIDs(t, db, "palabraunicazx"); len(got) != 0 {
		t.Fatalf("precondición: la memoria sin índice no debía encontrarse, got %v", got)
	}
	rep, err := OptimizeStorage(ctx, db, "proj", false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.SearchIndexRepaired != 1 {
		t.Errorf("SearchIndexRepaired = %d, se esperaba 1", rep.SearchIndexRepaired)
	}
	if got := buscarIDs(t, db, "palabraunicazx"); len(got) != 1 || got[0] != id {
		t.Errorf("tras optimize la memoria %d debía encontrarse, got %v", id, got)
	}
}

// Tarea 2: cuenta o repara filas que faltan y desfasadas, por proyecto.
func TestReconcileSearchIndex(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	falta := insertarMemoria(t, db, domain.Learning, "Falta", "termfaltaqx")
	desfasada := insertarMemoria(t, db, domain.Learning, "Desfasada", "termnuevoqx")
	insertarMemoria(t, db, domain.Learning, "Sana", "termsanaqx")
	otro, err := InsertMemory(db, &domain.Memory{Project: "otro", Type: domain.Learning, Title: "Otro", Content: "termotroqx"})
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []struct {
		sql string
		id  int64
	}{
		{`DELETE FROM memory_search WHERE rowid = ?`, falta},
		{`UPDATE memory_search SET content = 'termviejoqx' WHERE rowid = ?`, desfasada},
		{`DELETE FROM memory_search WHERE rowid = ?`, otro},
	} {
		if _, err := db.Exec(q.sql, q.id); err != nil {
			t.Fatal(err)
		}
	}

	n, err := ReconcileSearchIndex(ctx, db, "proj", true)
	if err != nil || n != 2 {
		t.Fatalf("dryRun: n=%d err=%v, se esperaban 2 del proyecto", n, err)
	}
	if got := buscarIDs(t, db, "termfaltaqx"); len(got) != 0 {
		t.Fatalf("dryRun no debía reparar nada, got %v", got)
	}
	n, err = ReconcileSearchIndex(ctx, db, "proj", false)
	if err != nil || n != 2 {
		t.Fatalf("reparar: n=%d err=%v, se esperaban 2", n, err)
	}
	if n, err := ReconcileSearchIndex(ctx, db, "proj", true); err != nil || n != 0 {
		t.Fatalf("tras reparar quedan %d divergencias (%v)", n, err)
	}
	if got := buscarIDs(t, db, "termfaltaqx"); len(got) != 1 || got[0] != falta {
		t.Errorf("la memoria que faltaba no se encuentra: %v", got)
	}
	if got := buscarIDs(t, db, "termnuevoqx"); len(got) != 1 || got[0] != desfasada {
		t.Errorf("la desfasada no se encuentra por su texto actual: %v", got)
	}
	if got := buscarIDs(t, db, "termviejoqx"); len(got) != 0 {
		t.Errorf("la desfasada se sigue encontrando por su texto viejo: %v", got)
	}
	if n, err := ReconcileSearchIndex(ctx, db, "otro", true); err != nil || n != 1 {
		t.Errorf("el otro proyecto no debía tocarse: n=%d err=%v", n, err)
	}

	if _, err := db.Exec(`DROP TABLE memory_search`); err != nil {
		t.Fatal(err)
	}
	if n, err := ReconcileSearchIndex(ctx, db, "proj", false); err != nil || n != 0 {
		t.Errorf("sin FTS5: n=%d err=%v, se esperaba 0 sin error", n, err)
	}
}

// Tarea 3: OptimizeStorage lo cuenta en el informe y en TotalCleaned.
func TestOptimizeStorage_ReparaIndiceDeBusqueda(t *testing.T) {
	ctx := context.Background()
	db := openTestDB(t)
	id := insertarMemoria(t, db, domain.Learning, "Sin índice", "termoptimizeqx")
	if _, err := db.Exec(`DELETE FROM memory_search WHERE rowid = ?`, id); err != nil {
		t.Fatal(err)
	}
	rep, err := OptimizeStorage(ctx, db, "proj", true)
	if err != nil || rep.SearchIndexRepaired != 1 || rep.TotalCleaned() < 1 {
		t.Fatalf("dryRun: %+v err=%v", rep, err)
	}
	if got := buscarIDs(t, db, "termoptimizeqx"); len(got) != 0 {
		t.Fatalf("dryRun no debía reparar: %v", got)
	}
	rep, err = OptimizeStorage(ctx, db, "proj", false)
	if err != nil || rep.SearchIndexRepaired != 1 || rep.TotalCleaned() < 1 {
		t.Fatalf("reparar: %+v err=%v", rep, err)
	}
	if got := buscarIDs(t, db, "termoptimizeqx"); len(got) != 1 {
		t.Errorf("tras optimize debía encontrarse: %v", got)
	}
}
