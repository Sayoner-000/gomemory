package persistence

import (
	"crypto/rand"
	"database/sql"
	"fmt"

	"mem/domain"
)

func newID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func StartSession(db *sql.DB, project string) (*domain.Session, error) {
	id := newID()
	var createdAt string
	err := db.QueryRow(
		`INSERT INTO sessions (id, project, created_at) VALUES (?, ?, `+Now+`) RETURNING created_at`,
		id, project,
	).Scan(&createdAt)
	if err != nil {
		return nil, fmt.Errorf("start session: %w", err)
	}
	return &domain.Session{
		ID:        id,
		Project:   project,
		CreatedAt: createdAt,
	}, nil
}

// SetSessionLastPrompt guarda el último prompt del usuario en la sesión activa
// del proyecto, para que InsertMemory lo adjunte como provenance a lo que se
// guarde en el turno. Redacta `<private>` y trunca a un tamaño razonable. Si no
// hay sesión activa no hace nada (best-effort): el prompt no se pierde de forma
// crítica, solo no habrá provenance para ese turno.
func SetSessionLastPrompt(db *sql.DB, project, prompt string) error {
	prompt = domain.ProtectText(prompt)
	prompt = domain.TruncateUTF8(prompt, maxOriginPromptLen)
	_, err := db.Exec(
		`UPDATE sessions SET last_prompt = ?
		 WHERE id = (SELECT id FROM sessions WHERE project = ? AND ended_at IS NULL AND conversation_id IS NULL
		             ORDER BY created_at DESC, rowid DESC LIMIT 1)`,
		prompt, project,
	)
	if err != nil {
		return fmt.Errorf("set session last prompt: %w", err)
	}
	return nil
}

// maxOriginPromptLen acota el prompt persistido para no inflar la BD ni el
// contexto con mensajes largos; alcanza para dar trazabilidad del pedido.
const maxOriginPromptLen = 2000

// UpdateSessionSummary reemplaza el resumen de la sesión id sin tocar
// ended_at (feature 030, US2 — research.md R4/R5). A diferencia de
// EndSession, NO cierra la sesión: existe justo porque la única vía previa
// para persistir un resumen (EndSession) la cerraba, y hookPostCompact no
// abría una sesión nueva, así que toda memoria guardada tras la primera
// compactación quedaba sin sesión asociada.
func UpdateSessionSummary(db *sql.DB, id, summary string) error {
	res, err := db.Exec(
		`UPDATE sessions SET summary = ? WHERE id = ? AND ended_at IS NULL`,
		domain.ProtectText(summary), id,
	)
	if err != nil {
		return fmt.Errorf("update session summary: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("session %s not found or already ended", id)
	}
	return nil
}

// beginEndSessionTx abre la transacción de EndSession; las pruebas inyectan su
// fallo (HCD-081, C-13).
var beginEndSessionTx = func(db *sql.DB) (*sql.Tx, error) { return db.Begin() }

// EndSession cierra la sesión id con su resumen protegido (spec 037,
// FR-001): ninguna región privada ni credencial reconocida se persiste.
//
// En la misma transacción retira las entregas de la sesión (delivered_blocks y
// context_deliveries), que nadie vuelve a leer tras el cierre (HCD-081). La
// limpieza nunca impide un cierre que funcionaría sin ella: si fallan la
// apertura, el borrado o la confirmación, la sesión se cierra con el UPDATE
// suelto y el barrido de entregas huérfanas (migración y OptimizeStorage)
// recoge esas filas después (Q4).
func EndSession(db *sql.DB, id, summary string) error {
	summary = domain.ProtectText(summary)
	const cerrar = `UPDATE sessions SET ended_at = ` + Now + `, summary = ? WHERE id = ? AND ended_at IS NULL`

	tx, err := beginEndSessionTx(db)
	if err != nil {
		return endSessionPlain(db, cerrar, summary, id, false)
	}
	res, err := tx.Exec(cerrar, summary, id)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("end session: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		_ = tx.Rollback()
		return fmt.Errorf("session %s not found or already ended", id)
	}
	for _, q := range []string{
		`DELETE FROM delivered_blocks WHERE session_id = ?`,
		`DELETE FROM context_deliveries WHERE session_id = ?`,
	} {
		if _, err := tx.Exec(q, id); err != nil {
			_ = tx.Rollback()
			return endSessionPlain(db, cerrar, summary, id, false)
		}
	}
	if err := tx.Commit(); err != nil {
		return endSessionPlain(db, cerrar, summary, id, true)
	}
	return nil
}

// endSessionPlain es el cierre de reserva, sin transacción ni limpieza. Tras un
// fallo de confirmación (trasCommit), la transacción ya vio la sesión abierta:
// si ahora no afecta filas pero la sesión está cerrada, la confirmación sí se
// aplicó y es éxito.
func endSessionPlain(db *sql.DB, cerrar, summary, id string, trasCommit bool) error {
	res, err := db.Exec(cerrar, summary, id)
	if err != nil {
		return fmt.Errorf("end session: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var ended sql.NullString
		if trasCommit && db.QueryRow(`SELECT ended_at FROM sessions WHERE id = ?`, id).Scan(&ended) == nil && ended.Valid {
			return nil
		}
		return fmt.Errorf("session %s not found or already ended", id)
	}
	return nil
}

// StartConversationSession abre la sesión de una conversación de agente
// (HCD-036). Sin conversación es StartSession.
func StartConversationSession(db *sql.DB, project, conversationID string) (*domain.Session, error) {
	if conversationID == "" {
		return StartSession(db, project)
	}
	s, err := StartSession(db, project)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(`UPDATE sessions SET conversation_id = ? WHERE id = ?`, conversationID, s.ID); err != nil {
		return nil, fmt.Errorf("start session: %w", err)
	}
	return s, nil
}

// ActiveConversationSession es la sesión abierta de una conversación de agente
// (HCD-036): nunca la de otro agente del mismo proyecto. Sin conversación es
// ActiveSession, la última abierta del proyecto, como antes.
func ActiveConversationSession(db *sql.DB, project, conversationID string) (*domain.Session, error) {
	if conversationID == "" {
		return ActiveSession(db, project)
	}
	return scanActiveSession(db.QueryRow(
		`SELECT id, project, COALESCE(summary,''), created_at, ended_at FROM sessions
		 WHERE project = ? AND ended_at IS NULL AND conversation_id = ? ORDER BY created_at DESC, rowid DESC LIMIT 1`,
		project, conversationID))
}

// SetConversationLastPrompt guarda el prompt en la sesión de la conversación.
func SetConversationLastPrompt(db *sql.DB, project, conversationID, prompt string) error {
	if conversationID == "" {
		return SetSessionLastPrompt(db, project, prompt)
	}
	prompt = domain.TruncateUTF8(domain.ProtectText(prompt), maxOriginPromptLen)
	if _, err := db.Exec(
		`UPDATE sessions SET last_prompt = ?
		 WHERE id = (SELECT id FROM sessions WHERE project = ? AND ended_at IS NULL AND conversation_id = ?
		             ORDER BY created_at DESC, rowid DESC LIMIT 1)`,
		prompt, project, conversationID,
	); err != nil {
		return fmt.Errorf("set session last prompt: %w", err)
	}
	return nil
}

// ActiveSession es la última sesión abierta del proyecto SIN conversación: la
// que comparten los procesos que no identifican a su agente. Nunca devuelve la
// sesión de un agente identificado (HCD-036).
func ActiveSession(db *sql.DB, project string) (*domain.Session, error) {
	return scanActiveSession(db.QueryRow(
		`SELECT id, project, COALESCE(summary,''), created_at, ended_at FROM sessions
		 WHERE project = ? AND ended_at IS NULL AND conversation_id IS NULL ORDER BY created_at DESC, rowid DESC LIMIT 1`,
		project))
}

func scanActiveSession(row *sql.Row) (*domain.Session, error) {
	var s domain.Session
	var endedAt sql.NullString
	err := row.Scan(&s.ID, &s.Project, &s.Summary, &s.CreatedAt, &endedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("active session: %w", err)
	}
	// Filas anteriores a la feature 037 pueden guardar el resumen en crudo:
	// se depura al leer, sin reescribir la fila (eso es tarea de sanitize).
	s.Summary = domain.ProtectText(s.Summary)
	if endedAt.Valid {
		s.EndedAt = &endedAt.String
	}
	return &s, nil
}

func RecentSessions(db *sql.DB, project string, limit int) ([]domain.Session, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	rows, err := db.Query(
		`SELECT id, project, COALESCE(summary,''), created_at, COALESCE(ended_at,'') FROM sessions
		 WHERE project = ? ORDER BY created_at DESC, rowid DESC LIMIT ?`,
		project, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var sessions []domain.Session
	for rows.Next() {
		var s domain.Session
		var endedAt string
		err := rows.Scan(&s.ID, &s.Project, &s.Summary, &s.CreatedAt, &endedAt)
		if err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}
		s.Summary = domain.ProtectText(s.Summary)
		if endedAt != "" {
			s.EndedAt = &endedAt
		}
		sessions = append(sessions, s)
	}
	if sessions == nil {
		sessions = []domain.Session{}
	}
	return sessions, rows.Err()
}

// LastSessionActivity devuelve la última escritura de la sesión id: la mayor
// fecha de actualización de sus memorias (checkpoints incluidos, a diferencia
// de SecondsSinceLastSave, que los excluye a propósito) o, sin memorias, la
// creación de la sesión. ok=false si la sesión no existe (feature 035, R2).
func LastSessionActivity(db *sql.DB, id string) (string, bool, error) {
	var ts sql.NullString
	err := db.QueryRow(
		`SELECT COALESCE(
		   (SELECT MAX(COALESCE(updated_at, created_at)) FROM memories WHERE session_id = s.id),
		   s.created_at)
		 FROM sessions s WHERE s.id = ?`,
		id,
	).Scan(&ts)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("última actividad de sesión: %w", err)
	}
	return ts.String, ts.Valid, nil
}
