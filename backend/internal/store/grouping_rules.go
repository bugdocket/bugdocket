package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"bugdocket/internal/grouping"

	"github.com/jackc/pgx/v5"
)

// GroupingRewriteRule is API JSON for one rewrite rule.
type GroupingRewriteRule struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Position    int    `json:"position"`
	Enabled     bool   `json:"enabled"`
	Pattern     string `json:"pattern"`
	Replacement string `json:"replacement"`
}

// GroupingFingerprintRule is API JSON for one fingerprint rule.
type GroupingFingerprintRule struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Position    int             `json:"position"`
	Enabled     bool            `json:"enabled"`
	Conditions  json.RawMessage `json:"conditions"`
	Fingerprint []string        `json:"fingerprint"`
	Title       string          `json:"title"`
}

// GroupingPreview is the grouping form of a pasted message.
type GroupingPreview struct {
	NormalisedMessage string `json:"normalised_message"`
	RewriteMessage    string `json:"rewrite_message"`
}

func (s *Store) ListGroupingRewriteRules(ctx context.Context, orgID string) ([]GroupingRewriteRule, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, position, enabled, pattern, replacement
		FROM grouping_rewrite_rules
		WHERE organisation_id = $1
		ORDER BY position ASC, created_at ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []GroupingRewriteRule{}
	for rows.Next() {
		var r GroupingRewriteRule
		if err := rows.Scan(&r.ID, &r.Name, &r.Position, &r.Enabled, &r.Pattern, &r.Replacement); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) CreateGroupingRewriteRule(ctx context.Context, orgID, name, pattern, replacement string, enabled bool) (GroupingRewriteRule, error) {
	name = strings.TrimSpace(name)
	pattern = strings.TrimSpace(pattern)
	if err := grouping.ValidateRewriteRule(name, pattern, replacement); err != nil {
		return GroupingRewriteRule{}, badRequest(err.Error())
	}
	if err := s.capGroupingRules(ctx, orgID, "grouping_rewrite_rules", grouping.MaxRewriteRules); err != nil {
		return GroupingRewriteRule{}, err
	}
	var pos int
	if err := s.pool.QueryRow(ctx, `
		SELECT coalesce(max(position), -1) + 1 FROM grouping_rewrite_rules WHERE organisation_id = $1`, orgID).Scan(&pos); err != nil {
		return GroupingRewriteRule{}, err
	}
	var id string
	err := s.pool.QueryRow(ctx, `
		INSERT INTO grouping_rewrite_rules (organisation_id, name, position, enabled, pattern, replacement)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		orgID, name, pos, enabled, pattern, replacement).Scan(&id)
	if err != nil {
		return GroupingRewriteRule{}, err
	}
	return s.getGroupingRewriteRule(ctx, orgID, id)
}

func (s *Store) UpdateGroupingRewriteRule(ctx context.Context, orgID, ruleID, name, pattern, replacement string, enabled bool) (GroupingRewriteRule, error) {
	name = strings.TrimSpace(name)
	pattern = strings.TrimSpace(pattern)
	if err := grouping.ValidateRewriteRule(name, pattern, replacement); err != nil {
		return GroupingRewriteRule{}, badRequest(err.Error())
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE grouping_rewrite_rules
		SET name = $3, enabled = $4, pattern = $5, replacement = $6, updated_at = now()
		WHERE id = $1 AND organisation_id = $2`, ruleID, orgID, name, enabled, pattern, replacement)
	if err != nil {
		return GroupingRewriteRule{}, err
	}
	if tag.RowsAffected() == 0 {
		return GroupingRewriteRule{}, ErrNotFound
	}
	return s.getGroupingRewriteRule(ctx, orgID, ruleID)
}

func (s *Store) DeleteGroupingRewriteRule(ctx context.Context, orgID, ruleID string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM grouping_rewrite_rules WHERE id = $1 AND organisation_id = $2`, ruleID, orgID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ReorderGroupingRewriteRules(ctx context.Context, orgID string, ids []string) error {
	return s.reorderGroupingRules(ctx, orgID, "grouping_rewrite_rules", ids)
}

func (s *Store) GetGroupingRewriteRule(ctx context.Context, orgID, id string) (GroupingRewriteRule, error) {
	return s.getGroupingRewriteRule(ctx, orgID, id)
}

func (s *Store) getGroupingRewriteRule(ctx context.Context, orgID, id string) (GroupingRewriteRule, error) {
	var r GroupingRewriteRule
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, position, enabled, pattern, replacement
		FROM grouping_rewrite_rules
		WHERE id = $1 AND organisation_id = $2`, id, orgID).
		Scan(&r.ID, &r.Name, &r.Position, &r.Enabled, &r.Pattern, &r.Replacement)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, err
}

func (s *Store) PreviewGroupingRewrite(ctx context.Context, orgID, message string) (GroupingPreview, error) {
	rules, err := loadGroupingRules(ctx, s.pool, orgID)
	if err != nil {
		return GroupingPreview{}, err
	}
	normalised := grouping.NormaliseMessage(grouping.CapGroupingMessage(message))
	return GroupingPreview{
		NormalisedMessage: normalised,
		RewriteMessage:    grouping.ApplyRewrite(normalised, rules.Rewrite),
	}, nil
}

func (s *Store) ListGroupingFingerprintRules(ctx context.Context, orgID string) ([]GroupingFingerprintRule, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, position, enabled, conditions, fingerprint, coalesce(title, '')
		FROM grouping_fingerprint_rules
		WHERE organisation_id = $1
		ORDER BY position ASC, created_at ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []GroupingFingerprintRule{}
	for rows.Next() {
		var r GroupingFingerprintRule
		if err := rows.Scan(&r.ID, &r.Name, &r.Position, &r.Enabled, &r.Conditions, &r.Fingerprint, &r.Title); err != nil {
			return nil, err
		}
		if r.Fingerprint == nil {
			r.Fingerprint = []string{}
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) CreateGroupingFingerprintRule(ctx context.Context, orgID, name string, enabled bool, conditions json.RawMessage, parts []string, title string) (GroupingFingerprintRule, error) {
	name = strings.TrimSpace(name)
	title = strings.TrimSpace(title)
	conds, err := parseFingerprintConditions(conditions)
	if err != nil {
		return GroupingFingerprintRule{}, err
	}
	if err := grouping.ValidateFingerprintRule(name, conds, parts, title); err != nil {
		return GroupingFingerprintRule{}, badRequest(err.Error())
	}
	if err := s.capGroupingRules(ctx, orgID, "grouping_fingerprint_rules", grouping.MaxFingerprintRules); err != nil {
		return GroupingFingerprintRule{}, err
	}
	var pos int
	if err := s.pool.QueryRow(ctx, `
		SELECT coalesce(max(position), -1) + 1 FROM grouping_fingerprint_rules WHERE organisation_id = $1`, orgID).Scan(&pos); err != nil {
		return GroupingFingerprintRule{}, err
	}
	var id string
	err = s.pool.QueryRow(ctx, `
		INSERT INTO grouping_fingerprint_rules (organisation_id, name, position, enabled, conditions, fingerprint, title)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		orgID, name, pos, enabled, conditions, parts, nullIfEmpty(title)).Scan(&id)
	if err != nil {
		return GroupingFingerprintRule{}, err
	}
	return s.getGroupingFingerprintRule(ctx, orgID, id)
}

func (s *Store) UpdateGroupingFingerprintRule(ctx context.Context, orgID, ruleID, name string, enabled bool, conditions json.RawMessage, parts []string, title string) (GroupingFingerprintRule, error) {
	name = strings.TrimSpace(name)
	title = strings.TrimSpace(title)
	conds, err := parseFingerprintConditions(conditions)
	if err != nil {
		return GroupingFingerprintRule{}, err
	}
	if err := grouping.ValidateFingerprintRule(name, conds, parts, title); err != nil {
		return GroupingFingerprintRule{}, badRequest(err.Error())
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE grouping_fingerprint_rules
		SET name = $3, enabled = $4, conditions = $5, fingerprint = $6, title = $7, updated_at = now()
		WHERE id = $1 AND organisation_id = $2`, ruleID, orgID, name, enabled, conditions, parts, nullIfEmpty(title))
	if err != nil {
		return GroupingFingerprintRule{}, err
	}
	if tag.RowsAffected() == 0 {
		return GroupingFingerprintRule{}, ErrNotFound
	}
	return s.getGroupingFingerprintRule(ctx, orgID, ruleID)
}

func (s *Store) DeleteGroupingFingerprintRule(ctx context.Context, orgID, ruleID string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM grouping_fingerprint_rules WHERE id = $1 AND organisation_id = $2`, ruleID, orgID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ReorderGroupingFingerprintRules(ctx context.Context, orgID string, ids []string) error {
	return s.reorderGroupingRules(ctx, orgID, "grouping_fingerprint_rules", ids)
}

func (s *Store) GetGroupingFingerprintRule(ctx context.Context, orgID, id string) (GroupingFingerprintRule, error) {
	return s.getGroupingFingerprintRule(ctx, orgID, id)
}

func (s *Store) getGroupingFingerprintRule(ctx context.Context, orgID, id string) (GroupingFingerprintRule, error) {
	var r GroupingFingerprintRule
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, position, enabled, conditions, fingerprint, coalesce(title, '')
		FROM grouping_fingerprint_rules
		WHERE id = $1 AND organisation_id = $2`, id, orgID).
		Scan(&r.ID, &r.Name, &r.Position, &r.Enabled, &r.Conditions, &r.Fingerprint, &r.Title)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNotFound
	}
	if r.Fingerprint == nil {
		r.Fingerprint = []string{}
	}
	return r, err
}

type queryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func loadGroupingRulesTx(ctx context.Context, tx pgx.Tx, orgID string) (grouping.Rules, error) {
	return loadGroupingRules(ctx, tx, orgID)
}

func loadGroupingRules(ctx context.Context, q queryer, orgID string) (grouping.Rules, error) {
	var out grouping.Rules
	rewriteRows, err := q.Query(ctx, `
		SELECT id, name, pattern, replacement, enabled
		FROM grouping_rewrite_rules
		WHERE organisation_id = $1
		ORDER BY position ASC, created_at ASC`, orgID)
	if err != nil {
		return out, err
	}
	defer rewriteRows.Close()
	for rewriteRows.Next() {
		var r grouping.RewriteRule
		if err := rewriteRows.Scan(&r.ID, &r.Name, &r.Pattern, &r.Replacement, &r.Enabled); err != nil {
			return out, err
		}
		out.Rewrite = append(out.Rewrite, r)
	}
	if err := rewriteRows.Err(); err != nil {
		return out, err
	}

	fpRows, err := q.Query(ctx, `
		SELECT id, name, enabled, conditions, fingerprint, coalesce(title, '')
		FROM grouping_fingerprint_rules
		WHERE organisation_id = $1
		ORDER BY position ASC, created_at ASC`, orgID)
	if err != nil {
		return out, err
	}
	defer fpRows.Close()
	for fpRows.Next() {
		var r grouping.FingerprintRule
		var raw []byte
		if err := fpRows.Scan(&r.ID, &r.Name, &r.Enabled, &raw, &r.Fingerprint, &r.Title); err != nil {
			return out, err
		}
		conds, err := parseFingerprintConditions(raw)
		if err != nil {
			continue
		}
		r.Conditions = conds
		out.Fingerprint = append(out.Fingerprint, r)
	}
	return out, fpRows.Err()
}

func parseFingerprintConditions(raw json.RawMessage) ([]grouping.FingerprintCondition, error) {
	var spec struct {
		All []grouping.FingerprintCondition `json:"all"`
	}
	if json.Unmarshal(raw, &spec) != nil {
		return nil, badRequest("invalid conditions")
	}
	return spec.All, nil
}

func (s *Store) capGroupingRules(ctx context.Context, orgID, table string, max int) error {
	var n int
	q := `SELECT count(*) FROM ` + table + ` WHERE organisation_id = $1`
	if err := s.pool.QueryRow(ctx, q, orgID).Scan(&n); err != nil {
		return err
	}
	if n >= max {
		return badRequest("too many grouping rules")
	}
	return nil
}

func (s *Store) reorderGroupingRules(ctx context.Context, orgID, table string, ids []string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := `UPDATE ` + table + ` SET position = $3, updated_at = now() WHERE id = $1 AND organisation_id = $2`
	for i, id := range ids {
		tag, err := tx.Exec(ctx, q, id, orgID, i)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
	}
	return tx.Commit(ctx)
}
