package persistence

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"

	"mem/application/ports"
	"mem/domain"
)

type ReviewRepository struct {
	db *sql.DB
}

func NewReviewRepository(db *sql.DB) ports.ReviewRepository {
	return &ReviewRepository{db: db}
}

func NewConsensusRepository(db *sql.DB) ports.ConsensusRepository {
	return &ReviewRepository{db: db}
}

func (r *ReviewRepository) CreateReview(review *domain.Review) error {
	// Texto libre del llamador: se protege al escribir (H-04).
	scope, err := json.Marshal(protectTextList(review.Target.Scope))
	if err != nil {
		return fmt.Errorf("encode target scope: %w", err)
	}
	severities, err := json.Marshal(review.AutoFixSeverities)
	if err != nil {
		return fmt.Errorf("encode auto-fix severities: %w", err)
	}
	deltaScope, err := json.Marshal(protectTextList(review.DeltaScope))
	if err != nil {
		return fmt.Errorf("encode delta scope: %w", err)
	}
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin create review: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`
		INSERT INTO reviews (
			project, review_id, target_type, target_revision, target_digest, target_scope,
			max_fix_rounds, auto_fix_severities, independence_level, independence_reason,
			round, status, verdict, created_at, updated_at,
			current_target_digest, fix_authorized,
			reviewer_a_provider, reviewer_a_model, reviewer_b_provider, reviewer_b_model,
			since_review_id, delta_scope, delta_source
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, COALESCE(NULLIF(?, ''), `+Now+`), COALESCE(NULLIF(?, ''), `+Now+`),
			?, ?, ?, ?, ?, ?, NULLIF(?, ''), ?, NULLIF(?, ''))`,
		review.Project, review.ID, string(review.Target.Type), review.Target.Revision, review.Target.Digest(), string(scope),
		review.MaxFixRounds, string(severities), string(review.IndependenceLevel), review.IndependenceReason,
		review.Round, string(review.Status), nullableVerdict(review.Verdict), formatReviewTime(review.CreatedAt),
		formatReviewTime(review.UpdatedAt),
		review.ActiveTargetDigest(), boolToInt(review.FixAuthorized),
		review.ReviewerA.Provider, review.ReviewerA.Model, review.ReviewerB.Provider, review.ReviewerB.Model,
		review.SinceReviewID, nullableJSONList(deltaScope, len(review.DeltaScope)), string(review.DeltaSource),
	)
	if err != nil {
		return fmt.Errorf("create review: %w", err)
	}
	if len(review.Inherited) > 0 {
		internalID, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("revisión recién creada: %w", err)
		}
		if err := writeInheritedTx(tx, internalID, review.Inherited); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit create review: %w", err)
	}
	return nil
}

// nullableJSONList guarda NULL para una lista vacía: una revisión sin enlace
// se lee igual que las anteriores a HCD-032.
func nullableJSONList(encoded []byte, n int) any {
	if n == 0 {
		return nil
	}
	return string(encoded)
}

// writeInheritedTx guarda los hallazgos heredados de una revisión enlazada
// dentro de la misma transacción de CreateReview (HCD-032 / HCD-113).
func writeInheritedTx(tx *sql.Tx, internalID int64, inherited []domain.SettledFinding) error {
	for _, s := range inherited {
		files, err := json.Marshal(protectTextList(s.Files))
		if err != nil {
			return fmt.Errorf("encode inherited files: %w", err)
		}
		if _, err := tx.Exec(`
			INSERT OR REPLACE INTO review_inherited (review_id, consensus_id, from_review_id, status, severity, claim, files)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			internalID, s.ConsensusID, s.FromReviewID, string(s.Status), string(s.Severity), redactarTexto(s.Claim), string(files)); err != nil {
			return fmt.Errorf("guardar hallazgo heredado: %w", err)
		}
	}
	return nil
}

// InheritedFindings implementa ports.ReviewRepository (HCD-032).
func (r *ReviewRepository) InheritedFindings(project, reviewID string) ([]domain.SettledFinding, error) {
	rows, err := r.db.Query(`
		SELECT ri.consensus_id, ri.from_review_id, ri.status, ri.severity, ri.claim, ri.files
		FROM review_inherited ri JOIN reviews rv ON rv.id = ri.review_id
		WHERE rv.project = ? AND rv.review_id = ? ORDER BY ri.consensus_id`, project, reviewID)
	if err != nil {
		return nil, fmt.Errorf("hallazgos heredados: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []domain.SettledFinding
	for rows.Next() {
		var s domain.SettledFinding
		var status, severity, files string
		if err := rows.Scan(&s.ConsensusID, &s.FromReviewID, &status, &severity, &s.Claim, &files); err != nil {
			return nil, err
		}
		s.Status, s.Severity = domain.ConsensusStatus(status), domain.Severity(severity)
		s.Claim = redactarTexto(s.Claim)
		if err := json.Unmarshal([]byte(files), &s.Files); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *ReviewRepository) GetReview(project, reviewID string) (*domain.Review, error) {
	row := r.db.QueryRow(`
		SELECT `+reviewColumns+`
		FROM reviews WHERE project = ? AND review_id = ?`, project, reviewID)
	return scanReview(row, project, reviewID)
}

func (r *ReviewRepository) UpdateReview(review *domain.Review) error {
	severities, err := json.Marshal(review.AutoFixSeverities)
	if err != nil {
		return fmt.Errorf("encode auto-fix severities: %w", err)
	}
	result, err := r.db.Exec(`
		UPDATE reviews SET max_fix_rounds = ?, auto_fix_severities = ?, independence_level = ?,
			independence_reason = ?, round = ?, status = ?, verdict = ?, updated_at = `+Now+`,
			current_target_digest = ?, fix_authorized = ?
		WHERE project = ? AND review_id = ?`,
		review.MaxFixRounds, string(severities), string(review.IndependenceLevel), review.IndependenceReason,
		review.Round, string(review.Status), nullableVerdict(review.Verdict),
		review.ActiveTargetDigest(), boolToInt(review.FixAuthorized), review.Project, review.ID,
	)
	if err != nil {
		return fmt.Errorf("update review: %w", err)
	}
	return requireAffected(result, "review")
}

// RejudgmentMark resume en un valor comparable el conjunto de re-juicios de una
// revisión: cuántos hay y cuál es el más reciente por identificador y por estado.
//
// Se calcula en el motor y no se acumula en un contador para que no pueda
// desincronizarse de las filas de las que sale. Un alta cambia el recuento; una
// modificación por ON CONFLICT cambia el estado agregado sin cambiar el recuento, y
// por eso la marca lleva las dos cosas.
func (r *ReviewRepository) RejudgmentMark(project, reviewID string) (string, error) {
	internalID, err := r.lookupReviewID(project, reviewID)
	if err != nil {
		return "", err
	}
	return rejudgmentMark(r.db, internalID)
}

func rejudgmentMark(q querier, internalID int64) (string, error) {
	rows, err := q.Query(`
		SELECT COUNT(*), COALESCE(MAX(id), 0), COALESCE(GROUP_CONCAT(id || ':' || state, ','), '')
		FROM (SELECT id, state FROM rejudgments WHERE review_id = ? ORDER BY id)`, internalID)
	if err != nil {
		return "", err
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		return "", rows.Err()
	}
	var total, maxID int64
	var estados string
	if err := rows.Scan(&total, &maxID, &estados); err != nil {
		return "", err
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	return fmt.Sprintf("%d:%d:%x", total, maxID, sha256.Sum256([]byte(estados))), nil
}

// ReviewerResultsMark resume los resultados y hallazgos de una ronda. Incluye
// todos los campos semánticos que pueden cambiar el veredicto o la cobertura del
// consenso; omite submitted_at porque un reintento idéntico no cambia el juicio.
func (r *ReviewRepository) ReviewerResultsMark(project, reviewID string, round int) (string, error) {
	internalID, err := r.lookupReviewID(project, reviewID)
	if err != nil {
		return "", err
	}
	return reviewerResultsMark(r.db, internalID, round)
}

func reviewerResultsMark(q querier, internalID int64, round int) (string, error) {
	rows, err := q.Query(`
		SELECT rr.id, rr.reviewer, rr.provider, rr.model, rr.status,
		       f.id, f.local_id, f.location, f.severity, f.category, f.claim,
		       f.evidence_class, f.evidence, f.confidence, f.settled_ref, f.settled
		FROM reviewer_results rr
		LEFT JOIN findings f ON f.reviewer_result_id = rr.id
		WHERE rr.review_id = ? AND rr.round = ?
		ORDER BY rr.id, f.id`, internalID, round)
	if err != nil {
		return "", err
	}
	defer func() { _ = rows.Close() }()
	hash := sha256.New()
	for rows.Next() {
		var resultID int64
		var reviewer, provider, model, status string
		var findingID sql.NullInt64
		var localID, location, severity, category, claim sql.NullString
		var evidenceClass, evidence, confidence sql.NullString
		// settled cambia el veredicto (HCD-032): forma parte de la marca para que
		// una finalización derivada antes de asentar un hallazgo se rechace.
		var settledRef, settled sql.NullInt64
		if err := rows.Scan(
			&resultID, &reviewer, &provider, &model, &status,
			&findingID, &localID, &location, &severity, &category, &claim,
			&evidenceClass, &evidence, &confidence, &settledRef, &settled,
		); err != nil {
			return "", err
		}
		fila, err := json.Marshal([]any{
			resultID, reviewer, provider, model, status,
			findingID.Valid, findingID.Int64,
			localID.String, location.String, severity.String, category.String,
			claim.String, evidenceClass.String, evidence.String, confidence.String,
			settledRef.Int64, settled.Int64,
		})
		if err != nil {
			return "", err
		}
		hash.Write(fila)
		hash.Write([]byte{0})
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

// SetReviewStatusAtomically escribe el estado de una revisión bajo comparación-y-cambio.
//
// La superficie de escritura es deliberadamente mínima: verdict, status y updated_at.
// La finalización y el envío de resultados usaban UpdateReview, que reescribe TODAS las columnas desde un objeto
// leído fuera de cualquier transacción; si una corrección se colaba en medio, la
// finalización devolvía `round` y `current_target_digest` a los valores obsoletos que
// había leído y encima cerraba la revisión. Al no existir aquí ninguna sentencia capaz
// de tocar esas columnas, ese daño deja de ser improbable y pasa a ser inexpresable.
//
// Lo que la guarda sí decide es si el veredicto sigue siendo válido: se derivó de un
// estado, una ronda y un target concretos, y si alguno cambió ya no es el mismo juicio.
func (r *ReviewRepository) SetReviewStatusAtomically(
	project, reviewID string, transition ports.StatusTransition,
) error {
	ctx := context.Background()
	// Conexión dedicada con BEGIN IMMEDIATE, por el motivo ya documentado en
	// RecordFixAtomically: el BEGIN diferido de database/sql toma el bloqueo en la
	// primera escritura y en WAL el perdedor recibe un SQLITE_BUSY que el
	// busy_timeout no reintenta.
	conn, err := r.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		return fmt.Errorf("tomar el bloqueo de escritura: %w", err)
	}
	comprometida := false
	defer func() {
		if !comprometida {
			rollbackOrDiscard(ctx, conn)
		}
	}()

	var internalID int64
	var estado string
	var ronda int
	var vigente, original sql.NullString
	err = conn.QueryRowContext(ctx,
		`SELECT id, status, round, current_target_digest, target_digest FROM reviews
		 WHERE project = ? AND review_id = ?`,
		project, reviewID).Scan(&internalID, &estado, &ronda, &vigente, &original)
	if err == sql.ErrNoRows {
		return fmt.Errorf("review %s not found", reviewID)
	}
	if err != nil {
		return err
	}

	if domain.ReviewStatus(estado) != transition.ExpectedStatus {
		return fmt.Errorf(
			"la revisión pasó a %s mientras se finalizaba: vuelve a derivar el veredicto",
			estado,
		)
	}
	if ronda != transition.ExpectedRound {
		return fmt.Errorf(
			"la revisión avanzó a la ronda %d mientras se finalizaba: vuelve a derivar el veredicto",
			ronda,
		)
	}
	actual := vigente.String
	if actual == "" {
		actual = original.String
	}
	if transition.ExpectedDigest != "" && actual != transition.ExpectedDigest {
		return fmt.Errorf(
			"el target vigente cambió mientras se finalizaba: el veredicto ya no corresponde a %s",
			transition.ExpectedDigest,
		)
	}
	// La marca de re-juicios se relee DENTRO de la transacción. Es la comprobación
	// que las otras tres no cubren: un re-juicio no toca status, round ni digest.
	if transition.ExpectedRejudgmentMark != "" {
		marca, err := rejudgmentMark(connQuerier{ctx, conn}, internalID)
		if err != nil {
			return err
		}
		if marca != transition.ExpectedRejudgmentMark {
			return fmt.Errorf(
				"los re-juicios cambiaron mientras se finalizaba: vuelve a derivar el veredicto",
			)
		}
	}
	// Los resultados de revisor también forman parte del veredicto. Antes podían
	// cambiar después de la lectura sin tocar ninguna de las guardas anteriores.
	if transition.ExpectedReviewerResultsMark != "" {
		marca, err := reviewerResultsMark(connQuerier{ctx, conn}, internalID, ronda)
		if err != nil {
			return err
		}
		if marca != transition.ExpectedReviewerResultsMark {
			return fmt.Errorf(
				"los resultados de revisor cambiaron mientras se finalizaba: vuelve a derivar el veredicto",
			)
		}
	}

	result, err := conn.ExecContext(ctx,
		`UPDATE reviews SET status = ?, verdict = ?, updated_at = `+Now+` WHERE id = ?`,
		string(transition.NextStatus), nullableVerdict(transition.Verdict), internalID)
	if err != nil {
		return fmt.Errorf("escribir el estado de la revisión: %w", err)
	}
	if err := requireAffected(result, "review"); err != nil {
		return err
	}

	if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
		return fmt.Errorf("confirmar el cambio de estado: %w", err)
	}
	comprometida = true
	return nil
}

func (r *ReviewRepository) ListReviews(project string, limit int) ([]domain.Review, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := r.db.Query(`
		SELECT review_id, `+reviewColumns+`
		FROM reviews WHERE project = ? ORDER BY id DESC LIMIT ?`, project, limit)
	if err != nil {
		return nil, fmt.Errorf("list reviews: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []domain.Review
	for rows.Next() {
		var reviewID string
		var raw reviewRow
		if err := rows.Scan(append([]any{&reviewID}, raw.dest()...)...); err != nil {
			return nil, err
		}
		review, err := raw.toDomain(project, reviewID)
		if err != nil {
			return nil, err
		}
		out = append(out, *review)
	}
	return out, rows.Err()
}

// CountPromotedMemories cuenta lo que esta revisión aportó a la memoria del proyecto.
//
//   - promovidas: memorias cuyo source_review_id es esta revisión.
//   - deduplicadas: de esas, las que se escribieron más de una vez (updated_at por
//     encima de created_at), es decir, promociones posteriores que reforzaron la
//     misma memoria en vez de crear otra.
//
// Salvedad honesta sobre el contrato: `review_finalize` publica estas dos métricas,
// pero promover exige veredicto APPROVED (FR-021), que solo existe DESPUÉS de
// finalizar. En la primera finalización de una revisión aprobada valdrán cero por
// construcción, y reflejan promociones ya hechas —el caso de una revisión que se
// consulta más tarde—. Se derivan del ledger y no de un contador acumulado, así que
// nunca afirman más de lo que hay escrito.
func (r *ReviewRepository) CountPromotedMemories(project, reviewID string) (int, int, error) {
	var promovidas, deduplicadas int
	err := r.db.QueryRow(`
		SELECT COUNT(*), COALESCE(SUM(CASE WHEN updated_at > created_at THEN 1 ELSE 0 END), 0)
		FROM memories WHERE project = ? AND source_review_id = ?`,
		project, reviewID).Scan(&promovidas, &deduplicadas)
	if err != nil {
		return 0, 0, fmt.Errorf("contar memorias promovidas: %w", err)
	}
	return promovidas, deduplicadas, nil
}
