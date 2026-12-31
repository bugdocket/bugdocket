package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"bugdocket/internal/store"

	"github.com/gin-gonic/gin"
)

func writeJSON(c *gin.Context, status int, v any) {
	c.JSON(status, v)
}

func writeCreated(c *gin.Context, v any) {
	writeJSON(c, http.StatusCreated, v)
}

// optionalJSONString distinguishes a missing PATCH field from JSON null.
// Missing leaves the current value; null clears it.
func optionalJSONString(raw json.RawMessage) (val *string, set bool, err error) {
	if len(raw) == 0 {
		return nil, false, nil
	}
	if string(raw) == "null" {
		return nil, true, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, false, err
	}
	return &s, true, nil
}

type issuePatchBody struct {
	IDs        []string        `json:"ids"`
	Status     *string         `json:"status"`
	AssigneeID json.RawMessage `json:"assignee_id"`
	ProjectID  json.RawMessage `json:"project_id"`
	MutedUntil *string         `json:"muted_until"`
}

func (b issuePatchBody) patch() (store.IssuePatch, error) {
	var p store.IssuePatch
	p.Status = b.Status
	assignee, hasAssignee, err := optionalJSONString(b.AssigneeID)
	if err != nil {
		return p, fmt.Errorf("%w: invalid assignee_id", store.ErrBadRequest)
	}
	p.AssigneeID = assignee
	p.HasAssignee = hasAssignee
	project, hasProject, err := optionalJSONString(b.ProjectID)
	if err != nil {
		return p, fmt.Errorf("%w: invalid project_id", store.ErrBadRequest)
	}
	p.ProjectID = project
	p.HasProject = hasProject
	if b.Status != nil && *b.Status == "muted" {
		until, err := store.ParseMutedUntil(b.MutedUntil, time.Now().UTC())
		if err != nil {
			return p, err
		}
		p.MutedUntil = until
	}
	return p, nil
}

func writeErr(c *gin.Context, err error) {
	msg := err.Error()
	// Wrapped store errors look like "bad request: name required". Clients see the suffix.
	if i := strings.Index(msg, ": "); i >= 0 {
		msg = msg[i+2:]
	}
	switch {
	case errors.Is(err, store.ErrUnauthorized):
		writeJSON(c, http.StatusUnauthorized, gin.H{"error": "unauthorized"})
	case errors.Is(err, store.ErrIngestReach):
		writeJSON(c, http.StatusForbidden, gin.H{"error": store.ErrIngestReach.Error()})
	case errors.Is(err, store.ErrForbidden):
		if msg == "forbidden" {
			msg = "owners only"
		}
		writeJSON(c, http.StatusForbidden, gin.H{"error": msg})
	case errors.Is(err, store.ErrNotFound):
		writeJSON(c, http.StatusNotFound, gin.H{"error": "not found"})
	case errors.Is(err, store.ErrConflict):
		writeJSON(c, http.StatusConflict, gin.H{"error": msg})
	case errors.Is(err, store.ErrTooMany):
		writeJSON(c, http.StatusTooManyRequests, gin.H{"error": store.ErrTooMany.Error()})
	case errors.Is(err, store.ErrBadRequest):
		writeJSON(c, http.StatusBadRequest, gin.H{"error": msg})
	default:
		slog.Error("request failed", "err", err, "path", logPath(c.Request.URL.Path))
		writeJSON(c, http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

const maxJSONBytes = 1 << 20

func bindJSON(c *gin.Context, dest any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxJSONBytes)
	if err := c.ShouldBindJSON(dest); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) || strings.Contains(err.Error(), "http: request body too large") {
			writeJSON(c, http.StatusRequestEntityTooLarge, gin.H{"error": "This request is too large. Send a smaller payload."})
			return false
		}
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "The request body is not valid JSON."})
		return false
	}
	return true
}
