package linear

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTeamsAndProjectsFollowEveryPage(t *testing.T) {
	var teamQueries, projectQueries int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("body: %v", err)
		}
		query, _ := body["query"].(string)
		vars, _ := body["variables"].(map[string]any)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(query, "teams("):
			teamQueries++
			if vars["after"] == nil {
				_, _ = w.Write([]byte(`{"data":{"teams":{"nodes":[{"id":"eng","name":"Engineering"}],"pageInfo":{"hasNextPage":true,"endCursor":"c1"}}}}`))
				return
			}
			_, _ = w.Write([]byte(`{"data":{"teams":{"nodes":[{"id":"plat","name":"Platform"}],"pageInfo":{"hasNextPage":false,"endCursor":null}}}}`))
		case strings.Contains(query, "projects("):
			projectQueries++
			if vars["after"] == nil {
				_, _ = w.Write([]byte(`{"data":{"team":{"id":"eng","name":"Engineering","projects":{"nodes":[{"id":"checkout","name":"Checkout"}],"pageInfo":{"hasNextPage":true,"endCursor":"p1"}}}}}`))
				return
			}
			_, _ = w.Write([]byte(`{"data":{"team":{"id":"eng","name":"Engineering","projects":{"nodes":[{"id":"billing","name":"Billing"}],"pageInfo":{"hasNextPage":false}}}}}`))
		default:
			t.Errorf("unexpected query %s", query)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(ts.Close)
	c := New()
	c.BaseURL = ts.URL
	c.HTTP = ts.Client()

	teams, err := c.Teams(context.Background(), "lin_api_e2e")
	if err != nil {
		t.Fatal(err)
	}
	if len(teams) != 2 || teams[0].ID != "eng" || teams[1].ID != "plat" || teamQueries != 2 {
		t.Fatalf("teams %+v queries %d", teams, teamQueries)
	}
	team, projects, err := c.TeamProjects(context.Background(), "lin_api_e2e", "eng")
	if err != nil {
		t.Fatal(err)
	}
	if team.Name != "Engineering" || len(projects) != 2 || projects[1].ID != "billing" || projectQueries != 2 {
		t.Fatalf("team %+v projects %+v queries %d", team, projects, projectQueries)
	}
}

func TestCheckKeyRejectsUnknownKey(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"errors":[{"message":"Authentication required"}]}`))
	}))
	t.Cleanup(ts.Close)
	c := New()
	c.BaseURL = ts.URL
	c.HTTP = ts.Client()
	err := c.CheckKey(context.Background(), "lin_api_nope")
	if err == nil || err.Error() != "Linear rejected the API key" {
		t.Fatalf("err %v", err)
	}
}

func TestCreateIssueOmitsPriorityAndState(t *testing.T) {
	var got map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "lin_api_e2e" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Errorf("body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"issueCreate":{"success":true,"issue":{"id":"iss_1","identifier":"ENG-1","url":"https://linear.app/e2e/issue/ENG-1/title"}}}}`))
	}))
	t.Cleanup(ts.Close)
	c := New()
	c.BaseURL = ts.URL
	c.HTTP = ts.Client()
	out, err := c.CreateIssue(context.Background(), "lin_api_e2e", CreateInput{
		Title: "APP-1 boom", Description: "hello", TeamID: "eng", ProjectID: "bill",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.URL == "" || out.Identifier != "ENG-1" {
		t.Fatalf("created %+v", out)
	}
	raw, _ := json.Marshal(got)
	body := string(raw)
	if strings.Contains(body, "priority") || strings.Contains(body, "stateId") {
		t.Fatalf("request set priority or state: %s", body)
	}
	vars := got["variables"].(map[string]any)["input"].(map[string]any)
	if vars["teamId"] != "eng" || vars["projectId"] != "bill" || vars["title"] != "APP-1 boom" {
		t.Fatalf("input %#v", vars)
	}
}

func TestCreateIssueSendsAssigneeAndStateWhenSet(t *testing.T) {
	var got map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Errorf("body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"issueCreate":{"success":true,"issue":{"id":"iss_1","identifier":"ENG-1","url":"https://linear.app/e2e/issue/ENG-1/title","updatedAt":"2026-01-02T00:00:00Z"}}}}`))
	}))
	t.Cleanup(ts.Close)
	c := New()
	c.BaseURL = ts.URL
	c.HTTP = ts.Client()
	if _, err := c.CreateIssue(context.Background(), "lin_api_e2e", CreateInput{
		Title: "APP-1 boom", Description: "hello", TeamID: "eng", ProjectID: "bill",
		AssigneeID: "user-1", StateID: "done",
	}); err != nil {
		t.Fatal(err)
	}
	vars := got["variables"].(map[string]any)["input"].(map[string]any)
	if vars["assigneeId"] != "user-1" || vars["stateId"] != "done" {
		t.Fatalf("input %#v", vars)
	}
}

func TestUpdateIssuePostsAssigneeAndState(t *testing.T) {
	var got map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Errorf("body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"issueUpdate":{"success":true,"issue":{"id":"iss_1","updatedAt":"2026-01-02T00:00:00Z","assignee":{"id":"user-1","name":"Mara","email":"mara@example.com"},"state":{"id":"done","type":"completed"}}}}}`))
	}))
	t.Cleanup(ts.Close)
	c := New()
	c.BaseURL = ts.URL
	c.HTTP = ts.Client()
	assignee := "user-1"
	out, err := c.UpdateIssue(context.Background(), "lin_api_e2e", "iss_1", UpdateInput{AssigneeID: &assignee, StateID: "done"})
	if err != nil {
		t.Fatal(err)
	}
	if out.ID != "iss_1" || out.State == nil || out.State.Type != "completed" {
		t.Fatalf("updated %+v", out)
	}
	input := got["variables"].(map[string]any)["input"].(map[string]any)
	if input["assigneeId"] != "user-1" || input["stateId"] != "done" {
		t.Fatalf("input %#v", input)
	}
}

func TestUsersAndTeamStatesAndIssuesByIDs(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("body: %v", err)
		}
		query, _ := body["query"].(string)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(query, "users("):
			_, _ = w.Write([]byte(`{"data":{"users":{"nodes":[{"id":"user-1","name":"Mara","email":"mara@example.com"}],"pageInfo":{"hasNextPage":false}}}}`))
		case strings.Contains(query, "states"):
			_, _ = w.Write([]byte(`{"data":{"team":{"id":"eng","states":{"nodes":[{"id":"todo","name":"Todo","type":"unstarted"},{"id":"done","name":"Done","type":"completed"}]}}}}`))
		case strings.Contains(query, "issues("):
			_, _ = w.Write([]byte(`{"data":{"issues":{"nodes":[{"id":"iss_1","updatedAt":"2026-01-02T00:00:00Z","assignee":{"id":"user-1","email":"mara@example.com"},"state":{"id":"done","type":"completed"}}],"pageInfo":{"hasNextPage":false}}}}`))
		default:
			t.Errorf("unexpected query %s", query)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(ts.Close)
	c := New()
	c.BaseURL = ts.URL
	c.HTTP = ts.Client()
	users, err := c.Users(context.Background(), "lin_api_e2e")
	if err != nil || len(users) != 1 || users[0].Email != "mara@example.com" {
		t.Fatalf("users %+v %v", users, err)
	}
	states, err := c.TeamStates(context.Background(), "lin_api_e2e", "eng")
	if err != nil || len(states) != 2 || states[1].Type != "completed" {
		t.Fatalf("states %+v %v", states, err)
	}
	issues, err := c.IssuesByIDs(context.Background(), "lin_api_e2e", []string{"iss_1"}, nil)
	if err != nil || len(issues) != 1 || issues[0].State == nil || issues[0].State.Type != "completed" {
		t.Fatalf("issues %+v %v", issues, err)
	}
}

func TestCreateCommentPostsIssueAndBody(t *testing.T) {
	var got map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Errorf("body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"commentCreate":{"success":true,"comment":{"id":"cmt_1"}}}}`))
	}))
	t.Cleanup(ts.Close)
	c := New()
	c.BaseURL = ts.URL
	c.HTTP = ts.Client()
	id, err := c.CreateComment(context.Background(), "lin_api_e2e", "iss_1", "From Ada (ada@example.com) via Bugdocket\n\nLooked at the stack")
	if err != nil {
		t.Fatal(err)
	}
	if id != "cmt_1" {
		t.Fatalf("id %q", id)
	}
	vars := got["variables"].(map[string]any)["input"].(map[string]any)
	if vars["issueId"] != "iss_1" || !strings.Contains(vars["body"].(string), "via Bugdocket") {
		t.Fatalf("input %#v", vars)
	}
}

func TestUpdateCommentPostsIDAndBody(t *testing.T) {
	var got map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Errorf("body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"commentUpdate":{"success":true,"comment":{"id":"cmt_1"}}}}`))
	}))
	t.Cleanup(ts.Close)
	c := New()
	c.BaseURL = ts.URL
	c.HTTP = ts.Client()
	if err := c.UpdateComment(context.Background(), "lin_api_e2e", "cmt_1", "From Ada (ada@example.com) via Bugdocket\n\nLooked again"); err != nil {
		t.Fatal(err)
	}
	vars := got["variables"].(map[string]any)
	if vars["id"] != "cmt_1" {
		t.Fatalf("id %#v", vars["id"])
	}
	input := vars["input"].(map[string]any)
	if !strings.Contains(input["body"].(string), "Looked again") {
		t.Fatalf("input %#v", input)
	}
}
