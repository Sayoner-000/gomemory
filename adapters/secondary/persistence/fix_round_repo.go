package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"mem/application/ports"
	"mem/domain"
)

// UpsertFixDelta escribe una ronda sin validar estado, presupuesto ni digest y
// pisa la ronda si ya existe. Por eso NO está en ports.ConsensusRepository:
// solo sirve para preparar fixtures. La vía de producción es RecordFixAtomically.
func (r *ReviewRepository) UpsertFixDelta(project, reviewID string, delta *domain.FixDelta) error {
	internalID, err := r.lookupReviewID(project, reviewID)
	if err != nil {
		return err
	}
	addressed := jsonArray(delta.AddressedConsensusIDs)
	paths := jsonArray(delta.ModifiedPaths)
	verification := jsonArray(redactarLista(delta.Verification))
	err = r.db.QueryRow(`
		INSERT INTO fix_rounds
			(review_id, round, base_target_digest, fixed_target_digest, addressed_consensus_ids,
			 modified_paths, verification, diff_digest)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(review_id, round) DO UPDATE SET
			base_target_digest = excluded.base_target_digest, fixed_target_digest = excluded.fixed_target_digest,
			addressed_consensus_ids = excluded.addressed_consensus_ids, modified_paths = excluded.modified_paths,
			verification = excluded.verification, diff_digest = excluded.diff_digest
		RETURNING id`, internalID, delta.Round, delta.BaseTargetDigest, delta.FixedTargetDigest, addressed,
		paths, verification, delta.DiffDigest).Scan(&delta.ID)
	if err != nil {
		return fmt.Errorf("upsert fix delta: %w", err)
	}
	delta.ReviewID = reviewID
	return nil
}

func (r *ReviewRepository) ListFixDeltas(project, reviewID string) ([]domain.FixDelta, error) {
	rows, err := r.db.Query(`
		SELECT fr.id, fr.round, fr.base_target_digest, fr.fixed_target_digest,
		       fr.addressed_consensus_ids, fr.modified_paths, fr.verification, fr.diff_digest, fr.created_at
		FROM fix_rounds fr JOIN reviews rv ON rv.id = fr.review_id
		WHERE rv.project = ? AND rv.review_id = ? ORDER BY fr.round`, project, reviewID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []domain.FixDelta
	for rows.Next() {
		var delta domain.FixDelta
		var addressed, paths, verification, createdAt string
		if err := rows.Scan(&delta.ID, &delta.Round, &delta.BaseTargetDigest, &delta.FixedTargetDigest,
			&addressed, &paths, &verification, &delta.DiffDigest, &createdAt); err != nil {
			return nil, err
		}
		delta.ReviewID = reviewID
		delta.CreatedAt = parseReviewTime(createdAt)
		if err := json.Unmarshal([]byte(addressed), &delta.AddressedConsensusIDs); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(paths), &delta.ModifiedPaths); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(verification), &delta.Verification); err != nil {
			return nil, err
		}
		redactarEnLugar(delta.Verification)
		out = append(out, delta)
	}
	return out, rows.Err()
}

// UpsertReJudgment persiste el re-juicio de un revisor y recalcula, en la MISMA
// transacción, el estado agregado del hallazgo.
//
// Que el recálculo viva aquí y no en el caso de uso es deliberado:
// consensus_findings.rejudgment_state es un valor derivado de la tabla rejudgments,
// y dos escrituras separadas dejarían una ventana en la que la columna afirma algo
// que sus filas de origen ya no respaldan. Esa ventana es justo la que aprovecharía
// una finalización concurrente para leer RESOLVED sin unanimidad.
func (r *ReviewRepository) UpsertReJudgment(project, reviewID string, judgment *domain.ReJudgment) error {
	if err := judgment.Validate(); err != nil {
		return err
	}
	// Conexión dedicada con BEGIN IMMEDIATE, igual que RecordFixAtomically y por el
	// mismo motivo: db.Begin() emite un BEGIN diferido que toma el bloqueo de
	// escritura en el primer INSERT, y en WAL el perdedor recibe SQLITE_BUSY, que el
	// busy_timeout no reintenta para una transacción que ya leyó.
	//
	// No es teórico: dos revisores re-juzgando en paralelo —el flujo normal de este
	// protocolo, no un caso raro— perdían la mayoría de las escrituras con
	// "database is locked". Reproducido con 16 re-juicios simultáneos: fallaban 11.
	ctx := context.Background()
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
	err = conn.QueryRowContext(ctx,
		`SELECT id, status FROM reviews WHERE project = ? AND review_id = ?`,
		project, reviewID).Scan(&internalID, &estado)
	if err == sql.ErrNoRows {
		return fmt.Errorf("review %s not found", reviewID)
	}
	if err != nil {
		return err
	}
	// El estado terminal se revalida DENTRO de la transacción. El caso de uso ya lo
	// comprobó, pero con una lectura de fuera: un revisor que se retracta lee la
	// revisión todavía abierta, pasa la comprobación, y escribe cuando la
	// finalización ya la cerró. El resultado era un ledger con APPROVED y el
	// hallazgo severo marcado como reaparecido — la aprobación falsa que el
	// protocolo existe para impedir.
	if domain.ReviewStatus(estado).Terminal() {
		return fmt.Errorf("la revisión está en estado terminal %s y no admite cambios", estado)
	}
	var findingID int64
	err = conn.QueryRowContext(ctx,
		`SELECT id FROM consensus_findings WHERE review_id = ? AND consensus_local_id = ?`,
		internalID, judgment.ConsensusLocalID).Scan(&findingID)
	if err == sql.ErrNoRows {
		return fmt.Errorf("el hallazgo de consenso %s no existe en esta revisión", judgment.ConsensusLocalID)
	}
	if err != nil {
		return err
	}

	evidence, err := json.Marshal(redactarLista(judgment.Evidence))
	if err != nil {
		return err
	}
	err = conn.QueryRowContext(ctx, `
		INSERT INTO rejudgments (review_id, round, consensus_finding_id, reviewer, state, evidence)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(review_id, round, consensus_finding_id, reviewer) DO UPDATE SET
			state = excluded.state, evidence = excluded.evidence
		RETURNING id`,
		internalID, judgment.Round, findingID, string(judgment.Reviewer),
		string(judgment.State), string(evidence)).Scan(&judgment.ID)
	if err != nil {
		return fmt.Errorf("upsert rejudgment: %w", err)
	}

	judgments, err := reJudgmentsForFinding(connQuerier{ctx, conn}, internalID, findingID, reviewID, judgment.ConsensusLocalID)
	if err != nil {
		return err
	}
	// Solo la ronda que se acaba de escribir: agregar todas dejaría que un
	// RESOLVED de una corrección anterior complete la unanimidad de esta.
	agregado := domain.AggregateReJudgmentForRound(judgments, judgment.Round)
	// La ronda viaja con el estado, en la misma sentencia. Guardar el veredicto sin
	// su ronda lo convierte en un valor sin fecha, y RecordFix abría la corrección
	// siguiente dejándolo intacto: el veredicto leía como vigente un RESOLVED que
	// pertenecía a la ronda anterior y aprobaba sin haber re-verificado nada.
	if _, err := conn.ExecContext(ctx,
		`UPDATE consensus_findings SET rejudgment_state = ?, rejudgment_round = ? WHERE id = ?`,
		string(agregado), judgment.Round, findingID); err != nil {
		return fmt.Errorf("actualizar el estado agregado: %w", err)
	}

	if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
		return fmt.Errorf("confirmar el re-juicio: %w", err)
	}
	comprometida = true
	judgment.ReviewID = reviewID
	return nil
}

// connQuerier adapta una *sql.Conn a la interfaz querier, para poder releer los
// re-juicios dentro de la transacción abierta sobre esa conexión.
type connQuerier struct {
	ctx  context.Context
	conn *sql.Conn
}

func (q connQuerier) Query(query string, args ...any) (*sql.Rows, error) {
	return q.conn.QueryContext(q.ctx, query, args...)
}

func (r *ReviewRepository) ListReJudgments(project, reviewID, consensusLocalID string) ([]domain.ReJudgment, error) {
	internalID, err := r.lookupReviewID(project, reviewID)
	if err != nil {
		return nil, err
	}
	var findingID int64
	err = r.db.QueryRow(`SELECT id FROM consensus_findings WHERE review_id = ? AND consensus_local_id = ?`,
		internalID, consensusLocalID).Scan(&findingID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return reJudgmentsForFinding(r.db, internalID, findingID, reviewID, consensusLocalID)
}

// ListReviewReJudgments lee en una sola consulta los re-juicios de todos los
// hallazgos de la revisión (HCD-092). Antes el estado de una revisión hacía
// tres consultas por hallazgo y con 1000 hallazgos pasaba de 2 s en Windows.
// Como ListReJudgments, una revisión inexistente es un error.
func (r *ReviewRepository) ListReviewReJudgments(project, reviewID string) (map[string][]domain.ReJudgment, error) {
	internalID, err := r.lookupReviewID(project, reviewID)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.Query(`
		SELECT rj.id, rj.round, rj.reviewer, rj.state, rj.evidence, cf.consensus_local_id
		FROM rejudgments rj JOIN consensus_findings cf ON cf.id = rj.consensus_finding_id
		WHERE rj.review_id = ? AND cf.review_id = ?
		ORDER BY cf.id, rj.round, rj.reviewer`, internalID, internalID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string][]domain.ReJudgment{}
	for rows.Next() {
		var localID string
		judgment, err := scanReJudgment(rows, reviewID, &localID)
		if err != nil {
			return nil, err
		}
		judgment.ConsensusLocalID = localID
		out[localID] = append(out[localID], judgment)
	}
	return out, rows.Err()
}

// scanReJudgment lee id, ronda, revisor, estado y evidencia (más las columnas
// extra que pida el llamador) y protege la evidencia, igual en las lecturas
// por hallazgo y en bloque.
func scanReJudgment(rows *sql.Rows, reviewID string, extra ...any) (domain.ReJudgment, error) {
	judgment := domain.ReJudgment{ReviewID: reviewID}
	var reviewer, state, evidence string
	if err := rows.Scan(append([]any{&judgment.ID, &judgment.Round, &reviewer, &state, &evidence}, extra...)...); err != nil {
		return judgment, err
	}
	judgment.Reviewer = domain.Reviewer(reviewer)
	judgment.State = domain.ReJudgmentState(state)
	if err := json.Unmarshal([]byte(evidence), &judgment.Evidence); err != nil {
		return judgment, err
	}
	redactarEnLugar(judgment.Evidence)
	return judgment, nil
}

// querier abstrae *sql.DB y *sql.Tx para poder leer los re-juicios dentro y fuera de
// una transacción sin duplicar la consulta.
type querier interface {
	Query(query string, args ...any) (*sql.Rows, error)
}

func reJudgmentsForFinding(
	q querier, internalReviewID, findingID int64, reviewID, consensusLocalID string,
) ([]domain.ReJudgment, error) {
	rows, err := q.Query(`
		SELECT id, round, reviewer, state, evidence
		FROM rejudgments WHERE review_id = ? AND consensus_finding_id = ?
		ORDER BY round, reviewer`, internalReviewID, findingID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []domain.ReJudgment
	for rows.Next() {
		judgment, err := scanReJudgment(rows, reviewID)
		if err != nil {
			return nil, err
		}
		judgment.ConsensusLocalID = consensusLocalID
		out = append(out, judgment)
	}
	return out, rows.Err()
}

// RecordFixAtomically escribe la ronda de corrección completa en una transacción.
//
// Se abre con BEGIN IMMEDIATE, no con el BEGIN diferido por defecto: el bloqueo de
// escritura se toma al abrir y no en el primer INSERT, que es lo que cierra la
// ventana entre contar las rondas existentes y escribir la nueva. El UNIQUE
// (review_id, round) es la red de seguridad final, y el recuento contra
// ExpectedRounds convierte la carrera perdida en un error explícito en vez de un
// sobrescrito silencioso.
func (r *ReviewRepository) RecordFixAtomically(
	project, reviewID string, transition ports.FixTransition,
) error {
	ctx := context.Background()
	// Una conexión dedicada, no una transacción de database/sql: db.Begin() emite
	// un BEGIN diferido, que en WAL toma el bloqueo de escritura al primer INSERT y
	// no al abrir. Entre el COUNT y el INSERT cabe otra transacción, y el perdedor
	// recibe SQLITE_BUSY_SNAPSHOT, que el busy_timeout NO reintenta. BEGIN IMMEDIATE
	// toma el bloqueo desde el principio y el busy_timeout sí lo cubre.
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
	var vigente, original sql.NullString
	err = conn.QueryRowContext(ctx,
		`SELECT id, status, current_target_digest, target_digest FROM reviews
		 WHERE project = ? AND review_id = ?`,
		project, reviewID).Scan(&internalID, &estado, &vigente, &original)
	if err == sql.ErrNoRows {
		return fmt.Errorf("review %s not found", reviewID)
	}
	if err != nil {
		return err
	}

	// El estado se revalida DENTRO de la transacción, y no basta con el digest: una
	// finalización NO cambia el target, así que una corrección que llegaba tarde
	// pasaba la comprobación de abajo y reabría una revisión ya terminal.
	if transition.ExpectedStatus != "" && domain.ReviewStatus(estado) != transition.ExpectedStatus {
		return fmt.Errorf(
			"la revisión pasó a %s mientras se registraba la corrección de la ronda %d",
			estado, transition.NextRound,
		)
	}

	// El target vigente se revalida DENTRO de la transacción. El caso de uso ya lo
	// comprobó, pero con una lectura de fuera: dos correcciones simultáneas leían
	// el mismo target, derivaban rondas distintas y se registraban las dos.
	actual := vigente.String
	if actual == "" {
		actual = original.String
	}
	if transition.ExpectedBaseDigest != "" && actual != transition.ExpectedBaseDigest {
		return fmt.Errorf("la ronda %d ya fue registrada por otra corrección (target vigente %s, se esperaba %s)",
			transition.NextRound, actual, transition.ExpectedBaseDigest)
	}

	var rondas int
	if err := conn.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM fix_rounds WHERE review_id = ?`, internalID).Scan(&rondas); err != nil {
		return err
	}
	if rondas != transition.ExpectedRounds {
		return fmt.Errorf("la ronda %d ya fue registrada por otra corrección (hay %d rondas, se esperaban %d)",
			transition.NextRound, rondas, transition.ExpectedRounds)
	}

	delta := transition.Delta
	addressed := jsonArray(delta.AddressedConsensusIDs)
	paths := jsonArray(delta.ModifiedPaths)
	verification := jsonArray(redactarLista(delta.Verification))
	err = conn.QueryRowContext(ctx, `
		INSERT INTO fix_rounds
			(review_id, round, base_target_digest, fixed_target_digest, addressed_consensus_ids,
			 modified_paths, verification, diff_digest)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING id`, internalID, delta.Round, delta.BaseTargetDigest, delta.FixedTargetDigest,
		addressed, paths, verification, delta.DiffDigest).Scan(&delta.ID)
	if err != nil {
		// Lo esperable es la colisión UNIQUE(review_id, round) con otra corrección
		// simultánea, pero el error real (disco, E/S, conexión) debe viajar.
		return fmt.Errorf("registrar la ronda %d (¿ya la registró otra corrección?): %w", transition.NextRound, err)
	}

	result, err := conn.ExecContext(ctx, `
		UPDATE reviews SET round = ?, status = ?, current_target_digest = ?, updated_at = `+Now+`
		WHERE id = ?`, transition.NextRound, string(transition.NextStatus),
		transition.CurrentTargetDigest, internalID)
	if err != nil {
		return fmt.Errorf("avanzar la revisión: %w", err)
	}
	if err := requireAffected(result, "review"); err != nil {
		return err
	}

	// Abrir una ronda invalida el veredicto de re-juicio de la anterior, en la misma
	// transacción que la abre. La columna es derivada y no debe sobrevivir al target
	// del que se dedujo: dejarla puesta hacía que review_status siguiera mostrando
	// RESOLVED sobre un código que ya nadie había vuelto a mirar.
	if _, err := conn.ExecContext(ctx, `
		UPDATE consensus_findings SET rejudgment_state = NULL, rejudgment_round = NULL
		WHERE review_id = ?`, internalID); err != nil {
		return fmt.Errorf("invalidar los re-juicios de la ronda anterior: %w", err)
	}

	if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
		return fmt.Errorf("confirmar la corrección: %w", err)
	}
	comprometida = true
	delta.ReviewID = reviewID
	return nil
}
