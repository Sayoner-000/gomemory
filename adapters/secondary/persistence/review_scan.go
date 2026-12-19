package persistence

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"mem/domain"
)

type scanner interface {
	Scan(dest ...any) error
}

// reviewColumns fija el orden de lectura de una revisión. Existe como constante
// porque tres consultas distintas deben coincidir columna a columna con reviewRow:
// listarlas a mano en cada una es la forma habitual de que una se quede atrás al
// añadir un campo.
const reviewColumns = `target_type, target_revision, target_digest, target_scope, max_fix_rounds,
	       auto_fix_severities, independence_level, independence_reason, round, status,
	       verdict, created_at, updated_at, current_target_digest, fix_authorized,
	       reviewer_a_provider, reviewer_a_model, reviewer_b_provider, reviewer_b_model,
	       since_review_id, delta_scope, delta_source`

// reviewRow son los valores crudos de una fila de reviews. Las columnas de la
// funcionalidad 028 se leen como nullable: una base anterior las tiene a NULL y debe
// seguir abriendo con el comportamiento de antes.
type reviewRow struct {
	targetType, revision, digest, scopeJSON string
	maxRounds                               int
	severitiesJSON, independence, reason    string
	round                                   int
	status                                  string
	verdict                                 sql.NullString
	createdAt, updatedAt                    string
	currentDigest                           sql.NullString
	fixAuthorized                           sql.NullInt64
	reviewerAProvider, reviewerAModel       sql.NullString
	reviewerBProvider, reviewerBModel       sql.NullString
	sinceReviewID, deltaScope, deltaSource  sql.NullString
}

func (raw *reviewRow) dest() []any {
	return []any{
		&raw.targetType, &raw.revision, &raw.digest, &raw.scopeJSON, &raw.maxRounds,
		&raw.severitiesJSON, &raw.independence, &raw.reason, &raw.round, &raw.status,
		&raw.verdict, &raw.createdAt, &raw.updatedAt, &raw.currentDigest, &raw.fixAuthorized,
		&raw.reviewerAProvider, &raw.reviewerAModel, &raw.reviewerBProvider, &raw.reviewerBModel,
		&raw.sinceReviewID, &raw.deltaScope, &raw.deltaSource,
	}
}

func (raw *reviewRow) toDomain(project, reviewID string) (*domain.Review, error) {
	var scope []string
	if err := json.Unmarshal([]byte(raw.scopeJSON), &scope); err != nil {
		return nil, err
	}
	// Las filas anteriores a la protección al escribir se depuran al leer.
	scope = protectTextList(scope)
	var severities []domain.Severity
	if err := json.Unmarshal([]byte(raw.severitiesJSON), &severities); err != nil {
		return nil, err
	}
	target, err := domain.NewTarget(domain.TargetType(raw.targetType), raw.revision, raw.digest, scope)
	if err != nil {
		return nil, err
	}
	target.CreatedAt = parseReviewTime(raw.createdAt)
	review := &domain.Review{
		ID: reviewID, Project: project, Target: target, MaxFixRounds: raw.maxRounds, AutoFixSeverities: severities,
		IndependenceLevel: domain.IndependenceLevel(raw.independence), IndependenceReason: raw.reason, Round: raw.round,
		Status: domain.ReviewStatus(raw.status), Verdict: domain.Verdict(raw.verdict.String),
		CreatedAt: parseReviewTime(raw.createdAt), UpdatedAt: parseReviewTime(raw.updatedAt),
		CurrentTargetDigest: raw.currentDigest.String,
		// NULL = revisión anterior a 028: autorizaba corregir, porque no existía
		// ninguna que no lo hiciera. Interpretarla como solo lectura la escalaría
		// sin que nadie lo hubiera pedido.
		FixAuthorized: !raw.fixAuthorized.Valid || raw.fixAuthorized.Int64 != 0,
		ReviewerA: domain.ReviewerIdentity{
			Provider: raw.reviewerAProvider.String, Model: raw.reviewerAModel.String,
		},
		ReviewerB: domain.ReviewerIdentity{
			Provider: raw.reviewerBProvider.String, Model: raw.reviewerBModel.String,
		},
	}
	if review.CurrentTargetDigest == "" {
		review.CurrentTargetDigest = target.Digest()
	}
	review.SinceReviewID = raw.sinceReviewID.String
	review.DeltaSource = domain.DeltaSource(raw.deltaSource.String)
	if raw.deltaScope.Valid && raw.deltaScope.String != "" {
		if err := json.Unmarshal([]byte(raw.deltaScope.String), &review.DeltaScope); err != nil {
			return nil, err
		}
		review.DeltaScope = protectTextList(review.DeltaScope)
	}
	return review, nil
}

func scanReview(row scanner, project, reviewID string) (*domain.Review, error) {
	var raw reviewRow
	err := row.Scan(raw.dest()...)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return raw.toDomain(project, reviewID)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func scanFinding(row scanner) (*domain.Finding, error) {
	var finding domain.Finding
	var severity, evidenceClass, evidence string
	var settled int
	if err := row.Scan(&finding.ID, &finding.ReviewerResultID, &finding.LocalID, &finding.Location, &severity,
		&finding.Category, &finding.Claim, &evidenceClass, &evidence, &finding.Confidence, &finding.SettledRef, &settled); err != nil {
		return nil, err
	}
	finding.Settled = settled != 0
	finding.Severity = domain.Severity(severity)
	finding.EvidenceClass = domain.EvidenceClass(evidenceClass)
	if err := json.Unmarshal([]byte(evidence), &finding.Evidence); err != nil {
		return nil, err
	}
	finding.Claim = redactarTexto(finding.Claim)
	redactarEnLugar(finding.Evidence)
	return &finding, nil
}

func (r *ReviewRepository) findingsForResult(resultID int64) ([]domain.Finding, error) {
	rows, err := r.db.Query(`
		SELECT id, reviewer_result_id, local_id, location, severity, category, claim, evidence_class, evidence, confidence,
		       COALESCE(settled_ref, 0), COALESCE(settled, 0)
		FROM findings WHERE reviewer_result_id = ? ORDER BY id`, resultID)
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

func scanConsensus(row scanner, reviewID string) (*domain.ConsensusFinding, error) {
	var finding domain.ConsensusFinding
	var status, severity, sources string
	var rejudgment, fingerprint sql.NullString
	var rejudgmentRound sql.NullInt64
	if err := row.Scan(&finding.ID, &finding.Round, &finding.ConsensusLocalID, &status, &severity,
		&finding.Claim, &sources, &rejudgment, &fingerprint, &rejudgmentRound); err != nil {
		return nil, err
	}
	finding.ReviewID = reviewID
	finding.Status = domain.ConsensusStatus(status)
	finding.Severity = domain.Severity(severity)
	finding.RejudgmentState = domain.ReJudgmentState(rejudgment.String)
	finding.RoundFingerprint = fingerprint.String
	finding.RejudgmentRound = int(rejudgmentRound.Int64)
	if err := json.Unmarshal([]byte(sources), &finding.SourceFindingIDs); err != nil {
		return nil, err
	}
	finding.Claim = redactarTexto(finding.Claim)
	return &finding, nil
}

// lookupReviewIDOpcional distingue "no existe" de "falló la consulta". Es lo que
// permite que una consulta de listado devuelva vacío en vez de error sin tener que
// inspeccionar el texto del error de lookupReviewID.
func (r *ReviewRepository) lookupReviewIDOpcional(project, reviewID string) (int64, bool, error) {
	var id int64
	err := r.db.QueryRow(`SELECT id FROM reviews WHERE project = ? AND review_id = ?`, project, reviewID).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

func (r *ReviewRepository) lookupReviewID(project, reviewID string) (int64, error) {
	var id int64
	err := r.db.QueryRow(`SELECT id FROM reviews WHERE project = ? AND review_id = ?`, project, reviewID).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("review %s not found", reviewID)
	}
	return id, err
}

func reviewInternalID(tx *sql.Tx, project, reviewID string) (int64, error) {
	var id int64
	err := tx.QueryRow(`SELECT id FROM reviews WHERE project = ? AND review_id = ?`, project, reviewID).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("review %s not found", reviewID)
	}
	return id, err
}

func requireAffected(result sql.Result, entity string) error {
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("%s not found", entity)
	}
	return nil
}

func nullableVerdict(verdict domain.Verdict) any {
	if verdict == "" {
		return nil
	}
	return string(verdict)
}

func nullableRejudgment(state domain.ReJudgmentState) any {
	if state == "" {
		return nil
	}
	return string(state)
}

func formatReviewTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Format("2006-01-02 15:04:05")
}

func parseReviewTime(value string) time.Time {
	return parseStoredTime(sql.NullString{String: value, Valid: value != ""})
}

// redactarTexto aplica al ledger de revisión la misma depuración que ya protege
// a las memorias (InsertMemory).
//
// Un revisor CITA el código que analiza: si esa línea trae una credencial, la
// cita entra en `claim`, en `evidence` o en `verification`. Sin esto, una
// revisión de seguridad se convierte en el sitio donde el secreto queda
// persistido en claro y luego se sirve por `mem review show` — y el ledger está
// pensado para durar, así que el descuido no caduca. Los lectores del ledger
// también la aplican, para que filas anteriores a la redacción al escribir no
// se reemitan en crudo (como relation.go).
func redactarTexto(s string) string {
	return domain.ProtectText(s)
}

// redactarEnLugar depura una lista leída sin convertir nil en vacía.
func redactarEnLugar(items []string) {
	for i := range items {
		items[i] = redactarTexto(items[i])
	}
}

// jsonArray serializa una lista para las columnas JSON de fix_rounds, que
// declaran DEFAULT '[]': una lista nil se guarda como "[]", nunca como "null".
// json.Marshal de un []string no puede fallar, por eso no hay error que propagar.
// rollbackOrDiscard deshace la transacción de una conexión dedicada. Si el
// ROLLBACK falla, marca la conexión como inválida para que database/sql la
// cierre en vez de devolverla al pool con la transacción abierta: la siguiente
// sentencia en autocommit que la reutilizara quedaría dentro y se perdería.
func rollbackOrDiscard(ctx context.Context, conn *sql.Conn) {
	if _, err := conn.ExecContext(ctx, `ROLLBACK`); err != nil {
		_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	}
}

func jsonArray(items []string) string {
	if items == nil {
		items = []string{}
	}
	out, _ := json.Marshal(items)
	return string(out)
}

func redactarLista(items []string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, redactarTexto(item))
	}
	return out
}

// protectTextList aplica ProtectText a cada elemento de una lista libre.
func protectTextList(items []string) []string {
	if items == nil {
		return nil
	}
	out := make([]string, len(items))
	for i, item := range items {
		out[i] = domain.ProtectText(item)
	}
	return out
}
