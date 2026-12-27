package metis

import "testing"

// Each person comes with what still needs them.
func TestListPersonUsageReadsTheProjectsPeople(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/participants/uses", 200, `{"people":[
		{"id":"p-1","username":"bob","active":true,"uses":[]},
		{"id":"p-2","username":"eli","active":true,"uses":[{"kind":"person","name":"fay"},{"kind":"open_task","count":2}]}
	]}`)
	got, err := client.ListPersonUsage(t.Context(), "proj-1")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if f.last().Query.Get("project_id") != "proj-1" {
		t.Errorf("asked for project %q", f.last().Query.Get("project_id"))
	}
	if len(got) != 2 || len(got[0].Uses) != 0 || got[1].Uses[0].Kind != PersonUsePerson || got[1].Uses[1].Count != 2 {
		t.Fatalf("got %+v", got)
	}
}

// The clean-up sends the project and the people, and reads who was kept.
func TestCleanUpPeopleSendsTheProjectAndPeople(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("POST /api/v1/participants/clean-up", 200, `{"result":{"removed":["bob"],"kept":[{"id":"p-2","username":"eli","why":"still needed","uses":[{"kind":"person","name":"fay"}]}]}}`)
	got, err := client.CleanUpPeople(t.Context(), "proj-1", []string{"p-1", "p-2"})
	if err != nil {
		t.Fatalf("clean up: %v", err)
	}
	body := f.last().Body
	if body["project_id"] != "proj-1" {
		t.Errorf("project = %v", body["project_id"])
	}
	if ids, ok := body["ids"].([]any); !ok || len(ids) != 2 || ids[0] != "p-1" {
		t.Errorf("ids = %v", body["ids"])
	}
	if len(got.Removed) != 1 || got.Removed[0] != "bob" || len(got.Kept) != 1 || got.Kept[0].Uses[0].Name != "fay" {
		t.Errorf("got %+v", got)
	}
}

// Nothing is sent without a project, without people, or with too many.
func TestCleanUpPeopleRefusesWhatTheServerWould(t *testing.T) {
	f, client := newFakeServer(t)
	if _, err := client.CleanUpPeople(t.Context(), "", []string{"p-1"}); err == nil {
		t.Error("no error without a project")
	}
	if _, err := client.CleanUpPeople(t.Context(), "proj-1", nil); err == nil {
		t.Error("no error without people")
	}
	if _, err := client.CleanUpPeople(t.Context(), "proj-1", make([]string, MaxPeopleCleanUp+1)); err == nil {
		t.Error("no error with too many people")
	}
	if _, err := client.ListPersonUsage(t.Context(), ""); err == nil {
		t.Error("no error listing without a project")
	}
	if f.count() != 0 {
		t.Errorf("%d requests were sent", f.count())
	}
}
