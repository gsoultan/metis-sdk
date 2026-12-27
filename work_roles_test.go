package metis

import (
	"net/http"
	"testing"
	"time"
)

// Roles are listed, made, changed, deleted and given, each at its path.
func TestWorkRoles(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/organizations/org-1/people-roles", 200, `{"roles":[{"id":"r-1","name":"Approver","holders":2}]}`)
	f.respond("POST /api/v1/organizations/org-1/people-roles", 200, `{"role":{"id":"r-2","name":"Buyer","holders":0}}`)
	f.respond("PATCH /api/v1/organizations/org-1/people-roles/r-2", 200, `{"role":{"id":"r-2","name":"Lead buyer","holders":0}}`)
	f.respond("DELETE /api/v1/organizations/org-1/people-roles/r-2", 200, `{}`)
	f.respond("PUT /api/v1/organizations/org-1/people/p-1/roles", 200, `{"roles":["Approver"]}`)

	roles, err := client.ListWorkRoles(t.Context(), "org-1")
	if err != nil || len(roles) != 1 || roles[0].Name != "Approver" || roles[0].Holders != 2 {
		t.Fatalf("roles = %+v, %v", roles, err)
	}
	made, err := client.CreateWorkRole(t.Context(), "org-1", "Buyer", "")
	if err != nil || made.ID != "r-2" || f.last().Body["name"] != "Buyer" {
		t.Fatalf("made = %+v, %v, sent %v", made, err, f.last().Body)
	}
	name := "Lead buyer"
	changed, err := client.ChangeWorkRole(t.Context(), "org-1", "r-2", WorkRoleChange{Name: &name})
	if err != nil || changed.Name != name || f.last().Body["description"] != nil {
		t.Fatalf("changed = %+v, %v, sent %v", changed, err, f.last().Body)
	}
	if err := client.DeleteWorkRole(t.Context(), "org-1", "r-2"); err != nil || f.last().Method != http.MethodDelete {
		t.Fatalf("delete: %v", err)
	}
	held, err := client.SetPersonWorkRoles(t.Context(), "org-1", "p-1", nil)
	if err != nil || len(held) != 1 {
		t.Fatalf("held = %v, %v", held, err)
	}
	if sent, ok := f.last().Body["roles"].([]any); !ok || len(sent) != 0 {
		t.Errorf("no roles is sent as an empty list, got %v", f.last().Body)
	}
	if _, err := client.CreateWorkRole(t.Context(), "org-1", "", ""); err == nil {
		t.Error("a role without a name was accepted")
	}
}

// A position is sent whole, and a person reporting to themselves is refused
// before any request.
func TestSetOrganizationGroupPosition(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("PUT /api/v1/organizations/org-1/people-groups/g-1/members/p-1", 200, `{}`)
	until := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	err := client.SetOrganizationGroupPosition(t.Context(), "org-1", "g-1", "p-1",
		Position{Title: "Accountant", ReportsToID: "p-2", Main: true, ValidUntil: &until})
	if err != nil {
		t.Fatal(err)
	}
	body := f.last().Body
	if body["role"] != GroupRoleMember || body["title"] != "Accountant" || body["reports_to_id"] != "p-2" ||
		body["main"] != true || body["valid_until"] != "2027-01-01T00:00:00Z" || body["valid_from"] != nil {
		t.Errorf("body = %v", body)
	}
	calls := len(f.requests)
	if err := client.SetOrganizationGroupPosition(t.Context(), "org-1", "g-1", "p-1", Position{ReportsToID: "p-1"}); err == nil {
		t.Error("a person reporting to themselves was accepted")
	}
	if len(f.requests) != calls {
		t.Error("a refused position was still sent")
	}
}

// The people list carries each person's positions and roles.
func TestOrganizationPeopleCarryPositionsAndRoles(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/organizations/org-1/people", 200, `{"people":[{"id":"p-1","username":"ada","active":true,"groups":["g-1"],
		"positions":[{"group_id":"g-1","group_name":"Finance","head":false,"main":true,"title":"Accountant","reports_to":{"id":"p-2","username":"agus"},"held":true}],
		"roles":["Approver"]}],"total":1}`)
	people, _, err := client.ListOrganizationPeople(t.Context(), "org-1", ListOrganizationPeopleOptions{})
	if err != nil || len(people) != 1 {
		t.Fatalf("people = %+v, %v", people, err)
	}
	p := people[0]
	if len(p.Positions) != 1 || p.Positions[0].Title != "Accountant" || p.Positions[0].ReportsTo.Username != "agus" || !p.Positions[0].Held || p.Roles[0] != "Approver" {
		t.Errorf("ada = %+v", p)
	}
}
