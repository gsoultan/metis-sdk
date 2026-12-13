package metis

import (
	"net/http"
	"testing"
)

// A project's scope is read for that project.
func TestGetPeopleScope(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/participants/scope", 200, `{"scope":{"mode":"groups","groups":["g-1"],"people":["p-1"]}}`)
	scope, err := client.GetPeopleScope(t.Context(), "proj-1")
	if err != nil || scope.Mode != PeopleScopeGroups || len(scope.Groups) != 1 || len(scope.People) != 1 {
		t.Fatalf("scope = %+v, %v", scope, err)
	}
	if f.last().Query.Get("project_id") != "proj-1" {
		t.Errorf("asked for project %q", f.last().Query.Get("project_id"))
	}
	if _, err := client.GetPeopleScope(t.Context(), ""); err == nil {
		t.Error("no project was accepted")
	}
}

// A dry run says so in the query, sends the scope, and reads the impact back.
func TestSetPeopleScopeDryRun(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("PUT /api/v1/participants/scope", 200, `{"scope":{"mode":"picked","groups":[],"people":["p-1"]},
		"before":2,"after":1,"added":0,"left_out":[{"id":"p-2","username":"bo"}],"left_out_count":1,"open_tasks":3,"applied":false}`)
	impact, err := client.SetPeopleScope(t.Context(), "proj-1", PeopleScope{Mode: PeopleScopePicked, People: []string{"p-1"}}, true)
	if err != nil {
		t.Fatal(err)
	}
	last := f.last()
	if last.Method != http.MethodPut || last.Query.Get("dry_run") != "true" || last.Query.Get("project_id") != "proj-1" {
		t.Errorf("sent %s %s?%s", last.Method, last.Path, last.Query.Encode())
	}
	if last.Body["mode"] != "picked" || last.Body["groups"] == nil {
		t.Errorf("body = %v", last.Body)
	}
	if impact.Applied || impact.LeftOutCount != 1 || impact.LeftOut[0].Username != "bo" || impact.OpenTasks != 3 {
		t.Errorf("impact = %+v", impact)
	}
}

// Without a dry run the query carries none.
func TestSetPeopleScopeApplies(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("PUT /api/v1/participants/scope", 200, `{"scope":{"mode":"everyone","groups":[],"people":[]},"before":1,"after":5,"added":4,"left_out":[],"left_out_count":0,"open_tasks":0,"applied":true}`)
	impact, err := client.SetPeopleScope(t.Context(), "proj-1", PeopleScope{Mode: PeopleScopeEveryone}, false)
	if err != nil || !impact.Applied || impact.Added != 4 {
		t.Fatalf("impact = %+v, %v", impact, err)
	}
	if f.last().Query.Has("dry_run") {
		t.Errorf("a change was sent as a dry run: %s", f.last().Query.Encode())
	}
}
