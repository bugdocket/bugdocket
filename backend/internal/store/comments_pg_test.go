package store

import (
	"errors"
	"strings"
	"testing"

	"bugdocket/internal/slack"
)

func TestIssueComments(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	author := in.invite("author-"+testEmail(t), "member", []string{in.team("Engineering").ID})
	other := in.invite("other-"+testEmail(t), "member", []string{in.team("Engineering").ID})

	if _, err := in.store.CreateIssueComment(in.ctx, author, "APP-1", "   "); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("empty: %v", err)
	}
	if _, err := in.store.CreateIssueComment(in.ctx, author, "APP-1", strings.Repeat("a", maxCommentBytes+1)); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("too long: %v", err)
	}

	created, err := in.store.CreateIssueComment(in.ctx, author, "APP-1", "  **retry** the worker  ")
	if err != nil {
		t.Fatal(err)
	}
	if created.Kind != "commented" || created.Body == nil || *created.Body != "**retry** the worker" {
		t.Fatalf("created %+v", created)
	}
	if !created.CanEdit || !created.CanDelete {
		t.Fatalf("author flags %+v", created)
	}

	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "resolve", nil); err != nil {
		t.Fatal(err)
	}

	history, err := in.store.GetIssueHistory(in.ctx, author, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(history) < 3 || history[0].Kind != "resolved" {
		t.Fatalf("merged history %+v", history)
	}
	var found bool
	for _, h := range history {
		if h.Kind == "commented" {
			found = true
			if h.Body == nil || *h.Body != "**retry** the worker" || !h.CanEdit {
				t.Fatalf("comment row %+v", h)
			}
		}
	}
	if !found {
		t.Fatal("comment missing from history")
	}

	asOther, err := in.store.GetIssueHistory(in.ctx, other, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range asOther {
		if h.Kind == "commented" && (h.CanEdit || h.CanDelete) {
			t.Fatalf("other member should not edit %+v", h)
		}
	}
	if _, err := in.store.UpdateIssueComment(in.ctx, other, "APP-1", created.ID, "nope"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("other edit: %v", err)
	}
	if err := in.store.DeleteIssueComment(in.ctx, other, "APP-1", created.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("other delete: %v", err)
	}

	edited, err := in.store.UpdateIssueComment(in.ctx, author, "APP-1", created.ID, "fixed in 1.4")
	if err != nil {
		t.Fatal(err)
	}
	if edited.Body == nil || *edited.Body != "fixed in 1.4" {
		t.Fatalf("edited %+v", edited)
	}
	if edited.UpdatedAt == nil || !edited.UpdatedAt.After(edited.CreatedAt) {
		t.Fatalf("updated_at %+v", edited)
	}

	ownerEdit, err := in.store.UpdateIssueComment(in.ctx, in.user, "APP-1", created.ID, "owner rewrite")
	if err != nil {
		t.Fatal(err)
	}
	if ownerEdit.Body == nil || *ownerEdit.Body != "owner rewrite" {
		t.Fatalf("owner edit %+v", ownerEdit)
	}

	if err := in.store.DeleteIssueComment(in.ctx, in.user, "APP-1", created.ID); err != nil {
		t.Fatal(err)
	}
	after, err := in.store.GetIssueHistory(in.ctx, in.user, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range after {
		if h.Kind == "commented" {
			t.Fatalf("comment still present %+v", h)
		}
	}

	own, err := in.store.CreateIssueComment(in.ctx, author, "APP-1", "author delete")
	if err != nil {
		t.Fatal(err)
	}
	if err := in.store.DeleteIssueComment(in.ctx, author, "APP-1", own.ID); err != nil {
		t.Fatal(err)
	}
}

func TestIssueCommentMissingAndWrongIssue(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	in.ingest(eventJSON(t, map[string]any{
		"exception": exceptionValues("KeyError", "missing"),
	}))
	created, err := in.store.CreateIssueComment(in.ctx, in.user, "APP-1", "on first")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.UpdateIssueComment(in.ctx, in.user, "APP-1", "999999", "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing update: %v", err)
	}
	if err := in.store.DeleteIssueComment(in.ctx, in.user, "APP-1", "999999"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing delete: %v", err)
	}
	if _, err := in.store.UpdateIssueComment(in.ctx, in.user, "APP-2", created.ID, "moved"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("wrong issue update: %v", err)
	}
	if err := in.store.DeleteIssueComment(in.ctx, in.user, "APP-2", created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("wrong issue delete: %v", err)
	}
}

func TestIssueCommentOrphanAuthor(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	member := in.invite("member-"+testEmail(t), "member", []string{in.team("Engineering").ID})
	created, err := in.store.CreateIssueComment(in.ctx, member, "APP-1", "left behind")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.pool.Exec(in.ctx, `UPDATE issue_comments SET author_id = NULL WHERE id = $1`, created.ID); err != nil {
		t.Fatal(err)
	}

	history, err := in.store.GetIssueHistory(in.ctx, member, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range history {
		if h.Kind == "commented" && (h.CanEdit || h.CanDelete) {
			t.Fatalf("member should not change an ownerless comment %+v", h)
		}
	}
	if _, err := in.store.UpdateIssueComment(in.ctx, member, "APP-1", created.ID, "nope"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("member orphan edit: %v", err)
	}
	edited, err := in.store.UpdateIssueComment(in.ctx, in.user, "APP-1", created.ID, "owner kept it")
	if err != nil {
		t.Fatal(err)
	}
	if edited.Body == nil || *edited.Body != "owner kept it" || !edited.CanEdit {
		t.Fatalf("owner orphan edit %+v", edited)
	}
}

func TestIssueCommentVisibilityAndDeleteCascade(t *testing.T) {
	in := setupInstall(t)
	support, err := in.store.CreateTeam(in.ctx, in.user.OrganisationID, in.user.ID, "Support")
	if err != nil {
		t.Fatal(err)
	}
	outsider := in.invite("out-"+testEmail(t), "member", []string{support.ID})
	in.ingest(eventJSON(t, nil))
	created, err := in.store.CreateIssueComment(in.ctx, in.user, "APP-1", "keep until delete")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := in.store.GetIssueHistory(in.ctx, outsider, "APP-1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("outsider history: %v", err)
	}
	if _, err := in.store.CreateIssueComment(in.ctx, outsider, "APP-1", "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("outsider create: %v", err)
	}

	if err := in.store.DeleteIssue(in.ctx, in.user, "APP-1"); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := in.store.pool.QueryRow(in.ctx, `SELECT count(*) FROM issue_comments WHERE id = $1`, created.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("comments after issue delete: %d", n)
	}
}

func TestIssueCommentsFollowProjectMerge(t *testing.T) {
	in := setupInstall(t)
	pay, err := in.store.CreateProject(in.ctx, in.user.OrganisationID, in.team("Engineering").ID, "Payments", "PAY")
	if err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, nil))
	moved, err := in.store.MoveIssue(in.ctx, in.user, "APP-1", &pay.ID)
	if err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, nil))
	unassigned, err := in.store.MoveIssue(in.ctx, in.user, moved.PublicID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.CreateIssueComment(in.ctx, in.user, "APP-2", "from project"); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.CreateIssueComment(in.ctx, in.user, unassigned.PublicID, "from unassigned"); err != nil {
		t.Fatal(err)
	}

	org, err := in.store.GetOrg(in.ctx, in.user.OrganisationID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.UpdateOrg(in.ctx, org.ID, org.Name, &pay.ID, nil, nil, nil, nil, nil, false, false, false, false, false, nil); err != nil {
		t.Fatal(err)
	}
	app := in.project("APP")
	if err := in.store.ArchiveProject(in.ctx, in.user.OrganisationID, app.ID); err != nil {
		t.Fatal(err)
	}

	history, err := in.store.GetIssueHistory(in.ctx, in.user, unassigned.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	var bodies []string
	for _, h := range history {
		if h.Kind == "commented" && h.Body != nil {
			bodies = append(bodies, *h.Body)
		}
	}
	if len(bodies) != 2 {
		t.Fatalf("merged comments %v history %+v", bodies, history)
	}
}

func TestCommentPushForRespectsFlags(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	iss := in.issue("APP-1")
	org, err := in.store.GetOrg(in.ctx, in.user.OrganisationID)
	if err != nil {
		t.Fatal(err)
	}
	push, err := in.store.CommentPushFor(in.ctx, in.user, "APP-1", "Ada", "hello", false)
	if err != nil {
		t.Fatal(err)
	}
	if push.Slack != nil || push.LinearIssueID != "" {
		t.Fatalf("defaults should stay local: %+v", push)
	}

	token, ch, key := "xoxb-test", "#alerts", "lin_api_e2e"
	if _, err := in.store.UpdateOrg(in.ctx, org.ID, org.Name, org.DefaultProjectID, &key, org.LinearTeamID, org.LinearTeamName, &token, &ch, false, false, false, true, true, nil); err != nil {
		t.Fatal(err)
	}
	if err := in.store.SaveIssueSlackMessage(in.ctx, iss.ID, "C123", "123.456"); err != nil {
		t.Fatal(err)
	}
	if err := in.store.ClaimLinearIssue(in.ctx, in.user.OrganisationID, iss.ID, "pending:1"); err != nil {
		t.Fatal(err)
	}
	push, err = in.store.CommentPushFor(in.ctx, in.user, "APP-1", "Ada", "hello", false)
	if err != nil {
		t.Fatal(err)
	}
	if push.Slack == nil || push.Slack.Kind != slack.KindCommented || push.Slack.ThreadTS != "123.456" || push.Slack.CommentBody != "hello" {
		t.Fatalf("slack push %+v", push.Slack)
	}
	if push.LinearIssueID != "" {
		t.Fatalf("pending Linear claim should not sync: %+v", push)
	}
	if err := in.store.CompleteLinearIssue(in.ctx, in.user.OrganisationID, iss.ID, "pending:1", "iss_1", "https://linear.app/e2e/issue/ENG-1/title"); err != nil {
		t.Fatal(err)
	}
	push, err = in.store.CommentPushFor(in.ctx, in.user, "APP-1", "Ada", "hello", false)
	if err != nil {
		t.Fatal(err)
	}
	if push.LinearKey != key || push.LinearIssueID != "iss_1" {
		t.Fatalf("linear push %+v", push)
	}

	projects, err := in.store.ListProjects(in.ctx, in.user, false)
	if err != nil || len(projects) == 0 {
		t.Fatalf("projects: %v %d", err, len(projects))
	}
	p := projects[0]
	off := false
	if _, err := in.store.UpdateProject(in.ctx, in.user.OrganisationID, p.ID, p.Name, p.TeamID, "", p.SlackQuietEnvironments, nil, nil, nil, &off, nil, deref(p.LinearProjectID), deref(p.LinearProjectName), &off); err != nil {
		t.Fatal(err)
	}
	push, err = in.store.CommentPushFor(in.ctx, in.user, "APP-1", "Ada", "hello", false)
	if err != nil {
		t.Fatal(err)
	}
	if push.Slack != nil || push.LinearIssueID != "" {
		t.Fatalf("project override off: %+v", push)
	}

	if _, err := in.store.UpdateProject(in.ctx, in.user.OrganisationID, p.ID, p.Name, p.TeamID, "", p.SlackQuietEnvironments, nil, nil, nil, nil, nil, deref(p.LinearProjectID), deref(p.LinearProjectName), nil); err != nil {
		t.Fatal(err)
	}
	created, err := in.store.CreateIssueComment(in.ctx, in.user, "APP-1", "hello")
	if err != nil {
		t.Fatal(err)
	}
	if err := in.store.SaveCommentLinearID(in.ctx, created.ID, "cmt_1"); err != nil {
		t.Fatal(err)
	}
	got, err := in.store.CommentLinearID(in.ctx, created.ID)
	if err != nil || got != "cmt_1" {
		t.Fatalf("linear comment id %q %v", got, err)
	}
	push, err = in.store.CommentPushFor(in.ctx, in.user, "APP-1", "Ada", "hello again", true)
	if err != nil {
		t.Fatal(err)
	}
	if push.Slack == nil || push.Slack.Kind != slack.KindCommentEdited {
		t.Fatalf("edit slack push %+v", push.Slack)
	}
}
