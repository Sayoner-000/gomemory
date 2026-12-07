package persistence

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// searchIndexDB es lo que necesita la reconciliación: *sql.DB y *sql.Tx.
type searchIndexDB interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// ReconcileSearchIndex cuenta (dryRun) o repara las memorias del proyecto sin
// fila en memory_search o con la fila desfasada respecto de memories (HCD-087).
// Las filas del índice sin memoria las retira limpiarIndiceDeMemorias. Sin
// FTS5 no hay índice que reconciliar: devuelve 0 sin error. Un project vacío
// abarca todas las memorias de la base.
func ReconcileSearchIndex(ctx context.Context, db *sql.DB, project string, dryRun bool) (int64, error) {
	if dryRun {
		return reconcileSearchIndex(ctx, db, project, true)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("reconciliar índice de búsqueda: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	n, err := reconcileSearchIndex(ctx, tx, project, false)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("reconciliar índice de búsqueda: %w", err)
	}
	return n, nil
}

type memoriaSinIndice struct {
	id             int64
	title, content string
}

func reconcileSearchIndex(ctx context.Context, q searchIndexDB, project string, dryRun bool) (int64, error) {
	var definicion sql.NullString
	err := q.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE name = 'memory_search'`).Scan(&definicion)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("índice de búsqueda: %w", err)
	}
	if !strings.Contains(strings.ToLower(definicion.String), "using fts5") {
		return 0, nil
	}
	// rowid = memories.id es como se escribe el índice; comparar por rowid usa la
	// clave de la tabla FTS y no recorre memory_id (UNINDEXED) por cada memoria.
	query := `SELECT m.id, COALESCE(m.title, ''), m.content
		FROM memories m LEFT JOIN memory_search s ON s.rowid = m.id
		WHERE (s.rowid IS NULL OR s.memory_id IS NOT m.id
		       OR COALESCE(s.title, '') IS NOT COALESCE(m.title, '') OR s.content IS NOT m.content)`
	var args []any
	if project != "" {
		query += ` AND m.project = ?`
		args = append(args, project)
	}
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("índice de búsqueda: %w", err)
	}
	var pendientes []memoriaSinIndice
	for rows.Next() {
		var m memoriaSinIndice
		if err := rows.Scan(&m.id, &m.title, &m.content); err != nil {
			_ = rows.Close()
			return 0, fmt.Errorf("índice de búsqueda: %w", err)
		}
		pendientes = append(pendientes, m)
	}
	// Cerrar antes de escribir: en una transacción solo hay una conexión.
	if err := rows.Close(); err != nil {
		return 0, fmt.Errorf("índice de búsqueda: %w", err)
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("índice de búsqueda: %w", err)
	}
	if dryRun {
		return int64(len(pendientes)), nil
	}
	for _, m := range pendientes {
		if _, err := q.ExecContext(ctx, `DELETE FROM memory_search WHERE rowid = ? OR memory_id = ?`, m.id, m.id); err != nil {
			return 0, fmt.Errorf("reparar índice de búsqueda: %w", err)
		}
		if _, err := q.ExecContext(ctx, `INSERT INTO memory_search (rowid, title, content, memory_id) VALUES (?, ?, ?, ?)`,
			m.id, m.title, m.content, m.id); err != nil {
			return 0, fmt.Errorf("reparar índice de búsqueda: %w", err)
		}
	}
	return int64(len(pendientes)), nil
}
