// Package linear calls the Linear GraphQL API to list teams, projects, users,
// and workflow states, to create or update one issue, and to add or edit a
// comment. Priority is omitted so Linear applies its own default.
package linear

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultAPI = "https://api.linear.app/graphql"

// Client calls Linear's GraphQL endpoint.
type Client struct {
	HTTP    *http.Client
	BaseURL string
}

// Team is a Linear team the API key can see.
type Team struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Project is a Linear project on one team.
type Project struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// CreatedIssue is the issue Linear returned from issueCreate.
type CreatedIssue struct {
	ID         string    `json:"id"`
	Identifier string    `json:"identifier"`
	URL        string    `json:"url"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// CreateInput is the issue bugdocket sends. Priority is not set.
// AssigneeID and StateID are omitted when empty so Linear keeps its defaults.
type CreateInput struct {
	Title       string
	Description string
	TeamID      string
	ProjectID   string
	AssigneeID  string
	StateID     string
}

// User is a Linear user the API key can see.
type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// WorkflowState is one status on a Linear team.
type WorkflowState struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// IssueSnapshot is the owner and workflow state of one Linear issue.
type IssueSnapshot struct {
	ID        string    `json:"id"`
	UpdatedAt time.Time `json:"updatedAt"`
	Assignee  *User     `json:"assignee"`
	State     *struct {
		ID   string `json:"id"`
		Type string `json:"type"`
	} `json:"state"`
}

// UpdateInput is a partial issueUpdate. Nil AssigneeID leaves the assignee.
// ClearAssignee sends null. Empty StateID leaves the workflow state.
type UpdateInput struct {
	AssigneeID    *string
	ClearAssignee bool
	StateID       string
}

// New returns a Client with a 15s timeout, talking to api.linear.app.
func New() *Client {
	return &Client{
		HTTP:    &http.Client{Timeout: 15 * time.Second},
		BaseURL: defaultAPI,
	}
}

// CheckKey accepts a personal API key Linear recognises. An empty key is
// disconnected and is not an error.
func (c *Client) CheckKey(ctx context.Context, key string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil
	}
	var data struct {
		Viewer struct {
			ID string `json:"id"`
		} `json:"viewer"`
	}
	if err := c.post(ctx, key, `query { viewer { id } }`, nil, &data); err != nil {
		return err
	}
	if data.Viewer.ID == "" {
		return fmt.Errorf("Linear rejected the API key")
	}
	return nil
}

const maxPages = 40

// Teams lists every team visible to the key.
func (c *Client) Teams(ctx context.Context, key string) ([]Team, error) {
	var all []Team
	var after *string
	q := `query($after: String) { teams(first: 50, after: $after) { nodes { id name } pageInfo { hasNextPage endCursor } } }`
	for page := 0; page < maxPages; page++ {
		var data struct {
			Teams struct {
				Nodes    []Team   `json:"nodes"`
				PageInfo pageInfo `json:"pageInfo"`
			} `json:"teams"`
		}
		if err := c.post(ctx, key, q, cursorVars(after), &data); err != nil {
			return nil, err
		}
		all = append(all, data.Teams.Nodes...)
		if !data.Teams.PageInfo.HasNextPage {
			if all == nil {
				return []Team{}, nil
			}
			return all, nil
		}
		next := data.Teams.PageInfo.EndCursor
		if next == "" || (after != nil && next == *after) {
			return nil, fmt.Errorf("could not reach Linear")
		}
		after = &next
	}
	return nil, fmt.Errorf("could not reach Linear")
}

// Team returns one team by id. It does not load that team's projects.
func (c *Client) Team(ctx context.Context, key, teamID string) (Team, error) {
	var data struct {
		Team *Team `json:"team"`
	}
	q := `query($id: String!) { team(id: $id) { id name } }`
	if err := c.post(ctx, key, q, map[string]any{"id": teamID}, &data); err != nil {
		return Team{}, err
	}
	if data.Team == nil || data.Team.ID == "" {
		return Team{}, fmt.Errorf("Linear team not found")
	}
	return *data.Team, nil
}

// TeamProjects returns one team and every project on it.
func (c *Client) TeamProjects(ctx context.Context, key, teamID string) (Team, []Project, error) {
	var team Team
	var all []Project
	var after *string
	q := `query($id: String!, $after: String) { team(id: $id) { id name projects(first: 50, after: $after) { nodes { id name } pageInfo { hasNextPage endCursor } } } }`
	for page := 0; page < maxPages; page++ {
		var data struct {
			Team *struct {
				ID       string `json:"id"`
				Name     string `json:"name"`
				Projects struct {
					Nodes    []Project `json:"nodes"`
					PageInfo pageInfo  `json:"pageInfo"`
				} `json:"projects"`
			} `json:"team"`
		}
		vars := cursorVars(after)
		vars["id"] = teamID
		if err := c.post(ctx, key, q, vars, &data); err != nil {
			return Team{}, nil, err
		}
		if data.Team == nil || data.Team.ID == "" {
			return Team{}, nil, fmt.Errorf("Linear team not found")
		}
		team = Team{ID: data.Team.ID, Name: data.Team.Name}
		all = append(all, data.Team.Projects.Nodes...)
		if !data.Team.Projects.PageInfo.HasNextPage {
			if all == nil {
				all = []Project{}
			}
			return team, all, nil
		}
		next := data.Team.Projects.PageInfo.EndCursor
		if next == "" || (after != nil && next == *after) {
			return Team{}, nil, fmt.Errorf("could not reach Linear")
		}
		after = &next
	}
	return Team{}, nil, fmt.Errorf("could not reach Linear")
}

type pageInfo struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

func cursorVars(after *string) map[string]any {
	if after == nil {
		return map[string]any{}
	}
	return map[string]any{"after": *after}
}

// CreateIssue files one issue. The request does not send priority.
func (c *Client) CreateIssue(ctx context.Context, key string, in CreateInput) (CreatedIssue, error) {
	var zero CreatedIssue
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return zero, fmt.Errorf("title required")
	}
	if strings.TrimSpace(in.TeamID) == "" || strings.TrimSpace(in.ProjectID) == "" {
		return zero, fmt.Errorf("Linear team and project are required")
	}
	input := map[string]any{
		"title":       title,
		"description": in.Description,
		"teamId":      in.TeamID,
		"projectId":   in.ProjectID,
	}
	if id := strings.TrimSpace(in.AssigneeID); id != "" {
		input["assigneeId"] = id
	}
	if id := strings.TrimSpace(in.StateID); id != "" {
		input["stateId"] = id
	}
	var data struct {
		IssueCreate struct {
			Success bool          `json:"success"`
			Issue   *CreatedIssue `json:"issue"`
		} `json:"issueCreate"`
	}
	q := `mutation($input: IssueCreateInput!) { issueCreate(input: $input) { success issue { id identifier url updatedAt } } }`
	if err := c.post(ctx, key, q, map[string]any{"input": input}, &data); err != nil {
		return zero, err
	}
	if !data.IssueCreate.Success || data.IssueCreate.Issue == nil || data.IssueCreate.Issue.ID == "" || data.IssueCreate.Issue.URL == "" {
		return zero, fmt.Errorf("Linear did not create the issue")
	}
	return *data.IssueCreate.Issue, nil
}

// UpdateIssue changes assignee and/or workflow state on a filed issue.
func (c *Client) UpdateIssue(ctx context.Context, key, issueID string, in UpdateInput) (IssueSnapshot, error) {
	var zero IssueSnapshot
	issueID = strings.TrimSpace(issueID)
	if issueID == "" {
		return zero, fmt.Errorf("Linear issue id required")
	}
	input := map[string]any{}
	if in.ClearAssignee {
		input["assigneeId"] = nil
	} else if in.AssigneeID != nil {
		input["assigneeId"] = strings.TrimSpace(*in.AssigneeID)
	}
	if id := strings.TrimSpace(in.StateID); id != "" {
		input["stateId"] = id
	}
	if len(input) == 0 {
		return zero, nil
	}
	var data struct {
		IssueUpdate struct {
			Success bool           `json:"success"`
			Issue   *IssueSnapshot `json:"issue"`
		} `json:"issueUpdate"`
	}
	q := `mutation($id: String!, $input: IssueUpdateInput!) { issueUpdate(id: $id, input: $input) { success issue { id updatedAt assignee { id name email } state { id type } } } }`
	if err := c.post(ctx, key, q, map[string]any{"id": issueID, "input": input}, &data); err != nil {
		return zero, err
	}
	if !data.IssueUpdate.Success || data.IssueUpdate.Issue == nil || data.IssueUpdate.Issue.ID == "" {
		return zero, fmt.Errorf("Linear did not update the issue")
	}
	return *data.IssueUpdate.Issue, nil
}

// Users lists every user visible to the key.
func (c *Client) Users(ctx context.Context, key string) ([]User, error) {
	var all []User
	var after *string
	q := `query($after: String) { users(first: 50, after: $after) { nodes { id name email } pageInfo { hasNextPage endCursor } } }`
	for page := 0; page < maxPages; page++ {
		var data struct {
			Users struct {
				Nodes    []User   `json:"nodes"`
				PageInfo pageInfo `json:"pageInfo"`
			} `json:"users"`
		}
		if err := c.post(ctx, key, q, cursorVars(after), &data); err != nil {
			return nil, err
		}
		all = append(all, data.Users.Nodes...)
		if !data.Users.PageInfo.HasNextPage {
			if all == nil {
				return []User{}, nil
			}
			return all, nil
		}
		next := data.Users.PageInfo.EndCursor
		if next == "" || (after != nil && next == *after) {
			return nil, fmt.Errorf("could not reach Linear")
		}
		after = &next
	}
	return nil, fmt.Errorf("could not reach Linear")
}

// TeamStates lists workflow states on one Linear team.
func (c *Client) TeamStates(ctx context.Context, key, teamID string) ([]WorkflowState, error) {
	teamID = strings.TrimSpace(teamID)
	if teamID == "" {
		return nil, fmt.Errorf("Linear team not found")
	}
	var data struct {
		Team *struct {
			ID     string `json:"id"`
			States struct {
				Nodes []WorkflowState `json:"nodes"`
			} `json:"states"`
		} `json:"team"`
	}
	q := `query($id: String!) { team(id: $id) { id states { nodes { id name type } } } }`
	if err := c.post(ctx, key, q, map[string]any{"id": teamID}, &data); err != nil {
		return nil, err
	}
	if data.Team == nil || data.Team.ID == "" {
		return nil, fmt.Errorf("Linear team not found")
	}
	if data.Team.States.Nodes == nil {
		return []WorkflowState{}, nil
	}
	return data.Team.States.Nodes, nil
}

// IssuesByIDs returns the named issues. since, when set, keeps issues updated after that time.
func (c *Client) IssuesByIDs(ctx context.Context, key string, ids []string, since *time.Time) ([]IssueSnapshot, error) {
	clean := make([]string, 0, len(ids))
	for _, id := range ids {
		if id = strings.TrimSpace(id); id != "" {
			clean = append(clean, id)
		}
	}
	if len(clean) == 0 {
		return []IssueSnapshot{}, nil
	}
	filter := map[string]any{"id": map[string]any{"in": clean}}
	if since != nil && !since.IsZero() {
		filter["updatedAt"] = map[string]any{"gt": since.UTC().Format(time.RFC3339Nano)}
	}
	var all []IssueSnapshot
	var after *string
	q := `query($filter: IssueFilter!, $after: String) { issues(filter: $filter, first: 50, after: $after) { nodes { id updatedAt assignee { id name email } state { id type } } pageInfo { hasNextPage endCursor } } }`
	for page := 0; page < maxPages; page++ {
		vars := cursorVars(after)
		vars["filter"] = filter
		var data struct {
			Issues struct {
				Nodes    []IssueSnapshot `json:"nodes"`
				PageInfo pageInfo        `json:"pageInfo"`
			} `json:"issues"`
		}
		if err := c.post(ctx, key, q, vars, &data); err != nil {
			return nil, err
		}
		all = append(all, data.Issues.Nodes...)
		if !data.Issues.PageInfo.HasNextPage {
			if all == nil {
				return []IssueSnapshot{}, nil
			}
			return all, nil
		}
		next := data.Issues.PageInfo.EndCursor
		if next == "" || (after != nil && next == *after) {
			return nil, fmt.Errorf("could not reach Linear")
		}
		after = &next
	}
	return nil, fmt.Errorf("could not reach Linear")
}

// CreateComment posts one Markdown comment on a Linear issue and returns its id.
func (c *Client) CreateComment(ctx context.Context, key, issueID, body string) (string, error) {
	issueID = strings.TrimSpace(issueID)
	body = strings.TrimSpace(body)
	if issueID == "" {
		return "", fmt.Errorf("Linear issue id required")
	}
	if body == "" {
		return "", fmt.Errorf("comment required")
	}
	var data struct {
		CommentCreate struct {
			Success bool `json:"success"`
			Comment *struct {
				ID string `json:"id"`
			} `json:"comment"`
		} `json:"commentCreate"`
	}
	q := `mutation($input: CommentCreateInput!) { commentCreate(input: $input) { success comment { id } } }`
	if err := c.post(ctx, key, q, map[string]any{"input": map[string]string{"issueId": issueID, "body": body}}, &data); err != nil {
		return "", err
	}
	if !data.CommentCreate.Success || data.CommentCreate.Comment == nil || data.CommentCreate.Comment.ID == "" {
		return "", fmt.Errorf("Linear did not create the comment")
	}
	return data.CommentCreate.Comment.ID, nil
}

// UpdateComment replaces the Markdown body of a Linear comment.
func (c *Client) UpdateComment(ctx context.Context, key, commentID, body string) error {
	commentID = strings.TrimSpace(commentID)
	body = strings.TrimSpace(body)
	if commentID == "" {
		return fmt.Errorf("Linear comment id required")
	}
	if body == "" {
		return fmt.Errorf("comment required")
	}
	var data struct {
		CommentUpdate struct {
			Success bool `json:"success"`
			Comment *struct {
				ID string `json:"id"`
			} `json:"comment"`
		} `json:"commentUpdate"`
	}
	q := `mutation($id: String!, $input: CommentUpdateInput!) { commentUpdate(id: $id, input: $input) { success comment { id } } }`
	if err := c.post(ctx, key, q, map[string]any{"id": commentID, "input": map[string]string{"body": body}}, &data); err != nil {
		return err
	}
	if !data.CommentUpdate.Success || data.CommentUpdate.Comment == nil || data.CommentUpdate.Comment.ID == "" {
		return fmt.Errorf("Linear did not update the comment")
	}
	return nil
}

type graphResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

func (c *Client) post(ctx context.Context, key, query string, vars any, dest any) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return fmt.Errorf("Linear rejected the API key")
	}
	payload := map[string]any{"query": query}
	if vars != nil {
		payload["variables"] = vars
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base(), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http().Do(req)
	if err != nil {
		return fmt.Errorf("could not reach Linear")
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("could not reach Linear")
	}
	return decodeGraph(resp.StatusCode, raw, dest)
}

func decodeGraph(status int, raw []byte, dest any) error {
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return fmt.Errorf("Linear rejected the API key")
	}
	var gr graphResponse
	if err := json.Unmarshal(raw, &gr); err != nil || (len(gr.Data) == 0 && len(gr.Errors) == 0) {
		return fmt.Errorf("could not reach Linear")
	}
	if err := graphErrors(gr); err != nil {
		return err
	}
	if status >= 300 {
		return fmt.Errorf("could not reach Linear")
	}
	if dest != nil && len(gr.Data) > 0 && string(gr.Data) != "null" {
		if err := json.Unmarshal(gr.Data, dest); err != nil {
			return fmt.Errorf("could not reach Linear")
		}
	}
	return nil
}

func graphErrors(gr graphResponse) error {
	if len(gr.Errors) == 0 {
		return nil
	}
	msg := gr.Errors[0].Message
	if authish(msg) {
		return fmt.Errorf("Linear rejected the API key")
	}
	if msg == "" {
		msg = "Linear request failed"
	}
	return fmt.Errorf("%s", msg)
}

func (c *Client) base() string {
	if c != nil && strings.TrimSpace(c.BaseURL) != "" {
		return strings.TrimRight(c.BaseURL, "/")
	}
	return defaultAPI
}

func (c *Client) http() *http.Client {
	if c != nil && c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

func authish(msg string) bool {
	m := strings.ToLower(msg)
	return strings.Contains(m, "auth") || strings.Contains(m, "api key") || strings.Contains(m, "unauthorized")
}
