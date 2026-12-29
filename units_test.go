package metis

import "testing"

// The unit names reach the same endpoints as the group names.
func TestUnitsUseTheGroupEndpoints(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/organizations/org-1/people-groups", 200, `{"groups":[{"id":"u-1","name":"Finance","kind":"Division","members":2,"heads":[]}]}`)
	units, err := client.ListUnits(t.Context(), "org-1")
	if err != nil || len(units) != 1 || units[0].Name != "Finance" {
		t.Fatalf("units = %+v, %v", units, err)
	}

	f.respond("POST /api/v1/organizations/org-1/people-groups", 200, `{"group":{"id":"u-2","name":"Accounts Payable","parent_id":"u-1","members":0,"heads":[]}}`)
	unit, err := client.CreateUnit(t.Context(), "org-1", NewUnit{Name: "Accounts Payable", ParentID: "u-1"})
	if err != nil || unit.ParentID != "u-1" {
		t.Fatalf("unit = %+v, %v", unit, err)
	}

	f.respond("PUT /api/v1/organizations/org-1/people-groups/u-2/members/p-1", 204, ``)
	if err := client.SetUnitPosition(t.Context(), "org-1", "u-2", "p-1", Position{Role: UnitRoleHead, Main: true}); err != nil {
		t.Fatal(err)
	}
	if body := f.last().Body; body["role"] != "head" || body["main"] != true {
		t.Errorf("body = %v", body)
	}

	f.respond("DELETE /api/v1/organizations/org-1/people-groups/u-2", 204, ``)
	if err := client.DeleteUnit(t.Context(), "org-1", "u-2"); err != nil {
		t.Fatal(err)
	}
	if PeopleScopeUnits != "groups" {
		t.Errorf("PeopleScopeUnits = %q, the server reads units mode as groups", PeopleScopeUnits)
	}
}
