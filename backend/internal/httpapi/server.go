// Package httpapi is the JSON HTTP API for bugdocket.
package httpapi

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"bugdocket/docs"
	"bugdocket/internal/slack"
	"bugdocket/internal/store"

	"github.com/gin-gonic/gin"
)

// Server wires store methods to Gin routes.
type Server struct {
	Store     *store.Store
	PublicURL string
	Frontend  string
	Log       *slog.Logger
	Slack     *slack.Client
}

func (s *Server) slackBot() *slack.Client {
	if s.Slack != nil {
		return s.Slack
	}
	return slack.New()
}

func (s *Server) log() *slog.Logger {
	if s.Log != nil {
		return s.Log
	}
	return slog.Default()
}

func (s *Server) Handler() http.Handler {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(s.cors())
	r.Use(s.logRequests())

	r.GET("/api/health", s.health)
	r.GET("/api/bootstrap", s.bootstrap)
	r.POST("/api/setup", s.setup)
	r.POST("/api/login", s.login)
	r.POST("/api/logout", s.logout)
	r.GET("/api/me", s.me)
	r.POST("/api/me", s.updateMe)
	r.GET("/api/me/avatar", s.avatar)
	r.POST("/api/me/avatar", s.updateAvatar)
	r.DELETE("/api/me/avatar", s.deleteAvatar)
	r.GET("/api/me/tokens", s.tokens)
	r.POST("/api/me/tokens", s.createToken)
	r.POST("/api/me/tokens/:id", s.revokeToken)
	r.GET("/api/org", s.org)
	r.POST("/api/org", s.updateOrg)
	r.GET("/api/users", s.users)
	r.GET("/api/users/:id/avatar", s.userAvatar)
	r.POST("/api/users/:id", s.updateUser)
	r.GET("/api/invites", s.invites)
	r.POST("/api/invites", s.createInvite)
	r.GET("/api/invite/:token", s.invitePreview)
	r.POST("/api/invite/:token", s.acceptInvite)
	r.GET("/api/teams", s.teams)
	r.POST("/api/teams", s.createTeam)
	r.POST("/api/teams/:id", s.updateTeam)
	r.GET("/api/projects", s.projects)
	r.POST("/api/projects", s.createProject)
	r.POST("/api/projects/:id", s.updateProject)
	r.GET("/api/ingest-keys", s.ingestKeys)
	r.POST("/api/ingest-keys", s.createIngestKey)
	r.POST("/api/ingest-keys/:id", s.updateIngestKey)
	r.GET("/api/routing-rules", s.routingRules)
	r.POST("/api/routing-rules", s.createRoutingRule)
	r.POST("/api/routing-rules/reorder", s.reorderRoutingRules)
	r.POST("/api/routing-rules/:id", s.updateRoutingRule)
	r.GET("/api/people", s.people)
	r.GET("/api/dashboard", s.dashboard)
	r.GET("/api/issues", s.issues)
	r.POST("/api/issues/actions", s.issueBulkAction)
	r.GET("/api/issues/:id", s.issue)
	r.GET("/api/issues/:id/assignees", s.issueAssignees)
	r.POST("/api/issues/:id", s.issueAction)
	r.POST("/api/:dsn_id/envelope/", s.envelope)
	r.POST("/api/:dsn_id/store/", s.storeJSON)
	r.GET("/openapi.yaml", s.openAPI)
	r.Any("/swagger/*any", gin.WrapH(swaggerUI()))
	return r
}

func (s *Server) cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == s.Frontend || origin == "http://localhost:5173" || origin == "http://127.0.0.1:5173" {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Content-Type, X-Sentry-Auth, Authorization")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func (s *Server) logRequests() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/api/health" {
			c.Next()
			return
		}
		start := time.Now()
		c.Next()
		s.log().Info("request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"ms", time.Since(start).Milliseconds(),
		)
	}
}

func (s *Server) health(c *gin.Context) {
	writeJSON(c, http.StatusOK, gin.H{"status": "ok"})
}

func (s *Server) bootstrap(c *gin.Context) {
	needs, err := s.Store.NeedsSetup(c.Request.Context())
	if err != nil {
		writeErr(c, err)
		return
	}
	u, err := s.user(c)
	if err != nil {
		writeJSON(c, http.StatusOK, gin.H{"needs_setup": needs, "user": nil})
		return
	}
	writeJSON(c, http.StatusOK, gin.H{"needs_setup": needs, "user": u})
}

func (s *Server) setup(c *gin.Context) {
	needs, err := s.Store.NeedsSetup(c.Request.Context())
	if err != nil {
		writeErr(c, err)
		return
	}
	if !needs {
		writeJSON(c, http.StatusConflict, gin.H{"error": "already set up"})
		return
	}
	var body struct {
		Email       string `json:"email"`
		Password    string `json:"password"`
		OrgName     string `json:"org_name"`
		TeamName    string `json:"team_name"`
		ProjectName string `json:"project_name"`
		ProjectKey  string `json:"project_key"`
	}
	if !bindJSON(c, &body) {
		return
	}
	if body.Email == "" || body.Password == "" || body.OrgName == "" || body.TeamName == "" || body.ProjectName == "" {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "missing fields"})
		return
	}
	res, err := s.Store.Setup(c.Request.Context(), store.SetupInput{
		Email: body.Email, Password: body.Password, OrgName: body.OrgName,
		TeamName: body.TeamName, ProjectName: body.ProjectName, ProjectKey: strings.ToUpper(body.ProjectKey),
	}, s.PublicURL)
	if err != nil {
		writeErr(c, err)
		return
	}
	u, token, err := s.Store.Login(c.Request.Context(), body.Email, body.Password)
	if err != nil {
		writeErr(c, err)
		return
	}
	setSession(c, token)
	writeJSON(c, http.StatusOK, gin.H{"dsn": res.DSN, "project_key": res.ProjectKey, "user": u})
}

func (s *Server) login(c *gin.Context) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !bindJSON(c, &body) {
		return
	}
	u, token, err := s.Store.Login(c.Request.Context(), body.Email, body.Password)
	if errors.Is(err, store.ErrUnauthorized) {
		writeJSON(c, http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if err != nil {
		writeErr(c, err)
		return
	}
	setSession(c, token)
	writeJSON(c, http.StatusOK, gin.H{"user": u})
}

func (s *Server) logout(c *gin.Context) {
	if tok, err := c.Cookie("bugdocket_session"); err == nil && tok != "" {
		_ = s.Store.DeleteSession(c.Request.Context(), tok)
	}
	clearSession(c)
	writeJSON(c, http.StatusOK, gin.H{"ok": true})
}

func (s *Server) me(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	writeJSON(c, http.StatusOK, u)
}

func (s *Server) updateMe(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	var body struct {
		Name            string `json:"name"`
		Email           string `json:"email"`
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if !bindJSON(c, &body) {
		return
	}
	out, err := s.Store.UpdateMe(c.Request.Context(), u.ID, body.Name, body.Email, body.CurrentPassword, body.NewPassword)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, out)
}

const maxAvatar = 2 << 20

var avatarTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/gif":  true,
	"image/webp": true,
}

func (s *Server) avatar(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	data, ct, err := s.Store.GetAvatar(c.Request.Context(), u.ID)
	s.writeAvatar(c, data, ct, err)
}

func (s *Server) userAvatar(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	data, ct, err := s.Store.GetOrgMemberAvatar(c.Request.Context(), u.OrganisationID, c.Param("id"))
	s.writeAvatar(c, data, ct, err)
}

func (s *Server) writeAvatar(c *gin.Context, data []byte, ct string, err error) {
	if err != nil {
		writeErr(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.Data(http.StatusOK, ct, data)
}

func (s *Server) updateAvatar(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAvatar+64<<10)
	f, hdr, err := c.Request.FormFile("file")
	if err != nil {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "choose a picture"})
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxAvatar+1))
	if err != nil {
		writeErr(c, err)
		return
	}
	if len(data) > maxAvatar {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "picture is too large (2 MB max)"})
		return
	}
	ct := http.DetectContentType(data)
	if !avatarTypes[ct] {
		ct = hdr.Header.Get("Content-Type")
	}
	if !avatarTypes[ct] {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "use a jpeg, png, gif, or webp"})
		return
	}
	out, err := s.Store.SetAvatar(c.Request.Context(), u.ID, data, ct)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, out)
}

func (s *Server) deleteAvatar(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	out, err := s.Store.ClearAvatar(c.Request.Context(), u.ID)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, out)
}

func (s *Server) tokens(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	list, err := s.Store.ListAPITokens(c.Request.Context(), u.ID)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
}

func (s *Server) createToken(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if !bindJSON(c, &body) {
		return
	}
	t, err := s.Store.CreateAPIToken(c.Request.Context(), u.ID, body.Name)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, t)
}

func (s *Server) revokeToken(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	var body struct {
		Action string `json:"action"`
	}
	if !bindJSON(c, &body) || body.Action != "revoke" {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "action required"})
		return
	}
	if err := s.Store.RevokeAPIToken(c.Request.Context(), u.ID, c.Param("id")); err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, gin.H{"ok": true})
}

func (s *Server) ingestKeys(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	keys, err := s.Store.ListIngestKeys(c.Request.Context(), u.OrganisationID, s.PublicURL)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, keys)
}

func (s *Server) issues(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	list, err := s.Store.ListIssues(c.Request.Context(), u, c.QueryArray("status"), c.QueryArray("env"), c.QueryArray("project"), c.QueryArray("assignee"), page, pageSize)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
}

func (s *Server) issue(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	detail, err := s.Store.GetIssueDetail(c.Request.Context(), u, c.Param("id"), c.Query("event"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, detail)
}

func (s *Server) dashboard(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	d, err := s.Store.Dashboard(c.Request.Context(), u)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, d)
}

func (s *Server) people(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	list, err := s.Store.ListPeople(c.Request.Context(), u.OrganisationID)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
}

func (s *Server) issueAssignees(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	list, err := s.Store.ListIssueAssignees(c.Request.Context(), u, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
}

func (s *Server) issueBulkAction(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	var body struct {
		IDs        []string `json:"ids"`
		Action     string   `json:"action"`
		AssigneeID *string  `json:"assignee_id"`
		ProjectID  *string  `json:"project_id"`
		MutedUntil *string  `json:"muted_until"`
	}
	if !bindJSON(c, &body) || body.Action == "" {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "action required"})
		return
	}
	var until *time.Time
	var err error
	if body.Action == "mute" {
		until, err = store.ParseMutedUntil(body.MutedUntil, time.Now().UTC())
		if err != nil {
			writeErr(c, err)
			return
		}
	}
	result, jobs, err := s.Store.BulkIssueAction(c.Request.Context(), u, body.IDs, body.Action, body.AssigneeID, body.ProjectID, until)
	if err != nil {
		writeErr(c, err)
		return
	}
	for _, job := range jobs {
		s.notifySlack(job)
	}
	writeJSON(c, http.StatusOK, result)
}

func (s *Server) issueAction(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	var body struct {
		Action     string  `json:"action"`
		AssigneeID *string `json:"assignee_id"`
		ProjectID  *string `json:"project_id"`
		MutedUntil *string `json:"muted_until"`
	}
	if !bindJSON(c, &body) || body.Action == "" {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "action required"})
		return
	}
	var issue store.Issue
	var job *slack.NotifyJob
	var err error
	switch body.Action {
	case "assign":
		issue, job, err = s.Store.AssignIssue(c.Request.Context(), u, c.Param("id"), body.AssigneeID)
	case "move":
		issue, err = s.Store.MoveIssue(c.Request.Context(), u, c.Param("id"), body.ProjectID)
	case "mute":
		var until *time.Time
		until, err = store.ParseMutedUntil(body.MutedUntil, time.Now().UTC())
		if err != nil {
			writeErr(c, err)
			return
		}
		issue, job, err = s.Store.SetIssueStatus(c.Request.Context(), u, c.Param("id"), body.Action, until)
	default:
		issue, job, err = s.Store.SetIssueStatus(c.Request.Context(), u, c.Param("id"), body.Action, nil)
	}
	if err != nil {
		writeErr(c, err)
		return
	}
	s.notifySlack(job)
	writeJSON(c, http.StatusOK, issue)
}

func (s *Server) openAPI(c *gin.Context) {
	c.Data(http.StatusOK, "application/yaml; charset=utf-8", docs.OpenAPI)
}
