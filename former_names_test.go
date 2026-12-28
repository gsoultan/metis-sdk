package metis

import (
	"net/http"
	"slices"
	"testing"
)

// A rename sends only the name, and reads back the group with its former
// names.
func TestRenameOrganizationGroup(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("PATCH /api/v1/organizations/org-1/people-groups/g-1", 200,
		`{"group":{"id":"g-1","name":"Treasury","members":1,"heads":[],"former_names":["Finance"]}}`)
	group, err := client.RenameOrganizationGroup(t.Context(), "org-1", "g-1", "Treasury")
	if err != nil || group.Name != "Treasury" || !slices.Equal(group.FormerNames, []string{"Finance"}) {
		t.Fatalf("group = %+v, %v", group, err)
	}
	body := f.last().Body
	if len(body) != 1 || body["name"] != "Treasury" {
		t.Errorf("body = %v, want the name alone", body)
	}
	if _, err := client.RenameOrganizationGroup(t.Context(), "org-1", "g-1", ""); err == nil {
		t.Error("an empty name was accepted")
	}
}

// A person lists the usernames they had before.
func TestOrganizationPersonFormerNames(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/organizations/org-1/people", 200,
		`{"people":[{"id":"p-1","username":"m.hamilton","active":true,"groups":[],"positions":[],"roles":[],"former_names":["margaret"]}],"total":1}`)
	people, _, err := client.ListOrganizationPeople(t.Context(), "org-1", ListOrganizationPeopleOptions{})
	if err != nil || len(people) != 1 || !slices.Equal(people[0].FormerNames, []string{"margaret"}) {
		t.Fatalf("people = %+v, %v", people, err)
	}
}

// Forgetting a former name deletes it by its path, with the name escaped as
// one segment.
func TestForgetFormerNames(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("DELETE /api/v1/organizations/org-1/people-groups/g-1/former-names/{name}", 200, `{}`)
	f.respond("DELETE /api/v1/organizations/org-1/people/p-1/former-names/{name}", 200, `{}`)

	if err := client.ForgetGroupFormerName(t.Context(), "org-1", "g-1", "R&D / Labs"); err != nil {
		t.Fatal(err)
	}
	if last := f.last(); last.Method != http.MethodDelete || last.Path != "/api/v1/organizations/org-1/people-groups/g-1/former-names/R&D / Labs" {
		t.Errorf("sent %s %s", last.Method, last.Path)
	}
	if err := client.ForgetPersonFormerName(t.Context(), "org-1", "p-1", "margaret"); err != nil {
		t.Fatal(err)
	}
	if last := f.last(); last.Path != "/api/v1/organizations/org-1/people/p-1/former-names/margaret" {
		t.Errorf("sent %s", last.Path)
	}
	if err := client.ForgetGroupFormerName(t.Context(), "org-1", "g-1", ""); err == nil {
		t.Error("an empty name was accepted")
	}
	if err := client.ForgetPersonFormerName(t.Context(), "", "p-1", "margaret"); err == nil {
		t.Error("no organization was accepted")
	}
}
