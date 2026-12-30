package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"

	"bugdocket/internal/linear"
	"bugdocket/internal/slack"
	"bugdocket/internal/store"

	"github.com/gin-gonic/gin"
)

func (s *Server) linearAPI() *linear.Client {
	if s.Linear != nil {
		return s.Linear
	}
	return linear.New()
}

func (s *Server) linearTeams(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	key, err := s.orgLinearKey(c, u.OrganisationID)
	if err != nil {
		writeErr(c, err)
		return
	}
	s.writeLinearTeams(c, key)
}

func (s *Server) previewLinearTeams(c *gin.Context) {
	if _, ok := s.requireOwner(c); !ok {
		return
	}
	var body struct {
		LinearAPIKey string `json:"linear_api_key"`
	}
	if !bindJSON(c, &body) {
		return
	}
	key := strings.TrimSpace(body.LinearAPIKey)
	if key == "" {
		writeErr(c, fmt.Errorf("%w: Linear API key required", store.ErrBadRequest))
		return
	}
	s.writeLinearTeams(c, key)
}

func (s *Server) writeLinearTeams(c *gin.Context, key string) {
	teams, err := s.linearAPI().Teams(c.Request.Context(), key)
	if err != nil {
		writeErr(c, linearErr(err))
		return
	}
	writeJSON(c, http.StatusOK, teams)
}

func (s *Server) linearProjects(c *gin.Context) {
	u, ok := s.requireOwner(c)
	if !ok {
		return
	}
	teamID := strings.TrimSpace(c.Query("linear_team_id"))
	if teamID == "" {
		writeErr(c, store.ErrBadRequest)
		return
	}
	key, err := s.orgLinearKey(c, u.OrganisationID)
	if err != nil {
		writeErr(c, err)
		return
	}
	_, projects, err := s.linearAPI().TeamProjects(c.Request.Context(), key, teamID)
	if err != nil {
		writeErr(c, linearErr(err))
		return
	}
	writeJSON(c, http.StatusOK, projects)
}

func (s *Server) issueLinear(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	issue, err := s.Store.GetIssue(c.Request.Context(), u, c.Param("id"))
	if err != nil {
		writeErr(c, err)
		return
	}
	draft := linearDraft{
		PriorityLabel:       "No priority",
		StatusLabel:         linearCreateStatusLabel(issue.Status),
		Title:               linearTitle(issue),
		DescriptionMarkdown: linearDescription(s.issueLink(issue.PublicID), issue),
		Projects:            []linear.Project{},
	}
	if issue.LinearIssueURL != nil {
		draft.LinearIssueURL = issue.LinearIssueURL
	}
	if issue.ProjectID == nil {
		draft.Reason = "Move this issue to a project before filing to Linear"
		writeJSON(c, http.StatusOK, draft)
		return
	}
	proj, err := s.Store.GetProject(c.Request.Context(), u, *issue.ProjectID)
	if err != nil {
		writeErr(c, err)
		return
	}
	bind, err := s.Store.LinearBindingFor(c.Request.Context(), u.OrganisationID, proj.TeamID)
	if err != nil {
		writeErr(c, err)
		return
	}
	if bind.APIKey == "" {
		draft.Reason = "Add Linear under Integrations"
		writeJSON(c, http.StatusOK, draft)
		return
	}
	if bind.TeamID == "" {
		draft.Reason = "Set a Linear team on the organisation or on this team"
		writeJSON(c, http.StatusOK, draft)
		return
	}
	draft.Team = &linear.Team{ID: bind.TeamID, Name: bind.TeamName}
	_, projects, err := s.linearAPI().TeamProjects(c.Request.Context(), bind.APIKey, bind.TeamID)
	if err != nil {
		writeErr(c, linearErr(err))
		return
	}
	writeJSON(c, http.StatusOK, finishLinearDraft(draft, issue, proj, bind.TeamName, projects))
}

func (s *Server) createLinearIssue(c *gin.Context) {
	u, ok := s.requireUser(c)
	if !ok {
		return
	}
	var body struct {
		Title           string `json:"title"`
		Description     string `json:"description"`
		LinearProjectID string `json:"linear_project_id"`
	}
	if !bindJSON(c, &body) {
		return
	}
	issue, bind, err := s.linearFileTarget(c, u, body.LinearProjectID)
	if err != nil {
		writeErr(c, err)
		return
	}
	claim, err := newLinearClaim()
	if err != nil {
		writeErr(c, err)
		return
	}
	if err := s.Store.ClaimLinearIssue(c.Request.Context(), u.OrganisationID, issue.ID, claim); err != nil {
		writeErr(c, err)
		return
	}
	in := linear.CreateInput{
		Title:       body.Title,
		Description: body.Description,
		TeamID:      bind.TeamID,
		ProjectID:   strings.TrimSpace(body.LinearProjectID),
	}
	s.fillLinearCreate(c.Request.Context(), bind, issue, &in)
	created, err := s.linearAPI().CreateIssue(c.Request.Context(), bind.APIKey, in)
	if err != nil {
		_ = s.Store.ReleaseLinearClaim(c.Request.Context(), u.OrganisationID, issue.ID, claim)
		writeErr(c, linearErr(err))
		return
	}
	if err := s.Store.CompleteLinearIssue(c.Request.Context(), u.OrganisationID, issue.ID, claim, created.ID, created.URL); err != nil {
		s.log().Error("linear issue created but not linked", "issue", issue.ID, "linear_id", created.ID, "err", err)
		writeErr(c, err)
		return
	}
	if !created.UpdatedAt.IsZero() {
		_ = s.Store.MarkLinearSynced(c.Request.Context(), issue.ID, created.UpdatedAt)
	}
	out, err := s.Store.GetIssue(c.Request.Context(), u, issue.PublicID)
	if err != nil {
		writeErr(c, err)
		return
	}
	writeJSON(c, http.StatusOK, out)
}

// linearFileTarget loads the issue and Linear binding that filing requires.
func (s *Server) linearFileTarget(c *gin.Context, u store.User, linearProjectID string) (store.Issue, store.LinearBinding, error) {
	var zero store.LinearBinding
	issue, err := s.Store.GetIssue(c.Request.Context(), u, c.Param("id"))
	if err != nil {
		return issue, zero, err
	}
	if issue.LinearIssueURL != nil {
		return issue, zero, fmt.Errorf("%w: this issue already has a Linear issue", store.ErrConflict)
	}
	if issue.ProjectID == nil {
		return issue, zero, fmt.Errorf("%w: move this issue to a project before filing to Linear", store.ErrBadRequest)
	}
	proj, err := s.Store.GetProject(c.Request.Context(), u, *issue.ProjectID)
	if err != nil {
		return issue, zero, err
	}
	if proj.LinearProjectID == nil || strings.TrimSpace(*proj.LinearProjectID) == "" {
		return issue, zero, fmt.Errorf("%w: map this project to a Linear project", store.ErrBadRequest)
	}
	bind, err := s.Store.LinearBindingFor(c.Request.Context(), u.OrganisationID, proj.TeamID)
	if err != nil {
		return issue, zero, err
	}
	if bind.APIKey == "" {
		return issue, zero, fmt.Errorf("%w: add Linear under Integrations", store.ErrBadRequest)
	}
	if bind.TeamID == "" {
		return issue, zero, fmt.Errorf("%w: set a Linear team on the organisation or on this team", store.ErrBadRequest)
	}
	_, projects, err := s.linearAPI().TeamProjects(c.Request.Context(), bind.APIKey, bind.TeamID)
	if err != nil {
		return issue, zero, linearErr(err)
	}
	if _, ok := linearProjectByID(projects, linearProjectID); !ok {
		return issue, zero, fmt.Errorf("%w: Linear project is not on this Linear team", store.ErrBadRequest)
	}
	return issue, bind, nil
}

func (s *Server) orgLinearKey(c *gin.Context, orgID string) (string, error) {
	org, err := s.Store.GetOrg(c.Request.Context(), orgID)
	if err != nil {
		return "", err
	}
	if org.LinearAPIKey == nil || strings.TrimSpace(*org.LinearAPIKey) == "" {
		return "", fmt.Errorf("%w: add Linear under Integrations first", store.ErrBadRequest)
	}
	return strings.TrimSpace(*org.LinearAPIKey), nil
}

func finishLinearDraft(draft linearDraft, issue store.Issue, proj store.Project, teamName string, projects []linear.Project) linearDraft {
	draft.Projects = projects
	if proj.LinearProjectID != nil {
		draft.MappedProjectID = proj.LinearProjectID
	}
	if proj.LinearProjectID == nil || strings.TrimSpace(*proj.LinearProjectID) == "" {
		draft.Reason = "Map this project to a Linear project"
		return draft
	}
	if issue.LinearIssueURL != nil {
		return draft
	}
	if _, ok := linearProjectByID(projects, *proj.LinearProjectID); !ok {
		draft.Reason = "The saved Linear project is not on " + teamName + "."
		draft.MappedProjectID = nil
		return draft
	}
	draft.CanCreate = true
	return draft
}

func (s *Server) resolveLinearTeam(c *gin.Context, key, teamID string) (string, error) {
	teamID = strings.TrimSpace(teamID)
	if teamID == "" {
		return "", nil
	}
	if key == "" {
		return "", fmt.Errorf("%w: add Linear under Integrations before choosing a Linear team", store.ErrBadRequest)
	}
	team, err := s.linearAPI().Team(c.Request.Context(), key, teamID)
	if err != nil {
		return "", linearErr(err)
	}
	return team.Name, nil
}

func newLinearClaim() (string, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return "pending:" + hex.EncodeToString(buf[:]), nil
}

func linearProjectByID(projects []linear.Project, id string) (linear.Project, bool) {
	id = strings.TrimSpace(id)
	for _, p := range projects {
		if p.ID == id {
			return p, true
		}
	}
	return linear.Project{}, false
}

func linearErr(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if msg == "Linear rejected the API key" || msg == "could not reach Linear" || msg == "Linear team not found" || msg == "Linear did not create the issue" || msg == "title required" {
		return fmt.Errorf("%w: %s", store.ErrBadRequest, msg)
	}
	return fmt.Errorf("%w: %s", store.ErrBadRequest, msg)
}

func linearTitle(issue store.Issue) string {
	return strings.TrimSpace(issue.PublicID + " " + issue.Title)
}

func linearDescription(link string, issue store.Issue) string {
	var b strings.Builder
	if link != "" {
		fmt.Fprintf(&b, "[%s](%s)\n\n", issue.PublicID, link)
	}
	if issue.ProjectName != nil && strings.TrimSpace(*issue.ProjectName) != "" {
		fmt.Fprintf(&b, "**Project:** %s\n", strings.TrimSpace(*issue.ProjectName))
	}
	if issue.LastEnvironment != nil && strings.TrimSpace(*issue.LastEnvironment) != "" {
		fmt.Fprintf(&b, "**Environment:** %s\n", strings.TrimSpace(*issue.LastEnvironment))
	}
	if issue.LastRelease != nil && strings.TrimSpace(*issue.LastRelease) != "" {
		fmt.Fprintf(&b, "**Release:** %s\n", strings.TrimSpace(*issue.LastRelease))
	}
	word := "times"
	if issue.Count == 1 {
		word = "time"
	}
	fmt.Fprintf(&b, "**Seen:** %d %s\n", issue.Count, word)
	if issue.Culprit != nil && strings.TrimSpace(*issue.Culprit) != "" {
		fmt.Fprintf(&b, "**Culprit:** %s\n", strings.TrimSpace(*issue.Culprit))
	}
	return strings.TrimRight(b.String(), "\n")
}

func (s *Server) issueLink(publicID string) string {
	return slack.IssueURL(s.Frontend, s.PublicURL, publicID)
}

func linearCreateStatusLabel(status string) string {
	switch status {
	case "resolved":
		return "Completed in Linear"
	case "archived":
		return "Canceled in Linear"
	default:
		return "The Linear team's default status"
	}
}

// linearDraft is the API JSON for GET /api/issues/{id}/linear.
type linearDraft struct {
	CanCreate           bool             `json:"can_create"`
	Reason              string           `json:"reason,omitempty"`
	LinearIssueURL      *string          `json:"linear_issue_url"`
	Team                *linear.Team     `json:"team"`
	Projects            []linear.Project `json:"projects"`
	MappedProjectID     *string          `json:"mapped_project_id"`
	Title               string           `json:"title"`
	DescriptionMarkdown string           `json:"description_markdown"`
	PriorityLabel       string           `json:"priority_label"`
	StatusLabel         string           `json:"status_label"`
}
