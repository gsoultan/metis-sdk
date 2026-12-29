package metis

import (
	"net/http"
	"testing"
)

// Sharing a unit posts the receiving organization to the unit's path.
func TestShareUnit(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("POST /api/v1/organizations/org-1/people-groups/u-1/shares", 200, `{"share":{"id":"us-1",
		"unit":{"id":"u-1","name":"Finance"},"from":{"id":"org-1","name":"Acme"},"to":{"id":"org-2","name":"Beta"},
		"shared_by":"admin","shared_at":"2026-12-28T10:00:00Z","people":4,
		"not_shared":[{"person":{"id":"p-2","username":"budi"},"reason":"Beta already has somebody called \"budi\""}]}}`)
	share, err := client.ShareUnit(t.Context(), "org-1", "u-1", "org-2")
	if err != nil {
		t.Fatal(err)
	}
	if body := f.last().Body; body["organization_id"] != "org-2" {
		t.Errorf("body = %v", body)
	}
	if share.Unit.Name != "Finance" || share.People != 4 || len(share.NotShared) != 1 || share.Accepted() {
		t.Errorf("share = %+v", share)
	}
	if _, err := client.ShareUnit(t.Context(), "org-1", "", "org-2"); err == nil {
		t.Error("a share with no unit was accepted")
	}
}

// Both directions come back, and an accepted unit share says so.
func TestListAndAcceptUnitShares(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/organizations/org-2/unit-shares", 200, `{"outgoing":[],
		"incoming":[{"id":"us-1","unit":{"id":"u-1","name":"Finance"},"from":{"id":"org-1","name":"Acme"},
		"to":{"id":"org-2"},"shared_by":"admin","shared_at":"2026-12-28T10:00:00Z","people":3}]}`)
	f.respond("POST /api/v1/organizations/org-2/unit-shares/us-1/accept", 200, `{"share":{"id":"us-1",
		"unit":{"id":"u-1","name":"Finance"},"from":{"id":"org-1"},"to":{"id":"org-2"},"shared_by":"admin",
		"shared_at":"2026-12-28T10:00:00Z","accepted_by":"boss","accepted_at":"2026-12-28T11:00:00Z","people":3}}`)
	shares, err := client.ListUnitShares(t.Context(), "org-2")
	if err != nil {
		t.Fatal(err)
	}
	if len(shares.Incoming) != 1 || shares.Incoming[0].From.Name != "Acme" || shares.Incoming[0].People != 3 {
		t.Errorf("shares = %+v", shares)
	}
	share, err := client.AcceptUnitShare(t.Context(), "org-2", "us-1")
	if err != nil {
		t.Fatal(err)
	}
	if !share.Accepted() || share.AcceptedBy != "boss" {
		t.Errorf("share = %+v", share)
	}
}

// A dry run says so in the query and reads back who would stop being shared.
func TestEndUnitShare(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("DELETE /api/v1/organizations/org-2/unit-shares/us-1", 200, `{"share":{"id":"us-1"},
		"people":3,"groups":1,"projects":2,"applied":false}`)
	ending, err := client.EndUnitShare(t.Context(), "org-2", "us-1", true)
	if err != nil {
		t.Fatal(err)
	}
	if last := f.last(); last.Method != http.MethodDelete || last.Query.Get("dry_run") != "true" {
		t.Errorf("sent %s %s?%s", last.Method, last.Path, last.Query.Encode())
	}
	if ending.Applied || ending.People != 3 || ending.Groups != 1 || ending.Projects != 2 {
		t.Errorf("ending = %+v", ending)
	}
}

// A person shared through a unit says which.
func TestAPersonShareNamesItsUnit(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/organizations/org-1/people-shares", 200, `{"incoming":[],"outgoing":[{"id":"s-1",
		"person":{"id":"p-1","username":"rina"},"from":{"id":"org-1"},"to":{"id":"org-2"},"shared_by":"admin",
		"shared_at":"2026-12-28T10:00:00Z","unit":{"id":"u-1","name":"Finance"}}]}`)
	shares, err := client.ListPersonShares(t.Context(), "org-1")
	if err != nil {
		t.Fatal(err)
	}
	if got := shares.Outgoing[0].Unit; got == nil || got.Name != "Finance" {
		t.Errorf("unit = %+v", got)
	}
}
