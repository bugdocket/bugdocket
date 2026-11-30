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
