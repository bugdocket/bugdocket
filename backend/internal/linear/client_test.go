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
	id, err := c.CreateComment(context.Background(), "lin_api_e2e", "iss_1", "From Bugdocket · Ada\n\nLooked at the stack")
	if err != nil {
		t.Fatal(err)
	}
	if id != "cmt_1" {
		t.Fatalf("id %q", id)
	}
	vars := got["variables"].(map[string]any)["input"].(map[string]any)
	if vars["issueId"] != "iss_1" || !strings.Contains(vars["body"].(string), "From Bugdocket") {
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
	if err := c.UpdateComment(context.Background(), "lin_api_e2e", "cmt_1", "From Bugdocket · Ada\n\nLooked again"); err != nil {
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
