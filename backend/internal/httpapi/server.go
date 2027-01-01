// Package httpapi is the JSON HTTP API for bugdocket.
package httpapi

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"bugdocket/docs"
	"bugdocket/internal/linear"
	"bugdocket/internal/slack"
	"bugdocket/internal/store"
	"bugdocket/internal/version"

	"github.com/gin-gonic/gin"
)

// Server wires store methods to Gin routes.
type Server struct {
	Store     *store.Store
	PublicURL string
	IngestURL string
	Frontend  string
	UIDir     string
	Log       *slog.Logger
	Slack     *slack.Client
	Linear    *linear.Client

	slackOnce  sync.Once
	outbound   *slack.Sender
	linearBusy sync.Map

	// IngestRateLimit is events per key and per IP per minute. Zero uses 600.
	IngestRateLimit int
	ingestOnce      sync.Once
	ingestLim       *ingestLimiter
}

func (s *Server) slackBot() *slack.Client {
	if s.Slack != nil {
		return s.Slack
	}
	return slack.New()
}

// slackQueue is the process-wide per-channel pacer. A preset outbound (tests)
// is kept. The worker for each channel lives until the process exits.
func (s *Server) slackQueue() *slack.Sender {
	s.slackOnce.Do(func() {
		if s.outbound != nil {
			return
		}
		s.outbound = slack.NewSender(s.deliverSlack)
		s.outbound.Log = s.log()
	})
	return s.outbound
}

func (s *Server) log() *slog.Logger {
	if s.Log != nil {
		return s.Log
	}
	return slog.Default()
}

func (s *Server) Handler() http.Handler {
	r := s.engine()
	r.GET("/api/health", s.health)
	r.GET("/api/bootstrap", s.bootstrap)
	r.POST("/api/setup", s.setup)
	r.PATCH("/api/onboarding", s.patchOnboarding)
	r.POST("/api/onboarding/complete", s.completeOnboarding)
	r.POST("/api/login", s.login)
	r.POST("/api/logout", s.logout)
	r.GET("/api/me", s.me)
	r.PATCH("/api/me", s.updateMe)
	r.GET("/api/me/avatar", s.avatar)
	r.PUT("/api/me/avatar", s.updateAvatar)
	r.DELETE("/api/me/avatar", s.deleteAvatar)
	r.GET("/api/me/tokens", s.tokens)
	r.POST("/api/me/tokens", s.createToken)
	r.DELETE("/api/me/tokens/:id", s.revokeToken)
	r.GET("/api/org", s.org)
	r.PATCH("/api/org", s.updateOrg)
	r.GET("/api/users", s.users)
	r.GET("/api/users/:id/avatar", s.userAvatar)
	r.GET("/api/users/:id", s.getUser)
	r.PATCH("/api/users/:id", s.updateUser)
	r.GET("/api/invites", s.invites)
	r.POST("/api/invites", s.createInvite)
	r.DELETE("/api/invites/:token", s.revokeInvite)
	r.GET("/api/invites/:token", s.invitePreview)
	r.POST("/api/invites/:token", s.acceptInvite)
	r.GET("/api/teams", s.teams)
	r.POST("/api/teams", s.createTeam)
	r.GET("/api/teams/:id", s.team)
	r.PATCH("/api/teams/:id", s.updateTeam)
	r.GET("/api/projects", s.projects)
	r.POST("/api/projects", s.createProject)
	r.GET("/api/projects/:id", s.project)
	r.PATCH("/api/projects/:id", s.updateProject)
	r.GET("/api/ingest-keys", s.ingestKeys)
	r.POST("/api/ingest-keys", s.createIngestKey)
	r.GET("/api/ingest-keys/:id", s.ingestKey)
	r.PATCH("/api/ingest-keys/:id", s.updateIngestKey)
	r.GET("/api/routing-rules", s.routingRules)
	r.POST("/api/routing-rules", s.createRoutingRule)
	r.PATCH("/api/routing-rules", s.reorderRoutingRules)
	r.GET("/api/routing-rules/:id", s.routingRule)
	r.PATCH("/api/routing-rules/:id", s.updateRoutingRule)
	r.DELETE("/api/routing-rules/:id", s.deleteRoutingRule)
	r.GET("/api/grouping-rewrite-rules", s.groupingRewriteRules)
	r.POST("/api/grouping-rewrite-rules", s.createGroupingRewriteRule)
	r.PATCH("/api/grouping-rewrite-rules", s.reorderGroupingRewriteRules)
	r.GET("/api/grouping-rewrite-rules/:id", s.groupingRewriteRule)
	r.PATCH("/api/grouping-rewrite-rules/:id", s.updateGroupingRewriteRule)
	r.DELETE("/api/grouping-rewrite-rules/:id", s.deleteGroupingRewriteRule)
	r.POST("/api/grouping/preview", s.previewGroupingRewrite)
	r.GET("/api/grouping-fingerprint-rules", s.groupingFingerprintRules)
	r.POST("/api/grouping-fingerprint-rules", s.createGroupingFingerprintRule)
	r.PATCH("/api/grouping-fingerprint-rules", s.reorderGroupingFingerprintRules)
	r.GET("/api/grouping-fingerprint-rules/:id", s.groupingFingerprintRule)
	r.PATCH("/api/grouping-fingerprint-rules/:id", s.updateGroupingFingerprintRule)
	r.DELETE("/api/grouping-fingerprint-rules/:id", s.deleteGroupingFingerprintRule)
	r.GET("/api/dashboard", s.dashboard)
	r.GET("/api/events", s.events)
	r.GET("/api/events/:event_id", s.event)
	r.GET("/api/issues", s.issues)
	r.PATCH("/api/issues", s.patchIssues)
	r.DELETE("/api/issues", s.deleteIssues)
	r.GET("/api/issues/:id/events/:event_id", s.issueEvent)
	r.GET("/api/issues/:id/events", s.issueEvents)
	r.GET("/api/issues/:id/event", s.issueEventPreview)
	r.GET("/api/issues/:id/tags", s.issueTags)
	r.GET("/api/issues/:id/context", s.issueContext)
	r.GET("/api/issues/:id/history", s.issueHistory)
	r.POST("/api/issues/:id/comments", s.createIssueComment)
	r.PATCH("/api/issues/:id/comments/:comment_id", s.updateIssueComment)
	r.DELETE("/api/issues/:id/comments/:comment_id", s.deleteIssueComment)
	r.GET("/api/issues/:id/trend", s.issueTrend)
	r.GET("/api/issues/:id/assignees", s.issueAssignees)
	r.GET("/api/issues/:id/linear", s.issueLinear)
	r.POST("/api/issues/:id/linear", s.createLinearIssue)
	r.GET("/api/linear/teams", s.linearTeams)
	r.POST("/api/linear/teams", s.previewLinearTeams)
	r.GET("/api/linear/projects", s.linearProjects)
	r.GET("/api/slack/channels", s.slackChannels)
	r.POST("/api/slack/channels", s.previewSlackChannels)
	r.GET("/api/issues/:id", s.issue)
	r.PATCH("/api/issues/:id", s.patchIssue)
	r.DELETE("/api/issues/:id", s.deleteIssue)
	s.mountIngest(r, store.ListenerPublic)
	r.GET("/openapi.yaml", s.openAPI)
	r.Any("/swagger/*any", gin.WrapH(swaggerUI()))
	if s.UIDir != "" {
		r.NoRoute(s.serveUI)
	}
	return r
}

// IngestHandler serves health and Sentry ingest for the private listener.
func (s *Server) IngestHandler() http.Handler {
	r := s.engine()
	r.GET("/api/health", s.health)
	s.mountIngest(r, store.ListenerPrivate)
	return r
}

func (s *Server) engine() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	_ = r.SetTrustedProxies(trustedProxies())
	r.Use(gin.Recovery())
	r.Use(s.securityHeaders())
	r.Use(s.cors())
	r.Use(s.csrfCookie())
	r.Use(s.logRequests())
	r.Use(s.restrictUntilSetup())
	return r
}

func (s *Server) mountIngest(r gin.IRoutes, listener string) {
	r.POST("/api/:dsn_id/envelope/", func(c *gin.Context) { s.envelope(c, listener) })
	r.POST("/api/:dsn_id/store/", func(c *gin.Context) { s.storeJSON(c, listener) })
}

func (s *Server) serveUI(c *gin.Context) {
	p := c.Request.URL.Path
	if strings.HasPrefix(p, "/api/") || p == "/openapi.yaml" || strings.HasPrefix(p, "/swagger") {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	f, err := http.Dir(s.UIDir).Open(p)
	if err == nil {
		defer f.Close()
		if st, err := f.Stat(); err == nil && !st.IsDir() {
			http.ServeContent(c.Writer, c.Request, st.Name(), st.ModTime(), f)
			return
		}
	}
	c.File(filepath.Join(s.UIDir, "index.html"))
}

func (s *Server) cors() gin.HandlerFunc {
	allow := s.allowedOrigins()
	return func(c *gin.Context) {
		origin := strings.TrimRight(c.GetHeader("Origin"), "/")
		if _, ok := allow[origin]; ok {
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
			"path", logPath(c.Request.URL.Path),
			"status", c.Writer.Status(),
			"ms", time.Since(start).Milliseconds(),
		)
	}
}

func (s *Server) health(c *gin.Context) {
	writeJSON(c, http.StatusOK, gin.H{"status": "ok", "version": version.Version})
}

func (s *Server) restrictUntilSetup() gin.HandlerFunc {
	return func(c *gin.Context) {
		if s.Store == nil || setupAllowed(c.Request.Method, c.Request.URL.Path) {
			c.Next()
			return
		}
		needs, err := s.Store.NeedsSetup(c.Request.Context())
		if err != nil {
			writeErr(c, err)
			c.Abort()
			return
		}
		if needs {
			writeJSON(c, http.StatusForbidden, gin.H{"error": "finish setup first"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func setupAllowed(method, path string) bool {
	if !strings.HasPrefix(path, "/api/") {
		return true
	}
	switch path {
	case "/api/health", "/api/bootstrap", "/api/login", "/api/logout", "/api/setup":
		return true
	case "/api/me":
		return method == http.MethodGet
	default:
		return false
	}
}

func (s *Server) bootstrap(c *gin.Context) {
	needs, err := s.Store.NeedsSetup(c.Request.Context())
	if err != nil {
		writeErr(c, err)
		return
	}
	onboarding, step, err := s.Store.Onboarding(c.Request.Context())
	if err != nil {
		writeErr(c, err)
		return
	}
	body := gin.H{
		"needs_setup":             needs,
		"needs_onboarding":        onboarding,
		"onboarding_step":         step,
		"user":                    nil,
		"version":                 version.Version,
		"linear_poll_interval_ms": s.linearPollInterval(c, "").Milliseconds(),
	}
	if needs {
		email, err := s.Store.SetupLoginEmail(c.Request.Context())
		if err != nil {
			writeErr(c, err)
			return
		}
		if email != "" {
			body["login_email"] = email
		}
	}
	u, err := s.user(c)
	if err != nil {
		writeJSON(c, http.StatusOK, body)
		return
	}
	body["user"] = u
	if u.Role != "owner" {
		body["needs_onboarding"] = false
	}
	body["linear_poll_interval_ms"] = s.linearPollInterval(c, u.OrganisationID).Milliseconds()
	writeJSON(c, http.StatusOK, body)
}

func (s *Server) setup(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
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
		Name        string `json:"name"`
		Password    string `json:"password"`
		OrgName     string `json:"org_name"`
		TeamName    string `json:"team_name"`
		ProjectName string `json:"project_name"`
		ProjectKey  string `json:"project_key"`
	}
	if !bindJSON(c, &body) {
		return
	}
	if body.Password == "" || body.OrgName == "" || body.TeamName == "" || body.ProjectName == "" {
		writeJSON(c, http.StatusBadRequest, gin.H{"error": "missing fields"})
		return
	}
	res, user, err := s.Store.CompleteSetup(c.Request.Context(), u, store.SetupInput{
		Name: body.Name, Password: body.Password, OrgName: body.OrgName,
		TeamName: body.TeamName, ProjectName: body.ProjectName, ProjectKey: strings.ToUpper(body.ProjectKey),
	}, s.PublicURL)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeCreated(c, gin.H{"dsn": res.DSN, "project_key": res.ProjectKey, "user": user})
}

func (s *Server) patchOnboarding(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	var body struct {
		Step string `json:"step"`
	}
	if !bindJSON(c, &body) {
		return
	}
	if err := s.Store.SetOnboardingStep(c.Request.Context(), u.OrganisationID, body.Step); err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, gin.H{"ok": true, "step": body.Step})
}

func (s *Server) completeOnboarding(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	if err := s.Store.CompleteOnboarding(c.Request.Context(), u.OrganisationID); err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, gin.H{"ok": true})
}

func (s *Server) login(c *gin.Context) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !bindJSON(c, &body) {
		return
	}
	email := strings.TrimSpace(body.Email)
	ip := c.ClientIP()
	if err := s.Store.CheckAuthAttempts(c.Request.Context(), "login-ip", ip); err != nil {
		writeErr(c, err)
		return
	}
	if err := s.Store.CheckAuthAttempts(c.Request.Context(), "login-email", email); err != nil {
		writeErr(c, err)
		return
	}
	u, token, err := s.Store.Login(c.Request.Context(), email, body.Password)
	if errors.Is(err, store.ErrUnauthorized) {
		s.Store.RecordAuthFailure(c.Request.Context(), "login-ip", ip)
		s.Store.RecordAuthFailure(c.Request.Context(), "login-email", email)
		writeJSON(c, http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if err != nil {
		writeErr(c, err)
		return
	}
	s.Store.ClearAuthAttempts(c.Request.Context(), "login-ip", ip)
	s.Store.ClearAuthAttempts(c.Request.Context(), "login-email", email)
	s.setSession(c, token)
	writeJSON(c, http.StatusOK, gin.H{"user": u})
}

func (s *Server) logout(c *gin.Context) {
	if tok, err := c.Cookie("bugdocket_session"); err == nil && tok != "" {
		_ = s.Store.DeleteSession(c.Request.Context(), tok)
	}
	s.clearSession(c)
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
		IssuePreview    *bool  `json:"issue_preview"`
	}
	if !bindJSON(c, &body) {
		return
	}
	keep, _ := c.Cookie("bugdocket_session")
	profile := strings.TrimSpace(body.Email) != "" || body.NewPassword != "" || body.CurrentPassword != "" || body.IssuePreview == nil
	var out store.User
	var err error
	if profile {
		out, err = s.Store.UpdateMe(c.Request.Context(), u.ID, body.Name, body.Email, body.CurrentPassword, body.NewPassword, keep)
		if err != nil {
			writeErr(c, err)
			return
		}
	} else {
		out = u
	}
	if body.IssuePreview != nil {
		out, err = s.Store.SetIssuePreview(c.Request.Context(), out, *body.IssuePreview)
		if err != nil {
			writeErr(c, err)
			return
		}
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
		writeJSON(c, http.StatusBadRequest, gin.H{"error": avatarFormError(err)})
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxAvatar+1))
	if err != nil {
		if pictureTooLarge(err) {
			writeJSON(c, http.StatusBadRequest, gin.H{"error": "picture is too large (2 MB max)"})
			return
		}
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
	out, err := s.Store.SetAvatar(c.Request.Context(), u, data, ct)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, out)
}

func pictureTooLarge(err error) bool {
	var maxErr *http.MaxBytesError
	return errors.As(err, &maxErr)
}

func avatarFormError(err error) string {
	if pictureTooLarge(err) {
		return "picture is too large (2 MB max)"
	}
	return "choose a picture"
}

func (s *Server) deleteAvatar(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	out, err := s.Store.ClearAvatar(c.Request.Context(), u)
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
	list, err := s.Store.ListAPITokens(c.Request.Context(), u.ID, u.OrganisationID)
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
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if !bindJSON(c, &body) {
		return
	}
	t, err := s.Store.CreateAPIToken(c.Request.Context(), u.ID, u.OrganisationID, body.Name, body.Password)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeCreated(c, t)
}

func (s *Server) revokeToken(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	if err := s.Store.RevokeAPIToken(c.Request.Context(), u.ID, u.OrganisationID, c.Param("id")); err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, gin.H{"ok": true})
}

func (s *Server) ingestKey(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	k, err := s.Store.GetIngestKey(c.Request.Context(), u.OrganisationID, c.Param("id"), s.PublicURL, s.IngestURL)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, k)
}

func (s *Server) ingestKeys(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	keys, err := s.Store.ListIngestKeys(c.Request.Context(), u.OrganisationID, s.PublicURL, s.IngestURL)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, keys)
}

func (s *Server) events(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	list, err := s.Store.ListEvents(c.Request.Context(), u, store.EventListQuery{
		Envs:        c.QueryArray("env"),
		ProjectKeys: c.QueryArray("project"),
		Levels:      c.QueryArray("level"),
		Q:           c.Query("q"),
		Sort:        c.Query("sort"),
		Order:       c.Query("order"),
		Page:        page,
		PageSize:    pageSize,
	})
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
}

func (s *Server) event(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	ev, err := s.Store.GetEvent(c.Request.Context(), u, c.Param("event_id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, ev)
}

func (s *Server) issues(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	list, err := s.Store.ListIssues(c.Request.Context(), u, store.IssueListQuery{
		Statuses:    c.QueryArray("status"),
		Envs:        c.QueryArray("env"),
		ProjectKeys: c.QueryArray("project"),
		Assignees:   c.QueryArray("assignee"),
		Q:           c.Query("q"),
		Sort:        c.Query("sort"),
		Order:       c.Query("order"),
		Page:        page,
		PageSize:    pageSize,
	})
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
	switch c.Query("include") {
	case "":
		issue, err := s.Store.GetIssue(c.Request.Context(), u, c.Param("id"))
		if err != nil {
			writeErr(c, err)
			return
		}
		s.pullLinearIssue(c.Request.Context(), u.OrganisationID, issue.PublicID)
		issue, err = s.Store.GetIssue(c.Request.Context(), u, issue.PublicID)
		if err != nil {
			writeErr(c, err)
			return
		}
		writeJSON(c, http.StatusOK, issue)
	case "all":
		detail, err := s.Store.GetIssueDetail(c.Request.Context(), u, c.Param("id"), c.Query("event"))
		if err != nil {
			writeErr(c, err)
			return
		}
		s.pullLinearIssue(c.Request.Context(), u.OrganisationID, detail.Issue.PublicID)
		detail, err = s.Store.GetIssueDetail(c.Request.Context(), u, detail.Issue.PublicID, c.Query("event"))
		if err != nil {
			writeErr(c, err)
			return
		}
		writeJSON(c, http.StatusOK, detail)
	default:
		writeErr(c, badRequestInclude())
	}
}

func badRequestInclude() error {
	return fmt.Errorf("%w: include must be all", store.ErrBadRequest)
}

func (s *Server) issueEventPreview(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	ev, err := s.Store.GetIssueEventPreview(c.Request.Context(), u, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, ev)
}

func (s *Server) issueEvents(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	list, err := s.Store.ListIssueEvents(c.Request.Context(), u, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
}

func (s *Server) issueEvent(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	ev, err := s.Store.GetIssueEvent(c.Request.Context(), u, c.Param("id"), c.Param("event_id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, ev)
}

func (s *Server) issueTags(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	list, err := s.Store.GetIssueTags(c.Request.Context(), u, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
}

func (s *Server) issueContext(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	list, err := s.Store.GetIssueContext(c.Request.Context(), u, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
}

func (s *Server) issueHistory(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	list, err := s.Store.GetIssueHistory(c.Request.Context(), u, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
}

func (s *Server) createIssueComment(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	var body struct {
		Body string `json:"body"`
	}
	if !bindJSON(c, &body) {
		return
	}
	entry, err := s.Store.CreateIssueComment(c.Request.Context(), u, c.Param("id"), body.Body)
	if err != nil {
		writeErr(c, err)
		return
	}
	s.pushIssueComment(c.Request.Context(), u, c.Param("id"), entry)
	writeCreated(c, entry)
}

func (s *Server) updateIssueComment(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	var body struct {
		Body string `json:"body"`
	}
	if !bindJSON(c, &body) {
		return
	}
	entry, err := s.Store.UpdateIssueComment(c.Request.Context(), u, c.Param("id"), c.Param("comment_id"), body.Body)
	if err != nil {
		writeErr(c, err)
		return
	}
	s.pushIssueCommentEdit(c.Request.Context(), u, c.Param("id"), entry)
	writeJSON(c, http.StatusOK, entry)
}

func (s *Server) deleteIssueComment(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	if err := s.Store.DeleteIssueComment(c.Request.Context(), u, c.Param("id"), c.Param("comment_id")); err != nil {
		writeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) issueTrend(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	list, err := s.Store.GetIssueTrend(c.Request.Context(), u, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, list)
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

func (s *Server) patchIssues(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	var body issuePatchBody
	if !bindJSON(c, &body) {
		return
	}
	patch, err := body.patch()
	if err != nil {
		writeErr(c, err)
		return
	}
	result, jobs, err := s.Store.PatchIssues(c.Request.Context(), u, body.IDs, patch)
	if err != nil {
		writeErr(c, err)
		return
	}
	for _, job := range jobs {
		s.notifySlack(job)
	}
	if linearPatchNeedsSync(patch) {
		s.pushLinearIssues(c.Request.Context(), u.OrganisationID, body.IDs)
	}
	writeJSON(c, http.StatusOK, result)
}

func (s *Server) patchIssue(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	var body issuePatchBody
	if !bindJSON(c, &body) {
		return
	}
	patch, err := body.patch()
	if err != nil {
		writeErr(c, err)
		return
	}
	issue, jobs, err := s.Store.PatchIssue(c.Request.Context(), u, c.Param("id"), patch)
	if err != nil {
		writeErr(c, err)
		return
	}
	for _, job := range jobs {
		s.notifySlack(job)
	}
	if linearPatchNeedsSync(patch) {
		s.pushLinearIssue(c.Request.Context(), u.OrganisationID, issue.PublicID)
	}
	writeJSON(c, http.StatusOK, issue)
}

func (s *Server) deleteIssues(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	var body issuePatchBody
	if !bindJSON(c, &body) {
		return
	}
	result, err := s.Store.DeleteIssues(c.Request.Context(), u, body.IDs)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, result)
}

func (s *Server) deleteIssue(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	if err := s.Store.DeleteIssue(c.Request.Context(), u, c.Param("id")); err != nil {
		writeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) openAPI(c *gin.Context) {
	c.Data(http.StatusOK, "application/yaml; charset=utf-8", docs.OpenAPI)
}
