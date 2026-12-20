package store

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

const maxCommentBytes = 16 << 10

func commentBody(body string) (string, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return "", badRequest("comment required")
	}
	if len(body) > maxCommentBytes {
		return "", badRequest("comment too long")
	}
	if !utf8.ValidString(body) {
		return "", badRequest("comment must be utf-8")
	}
	return body, nil
}

func canChangeComment(user User, authorID *string) bool {
	if user.Role == "owner" {
		return true
	}
	return authorID != nil && *authorID == user.ID
}

func commentEntry(id string, email *string, body string, created, updated time.Time, user User, authorID *string) HistoryEntry {
	ok := canChangeComment(user, authorID)
	return HistoryEntry{
		ID:         id,
		Kind:       "commented",
		ActorEmail: email,
		CreatedAt:  created,
		Body:       &body,
		UpdatedAt:  &updated,
		CanEdit:    ok,
		CanDelete:  ok,
	}
}

func (s *Store) issueComments(ctx context.Context, issueID string, user User) ([]HistoryEntry, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.id::text, u.email, c.author_id::text, c.body, c.created_at, c.updated_at
		FROM issue_comments c
		LEFT JOIN users u ON u.id = c.author_id
		WHERE c.issue_id = $1
		ORDER BY c.created_at DESC, c.id DESC`, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HistoryEntry
	for rows.Next() {
		var id, body string
		var email, authorID *string
		var created, updated time.Time
		if err := rows.Scan(&id, &email, &authorID, &body, &created, &updated); err != nil {
			return nil, err
		}
		out = append(out, commentEntry(id, email, body, created, updated, user, authorID))
	}
	return out, rows.Err()
}

// CreateIssueComment is POST /api/issues/{id}/comments.
func (s *Store) CreateIssueComment(ctx context.Context, user User, publicID, body string) (HistoryEntry, error) {
	var zero HistoryEntry
	body, err := commentBody(body)
	if err != nil {
		return zero, err
	}
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return zero, err
	}
	var id string
	var created, updated time.Time
	err = s.pool.QueryRow(ctx, `
		INSERT INTO issue_comments (organisation_id, issue_id, author_id, body)
		SELECT organisation_id, id, $2, $3 FROM issues WHERE id = $1
		RETURNING id::text, created_at, updated_at`,
		issue.ID, user.ID, body).Scan(&id, &created, &updated)
	if err != nil {
		return zero, wrap("create comment", err)
	}
	email := user.Email
	return commentEntry(id, &email, body, created, updated, user, &user.ID), nil
}

func (s *Store) lookupComment(ctx context.Context, issueID, commentID string) (authorID *string, body string, email *string, created, updated time.Time, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT c.author_id::text, c.body, u.email, c.created_at, c.updated_at
		FROM issue_comments c
		LEFT JOIN users u ON u.id = c.author_id
		WHERE c.id = $1 AND c.issue_id = $2`, commentID, issueID).
		Scan(&authorID, &body, &email, &created, &updated)
	if err == pgx.ErrNoRows {
		return nil, "", nil, time.Time{}, time.Time{}, ErrNotFound
	}
	return authorID, body, email, created, updated, err
}

// UpdateIssueComment is PATCH /api/issues/{id}/comments/{comment_id}.
func (s *Store) UpdateIssueComment(ctx context.Context, user User, publicID, commentID, body string) (HistoryEntry, error) {
	var zero HistoryEntry
	body, err := commentBody(body)
	if err != nil {
		return zero, err
	}
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return zero, err
	}
	authorID, _, email, created, _, err := s.lookupComment(ctx, issue.ID, commentID)
	if err != nil {
		return zero, wrap("lookup comment", err)
	}
	if !canChangeComment(user, authorID) {
		return zero, fmt.Errorf("%w: only the author or an owner can change this comment", ErrForbidden)
	}
	var updated time.Time
	err = s.pool.QueryRow(ctx, `
		UPDATE issue_comments SET body = $3, updated_at = now()
		WHERE id = $1 AND issue_id = $2
		RETURNING updated_at`, commentID, issue.ID, body).Scan(&updated)
	if err == pgx.ErrNoRows {
		return zero, ErrNotFound
	}
	if err != nil {
		return zero, wrap("update comment", err)
	}
	return commentEntry(commentID, email, body, created, updated, user, authorID), nil
}

// DeleteIssueComment is DELETE /api/issues/{id}/comments/{comment_id}.
func (s *Store) DeleteIssueComment(ctx context.Context, user User, publicID, commentID string) error {
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return err
	}
	authorID, _, _, _, _, err := s.lookupComment(ctx, issue.ID, commentID)
	if err != nil {
		return wrap("lookup comment", err)
	}
	if !canChangeComment(user, authorID) {
		return fmt.Errorf("%w: only the author or an owner can change this comment", ErrForbidden)
	}
	tag, err := s.pool.Exec(ctx, `DELETE FROM issue_comments WHERE id = $1 AND issue_id = $2`, commentID, issue.ID)
	if err != nil {
		return wrap("delete comment", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
