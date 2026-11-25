package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"bugdocket/internal/store"

	"github.com/gin-gonic/gin"
)

func writeJSON(c *gin.Context, status int, v any) {
	c.JSON(status, v)
}

func writeErr(c *gin.Context, err error) {
	msg := err.Error()
	if i := strings.Index(msg, ": "); i >= 0 {
		msg = msg[i+2:]
	}
	switch {
	case errors.Is(err, store.ErrUnauthorized):
		writeJSON(c, http.StatusUnauthorized, gin.H{"error": "unauthorized"})
	case errors.Is(err, store.ErrForbidden):
		writeJSON(c, http.StatusForbidden, gin.H{"error": "owners only"})
	case errors.Is(err, store.ErrNotFound):
		writeJSON(c, http.StatusNotFound, gin.H{"error": "not found"})
	case errors.Is(err, store.ErrConflict):
		writeJSON(c, http.StatusConflict, gin.H{"error": msg})
	case errors.Is(err, store.ErrBadRequest):
		writeJSON(c, http.StatusBadRequest, gin.H{"error": msg})
	default:
		slog.Error("request failed", "err", err, "path", c.Request.URL.Path)
		writeJSON(c, http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

func bindJSON(c *gin.Context, dest any) bool {
	if err := c.ShouldBindJSON(dest); err != nil {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "invalid json"})
		return false
	}
	return true
}
