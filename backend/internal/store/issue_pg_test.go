package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"bugdocket/internal/slack"
)

func TestListIssuesFilters(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	in.ingest(eventJSON(t, map[string]any{
		"environment": "staging",
		"exception":   exceptionValues("TimeoutError", "slow"),
	}))
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "resolve", nil); err != nil {
		t.Fatal(err)
	}

	openProd := in.list("open", "", nil, nil)
	if len(openProd) != 0 {
		t.Fatalf("default list should hide staging and resolved, got %d", len(openProd))
	}
	openAllEnv := in.list("open", "all", nil, nil)
	if len(openAllEnv) != 1 || openAllEnv[0].PublicID != "APP-2" {
		t.Fatalf("open all-env: %+v", openAllEnv)
	}
	staging := in.list("open", "staging", nil, nil)
	if len(staging) != 1 || staging[0].PublicID != "APP-2" {
		t.Fatalf("staging: %+v", staging)
	}
	resolved := in.list("resolved", "", nil, nil)
	if len(resolved) != 1 || resolved[0].PublicID != "APP-1" {
		t.Fatalf("resolved: %+v", resolved)
	}
	all := in.list("all", "all", nil, nil)
	if len(all) != 2 {
		t.Fatalf("all: %d", len(all))
	}

	byProject := in.list("all", "all", []string{"APP"}, nil)
	if len(byProject) != 2 {
		t.Fatalf("project APP: %d", len(byProject))
	}
	none := in.list("all", "all", []string{"PAY"}, nil)
	if len(none) != 0 {
		t.Fatalf("missing project: %d", len(none))
	}
	unassignedProj := in.list("all", "all", []string{"unassigned"}, nil)
	if len(unassignedProj) != 0 {
		t.Fatalf("unassigned project: %d", len(unassignedProj))
	}

	unassignedPeople := in.list("all", "all", nil, []string{"unassigned"})
	if len(unassignedPeople) != 2 {
		t.Fatalf("unassigned people: %d", len(unassignedPeople))
	}

	openAndResolved, err := in.store.ListIssues(in.ctx, in.user, IssueListQuery{
		Statuses: []string{"open", "resolved"}, Envs: []string{"all"}, Page: 1, PageSize: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(openAndResolved.Items) != 2 {
		t.Fatalf("open+resolved all-env: %d", len(openAndResolved.Items))
	}
	prodAndStaging, err := in.store.ListIssues(in.ctx, in.user, IssueListQuery{
		Statuses: []string{"all"}, Envs: []string{"production", "staging"}, Page: 1, PageSize: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(prodAndStaging.Items) != 2 {
		t.Fatalf("production+staging: %d", len(prodAndStaging.Items))
	}
}

func TestListIssuesPagination(t *testing.T) {
	in := setupInstall(t)
	for i := 0; i < 30; i++ {
		in.ingest(eventJSON(t, map[string]any{
			"exception": exceptionValues(fmt.Sprintf("Err%d", i), "fail"),
		}))
	}

	first, err := in.store.ListIssues(in.ctx, in.user, IssueListQuery{Statuses: []string{"open"}, Envs: []string{""}})
	if err != nil {
		t.Fatal(err)
	}
	if first.Total != 30 || first.Page != 1 || first.PageSize != 25 || len(first.Items) != 25 {
		t.Fatalf("page 1 default: total=%d page=%d size=%d n=%d", first.Total, first.Page, first.PageSize, len(first.Items))
	}

	second, err := in.store.ListIssues(in.ctx, in.user, IssueListQuery{
		Statuses: []string{"open"}, Envs: []string{""}, Page: 2, PageSize: 25,
	})
	if err != nil {
		t.Fatal(err)
	}
	if second.Total != 30 || second.Page != 2 || len(second.Items) != 5 {
		t.Fatalf("page 2: total=%d page=%d n=%d", second.Total, second.Page, len(second.Items))
	}
	if second.Items[0].PublicID == first.Items[0].PublicID {
		t.Fatalf("page 2 repeated %s", second.Items[0].PublicID)
	}

	clamped, err := in.store.ListIssues(in.ctx, in.user, IssueListQuery{
		Statuses: []string{"open"}, Envs: []string{""}, Page: 99, PageSize: 25,
	})
	if err != nil {
		t.Fatal(err)
	}
	if clamped.Page != 2 || len(clamped.Items) != 5 {
		t.Fatalf("past last page: page=%d n=%d", clamped.Page, len(clamped.Items))
	}
}

func TestListIssuesSearch(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	in.ingest(eventJSON(t, map[string]any{
		"exception": exceptionValues("TimeoutError", "slow"),
	}))
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "resolve", nil); err != nil {
		t.Fatal(err)
	}

	byID := in.listQuery(IssueListQuery{Statuses: []string{"all"}, Envs: []string{"all"}, Q: "APP-2"})
	if len(byID.Items) != 1 || byID.Items[0].PublicID != "APP-2" {
		t.Fatalf("public_id: %+v", idsOf(byID.Items))
	}
	byTitle := in.listQuery(IssueListQuery{Statuses: []string{"all"}, Envs: []string{"all"}, Q: "timeout"})
	if len(byTitle.Items) != 1 || byTitle.Items[0].PublicID != "APP-2" {
		t.Fatalf("title: %+v", idsOf(byTitle.Items))
	}
	either := in.listQuery(IssueListQuery{Statuses: []string{"all"}, Envs: []string{"all"}, Q: "APP"})
	if len(either.Items) != 2 {
		t.Fatalf("or across id and title: %+v", idsOf(either.Items))
	}
	openOnly := in.listQuery(IssueListQuery{Statuses: []string{"open"}, Envs: []string{"all"}, Q: "APP-1"})
	if len(openOnly.Items) != 0 {
		t.Fatalf("search AND status: %+v", idsOf(openOnly.Items))
	}
	empty := in.listQuery(IssueListQuery{Statuses: []string{"all"}, Envs: []string{"all"}, Q: "   "})
	if len(empty.Items) != 2 {
		t.Fatalf("blank q: %d", len(empty.Items))
	}
	literal := in.listQuery(IssueListQuery{Statuses: []string{"all"}, Envs: []string{"all"}, Q: "%"})
	if len(literal.Items) != 0 {
		t.Fatalf("percent should be literal, got %+v", idsOf(literal.Items))
	}
	if _, err := in.store.ListIssues(in.ctx, in.user, IssueListQuery{Q: strings.Repeat("a", 201)}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("long q: %v", err)
	}
}

func TestListIssuesSort(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("AlphaError", "a")}))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("BusyError", "b")}))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("BusyError", "b")}))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("ZedError", "z")}))
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "resolve", nil); err != nil {
		t.Fatal(err)
	}
	until := time.Now().UTC().Add(time.Hour)
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-3", "mute", &until); err != nil {
		t.Fatal(err)
	}

	def := in.listQuery(IssueListQuery{Statuses: []string{"all"}, Envs: []string{"all"}})
	if def.Items[0].PublicID != "APP-3" {
		t.Fatalf("default last_seen desc: %+v", idsOf(def.Items))
	}

	byCount := in.listQuery(IssueListQuery{Statuses: []string{"all"}, Envs: []string{"all"}, Sort: "count", Order: "desc"})
	if byCount.Items[0].PublicID != "APP-2" || byCount.Items[0].Count < 2 {
		t.Fatalf("count desc: %+v", countsOf(byCount.Items))
	}

	byTitle := in.listQuery(IssueListQuery{Statuses: []string{"all"}, Envs: []string{"all"}, Sort: "title", Order: "asc"})
	if byTitle.Items[0].Title > byTitle.Items[1].Title || byTitle.Items[1].Title > byTitle.Items[2].Title {
		t.Fatalf("title asc: %+v", titlesOf(byTitle.Items))
	}

	byStatus := in.listQuery(IssueListQuery{Statuses: []string{"all"}, Envs: []string{"all"}, Sort: "status", Order: "asc"})
	if byStatus.Items[0].Status != "open" || byStatus.Items[1].Status != "muted" || byStatus.Items[2].Status != "resolved" {
		t.Fatalf("status workflow: %+v", statusesOf(byStatus.Items))
	}

	for i := 4; i <= 12; i++ {
		in.ingest(eventJSON(t, map[string]any{
			"exception": exceptionValues(fmt.Sprintf("Err%d", i), "n"),
		}))
	}
	byID := in.listQuery(IssueListQuery{Statuses: []string{"all"}, Envs: []string{"all"}, Sort: "id", Order: "asc", Page: 1, PageSize: 100})
	if byID.Items[0].PublicID != "APP-1" || byID.Items[1].PublicID != "APP-2" || byID.Items[9].PublicID != "APP-10" {
		t.Fatalf("natural id: %+v", idsOf(byID.Items))
	}

	ada := in.invite("ada-"+testEmail(t), "member", []string{in.team("Engineering").ID})
	zed := in.invite("zed-"+testEmail(t), "member", []string{in.team("Engineering").ID})
	if _, err := in.store.pool.Exec(in.ctx, `UPDATE users SET name = $1 WHERE id = $2`, "Ada", ada.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.pool.Exec(in.ctx, `UPDATE users SET name = $1 WHERE id = $2`, "Zed", zed.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := in.store.AssignIssue(in.ctx, in.user, "APP-1", &zed.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := in.store.AssignIssue(in.ctx, in.user, "APP-2", &ada.ID); err != nil {
		t.Fatal(err)
	}
	byAssignee := in.listQuery(IssueListQuery{Statuses: []string{"all"}, Envs: []string{"all"}, Sort: "assignee", Order: "asc", Page: 1, PageSize: 100})
	if byAssignee.Items[0].PublicID != "APP-2" || byAssignee.Items[1].PublicID != "APP-1" {
		t.Fatalf("assignee names first: %+v", idsOf(byAssignee.Items))
	}
	last := byAssignee.Items[len(byAssignee.Items)-1]
	if last.AssigneeID != nil {
		t.Fatalf("unassigned should be last, got %s", last.PublicID)
	}

	if _, err := in.store.ListIssues(in.ctx, in.user, IssueListQuery{Sort: "nope"}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("bad sort: %v", err)
	}
	if _, err := in.store.ListIssues(in.ctx, in.user, IssueListQuery{Order: "up"}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("bad order: %v", err)
	}
}

func idsOf(items []Issue) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.PublicID
	}
	return out
}

func titlesOf(items []Issue) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Title
	}
	return out
}

func statusesOf(items []Issue) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Status
	}
	return out
}

func countsOf(items []Issue) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = fmt.Sprintf("%s:%d", it.PublicID, it.Count)
	}
	return out
}

func TestListIssuesAssigneeAndMemberVisibility(t *testing.T) {
	in := setupInstall(t)
	support, err := in.store.CreateTeam(in.ctx, in.user.OrganisationID, in.user.ID, "Support")
	if err != nil {
		t.Fatal(err)
	}
	pay, err := in.store.CreateProject(in.ctx, in.user.OrganisationID, support.ID, "Payments", "PAY")
	if err != nil {
		t.Fatal(err)
	}
	member := in.invite(testEmail(t)+".m", "member", []string{support.ID})
	in.ingest(eventJSON(t, nil))

	ownerSees := in.list("open", "", nil, nil)
	if len(ownerSees) != 1 {
		t.Fatalf("owner: %d", len(ownerSees))
	}
	memberList, err := in.store.ListIssues(in.ctx, member, IssueListQuery{
		Statuses: []string{"open"}, Envs: []string{""}, Page: 1, PageSize: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(memberList.Items) != 0 {
		t.Fatalf("member should not see Engineering issue, got %d", len(memberList.Items))
	}

	eng := in.invite("eng-"+testEmail(t), "member", []string{in.team("Engineering").ID})
	got, _, err := in.store.AssignIssue(in.ctx, in.user, "APP-1", &eng.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.AssigneeID == nil || *got.AssigneeID != eng.ID {
		t.Fatalf("assignee %#v", got.AssigneeID)
	}
	mine := in.list("open", "", nil, []string{eng.ID})
	if len(mine) != 1 {
		t.Fatalf("assignee filter: %d", len(mine))
	}
	stillUnassigned := in.list("open", "", nil, []string{"unassigned"})
	if len(stillUnassigned) != 0 {
		t.Fatalf("unassigned after assign: %d", len(stillUnassigned))
	}

	moved, err := in.store.MoveIssue(in.ctx, in.user, "APP-1", &pay.ID)
	if err != nil {
		t.Fatal(err)
	}
	if moved.PublicID != "PAY-1" {
		t.Fatalf("moved id %s", moved.PublicID)
	}
	memberList, err = in.store.ListIssues(in.ctx, member, IssueListQuery{
		Statuses: []string{"open"}, Envs: []string{""}, Page: 1, PageSize: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(memberList.Items) != 1 || memberList.Items[0].PublicID != "PAY-1" {
		t.Fatalf("member after move: %+v", memberList.Items)
	}
}

func TestSetIssueStatusAndExpireMutes(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))

	got, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "resolve", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "resolved" {
		t.Fatalf("resolve: %s", got.Status)
	}
	got, _, err = in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "resolve", nil)
	if err != nil || got.Status != "resolved" {
		t.Fatalf("resolve noop: %v %s", err, got.Status)
	}
	got, _, err = in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "unresolve", nil)
	if err != nil || got.Status != "open" {
		t.Fatalf("unresolve: %v %s", err, got.Status)
	}

	until := time.Now().UTC().Add(2 * time.Hour)
	got, _, err = in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "mute", &until)
	if err != nil || got.Status != "muted" || got.MutedUntil == nil {
		t.Fatalf("mute: %v %+v", err, got)
	}
	got, _, err = in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "unmute", nil)
	if err != nil || got.Status != "open" {
		t.Fatalf("unmute: %v %s", err, got.Status)
	}
	got, _, err = in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "mute", nil)
	if err != nil || got.Status != "muted" || got.MutedUntil != nil {
		t.Fatalf("mute forever: %v muted_until=%v", err, got.MutedUntil)
	}

	kinds := historyKinds(in.detail("APP-1"))
	if kinds[0] != "muted" {
		t.Fatalf("history %v", kinds)
	}
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "nope", nil); err == nil {
		t.Fatal("unknown action")
	}

	until = time.Now().UTC().Add(time.Hour)
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "unmute", nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "mute", &until); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.pool.Exec(in.ctx, `UPDATE issues SET muted_until = $1 WHERE public_id = $2`,
		time.Now().UTC().Add(-time.Minute), "APP-1"); err != nil {
		t.Fatal(err)
	}
	open := in.list("open", "", nil, nil)
	if len(open) != 1 || open[0].Status != "open" {
		t.Fatalf("expire via list: %+v", open)
	}
	muted := in.list("muted", "", nil, nil)
	if len(muted) != 0 {
		t.Fatalf("muted after expire: %d", len(muted))
	}
	d := in.detail("APP-1")
	if !expiredUnmute(d.History[0]) {
		t.Fatalf("expire history %+v", d.History[0])
	}
}

func TestAssignAndMoveIssue(t *testing.T) {
	in := setupInstall(t)
	pay, err := in.store.CreateProject(in.ctx, in.user.OrganisationID, in.team("Engineering").ID, "Payments", "PAY")
	if err != nil {
		t.Fatal(err)
	}
	_, err = in.store.CreateRoutingRule(in.ctx, in.user.OrganisationID, "staging to pay", pay.ID, true,
		json.RawMessage(`{"all":[{"field":"environment","op":"eq","value":"staging"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	eng := in.invite("asg-"+testEmail(t), "member", []string{in.team("Engineering").ID})
	in.ingest(eventJSON(t, nil))
	in.ingest(eventJSON(t, map[string]any{
		"environment": "staging",
		"exception":   exceptionValues("OSError", "disk"),
	}))

	got, _, err := in.store.AssignIssue(in.ctx, in.user, "APP-1", &eng.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.AssigneeID == nil || *got.AssigneeID != eng.ID {
		t.Fatalf("assignee %#v", got.AssigneeID)
	}
	again, _, err := in.store.AssignIssue(in.ctx, in.user, "APP-1", &eng.ID)
	if err != nil || again.AssigneeID == nil || *again.AssigneeID != eng.ID {
		t.Fatalf("assign noop: %v %#v", err, again.AssigneeID)
	}
	cleared, _, err := in.store.AssignIssue(in.ctx, in.user, "APP-1", nil)
	if err != nil || cleared.AssigneeID != nil {
		t.Fatalf("unassign: %v %#v", err, cleared.AssigneeID)
	}
	unassign := in.detail("APP-1").History[0]
	if unassign.Kind != "unassigned" {
		t.Fatalf("unassign history %s", unassign.Kind)
	}
	var who struct {
		AssigneeID    string `json:"assignee_id"`
		AssigneeName  string `json:"assignee_name"`
		AssigneeEmail string `json:"assignee_email"`
	}
	if err := json.Unmarshal(unassign.Detail, &who); err != nil {
		t.Fatal(err)
	}
	if who.AssigneeID != eng.ID || who.AssigneeEmail != eng.Email {
		t.Fatalf("unassign detail %+v", who)
	}
	bogus := "999999"
	if _, _, err := in.store.AssignIssue(in.ctx, in.user, "APP-1", &bogus); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("bad assignee: %v", err)
	}

	moved, err := in.store.MoveIssue(in.ctx, in.user, "APP-1", &pay.ID)
	if err != nil {
		t.Fatal(err)
	}
	if moved.PublicID != "PAY-2" {
		t.Fatalf("move onto PAY with existing PAY-1: got %s", moved.PublicID)
	}
	d := in.detail("PAY-2")
	if d.History[0].Kind != "moved" {
		t.Fatalf("move history %v", historyKinds(d))
	}

	in.ingest(eventJSON(t, nil))
	if _, err := in.store.MoveIssue(in.ctx, in.user, "APP-2", &pay.ID); !errors.Is(err, ErrConflict) {
		t.Fatalf("clash: %v", err)
	}

	unassigned, err := in.store.MoveIssue(in.ctx, in.user, "PAY-2", nil)
	if err != nil {
		t.Fatal(err)
	}
	if unassigned.PublicID != "U-1" || unassigned.ProjectID != nil {
		t.Fatalf("unassigned move %+v", unassigned)
	}
}

func TestBulkIssueAction(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	in.ingest(eventJSON(t, map[string]any{
		"exception": exceptionValues("TimeoutError", "slow"),
	}))
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "resolve", nil); err != nil {
		t.Fatal(err)
	}

	got, _, err := in.store.BulkIssueAction(in.ctx, in.user, []string{"APP-1", "APP-2", "APP-1"}, "resolve", nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Updated != 1 || len(got.Skipped) != 1 || got.Skipped[0] != "APP-1" || len(got.Errors) != 0 {
		t.Fatalf("resolve mixed: %+v", got)
	}
	if in.issue("APP-2").Status != "resolved" {
		t.Fatalf("APP-2 status %s", in.issue("APP-2").Status)
	}

	missing, _, err := in.store.BulkIssueAction(in.ctx, in.user, []string{"APP-9"}, "resolve", nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if missing.Updated != 0 || len(missing.Errors) != 1 || missing.Errors[0].ID != "APP-9" || missing.Errors[0].Error != "not found" {
		t.Fatalf("missing: %+v", missing)
	}

	if _, _, err := in.store.BulkIssueAction(in.ctx, in.user, nil, "resolve", nil, nil, nil); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("empty ids: %v", err)
	}
	tooMany := make([]string, 101)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("APP-%d", i+1)
	}
	if _, _, err := in.store.BulkIssueAction(in.ctx, in.user, tooMany, "resolve", nil, nil, nil); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("too many: %v", err)
	}
}

func TestPatchIssue(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	resolved := "resolved"
	got, _, err := in.store.PatchIssue(in.ctx, in.user, "APP-1", IssuePatch{Status: &resolved})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "resolved" {
		t.Fatalf("status %s", got.Status)
	}
	open := "open"
	got, _, err = in.store.PatchIssue(in.ctx, in.user, "APP-1", IssuePatch{Status: &open})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "open" {
		t.Fatalf("unresolve %s", got.Status)
	}
	muted := "muted"
	got, _, err = in.store.PatchIssue(in.ctx, in.user, "APP-1", IssuePatch{Status: &muted})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "muted" {
		t.Fatalf("mute %s", got.Status)
	}
	bulk, _, err := in.store.PatchIssues(in.ctx, in.user, []string{"APP-1"}, IssuePatch{Status: &open})
	if err != nil {
		t.Fatal(err)
	}
	if bulk.Updated != 1 {
		t.Fatalf("unmute bulk: %+v", bulk)
	}
}

func TestSlackActionJobsRespectFlags(t *testing.T) {
	in := setupInstall(t)
	org, err := in.store.GetOrg(in.ctx, in.user.OrganisationID)
	if err != nil {
		t.Fatal(err)
	}
	token, ch := "xoxb-test", "#alerts"
	if _, err := in.store.UpdateOrg(in.ctx, org.ID, org.Name, org.DefaultProjectID, org.LinearAPIKey, nil, nil, &token, &ch, false, false, false, false, false, nil); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, nil))
	iss, job, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "resolve", nil)
	if err != nil {
		t.Fatal(err)
	}
	if job != nil {
		t.Fatalf("org flags off: %#v", job)
	}
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "unresolve", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.UpdateOrg(in.ctx, org.ID, org.Name, org.DefaultProjectID, org.LinearAPIKey, nil, nil, &token, &ch, true, true, true, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if err := in.store.SaveIssueSlackMessage(in.ctx, iss.ID, "C123", "123.456"); err != nil {
		t.Fatal(err)
	}
	_, job, err = in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "resolve", nil)
	if err != nil {
		t.Fatal(err)
	}
	if job == nil || job.Kind != slack.KindResolved || job.Channel != "C123" || job.ThreadTS != "123.456" {
		t.Fatalf("resolve job %#v", job)
	}
	_, job, err = in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "unresolve", nil)
	if err != nil {
		t.Fatal(err)
	}
	if job == nil || job.Kind != slack.KindUnresolved || job.ThreadTS != "123.456" {
		t.Fatalf("unresolve job %#v", job)
	}
	projects, err := in.store.ListProjects(in.ctx, in.user, false)
	if err != nil || len(projects) == 0 {
		t.Fatalf("projects: %v %d", err, len(projects))
	}
	p := projects[0]
	off := false
	if _, err := in.store.UpdateProject(in.ctx, in.user.OrganisationID, p.ID, p.Name, p.TeamID, "", p.SlackQuietEnvironments, &off, nil, nil, nil, nil, "", "", nil); err != nil {
		t.Fatal(err)
	}
	_, job, err = in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "resolve", nil)
	if err != nil {
		t.Fatal(err)
	}
	if job != nil {
		t.Fatalf("project override off: %#v", job)
	}
	eng := in.invite("slack-"+testEmail(t), "member", []string{in.team("Engineering").ID})
	_, job, err = in.store.AssignIssue(in.ctx, in.user, "APP-1", &eng.ID)
	if err != nil {
		t.Fatal(err)
	}
	if job == nil || job.Kind != slack.KindAssigned || job.Assignee == "" {
		t.Fatalf("assign inherits org on: %#v", job)
	}
	_, job, err = in.store.AssignIssue(in.ctx, in.user, "APP-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if job == nil || job.Kind != slack.KindUnassigned {
		t.Fatalf("unassign job %#v", job)
	}
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "unresolve", nil); err != nil {
		t.Fatal(err)
	}
	_, job, err = in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "mute", nil)
	if err != nil {
		t.Fatal(err)
	}
	if job == nil || job.Kind != slack.KindMuted || job.MuteUntil != nil {
		t.Fatalf("mute forever %#v", job)
	}
	_, job, err = in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "unmute", nil)
	if err != nil {
		t.Fatal(err)
	}
	if job == nil || job.Kind != slack.KindUnmuted {
		t.Fatalf("unmute job %#v", job)
	}
	until := time.Now().UTC().Add(time.Hour)
	_, job, err = in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "mute", &until)
	if err != nil {
		t.Fatal(err)
	}
	if job == nil || job.Kind != slack.KindMuted || job.MuteUntil == nil {
		t.Fatalf("mute until %#v", job)
	}
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "unmute", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.UpdateProject(in.ctx, in.user.OrganisationID, p.ID, p.Name, p.TeamID, "", p.SlackQuietEnvironments, &off, nil, &off, nil, nil, "", "", nil); err != nil {
		t.Fatal(err)
	}
	_, job, err = in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "mute", nil)
	if err != nil {
		t.Fatal(err)
	}
	if job != nil {
		t.Fatalf("project mute override off: %#v", job)
	}
}

func TestArchiveUnarchiveAndDeleteIssue(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))

	got, job, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "archive", nil)
	if err != nil {
		t.Fatal(err)
	}
	if job != nil {
		t.Fatalf("archive slack: %#v", job)
	}
	if got.Status != "archived" {
		t.Fatalf("archive: %s", got.Status)
	}
	kinds := historyKinds(in.detail("APP-1"))
	if kinds[0] != "archived" {
		t.Fatalf("history %v", kinds)
	}
	if open := in.list("open", "", nil, nil); len(open) != 0 {
		t.Fatalf("open after archive: %+v", open)
	}
	archived := in.list("archived", "", nil, nil)
	if len(archived) != 1 || archived[0].PublicID != "APP-1" {
		t.Fatalf("archived list: %+v", archived)
	}
	got, _, err = in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "archive", nil)
	if err != nil || got.Status != "archived" {
		t.Fatalf("archive noop: %v %s", err, got.Status)
	}

	got, job, err = in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "unarchive", nil)
	if err != nil {
		t.Fatal(err)
	}
	if job != nil {
		t.Fatalf("unarchive slack: %#v", job)
	}
	if got.Status != "open" {
		t.Fatalf("unarchive: %s", got.Status)
	}
	kinds = historyKinds(in.detail("APP-1"))
	if kinds[0] != "unarchived" {
		t.Fatalf("unarchive history %v", kinds)
	}

	archivedStatus := "archived"
	got, _, err = in.store.PatchIssue(in.ctx, in.user, "APP-1", IssuePatch{Status: &archivedStatus})
	if err != nil || got.Status != "archived" {
		t.Fatalf("patch archive: %v %s", err, got.Status)
	}

	if err := in.store.DeleteIssue(in.ctx, in.user, "APP-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.lookupIssue(in.ctx, in.user, "APP-1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("lookup after delete: %v", err)
	}
	var events int
	if err := in.store.pool.QueryRow(in.ctx, `SELECT count(*) FROM events`).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if events != 0 {
		t.Fatalf("events after delete: %d", events)
	}

	in.ingest(eventJSON(t, nil))
	next := in.issue("APP-2")
	if next.Status != "open" || next.Count != 1 {
		t.Fatalf("reingest %+v", next)
	}

	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("OtherError", "x")}))
	bulk, err := in.store.DeleteIssues(in.ctx, in.user, []string{"APP-2", "APP-3"})
	if err != nil {
		t.Fatal(err)
	}
	if bulk.Updated != 2 || len(bulk.Errors) != 0 {
		t.Fatalf("bulk delete: %+v", bulk)
	}
}
