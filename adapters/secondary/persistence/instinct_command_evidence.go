package persistence

import (
	"context"
	"time"

	"mem/domain"
)

func canonicalEvidence(slug, label string) bool {
	key, canonical := domain.CommandInstinctPattern(label)
	return key != "" && key == slug && canonical == label
}

func (s *InstinctStore) CommandEvidence(ctx context.Context, origin string) ([]domain.CommandEvidence, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT e.slug,e.label,e.observations,e.last_seen_ns
FROM instinct_command_evidence e JOIN instinct_stats i ON i.project=e.project AND i.slug=e.slug
WHERE e.project=? AND e.origin=? AND i.status!='rejected'`, s.project, origin)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []domain.CommandEvidence
	for rows.Next() {
		var e domain.CommandEvidence
		var seen int64
		if err := rows.Scan(&e.Slug, &e.Label, &e.Observations, &seen); err != nil {
			return nil, err
		}
		e.LastSeen = time.Unix(0, seen).UTC()
		result = append(result, e)
	}
	return result, rows.Err()
}

func (s *InstinctGlobalStore) RecordCommandEvidence(ctx context.Context, origin, contributor string, evidence []domain.CommandEvidence) error {
	if origin == "" || contributor == "" || len(evidence) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, row := range evidence {
		if row.Observations <= 0 || row.LastSeen.IsZero() || !canonicalEvidence(row.Slug, row.Label) {
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO instinct_verified_commands(origin,contributor,slug,label,observations,last_seen_ns)
VALUES(?,?,?,?,?,?) ON CONFLICT(origin,contributor,slug) DO UPDATE SET
observations=MAX(instinct_verified_commands.observations,excluded.observations),
last_seen_ns=MAX(instinct_verified_commands.last_seen_ns,excluded.last_seen_ns)`,
			origin, contributor, row.Slug, row.Label, row.Observations, row.LastSeen.UnixNano()); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *InstinctGlobalStore) verifiedGlobalCommands(ctx context.Context, minConfidence float64) ([]domain.Instinct, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT slug,origin,MAX(label),SUM(observations),MAX(last_seen_ns)
FROM instinct_verified_commands GROUP BY slug,origin ORDER BY slug,origin`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Instinct
	var current domain.Instinct
	var newest int64
	flush := func() {
		if len(current.Projects) >= 2 && current.Confidence+1e-9 >= minConfidence {
			current.LastSeen = time.Unix(0, newest).UTC().Format(time.RFC3339Nano)
			out = append(out, current)
		}
	}
	for rows.Next() {
		var slug, origin, label string
		var n int
		var seen int64
		if err := rows.Scan(&slug, &origin, &label, &n, &seen); err != nil {
			return nil, err
		}
		confidence := domain.InstinctConfidence(n, 0)
		if confidence+1e-9 < .5 || !canonicalEvidence(slug, label) {
			continue
		}
		if current.Slug != slug {
			flush()
			current = domain.Instinct{Slug: slug, Kind: "cmd", Scope: "global", Status: "proposed", Description: label}
			newest = seen
		}
		current.Projects = append(current.Projects, origin)
		current.Confidence = max(current.Confidence, confidence)
		newest = max(newest, seen)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	flush()
	return out, nil
}

func (u UnavailableInstinctGlobal) RecordCommandEvidence(context.Context, string, string, []domain.CommandEvidence) error {
	return u.err()
}
