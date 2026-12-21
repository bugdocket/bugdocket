package httpapi

import (
	"strings"
	"testing"

	"bugdocket/internal/linear"
	"bugdocket/internal/store"
)

func TestLinearProjectMustBelongToTeam(t *testing.T) {
	projects := []linear.Project{{ID: "checkout", Name: "Checkout"}, {ID: "billing", Name: "Billing"}}
	if _, ok := linearProjectByID(projects, "payments"); ok {
		t.Fatal("payments is not on this team")
	}
	got, ok := linearProjectByID(projects, "billing")
	if !ok || got.Name != "Billing" {
		t.Fatalf("billing %+v %v", got, ok)
	}
}

func TestLinearDescriptionOmitsBlankLines(t *testing.T) {
	env := "production"
	issue := store.Issue{
		PublicID: "APP-1", Title: "boom", Count: 2, LastEnvironment: &env, ProjectName: strPtr("App"),
	}
	body := linearDescription("http://localhost:15173/issues/APP-1", issue)
	if !strings.Contains(body, "[APP-1](http://localhost:15173/issues/APP-1)") {
		t.Fatalf("link missing\n%s", body)
	}
	if strings.Contains(body, "Release") || strings.Contains(body, "Culprit") || strings.Contains(body, "stack") {
		t.Fatalf("blank or stack leaked\n%s", body)
	}
	if !strings.Contains(body, "**Seen:** 2 times") || !strings.Contains(body, "**Project:** App") {
		t.Fatalf("summary\n%s", body)
	}
	if linearTitle(issue) != "APP-1 boom" {
		t.Fatal(linearTitle(issue))
	}
}

func TestFinishLinearDraft(t *testing.T) {
	mapped := "billing"
	issue := store.Issue{PublicID: "APP-1"}
	proj := store.Project{LinearProjectID: &mapped}
	projects := []linear.Project{{ID: "billing", Name: "Billing"}}
	got := finishLinearDraft(linearDraft{}, issue, proj, "Engineering", projects)
	if !got.CanCreate || got.Reason != "" {
		t.Fatalf("ready %+v", got)
	}
	unmapped := finishLinearDraft(linearDraft{}, issue, store.Project{}, "Engineering", projects)
	if unmapped.CanCreate || unmapped.Reason != "Map this project to a Linear project" {
		t.Fatalf("unmapped %+v", unmapped)
	}
	url := "https://linear.app/issue/1"
	filed := finishLinearDraft(linearDraft{}, store.Issue{LinearIssueURL: &url}, proj, "Engineering", projects)
	if filed.CanCreate {
		t.Fatalf("already filed %+v", filed)
	}
	missing := finishLinearDraft(linearDraft{}, issue, proj, "Engineering", []linear.Project{{ID: "checkout"}})
	if missing.CanCreate || missing.MappedProjectID != nil {
		t.Fatalf("missing project %+v", missing)
	}
}

func strPtr(s string) *string { return &s }
