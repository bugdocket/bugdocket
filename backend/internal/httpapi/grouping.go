package httpapi

import (
	"encoding/json"
	"net/http"

	"bugdocket/internal/store"

	"github.com/gin-gonic/gin"
)

func (s *Server) groupingRewriteRules(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	list, err := s.Store.ListGroupingRewriteRules(c.Request.Context(), u.OrganisationID)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
}

func (s *Server) createGroupingRewriteRule(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body store.GroupingRewriteRule
	if !bindJSON(c, &body) {
		return
	}
	out, err := s.Store.CreateGroupingRewriteRule(c.Request.Context(), u.OrganisationID, body.Name, body.Pattern, body.Replacement, body.Enabled)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeCreated(c, out)
}

func (s *Server) groupingRewriteRule(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	out, err := s.Store.GetGroupingRewriteRule(c.Request.Context(), u.OrganisationID, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, out)
}

func (s *Server) updateGroupingRewriteRule(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body store.GroupingRewriteRule
	if !bindJSON(c, &body) {
		return
	}
	out, err := s.Store.UpdateGroupingRewriteRule(c.Request.Context(), u.OrganisationID, c.Param("id"), body.Name, body.Pattern, body.Replacement, body.Enabled)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, out)
}

func (s *Server) deleteGroupingRewriteRule(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	if err := s.Store.DeleteGroupingRewriteRule(c.Request.Context(), u.OrganisationID, c.Param("id")); err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, gin.H{"ok": true})
}

func (s *Server) reorderGroupingRewriteRules(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body struct {
		IDs []string `json:"ids"`
	}
	if !bindJSON(c, &body) {
		return
	}
	if err := s.Store.ReorderGroupingRewriteRules(c.Request.Context(), u.OrganisationID, body.IDs); err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, gin.H{"ok": true})
}

func (s *Server) previewGroupingRewrite(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body struct {
		Message string `json:"message"`
	}
	if !bindJSON(c, &body) {
		return
	}
	out, err := s.Store.PreviewGroupingRewrite(c.Request.Context(), u.OrganisationID, body.Message)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, out)
}

func (s *Server) groupingFingerprintRules(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	list, err := s.Store.ListGroupingFingerprintRules(c.Request.Context(), u.OrganisationID)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
}

func (s *Server) createGroupingFingerprintRule(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body store.GroupingFingerprintRule
	if !bindJSON(c, &body) {
		return
	}
	out, err := s.Store.CreateGroupingFingerprintRule(c.Request.Context(), u.OrganisationID, body.Name, body.Enabled, body.Conditions, body.Fingerprint, body.Title)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeCreated(c, out)
}

func (s *Server) groupingFingerprintRule(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	out, err := s.Store.GetGroupingFingerprintRule(c.Request.Context(), u.OrganisationID, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, out)
}

func (s *Server) updateGroupingFingerprintRule(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body struct {
		Name        string          `json:"name"`
		Enabled     bool            `json:"enabled"`
		Conditions  json.RawMessage `json:"conditions"`
		Fingerprint []string        `json:"fingerprint"`
		Title       string          `json:"title"`
	}
	if !bindJSON(c, &body) {
		return
	}
	out, err := s.Store.UpdateGroupingFingerprintRule(c.Request.Context(), u.OrganisationID, c.Param("id"), body.Name, body.Enabled, body.Conditions, body.Fingerprint, body.Title)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, out)
}

func (s *Server) deleteGroupingFingerprintRule(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	if err := s.Store.DeleteGroupingFingerprintRule(c.Request.Context(), u.OrganisationID, c.Param("id")); err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, gin.H{"ok": true})
}

func (s *Server) reorderGroupingFingerprintRules(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body struct {
		IDs []string `json:"ids"`
	}
	if !bindJSON(c, &body) {
		return
	}
	if err := s.Store.ReorderGroupingFingerprintRules(c.Request.Context(), u.OrganisationID, body.IDs); err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, gin.H{"ok": true})
}
