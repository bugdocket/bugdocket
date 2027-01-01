package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"bugdocket/internal/store"

	"github.com/gin-gonic/gin"
)

func (s *Server) org(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	o, err := s.Store.GetOrg(c.Request.Context(), u.OrganisationID)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, o)
}

func (s *Server) updateOrg(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body struct {
		Name                      string   `json:"name"`
		DefaultProjectID          *string  `json:"default_project_id"`
		LinearAPIKey              *string  `json:"linear_api_key"`
		LinearTeamID              *string  `json:"linear_team_id"`
		SlackBotToken             *string  `json:"slack_bot_token"`
		SlackChannelID            *string  `json:"slack_channel_id"`
		SlackNotifyResolved       bool     `json:"slack_notify_resolved"`
		SlackNotifyAssigned       bool     `json:"slack_notify_assigned"`
		SlackNotifyMuted          bool     `json:"slack_notify_muted"`
		SlackNotifyCommented      bool     `json:"slack_notify_commented"`
		SlackMessageFields        []string `json:"slack_message_fields"`
		LinearSyncComments        bool     `json:"linear_sync_comments"`
		LinearPollIntervalSeconds *int     `json:"linear_poll_interval_seconds"`
	}
	if !bindJSON(c, &body) {
		return
	}
	if err := s.checkNewSlackToken(c, body.SlackBotToken); err != nil {
		writeErr(c, err)
		return
	}
	if body.LinearPollIntervalSeconds != nil {
		if err := store.ValidateLinearPollIntervalSeconds(*body.LinearPollIntervalSeconds); err != nil {
			writeErr(c, err)
			return
		}
	}
	key, teamID, teamName, err := s.resolveOrgLinear(c, u.OrganisationID, body.LinearAPIKey, body.LinearTeamID)
	if err != nil {
		writeErr(c, err)
		return
	}
	keyPtr := &key
	teamPtr := &teamID
	teamNamePtr := &teamName
	o, err := s.Store.UpdateOrg(c.Request.Context(), u.OrganisationID, body.Name, body.DefaultProjectID, keyPtr, teamPtr, teamNamePtr, body.SlackBotToken, body.SlackChannelID, body.SlackNotifyResolved, body.SlackNotifyAssigned, body.SlackNotifyMuted, body.SlackNotifyCommented, body.LinearSyncComments, body.SlackMessageFields)
	if err != nil {
		writeErr(c, err)
		return
	}
	if body.LinearPollIntervalSeconds != nil {
		if err := s.Store.UpdateLinearPollIntervalSeconds(c.Request.Context(), u.OrganisationID, *body.LinearPollIntervalSeconds); err != nil {
			writeErr(c, err)
			return
		}
		o, err = s.Store.GetOrg(c.Request.Context(), u.OrganisationID)
		if err != nil {
			writeErr(c, err)
			return
		}
	}
	writeJSON(c, http.StatusOK, o)
}

func (s *Server) checkNewSlackToken(c *gin.Context, token *string) error {
	if token == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*token)
	if trimmed == "" {
		return nil
	}
	if err := s.slackBot().CheckBotToken(c.Request.Context(), trimmed); err != nil {
		return fmt.Errorf("%w: %s", store.ErrBadRequest, err.Error())
	}
	return nil
}

func (s *Server) resolveOrgLinear(c *gin.Context, orgID string, apiKey, teamID *string) (string, string, string, error) {
	cur, err := s.Store.GetOrg(c.Request.Context(), orgID)
	if err != nil {
		return "", "", "", err
	}
	storedKey := strings.TrimSpace(ptrString(cur.LinearAPIKey))
	key := storedKey
	if apiKey != nil {
		key = strings.TrimSpace(*apiKey)
	}
	if key != storedKey && key != "" {
		if err := s.linearAPI().CheckKey(c.Request.Context(), key); err != nil {
			return "", "", "", linearErr(err)
		}
	}
	storedTeam := strings.TrimSpace(ptrString(cur.LinearTeamID))
	nextTeam := storedTeam
	teamName := strings.TrimSpace(ptrString(cur.LinearTeamName))
	if teamID == nil {
		return key, nextTeam, teamName, nil
	}
	next := strings.TrimSpace(*teamID)
	if next == storedTeam {
		return key, nextTeam, teamName, nil
	}
	nextTeam = next
	if next == "" {
		return key, nextTeam, "", nil
	}
	teamName, err = s.resolveLinearTeam(c, key, next)
	return key, nextTeam, teamName, err
}

func (s *Server) users(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	if u.Role != "owner" {
		list, err := s.Store.ListUserDirectory(c.Request.Context(), u.OrganisationID)
		if err != nil {
			writeErr(c, err)
			return
		}
		writeJSON(c, http.StatusOK, list)
		return
	}
	list, err := s.Store.ListUsers(c.Request.Context(), u.OrganisationID)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
}

func (s *Server) getUser(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	out, err := s.Store.GetUser(c.Request.Context(), u.OrganisationID, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, out)
}

func (s *Server) updateUser(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body struct {
		Role     *string   `json:"role"`
		Disabled *bool     `json:"disabled"`
		TeamIDs  *[]string `json:"team_ids"`
	}
	if !bindJSON(c, &body) {
		return
	}
	out, err := s.Store.UpdateUser(c.Request.Context(), u.OrganisationID, c.Param("id"), body.Role, body.Disabled, body.TeamIDs)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, out)
}

func (s *Server) invites(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	list, err := s.Store.ListInvites(c.Request.Context(), u.OrganisationID)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
}

func (s *Server) createInvite(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body struct {
		Email   string   `json:"email"`
		Role    string   `json:"role"`
		TeamIDs []string `json:"team_ids"`
	}
	if !bindJSON(c, &body) {
		return
	}
	inv, err := s.Store.CreateInvite(c.Request.Context(), u.OrganisationID, u.ID, body.Email, body.Role, body.TeamIDs)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeCreated(c, inv)
}

func (s *Server) invitePreview(c *gin.Context) {
	p, err := s.Store.InvitePreview(c.Request.Context(), c.Param("token"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, p)
}

func (s *Server) revokeInvite(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	if err := s.Store.RevokeInvite(c.Request.Context(), u.OrganisationID, c.Param("token")); err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, gin.H{"ok": true})
}

func (s *Server) acceptInvite(c *gin.Context) {
	var body struct {
		Password string `json:"password"`
	}
	if !bindJSON(c, &body) {
		return
	}
	ip := c.ClientIP()
	inviteToken := c.Param("token")
	if err := s.Store.CheckAuthAttempts(c.Request.Context(), "invite-ip", ip); err != nil {
		writeErr(c, err)
		return
	}
	if err := s.Store.CheckAuthAttempts(c.Request.Context(), "invite-token", inviteToken); err != nil {
		writeErr(c, err)
		return
	}
	u, token, err := s.Store.AcceptInvite(c.Request.Context(), inviteToken, body.Password)
	if errors.Is(err, store.ErrNotFound) || errors.Is(err, store.ErrConflict) || errors.Is(err, store.ErrUnauthorized) {
		s.Store.RecordAuthFailure(c.Request.Context(), "invite-ip", ip)
		s.Store.RecordAuthFailure(c.Request.Context(), "invite-token", inviteToken)
		writeErr(c, err)
		return
	}
	if err != nil {
		writeErr(c, err)
		return
	}
	s.Store.ClearAuthAttempts(c.Request.Context(), "invite-ip", ip)
	s.Store.ClearAuthAttempts(c.Request.Context(), "invite-token", inviteToken)
	s.setSession(c, token)
	writeJSON(c, http.StatusOK, gin.H{"user": u})
}

func (s *Server) teams(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	list, err := s.Store.ListTeams(c.Request.Context(), u.OrganisationID, c.Query("archived") == "1")
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
}

func (s *Server) createTeam(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if !bindJSON(c, &body) {
		return
	}
	t, err := s.Store.CreateTeam(c.Request.Context(), u.OrganisationID, u.ID, body.Name)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeCreated(c, t)
}

func (s *Server) team(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	t, err := s.Store.GetTeam(c.Request.Context(), u.OrganisationID, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, t)
}

func (s *Server) updateTeam(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body struct {
		Name         string  `json:"name"`
		LinearTeamID *string `json:"linear_team_id"`
		Archived     *bool   `json:"archived"`
	}
	if !bindJSON(c, &body) {
		return
	}
	if body.Archived != nil {
		if !*body.Archived {
			writeJSON(c, http.StatusBadRequest, gin.H{"error": "cannot unarchive"})
			return
		}
		if err := s.Store.ArchiveTeam(c.Request.Context(), u.OrganisationID, c.Param("id")); err != nil {
			writeErr(c, err)
			return
		}
		t, err := s.Store.GetTeam(c.Request.Context(), u.OrganisationID, c.Param("id"))
		if err != nil {
			writeErr(c, err)
			return
		}
		writeJSON(c, http.StatusOK, t)
		return
	}
	cur, err := s.Store.GetTeam(c.Request.Context(), u.OrganisationID, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	org, err := s.Store.GetOrg(c.Request.Context(), u.OrganisationID)
	if err != nil {
		writeErr(c, err)
		return
	}
	key := strings.TrimSpace(ptrString(org.LinearAPIKey))
	storedTeam := strings.TrimSpace(ptrString(cur.LinearTeamID))
	teamID := storedTeam
	teamName := strings.TrimSpace(ptrString(cur.LinearTeamName))
	if body.LinearTeamID != nil {
		next := strings.TrimSpace(*body.LinearTeamID)
		if next != storedTeam {
			teamID = next
			if next == "" {
				teamName = ""
			} else {
				teamName, err = s.resolveLinearTeam(c, key, next)
				if err != nil {
					writeErr(c, err)
					return
				}
			}
		}
	}
	t, err := s.Store.UpdateTeam(c.Request.Context(), u.OrganisationID, c.Param("id"), body.Name, teamID, teamName)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, t)
}

func (s *Server) projects(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	list, err := s.Store.ListProjects(c.Request.Context(), u, c.Query("archived") == "1")
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
}

func (s *Server) createProject(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body struct {
		Name   string `json:"name"`
		Key    string `json:"key"`
		TeamID string `json:"team_id"`
	}
	if !bindJSON(c, &body) {
		return
	}
	p, err := s.Store.CreateProject(c.Request.Context(), u.OrganisationID, body.TeamID, body.Name, body.Key)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeCreated(c, p)
}

func (s *Server) project(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	p, err := s.Store.GetProject(c.Request.Context(), u, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, p)
}

func (s *Server) updateProject(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body struct {
		Name                   string          `json:"name"`
		TeamID                 string          `json:"team_id"`
		SlackChannelID         string          `json:"slack_channel_id"`
		SlackQuietEnvironments []string        `json:"slack_quiet_environments"`
		SlackNotifyResolved    *bool           `json:"slack_notify_resolved"`
		SlackNotifyAssigned    *bool           `json:"slack_notify_assigned"`
		SlackNotifyMuted       *bool           `json:"slack_notify_muted"`
		SlackNotifyCommented   *bool           `json:"slack_notify_commented"`
		SlackMessageFields     json.RawMessage `json:"slack_message_fields"`
		LinearProjectID        *string         `json:"linear_project_id"`
		LinearSyncComments     *bool           `json:"linear_sync_comments"`
		Archived               *bool           `json:"archived"`
	}
	if !bindJSON(c, &body) {
		return
	}
	if body.Archived != nil {
		s.archiveProjectPatch(c, u, *body.Archived)
		return
	}
	cur, err := s.Store.GetProject(c.Request.Context(), u, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	linearID, linearName, err := s.resolveProjectLinear(c, u.OrganisationID, body.TeamID, cur, body.LinearProjectID)
	if err != nil {
		writeErr(c, err)
		return
	}
	fields, err := parseProjectSlackFields(cur.SlackMessageFields, body.SlackMessageFields)
	if err != nil {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "invalid slack_message_fields"})
		return
	}
	p, err := s.Store.UpdateProject(c.Request.Context(), u.OrganisationID, c.Param("id"), body.Name, body.TeamID, body.SlackChannelID, body.SlackQuietEnvironments, body.SlackNotifyResolved, body.SlackNotifyAssigned, body.SlackNotifyMuted, body.SlackNotifyCommented, fields, linearID, linearName, body.LinearSyncComments)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, p)
}

func (s *Server) archiveProjectPatch(c *gin.Context, u store.User, archived bool) {
	if !archived {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "cannot unarchive"})
		return
	}
	if err := s.Store.ArchiveProject(c.Request.Context(), u.OrganisationID, c.Param("id")); err != nil {
		writeErr(c, err)
		return
	}
	p, err := s.Store.GetProject(c.Request.Context(), u, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, p)
}

// resolveProjectLinear keeps the stored Linear project unless the patch names a
// different id. A new id is checked against the team's Linear projects so a
// stale picker cannot attach a project the key cannot see.
func (s *Server) resolveProjectLinear(c *gin.Context, orgID, teamID string, cur store.Project, nextID *string) (string, string, error) {
	linearID := strings.TrimSpace(ptrString(cur.LinearProjectID))
	linearName := strings.TrimSpace(ptrString(cur.LinearProjectName))
	if nextID == nil {
		return linearID, linearName, nil
	}
	next := strings.TrimSpace(*nextID)
	if next == linearID {
		return linearID, linearName, nil
	}
	if next == "" {
		return "", "", nil
	}
	bind, err := s.Store.LinearBindingFor(c.Request.Context(), orgID, teamID)
	if err != nil {
		return "", "", err
	}
	if bind.APIKey == "" || bind.TeamID == "" {
		return "", "", fmt.Errorf("%w: set a Linear team on the organisation or on this team first", store.ErrBadRequest)
	}
	_, projects, err := s.linearAPI().TeamProjects(c.Request.Context(), bind.APIKey, bind.TeamID)
	if err != nil {
		return "", "", linearErr(err)
	}
	match, ok := linearProjectByID(projects, next)
	if !ok {
		return "", "", fmt.Errorf("%w: Linear project is not on this Linear team", store.ErrBadRequest)
	}
	return next, match.Name, nil
}

func parseProjectSlackFields(current []string, raw json.RawMessage) ([]string, error) {
	if len(raw) == 0 {
		return current, nil
	}
	if string(raw) == "null" {
		return nil, nil
	}
	var fields []string
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	return fields, nil
}

func (s *Server) createIngestKey(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body struct {
		Name  string `json:"name"`
		Reach string `json:"reach"`
	}
	if !bindJSON(c, &body) {
		return
	}
	k, err := s.Store.CreateIngestKey(c.Request.Context(), u.OrganisationID, body.Name, body.Reach, s.PublicURL, s.IngestURL)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeCreated(c, k)
}

func (s *Server) updateIngestKey(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body struct {
		Archived *bool   `json:"archived"`
		Reach    *string `json:"reach"`
	}
	if !bindJSON(c, &body) {
		return
	}
	if body.Archived != nil && body.Reach != nil {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "set reach or archived, not both"})
		return
	}
	if body.Archived != nil {
		if !*body.Archived {
			writeJSON(c, http.StatusBadRequest, gin.H{"error": "cannot unarchive"})
			return
		}
		if err := s.Store.ArchiveIngestKey(c.Request.Context(), u.OrganisationID, c.Param("id")); err != nil {
			writeErr(c, err)
			return
		}
		writeJSON(c, http.StatusOK, gin.H{"ok": true})
		return
	}
	if body.Reach == nil {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "reach or archived required"})
		return
	}
	k, err := s.Store.UpdateIngestKeyReach(c.Request.Context(), u.OrganisationID, c.Param("id"), *body.Reach, s.PublicURL, s.IngestURL)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, k)
}

func (s *Server) routingRules(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	list, err := s.Store.ListRoutingRules(c.Request.Context(), u.OrganisationID)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
}

func (s *Server) createRoutingRule(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body store.RoutingRule
	if !bindJSON(c, &body) {
		return
	}
	out, err := s.Store.CreateRoutingRule(c.Request.Context(), u.OrganisationID, body.Name, body.ProjectID, body.Enabled, body.Conditions)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeCreated(c, out)
}

func (s *Server) routingRule(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	out, err := s.Store.GetRoutingRule(c.Request.Context(), u.OrganisationID, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, out)
}

func (s *Server) updateRoutingRule(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body struct {
		Name       string          `json:"name"`
		ProjectID  string          `json:"project_id"`
		Enabled    bool            `json:"enabled"`
		Conditions json.RawMessage `json:"conditions"`
	}
	if !bindJSON(c, &body) {
		return
	}
	out, err := s.Store.UpdateRoutingRule(c.Request.Context(), u.OrganisationID, c.Param("id"), body.Name, body.ProjectID, body.Enabled, body.Conditions)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, out)
}

func (s *Server) deleteRoutingRule(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	if err := s.Store.DeleteRoutingRule(c.Request.Context(), u.OrganisationID, c.Param("id")); err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, gin.H{"ok": true})
}

func (s *Server) reorderRoutingRules(c *gin.Context) {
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
	if err := s.Store.ReorderRoutingRules(c.Request.Context(), u.OrganisationID, body.IDs); err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, gin.H{"ok": true})
}

func ptrString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
