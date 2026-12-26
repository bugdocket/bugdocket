package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"bugdocket/internal/linear"
	"bugdocket/internal/store"
)

func TestLinearPatchNeedsSync(t *testing.T) {
	muted := "muted"
	resolved := "resolved"
	open := "open"
	if linearPatchNeedsSync(store.IssuePatch{Status: &muted}) {
		t.Fatal("mute should not sync")
	}
	if !linearPatchNeedsSync(store.IssuePatch{Status: &resolved}) {
		t.Fatal("resolve should sync")
	}
	if !linearPatchNeedsSync(store.IssuePatch{Status: &open}) {
		t.Fatal("reopen should sync")
	}
	if !linearPatchNeedsSync(store.IssuePatch{HasAssignee: true}) {
		t.Fatal("assign should sync")
	}
	if linearPatchNeedsSync(store.IssuePatch{HasProject: true}) {
		t.Fatal("move should not sync")
	}
}

func TestLocalWinsUsesLaterTimestamp(t *testing.T) {
	synced := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	issue := store.LinearSyncIssue{
		UpdatedAt:      synced.Add(2 * time.Minute),
		LinearSyncedAt: &synced,
	}
	if !localWins(issue, synced.Add(time.Minute)) {
		t.Fatal("later local change should win")
	}
	if localWins(issue, synced.Add(3*time.Minute)) {
		t.Fatal("later Linear change should win")
	}
}

func TestLinearOwnerAndStatusSyncAPI(t *testing.T) {
	t.Setenv("SECRET_KEY", "test-secret-key-not-for-production-use")
	dbURL := migrateTestDatabase(t)
	ctx := context.Background()
	st, err := store.Connect(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)

	createdAdmin, password, err := st.EnsureAdmin(ctx)
	if err != nil || !createdAdmin {
		t.Fatalf("admin: created=%v err=%v", createdAdmin, err)
	}
	owner, _, err := st.Login(ctx, store.AdminEmail, password)
	if err != nil {
		t.Fatal(err)
	}
	_, owner, err = st.CompleteSetup(ctx, owner, store.SetupInput{
		Name: "Owner", Password: "password12", OrgName: t.Name(),
		TeamName: "Engineering", ProjectName: "App", ProjectKey: "APP",
	}, "https://bugs.example.com")
	if err != nil {
		t.Fatal(err)
	}
	keys, err := st.ListIngestKeys(ctx, owner.OrganisationID, "https://bugs.example.com", "")
	if err != nil || len(keys) != 1 {
		t.Fatalf("setup key: %+v %v", keys, err)
	}
	pub, sec, dsnID := dsnParts(t, keys[0].DSN)
	teams, err := st.ListTeams(ctx, owner.OrganisationID, false)
	if err != nil || len(teams) != 1 {
		t.Fatalf("teams: %+v %v", teams, err)
	}
	inv, err := st.CreateInvite(ctx, owner.OrganisationID, owner.ID, "jane@example.com", "member", []string{teams[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	jane, _, err := st.AcceptInvite(ctx, inv.Token, "jane-pass-1")
	if err != nil {
		t.Fatal(err)
	}

	fake := newFakeLinear()
	linearSrv := httptest.NewServer(fake)
	t.Cleanup(linearSrv.Close)
	linearCli := linear.New()
	linearCli.BaseURL = linearSrv.URL
	linearCli.HTTP = linearSrv.Client()
	srv := &Server{Store: st, PublicURL: "https://bugs.example.com", Frontend: "https://bugs.example.com", Linear: linearCli}
	h := srv.Handler()
	if code, body := postStore(h, dsnID, pub, sec); code != http.StatusOK {
		t.Fatalf("ingest: %d %s", code, body)
	}

	org, err := st.GetOrg(ctx, owner.OrganisationID)
	if err != nil {
		t.Fatal(err)
	}
	key, teamID, teamName := "lin_api_e2e", "eng", "Engineering"
	if _, err := st.UpdateOrg(ctx, org.ID, org.Name, org.DefaultProjectID, &key, &teamID, &teamName, org.SlackBotToken, org.SlackChannelID, false, false, false, false, false, nil); err != nil {
		t.Fatal(err)
	}
	projects, err := st.ListProjects(ctx, owner, false)
	if err != nil || len(projects) != 1 {
		t.Fatalf("projects: %+v %v", projects, err)
	}
	p := projects[0]
	if _, err := st.UpdateProject(ctx, owner.OrganisationID, p.ID, p.Name, p.TeamID, "", nil, nil, nil, nil, nil, nil, "checkout", "Checkout", nil); err != nil {
		t.Fatal(err)
	}

	cookies := loginCookies(t, h, store.AdminEmail, "password12")
	if code, body := commentJSON(h, cookies, http.MethodPatch, "/api/issues/APP-1", `{"assignee_id":"`+jane.ID+`"}`); code != http.StatusOK {
		t.Fatalf("assign: %d %s", code, body)
	}
	if code, body := commentJSON(h, cookies, http.MethodPost, "/api/issues/APP-1/linear", `{"title":"APP-1 boom","description":"filed","linear_project_id":"checkout"}`); code != http.StatusOK {
		t.Fatalf("file: %d %s", code, body)
	}
	created := fake.issue("issue-1")
	if created.AssigneeID != "user-jane" {
		t.Fatalf("create assignee %s", created.AssigneeID)
	}
	if created.CreateStateID != "" {
		t.Fatalf("open create sent state %s", created.CreateStateID)
	}

	if code, body := commentJSON(h, cookies, http.MethodPatch, "/api/issues/APP-1", `{"status":"resolved"}`); code != http.StatusOK {
		t.Fatalf("resolve: %d %s", code, body)
	}
	if got := fake.issue("issue-1"); got.StateType != "completed" {
		t.Fatalf("linear after resolve %+v", got)
	}

	fake.setFailUpdates(true)
	if code, body := commentJSON(h, cookies, http.MethodPatch, "/api/issues/APP-1", `{"status":"open"}`); code != http.StatusOK {
		t.Fatalf("reopen with Linear down: %d %s", code, body)
	}
	issue, err := st.GetIssue(ctx, owner, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	if issue.Status != "open" {
		t.Fatalf("Linear failure rolled back Bugdocket: %s", issue.Status)
	}
	fake.setFailUpdates(false)
	srv.pushLinearIssue(ctx, owner.OrganisationID, "APP-1")
	if got := fake.issue("issue-1"); got.StateType != "unstarted" {
		t.Fatalf("retry reopen %+v", got)
	}

	updatesBeforeMute := fake.updateCount()
	if code, body := commentJSON(h, cookies, http.MethodPatch, "/api/issues/APP-1", `{"status":"muted"}`); code != http.StatusOK {
		t.Fatalf("mute: %d %s", code, body)
	}
	if fake.updateCount() != updatesBeforeMute {
		t.Fatal("mute wrote to Linear")
	}
	if code, body := commentJSON(h, cookies, http.MethodPatch, "/api/issues/APP-1", `{"status":"open"}`); code != http.StatusOK {
		t.Fatalf("unmute: %d %s", code, body)
	}

	fake.setIssue("issue-1", "user-jane", "completed")
	listed, err := st.GetIssue(ctx, owner, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	if listed.Status != "open" {
		t.Fatalf("list/store read pulled Linear: %s", listed.Status)
	}
	if code, body := commentJSON(h, cookies, http.MethodGet, "/api/issues/APP-1", ""); code != http.StatusOK {
		t.Fatalf("load issue: %d %s", code, body)
	} else if !strings.Contains(body, `"status":"resolved"`) {
		t.Fatalf("inbound done %s", body)
	}
	issue, err = st.GetIssue(ctx, owner, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	if issue.Status != "resolved" {
		t.Fatalf("inbound done %s", issue.Status)
	}
	if issue.AssigneeID == nil || *issue.AssigneeID != jane.ID {
		t.Fatalf("inbound kept assignee %+v", issue.AssigneeID)
	}

	updatesAfterInbound := fake.updateCount()
	if code, body := commentJSON(h, cookies, http.MethodGet, "/api/issues/APP-1", ""); code != http.StatusOK {
		t.Fatalf("reload issue: %d %s", code, body)
	}
	if fake.updateCount() != updatesAfterInbound {
		t.Fatal("load echoed a Linear write")
	}

	fake.setIssue("issue-1", "", "unstarted")
	if code, body := commentJSON(h, cookies, http.MethodGet, "/api/issues/APP-1", ""); code != http.StatusOK {
		t.Fatalf("reload reopen: %d %s", code, body)
	}
	issue, err = st.GetIssue(ctx, owner, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	if issue.Status != "open" || issue.AssigneeID != nil {
		t.Fatalf("inbound reopen/unassign %+v", issue)
	}

	if code, body := postStore(h, dsnID, pub, sec); code != http.StatusOK {
		t.Fatalf("regress ingest: %d %s", code, body)
	}
	if code, body := commentJSON(h, cookies, http.MethodPatch, "/api/issues/APP-1", `{"status":"resolved"}`); code != http.StatusOK {
		t.Fatalf("resolve again: %d %s", code, body)
	}
	if got := fake.issue("issue-1"); got.StateType != "completed" {
		t.Fatalf("linear completed %+v", got)
	}
	if code, body := postStore(h, dsnID, pub, sec); code != http.StatusOK {
		t.Fatalf("regression: %d %s", code, body)
	}
	issue, err = st.GetIssue(ctx, owner, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	if issue.Status != "open" {
		t.Fatalf("regression status %s", issue.Status)
	}
	if got := fake.issue("issue-1"); linear.LinearDone(got.StateType) {
		t.Fatalf("regression left Linear done %+v", got)
	}
}

func TestLinearPollIntervalSetting(t *testing.T) {
	t.Setenv("SECRET_KEY", "test-secret-key-not-for-production-use")
	dbURL := migrateTestDatabase(t)
	ctx := context.Background()
	st, err := store.Connect(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)

	createdAdmin, password, err := st.EnsureAdmin(ctx)
	if err != nil || !createdAdmin {
		t.Fatalf("admin: created=%v err=%v", createdAdmin, err)
	}
	owner, _, err := st.Login(ctx, store.AdminEmail, password)
	if err != nil {
		t.Fatal(err)
	}
	_, owner, err = st.CompleteSetup(ctx, owner, store.SetupInput{
		Name: "Owner", Password: "password12", OrgName: t.Name(),
		TeamName: "Engineering", ProjectName: "App", ProjectKey: "APP",
	}, "https://bugs.example.com")
	if err != nil {
		t.Fatal(err)
	}

	org, err := st.GetOrg(ctx, owner.OrganisationID)
	if err != nil {
		t.Fatal(err)
	}
	if org.LinearPollIntervalSeconds != 30 {
		t.Fatalf("default interval %d", org.LinearPollIntervalSeconds)
	}

	srv := &Server{Store: st, PublicURL: "https://bugs.example.com", Frontend: "https://bugs.example.com"}
	h := srv.Handler()
	cookies := loginCookies(t, h, store.AdminEmail, "password12")

	if code, body := commentJSON(h, cookies, http.MethodGet, "/api/bootstrap", ""); code != http.StatusOK {
		t.Fatalf("bootstrap: %d %s", code, body)
	} else if !strings.Contains(body, `"linear_poll_interval_ms":30000`) {
		t.Fatalf("bootstrap default %s", body)
	}

	if code, body := commentJSON(h, cookies, http.MethodPatch, "/api/org", `{"name":"`+org.Name+`","linear_poll_interval_seconds":15}`); code != http.StatusOK {
		t.Fatalf("save interval: %d %s", code, body)
	} else if !strings.Contains(body, `"linear_poll_interval_seconds":15`) {
		t.Fatalf("saved interval %s", body)
	}
	if code, body := commentJSON(h, cookies, http.MethodGet, "/api/bootstrap", ""); code != http.StatusOK {
		t.Fatalf("bootstrap after save: %d %s", code, body)
	} else if !strings.Contains(body, `"linear_poll_interval_ms":15000`) {
		t.Fatalf("bootstrap saved %s", body)
	}
	if code, body := commentJSON(h, cookies, http.MethodPatch, "/api/org", `{"name":"`+org.Name+`","linear_poll_interval_seconds":0}`); code != http.StatusBadRequest {
		t.Fatalf("zero interval: %d %s", code, body)
	}
}

type fakeLinearIssue struct {
	ID            string
	AssigneeID    string
	CreateStateID string
	StateID       string
	StateType     string
	UpdatedAt     time.Time
}

type fakeLinear struct {
	mu          sync.Mutex
	seq         int
	issues      map[string]*fakeLinearIssue
	updates     int
	failUpdates bool
}

func newFakeLinear() *fakeLinear {
	return &fakeLinear{issues: map[string]*fakeLinearIssue{}}
}

func (f *fakeLinear) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	query, _ := body["query"].(string)
	vars, _ := body["variables"].(map[string]any)
	w.Header().Set("Content-Type", "application/json")
	switch {
	case strings.Contains(query, "viewer"):
		_, _ = w.Write([]byte(`{"data":{"viewer":{"id":"viewer-1"}}}`))
	case strings.Contains(query, "users"):
		_, _ = w.Write([]byte(`{"data":{"users":{"nodes":[{"id":"user-jane","name":"Jane","email":"jane@example.com"},{"id":"user-owner","name":"Owner","email":"admin@bugdocket"}],"pageInfo":{"hasNextPage":false}}}}`))
	case strings.Contains(query, "issueUpdate"):
		f.handleUpdate(w, vars)
	case strings.Contains(query, "issueCreate"):
		f.handleCreate(w, vars)
	case strings.Contains(query, "issues("):
		f.handleIssues(w, vars)
	case strings.Contains(query, "states"):
		_, _ = w.Write([]byte(`{"data":{"team":{"id":"eng","states":{"nodes":[{"id":"todo","name":"Todo","type":"unstarted"},{"id":"doing","name":"Doing","type":"started"},{"id":"done","name":"Done","type":"completed"},{"id":"canceled","name":"Canceled","type":"canceled"},{"id":"backlog","name":"Backlog","type":"backlog"}]}}}}`))
	case strings.Contains(query, "projects"):
		_, _ = w.Write([]byte(`{"data":{"team":{"id":"eng","name":"Engineering","projects":{"nodes":[{"id":"checkout","name":"Checkout"}],"pageInfo":{"hasNextPage":false}}}}}`))
	default:
		_, _ = w.Write([]byte(`{"errors":[{"message":"unsupported query"}]}`))
	}
}

func (f *fakeLinear) handleCreate(w http.ResponseWriter, vars map[string]any) {
	input, _ := vars["input"].(map[string]any)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seq++
	id := "issue-" + itoa(f.seq)
	stateID, _ := input["stateId"].(string)
	assignee, _ := input["assigneeId"].(string)
	issue := &fakeLinearIssue{
		ID: id, AssigneeID: assignee, CreateStateID: stateID, StateID: stateID, StateType: stateType(stateID), UpdatedAt: time.Now().UTC(),
	}
	if issue.StateType == "" {
		issue.StateID = "todo"
		issue.StateType = "unstarted"
	}
	f.issues[id] = issue
	_ = json.NewEncoder(w).Encode(map[string]any{
		"data": map[string]any{
			"issueCreate": map[string]any{
				"success": true,
				"issue": map[string]any{
					"id": id, "identifier": "ENG-1", "url": "https://linear.app/e2e/issue/ENG-1/title",
					"updatedAt": issue.UpdatedAt.Format(time.RFC3339Nano),
				},
			},
		},
	})
}

func (f *fakeLinear) handleUpdate(w http.ResponseWriter, vars map[string]any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failUpdates {
		_, _ = w.Write([]byte(`{"errors":[{"message":"Linear is down"}]}`))
		return
	}
	id, _ := vars["id"].(string)
	input, _ := vars["input"].(map[string]any)
	issue := f.issues[id]
	if issue == nil {
		_, _ = w.Write([]byte(`{"errors":[{"message":"missing issue"}]}`))
		return
	}
	f.updates++
	if _, ok := input["assigneeId"]; ok {
		if input["assigneeId"] == nil {
			issue.AssigneeID = ""
		} else if s, ok := input["assigneeId"].(string); ok {
			issue.AssigneeID = s
		}
	}
	if s, ok := input["stateId"].(string); ok && s != "" {
		issue.StateID = s
		issue.StateType = stateType(s)
	}
	issue.UpdatedAt = time.Now().UTC()
	_ = json.NewEncoder(w).Encode(map[string]any{
		"data": map[string]any{
			"issueUpdate": map[string]any{
				"success": true,
				"issue":   snapshotJSON(issue),
			},
		},
	})
}

func (f *fakeLinear) handleIssues(w http.ResponseWriter, vars map[string]any) {
	filter, _ := vars["filter"].(map[string]any)
	idFilter, _ := filter["id"].(map[string]any)
	rawIDs, _ := idFilter["in"].([]any)
	want := map[string]bool{}
	for _, id := range rawIDs {
		if s, ok := id.(string); ok {
			want[s] = true
		}
	}
	var since time.Time
	if updated, ok := filter["updatedAt"].(map[string]any); ok {
		if gt, ok := updated["gt"].(string); ok {
			since, _ = time.Parse(time.RFC3339Nano, gt)
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	nodes := []map[string]any{}
	for _, issue := range f.issues {
		if len(want) > 0 && !want[issue.ID] {
			continue
		}
		if !since.IsZero() && !issue.UpdatedAt.After(since) {
			continue
		}
		nodes = append(nodes, snapshotJSON(issue))
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"data": map[string]any{
			"issues": map[string]any{
				"nodes":    nodes,
				"pageInfo": map[string]any{"hasNextPage": false},
			},
		},
	})
}

func (f *fakeLinear) issue(id string) fakeLinearIssue {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.issues[id] == nil {
		return fakeLinearIssue{}
	}
	return *f.issues[id]
}

func (f *fakeLinear) setIssue(id, assignee, stateType string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	issue := f.issues[id]
	if issue == nil {
		return
	}
	issue.AssigneeID = assignee
	issue.StateType = stateType
	issue.StateID = stateIDForType(stateType)
	issue.UpdatedAt = time.Now().UTC()
}

func (f *fakeLinear) setFailUpdates(v bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failUpdates = v
}

func (f *fakeLinear) updateCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.updates
}

func snapshotJSON(issue *fakeLinearIssue) map[string]any {
	out := map[string]any{
		"id":        issue.ID,
		"updatedAt": issue.UpdatedAt.Format(time.RFC3339Nano),
		"state":     map[string]any{"id": issue.StateID, "type": issue.StateType},
	}
	if issue.AssigneeID != "" {
		email := "jane@example.com"
		if issue.AssigneeID == "user-owner" {
			email = "admin@bugdocket"
		}
		out["assignee"] = map[string]any{"id": issue.AssigneeID, "name": "User", "email": email}
	} else {
		out["assignee"] = nil
	}
	return out
}

func stateType(id string) string {
	switch id {
	case "todo":
		return "unstarted"
	case "doing":
		return "started"
	case "done":
		return "completed"
	case "canceled":
		return "canceled"
	case "backlog":
		return "backlog"
	default:
		return ""
	}
}

func stateIDForType(typ string) string {
	switch typ {
	case "unstarted":
		return "todo"
	case "started":
		return "doing"
	case "completed":
		return "done"
	case "canceled":
		return "canceled"
	case "backlog":
		return "backlog"
	default:
		return ""
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
