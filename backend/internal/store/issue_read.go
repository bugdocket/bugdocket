package store

import (
	"context"
	"strings"
)

// GetIssue is the Issue resource for GET /api/issues/{id}.
func (s *Store) GetIssue(ctx context.Context, user User, publicID string) (Issue, error) {
	return s.lookupIssue(ctx, user, publicID)
}

// ListIssueEvents is GET /api/issues/{id}/events.
func (s *Store) ListIssueEvents(ctx context.Context, user User, publicID string) ([]IssueEventSummary, error) {
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return nil, err
	}
	return s.listIssueEvents(ctx, issue.ID)
}

// GetIssueEvent is GET /api/issues/{id}/events/{event_id}.
func (s *Store) GetIssueEvent(ctx context.Context, user User, publicID, eventID string) (*IssueEventDetail, error) {
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return nil, err
	}
	want := strings.ReplaceAll(strings.ToLower(eventID), "-", "")
	ev, err := s.loadIssueEvent(ctx, issue.ID, want)
	if err != nil {
		return nil, err
	}
	if ev == nil {
		return nil, ErrNotFound
	}
	return ev, nil
}

// GetIssueEventPreview is GET /api/issues/{id}/event (compact latest occurrence).
func (s *Store) GetIssueEventPreview(ctx context.Context, user User, publicID string) (IssueEventPreview, error) {
	var zero IssueEventPreview
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return zero, err
	}
	ev, err := s.loadIssueEvent(ctx, issue.ID, "")
	if err != nil {
		return zero, err
	}
	if ev == nil {
		return zero, ErrNotFound
	}
	return compactIssueEvent(ev), nil
}

// GetIssueTags is GET /api/issues/{id}/tags.
func (s *Store) GetIssueTags(ctx context.Context, user User, publicID string) ([]TagGroup, error) {
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return nil, err
	}
	return s.issueTags(ctx, issue.ID)
}

// GetIssueContext is GET /api/issues/{id}/context.
func (s *Store) GetIssueContext(ctx context.Context, user User, publicID string) ([]ContextGroup, error) {
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return nil, err
	}
	return s.issueContext(ctx, issue.ID)
}

// GetIssueHistory is GET /api/issues/{id}/history.
func (s *Store) GetIssueHistory(ctx context.Context, user User, publicID string) ([]HistoryEntry, error) {
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return nil, err
	}
	return s.issueHistory(ctx, issue.ID, user)
}

// GetIssueTrend is GET /api/issues/{id}/trend.
func (s *Store) GetIssueTrend(ctx context.Context, user User, publicID string) ([]TrendBucket, error) {
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return nil, err
	}
	return s.issueTrend(ctx, issue.ID)
}

func compactIssueEvent(e *IssueEventDetail) IssueEventPreview {
	out := IssueEventPreview{
		EventID:     e.EventID,
		Timestamp:   e.Timestamp,
		Environment: e.Environment,
		Release:     e.Release,
		Level:       e.Level,
		Handled:     e.Handled,
		InAppFrame:  e.InAppFrame,
		Platform:    e.Platform,
		Message:     e.Message,
		Culprit:     e.Culprit,
		Exceptions:  make([]CompactException, 0, len(e.Exceptions)),
	}
	for _, ex := range e.Exceptions {
		cex := CompactException{
			Type:    ex.Type,
			Value:   ex.Value,
			Module:  ex.Module,
			Handled: ex.Handled,
			Frames:  make([]CompactFrame, 0, len(ex.Frames)),
		}
		for _, f := range ex.Frames {
			cex.Frames = append(cex.Frames, CompactFrame{
				Filename: f.Filename,
				AbsPath:  f.AbsPath,
				Function: f.Function,
				Lineno:   f.Lineno,
				InApp:    f.InApp,
			})
		}
		out.Exceptions = append(out.Exceptions, cex)
	}
	return out
}
