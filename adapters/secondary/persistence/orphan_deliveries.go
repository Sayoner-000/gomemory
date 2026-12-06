package persistence

import (
	"context"
	"database/sql"
	"fmt"
)

// Entregas huérfanas (HCD-081): filas de delivered_blocks y context_deliveries
// cuya sesión no está abierta (cerrada o inexistente). Nadie las vuelve a leer:
// solo se consultan para la sesión activa. EndSession las retira al cerrar; este
// barrido recoge el acumulado anterior, las que cierra un binario anterior y las
// que inserta un Mark concurrente tras el cierre.
const sesionNoAbierta = `session_id NOT IN (SELECT id FROM sessions WHERE ended_at IS NULL)`

var tablasDeEntregas = []string{"delivered_blocks", "context_deliveries"}

// entregasExecer y entregasQuerier los cumplen *sql.DB, *sql.Tx y *sql.Conn.
type entregasExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

type entregasQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// contarEntregasHuerfanas cuenta las entregas que retiraría el barrido.
func contarEntregasHuerfanas(ctx context.Context, q entregasQuerier) (int64, error) {
	var total int64
	for _, t := range tablasDeEntregas {
		var n int64
		if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+t+` WHERE `+sesionNoAbierta).Scan(&n); err != nil {
			return 0, fmt.Errorf("contar entregas huérfanas: %w", err)
		}
		total += n
	}
	return total, nil
}

// barrerEntregasHuerfanas borra las entregas huérfanas y devuelve cuántas borró.
func barrerEntregasHuerfanas(ctx context.Context, ex entregasExecer) (int64, error) {
	var total int64
	for _, t := range tablasDeEntregas {
		res, err := ex.ExecContext(ctx, `DELETE FROM `+t+` WHERE `+sesionNoAbierta)
		if err != nil {
			return total, fmt.Errorf("barrer entregas huérfanas: %w", err)
		}
		if n, err := res.RowsAffected(); err == nil {
			total += n
		}
	}
	return total, nil
}
