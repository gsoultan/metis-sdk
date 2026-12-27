package metis

import (
	"net/http"
	"testing"
)

// Fields are listed, defined and deleted for one project, under their key.
func TestPersonFields(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/person-fields", 200, `{"fields":[{"key":"grade","label":"Grade","kind":"choice","options":["Staff","Manager"],"position":1}]}`)
	fields, err := client.ListPersonFields(t.Context(), "proj-1")
	if err != nil || len(fields) != 1 || fields[0].Kind != PersonFieldChoice || len(fields[0].Options) != 2 {
		t.Fatalf("fields = %+v, %v", fields, err)
	}
	if f.last().Query.Get("project_id") != "proj-1" {
		t.Errorf("asked for project %q", f.last().Query.Get("project_id"))
	}

	f.respond("PUT /api/v1/person-fields/department", 200, `{"field":{"key":"department","label":"Department","kind":"text","position":2}}`)
	saved, err := client.SavePersonField(t.Context(), "proj-1", PersonField{Key: "department", Label: "Department", Kind: PersonFieldText})
	if err != nil || saved.Position != 2 {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
	if body := f.last().Body; body["label"] != "Department" || body["kind"] != "text" {
		t.Errorf("body = %v", body)
	}

	f.respond("DELETE /api/v1/person-fields/department", 200, `{}`)
	if err := client.DeletePersonField(t.Context(), "proj-1", "department"); err != nil {
		t.Fatal(err)
	}
	if last := f.last(); last.Method != http.MethodDelete || last.Path != "/api/v1/person-fields/department" {
		t.Errorf("sent %s %s", last.Method, last.Path)
	}
	if _, err := client.SavePersonField(t.Context(), "proj-1", PersonField{}); err == nil {
		t.Error("a field with no key was sent")
	}
}

// An organization's fields are listed, defined and deleted on the
// organization, under their key.
func TestOrganizationPersonFields(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/organizations/org-1/person-fields", 200, `{"fields":[{"organization_id":"org-1","key":"grade","label":"Grade","kind":"choice","options":["Staff","Manager"],"position":1}]}`)
	fields, err := client.ListOrganizationPersonFields(t.Context(), "org-1")
	if err != nil || len(fields) != 1 || fields[0].OrganizationID != "org-1" || fields[0].Kind != PersonFieldChoice {
		t.Fatalf("fields = %+v, %v", fields, err)
	}

	f.respond("PUT /api/v1/organizations/org-1/person-fields/location", 200, `{"field":{"organization_id":"org-1","key":"location","label":"Location","kind":"text","position":2}}`)
	saved, err := client.SaveOrganizationPersonField(t.Context(), "org-1", PersonField{OrganizationID: "elsewhere", Key: "location", Label: "Location", Kind: PersonFieldText})
	if err != nil || saved.Position != 2 || saved.OrganizationID != "org-1" {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
	if body := f.last().Body; body["label"] != "Location" || body["organization_id"] != nil {
		t.Errorf("body = %v; want the label and no organization of its own", body)
	}

	f.respond("DELETE /api/v1/organizations/org-1/person-fields/location", 200, `{}`)
	if err := client.DeleteOrganizationPersonField(t.Context(), "org-1", "location"); err != nil {
		t.Fatal(err)
	}
	if last := f.last(); last.Method != http.MethodDelete || last.Path != "/api/v1/organizations/org-1/person-fields/location" {
		t.Errorf("sent %s %s", last.Method, last.Path)
	}
	if _, err := client.ListOrganizationPersonFields(t.Context(), ""); err == nil {
		t.Error("a list with no organization was sent")
	}
	if err := client.DeleteOrganizationPersonField(t.Context(), "org-1", ""); err == nil {
		t.Error("a delete with no key was sent")
	}
}

// A person's values are sent as a map and read back as they now are.
func TestSetParticipantFields(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("PUT /api/v1/participants/p-1/fields", 200, `{"fields":{"department":"Finance","grade":"Manager"}}`)
	got, err := client.SetParticipantFields(t.Context(), "proj-1", "p-1", map[string]string{"grade": "manager"})
	if err != nil || got["grade"] != "Manager" || got["department"] != "Finance" {
		t.Fatalf("fields = %v, %v", got, err)
	}
	sent, _ := f.last().Body["fields"].(map[string]any)
	if sent["grade"] != "manager" || f.last().Query.Get("project_id") != "proj-1" {
		t.Errorf("body = %v", f.last().Body)
	}
}

// The starter is read from the run's variables, and a run with none says so.
func TestInstanceStarter(t *testing.T) {
	run := Instance{StartedBy: "dana", Variables: Variables{StarterVariable: map[string]any{
		"username": "dana", "display_name": "Dana", "teams": []any{"finance"}, "grade": "Staff",
	}}}
	starter, ok := run.Starter()
	if !ok || starter.Username != "dana" || starter.DisplayName != "Dana" || len(starter.Teams) != 1 || starter.Fields["grade"] != "Staff" || len(starter.Fields) != 1 {
		t.Fatalf("starter = %+v, %v", starter, ok)
	}
	if _, ok := (Instance{}).Starter(); ok {
		t.Error("a run with no starter variable had a starter")
	}
}
