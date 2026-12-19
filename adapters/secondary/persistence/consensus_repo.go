package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"mem/domain"
)

func (r *ReviewRepository) UpsertReviewerResult(project, reviewID string, result *domain.ReviewerResult) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	internalID, err := reviewInternalID(tx, project, reviewID)
	if err != nil {
		return err
	}
	if err := persistReviewerResult(context.Background(), tx, internalID, reviewID, result); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit reviewer result: %w", err)
	}
	return nil
}

// UpsertReviewerResultAtomically comprueba la fase y la ronda bajo el mismo
// BEGIN IMMEDIATE que persiste el resultado. La comprobación previa del caso de
// uso sigue dando errores tempranos, pero esta es la que cierra la carrera.
func (r *ReviewRepository) UpsertReviewerResultAtomically(
	project, reviewID string,
	expectedStatus domain.ReviewStatus,
	expectedRound int,
	result *domain.ReviewerResult,
) error {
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
	var status string
	var round int
	err = conn.QueryRowContext(ctx,
		`SELECT id, status, round FROM reviews WHERE project = ? AND review_id = ?`,
		project, reviewID,
	).Scan(&internalID, &status, &round)
	if err == sql.ErrNoRows {
		return fmt.Errorf("review %s not found", reviewID)
	}
	if err != nil {
		return err
	}
	actualStatus := domain.ReviewStatus(status)
	if actualStatus.Terminal() {
		return fmt.Errorf("la revisión está en estado terminal %s y no admite cambios", status)
	}
	if actualStatus != expectedStatus || round != expectedRound {
		return fmt.Errorf(
			"la revisión cambió a %s ronda %d mientras se enviaba el resultado; vuelve a intentarlo",
			status, round,
		)
	}
	faseEsperada := domain.ReviewAwaitingReviewers
	if round > 0 {
		faseEsperada = domain.ReviewRejudging
	}
	if actualStatus != faseEsperada {
		// Fuera de la fase de recogida, la guarda protege UNA cosa: que un reenvío no
		// MUTE las fuentes sobre las que ya se construyó el consenso. Rechazar por
		// fase a secas cerraba además dos puertas que deben seguir abiertas.
		//
		// La primera es el fail-closed. consensus_ready lo escribe el propio envío
		// del segundo revisor, así que la ventana se cerraba en el mismo instante en
		// que ambos terminaban: a partir de ahí nadie podía declarar failure y la
		// transición consensus_ready -> incomplete quedaba inalcanzable, con el
		// dominio declarándola legal y sin nadie capaz de ejecutarla. Una ejecución
		// inválida terminaba APPROVED, que es justo lo que INV-010 prohíbe.
		//
		// La segunda es la idempotencia de reenvío que promete FR-039: un reintento
		// de transporte con contenido idéntico pasaba de no-op a error duro.
		if result.Status == domain.ReviewerResultFailure {
			// Declarar el fallo es hablar de la EJECUCIÓN del revisor, no aportar
			// material nuevo. Dejar pasar el failure sin mirar su contenido convertía
			// la declaración en una vía de escritura libre: persistReviewerResult
			// escribe los hallazgos con ON CONFLICT DO UPDATE, así que uno con el
			// mismo local_id reescribía el claim, la severidad o la evidencia de la
			// fuente sobre la que YA se había construido el consenso —justo lo que
			// esta guarda existe para impedir—.
			//
			// Rechazar solo los hallazgos, y no el failure, es lo que mantiene las
			// dos invariantes a la vez: el fail-closed sigue alcanzable y las fuentes
			// del consenso siguen siendo inmutables. Es la misma regla que ya rige en
			// las rondas de revalidación, y por el mismo motivo: no hay consenso que
			// pueda clasificar un hallazgo que llega aquí.
			if len(result.Findings) > 0 {
				return fmt.Errorf(
					"la revisión está en %s: un resultado failure puede declararse siempre, "+
						"pero no puede traer hallazgos; envíalo sin ellos y abre una revisión "+
						"nueva para el material que no estuviera clasificado",
					status,
				)
			}
		} else {
			identico, err := resultadoCoincideConElPersistido(ctx, connQuerier{ctx, conn}, internalID, result)
			if err != nil {
				return err
			}
			if !identico {
				return fmt.Errorf(
					"la revisión está en %s y los resultados de la ronda %d ya no se pueden modificar",
					status, round,
				)
			}
		}
	}
	if result.Round != round {
		return fmt.Errorf("el resultado pertenece a la ronda %d, la vigente es la %d", result.Round, round)
	}
	// «Un resultado failure es final para la ronda» se comprobaba SOLO en el caso de
	// uso, con un ListReviewerResults suelto fuera de toda transacción. Entre esa
	// lectura y esta escritura cabía un envío success que pisaba el failure vía
	// ON CONFLICT DO UPDATE, y el ledger quedaba sin rastro de la ejecución fallida.
	// La comprobación previa sigue dando errores tempranos; esta cierra la carrera.
	var previo string
	err = conn.QueryRowContext(ctx,
		`SELECT status FROM reviewer_results WHERE review_id = ? AND reviewer = ? AND round = ?`,
		internalID, string(result.Reviewer), round,
	).Scan(&previo)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if err == nil && domain.ReviewerResultStatus(previo) == domain.ReviewerResultFailure {
		return fmt.Errorf("failed reviewer result is final for this round")
	}
	if err := persistReviewerResult(ctx, conn, internalID, reviewID, result); err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
		return fmt.Errorf("commit reviewer result: %w", err)
	}
	comprometida = true
	return nil
}

type reviewerResultWriter interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// resultadoCoincideConElPersistido indica si el resultado entrante es, campo a campo,
// el que ya está guardado para ese revisor y esa ronda.
//
// La comparación se hace sobre los valores REDACTADOS porque es lo que hay en la
// tabla: persistReviewerResult redacta claim y evidence al escribir, así que comparar
// contra el texto crudo declararía «distinto» un reenvío idéntico que cite un secreto
// —exactamente el reintento que esto existe para dejar pasar—.
//
// submitted_at queda fuera a propósito: un reintento idéntico no cambia el juicio, y
// meter la marca de tiempo haría que ningún reenvío coincidiera nunca.
func resultadoCoincideConElPersistido(
	ctx context.Context, q querier, internalID int64, result *domain.ReviewerResult,
) (bool, error) {
	rows, err := q.Query(`
		SELECT rr.provider, rr.model, rr.status,
		       f.local_id, f.location, f.severity, f.category, f.claim,
		       f.evidence_class, f.evidence, f.confidence,
		       COALESCE(f.settled_ref, 0), COALESCE(f.settled, 0)
		FROM reviewer_results rr
		LEFT JOIN findings f ON f.reviewer_result_id = rr.id
		WHERE rr.review_id = ? AND rr.reviewer = ? AND rr.round = ?
		ORDER BY f.local_id`, internalID, string(result.Reviewer), result.Round)
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()

	type hallazgoGuardado struct {
		localID, location, severity, category, claim string
		evidenceClass, evidence, confidence          string
		settledRef, settled                          int64
	}
	var provider, model, status string
	guardados := make(map[string]hallazgoGuardado)
	filas := 0
	for rows.Next() {
		var localID, location, severity, category, claim sql.NullString
		var evidenceClass, evidence, confidence sql.NullString
		var settledRef, settled int64
		if err := rows.Scan(
			&provider, &model, &status,
			&localID, &location, &severity, &category, &claim,
			&evidenceClass, &evidence, &confidence, &settledRef, &settled,
		); err != nil {
			return false, err
		}
		filas++
		if !localID.Valid {
			continue
		}
		guardados[localID.String] = hallazgoGuardado{
			localID: localID.String, location: location.String, severity: severity.String,
			category: category.String, claim: claim.String, evidenceClass: evidenceClass.String,
			evidence: evidence.String, confidence: confidence.String,
			settledRef: settledRef, settled: settled,
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	// Sin fila previa no hay nada que reenviar: es un alta, y un alta fuera de fase
	// sí debe rechazarse.
	if filas == 0 {
		return false, nil
	}
	if provider != result.Provider || model != result.Model || status != string(result.Status) {
		return false, nil
	}
	if len(guardados) != len(result.Findings) {
		return false, nil
	}
	for i := range result.Findings {
		entrante := &result.Findings[i]
		guardado, existe := guardados[entrante.LocalID]
		if !existe {
			return false, nil
		}
		evidence, err := json.Marshal(redactarLista(entrante.Evidence))
		if err != nil {
			return false, err
		}
		if guardado.location != entrante.Location ||
			guardado.severity != string(entrante.Severity) ||
			guardado.category != entrante.Category ||
			guardado.claim != redactarTexto(entrante.Claim) ||
			guardado.evidenceClass != string(entrante.EvidenceClass) ||
			guardado.evidence != string(evidence) ||
			guardado.confidence != entrante.Confidence ||
			// HCD-032: cambiar la cita de un heredado no es un reenvío idéntico.
			guardado.settledRef != entrante.SettledRef ||
			guardado.settled != int64(boolToInt(entrante.Settled)) {
			return false, nil
		}
	}
	return true, nil
}

func persistReviewerResult(
	ctx context.Context,
	writer reviewerResultWriter,
	internalID int64,
	reviewID string,
	result *domain.ReviewerResult,
) error {
	var resultID int64
	err := writer.QueryRowContext(ctx, `
		INSERT INTO reviewer_results (review_id, reviewer, round, provider, model, status, submitted_at)
		VALUES (?, ?, ?, ?, ?, ?, `+Now+`)
		ON CONFLICT(review_id, reviewer, round) DO UPDATE SET
			provider = excluded.provider, model = excluded.model, status = excluded.status, submitted_at = excluded.submitted_at
		RETURNING id`,
		internalID, string(result.Reviewer), result.Round, result.Provider, result.Model, string(result.Status),
	).Scan(&resultID)
	if err != nil {
		return fmt.Errorf("upsert reviewer result: %w", err)
	}
	result.ID = resultID
	result.ReviewID = reviewID
	for i := range result.Findings {
		finding := &result.Findings[i]
		evidence, err := json.Marshal(redactarLista(finding.Evidence))
		if err != nil {
			return fmt.Errorf("encode finding evidence: %w", err)
		}
		err = writer.QueryRowContext(ctx, `
			INSERT INTO findings (reviewer_result_id, local_id, location, severity, category, claim, evidence_class, evidence, confidence, settled_ref, settled)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(reviewer_result_id, local_id) DO UPDATE SET
				location = excluded.location, severity = excluded.severity, category = excluded.category,
				claim = excluded.claim, evidence_class = excluded.evidence_class,
				evidence = excluded.evidence, confidence = excluded.confidence,
				settled_ref = excluded.settled_ref, settled = excluded.settled
			RETURNING id`, resultID, finding.LocalID, finding.Location, string(finding.Severity), finding.Category,
			redactarTexto(finding.Claim), string(finding.EvidenceClass), string(evidence), finding.Confidence,
			finding.SettledRef, boolToInt(finding.Settled)).Scan(&finding.ID)
		if err != nil {
			return fmt.Errorf("upsert finding %s: %w", finding.LocalID, err)
		}
		finding.ReviewerResultID = resultID
	}
	return nil
}

func (r *ReviewRepository) ListReviewerResults(project, reviewID string, round int) ([]domain.ReviewerResult, error) {
	rows, err := r.db.Query(`
		SELECT rr.id, rr.reviewer, rr.round, rr.provider, rr.model, rr.status, rr.submitted_at
		FROM reviewer_results rr JOIN reviews rv ON rv.id = rr.review_id
		WHERE rv.project = ? AND rv.review_id = ? AND rr.round = ? ORDER BY rr.reviewer`, project, reviewID, round)
	if err != nil {
		return nil, fmt.Errorf("list reviewer results: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []domain.ReviewerResult
	for rows.Next() {
		var result domain.ReviewerResult
		var reviewer, status, submittedAt string
		if err := rows.Scan(&result.ID, &reviewer, &result.Round, &result.Provider, &result.Model, &status, &submittedAt); err != nil {
			return nil, err
		}
		result.ReviewID = reviewID
		result.Reviewer = domain.Reviewer(reviewer)
		result.Status = domain.ReviewerResultStatus(status)
		result.SubmittedAt = parseReviewTime(submittedAt)
		result.Findings, err = r.findingsForResult(result.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, result)
	}
	return out, rows.Err()
}

func (r *ReviewRepository) GetFinding(project, reviewID string, findingID int64) (*domain.Finding, error) {
	row := r.db.QueryRow(`
		SELECT f.id, f.reviewer_result_id, f.local_id, f.location, f.severity, f.category,
		       f.claim, f.evidence_class, f.evidence, f.confidence, COALESCE(f.settled_ref, 0), COALESCE(f.settled, 0)
		FROM findings f
		JOIN reviewer_results rr ON rr.id = f.reviewer_result_id
		JOIN reviews rv ON rv.id = rr.review_id
		WHERE rv.project = ? AND rv.review_id = ? AND f.id = ?`, project, reviewID, findingID)
	finding, err := scanFinding(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return finding, err
}

func (r *ReviewRepository) ListFindings(project, reviewID string, round int) ([]domain.Finding, error) {
	rows, err := r.db.Query(`
		SELECT f.id, f.reviewer_result_id, f.local_id, f.location, f.severity, f.category,
		       f.claim, f.evidence_class, f.evidence, f.confidence, COALESCE(f.settled_ref, 0), COALESCE(f.settled, 0)
		FROM findings f
		JOIN reviewer_results rr ON rr.id = f.reviewer_result_id
		JOIN reviews rv ON rv.id = rr.review_id
		WHERE rv.project = ? AND rv.review_id = ? AND rr.round = ? ORDER BY f.id`, project, reviewID, round)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []domain.Finding
	for rows.Next() {
		finding, err := scanFinding(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *finding)
	}
	return out, rows.Err()
}

// upsertConsensusSQL escribe un hallazgo de consenso. Se comparte entre la escritura
// suelta y ReplaceConsensusRound para que la ronda completa y la fila individual no
// puedan divergir en columnas.
const upsertConsensusSQL = `
	INSERT INTO consensus_findings
		(review_id, round, consensus_local_id, status, severity, claim, source_finding_ids,
		 rejudgment_state, round_fingerprint, rejudgment_round)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(review_id, consensus_local_id) DO UPDATE SET
		round = excluded.round, status = excluded.status, severity = excluded.severity,
		claim = excluded.claim, source_finding_ids = excluded.source_finding_ids,
		rejudgment_state = excluded.rejudgment_state, round_fingerprint = excluded.round_fingerprint,
		rejudgment_round = excluded.rejudgment_round
	RETURNING id`

func consensusArgs(internalID int64, finding *domain.ConsensusFinding) ([]any, error) {
	sources, err := json.Marshal(finding.SourceFindingIDs)
	if err != nil {
		return nil, err
	}
	return []any{
		internalID, finding.Round, finding.ConsensusLocalID, string(finding.Status),
		string(finding.Severity), redactarTexto(finding.Claim), string(sources),
		nullableRejudgment(finding.RejudgmentState), finding.RoundFingerprint,
		finding.RejudgmentRound,
	}, nil
}

func (r *ReviewRepository) UpsertConsensusFinding(project, reviewID string, finding *domain.ConsensusFinding) error {
	internalID, err := r.lookupReviewID(project, reviewID)
	if err != nil {
		return err
	}
	args, err := consensusArgs(internalID, finding)
	if err != nil {
		return err
	}
	if err := r.db.QueryRow(upsertConsensusSQL, args...).Scan(&finding.ID); err != nil {
		return fmt.Errorf("upsert consensus finding: %w", err)
	}
	finding.ReviewID = reviewID
	return nil
}

// ReplaceConsensusRound persiste la clasificación completa de una ronda dentro de una
// única transacción, con la comprobación de "ya existe" hecha DENTRO de ella.
//
// Antes esto era un check-then-write en el caso de uso: listar los hallazgos, ver el
// ledger vacío y recorrer un bucle de inserciones, cada una en su propia transacción
// implícita. Dos llamadas simultáneas veían las dos el ledger vacío y escribían las
// dos, dejando la ronda mezclada; y un error a mitad del bucle dejaba media
// clasificación escrita, que es exactamente el estado que hayFuentesSinClasificar
// tiene que detectar más tarde. Ahora la ronda entra entera o no entra.
func (r *ReviewRepository) ReplaceConsensusRound(
	project, reviewID string, expectedRound int, fingerprint string,
	findings []domain.ConsensusFinding,
) ([]domain.ConsensusFinding, bool, error) {
	ctx := context.Background()
	// Conexión dedicada con BEGIN IMMEDIATE, por el mismo motivo que
	// RecordFixAtomically y UpsertReJudgment: el BEGIN diferido de database/sql toma
	// el bloqueo en la primera escritura y en WAL el perdedor recibe un SQLITE_BUSY
	// que el busy_timeout no reintenta para una transacción que ya leyó.
	conn, err := r.db.Conn(ctx)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		return nil, false, fmt.Errorf("tomar el bloqueo de escritura: %w", err)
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
	err = conn.QueryRowContext(ctx,
		`SELECT id, status, round FROM reviews WHERE project = ? AND review_id = ?`,
		project, reviewID).Scan(&internalID, &estado, &ronda)
	if err == sql.ErrNoRows {
		return nil, false, fmt.Errorf("review %s not found", reviewID)
	}
	if err != nil {
		return nil, false, err
	}
	// Estado y ronda se revalidan aquí dentro: el caso de uso los comprobó con una
	// lectura de fuera, y entre esa lectura y esta escritura cabe una corrección
	// entera o una finalización.
	if domain.ReviewStatus(estado).Terminal() {
		return nil, false, fmt.Errorf("la revisión está en estado terminal %s y no admite cambios", estado)
	}
	if ronda != expectedRound {
		return nil, false, fmt.Errorf(
			"la revisión avanzó a la ronda %d mientras se construía el consenso de la ronda %d",
			ronda, expectedRound,
		)
	}

	existentes, err := consensusDeRonda(connQuerier{ctx, conn}, internalID, reviewID, expectedRound)
	if err != nil {
		return nil, false, err
	}
	if len(existentes) > 0 {
		// Reenviar la ronda exacta es una lectura; reemplazarla por otra distinta
		// permitiría reclasificar un confirmado como informativo justo antes de
		// finalizar, que es una aprobación falsa por otra puerta (FR-005).
		//
		// La huella se recalcula de las filas y no se lee de round_fingerprint: una
		// ronda escrita antes de esa columna la tiene vacía, y compararla con la
		// columna dejaría pasar el reemplazo justo en las revisiones más antiguas.
		if domain.ClassificationFingerprint(existentes) != fingerprint {
			return nil, false, fmt.Errorf(
				"la ronda %d ya tiene un consenso registrado y no admite reemplazo", expectedRound,
			)
		}
		return existentes, true, nil
	}

	persistidos := make([]domain.ConsensusFinding, len(findings))
	copy(persistidos, findings)
	for i := range persistidos {
		args, err := consensusArgs(internalID, &persistidos[i])
		if err != nil {
			return nil, false, err
		}
		if err := conn.QueryRowContext(ctx, upsertConsensusSQL, args...).Scan(&persistidos[i].ID); err != nil {
			return nil, false, fmt.Errorf("persistir el consenso %s: %w", persistidos[i].ConsensusLocalID, err)
		}
		persistidos[i].ReviewID = reviewID
	}

	if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
		return nil, false, fmt.Errorf("confirmar el consenso: %w", err)
	}
	comprometida = true
	return persistidos, false, nil
}

func (r *ReviewRepository) GetConsensusFinding(project, reviewID, localID string) (*domain.ConsensusFinding, error) {
	row := r.db.QueryRow(`
		SELECT cf.id, cf.round, cf.consensus_local_id, cf.status, cf.severity, cf.claim,
		       cf.source_finding_ids, cf.rejudgment_state, cf.round_fingerprint, cf.rejudgment_round
		FROM consensus_findings cf JOIN reviews rv ON rv.id = cf.review_id
		WHERE rv.project = ? AND rv.review_id = ? AND cf.consensus_local_id = ?`, project, reviewID, localID)
	finding, err := scanConsensus(row, reviewID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return finding, err
}

func (r *ReviewRepository) ListConsensusFindings(project, reviewID string, round int) ([]domain.ConsensusFinding, error) {
	// Una revisión inexistente devuelve lista vacía y ningún error, que es el
	// contrato que tenía la consulta original con su JOIN. Al extraer la consulta
	// para poder releerla dentro de una transacción se coló un lookup que traduce
	// "no hay filas" en error: un cambio de contrato de un método público del puerto
	// que nadie pidió. Hoy no tiene llamadores en producción, y eso no lo vuelve
	// inofensivo — lo vuelve una trampa para el primero que llegue.
	internalID, encontrada, err := r.lookupReviewIDOpcional(project, reviewID)
	if err != nil || !encontrada {
		return nil, err
	}
	return consensusDeRonda(r.db, internalID, reviewID, round)
}

// consensusDeRonda lee la clasificación de una ronda por el id interno de la revisión.
//
// Toma un querier en vez de usar r.db para que ReplaceConsensusRound pueda releer las
// filas DENTRO de su transacción. Comprobar si la ronda ya existe desde fuera es
// precisamente lo que hacía de esto un check-then-write.
func consensusDeRonda(q querier, internalID int64, reviewID string, round int) ([]domain.ConsensusFinding, error) {
	rows, err := q.Query(`
		SELECT cf.id, cf.round, cf.consensus_local_id, cf.status, cf.severity, cf.claim,
		       cf.source_finding_ids, cf.rejudgment_state, cf.round_fingerprint, cf.rejudgment_round
		FROM consensus_findings cf
		WHERE cf.review_id = ? AND cf.round = ? ORDER BY cf.id`, internalID, round)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []domain.ConsensusFinding
	for rows.Next() {
		finding, err := scanConsensus(rows, reviewID)
		if err != nil {
			return nil, err
		}
		out = append(out, *finding)
	}
	return out, rows.Err()
}

func (r *ReviewRepository) ListAllConsensusFindings(project, reviewID string) ([]domain.ConsensusFinding, error) {
	rows, err := r.db.Query(`
		SELECT cf.id, cf.round, cf.consensus_local_id, cf.status, cf.severity, cf.claim,
		       cf.source_finding_ids, cf.rejudgment_state, cf.round_fingerprint, cf.rejudgment_round
		FROM consensus_findings cf JOIN reviews rv ON rv.id = cf.review_id
		WHERE rv.project = ? AND rv.review_id = ? ORDER BY cf.id`, project, reviewID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []domain.ConsensusFinding
	for rows.Next() {
		finding, err := scanConsensus(rows, reviewID)
		if err != nil {
			return nil, err
		}
		out = append(out, *finding)
	}
	return out, rows.Err()
}
