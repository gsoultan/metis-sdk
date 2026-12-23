package metis

import (
	"net/http"
	"testing"
)

const shareJSON = `{"share":{"id":"s-1","person":{"id":"p-1","username":"rina"},"email":"rina@example.com",
	"from":{"id":"org-1","name":"Acme"},"to":{"id":"org-2","name":"Beta"},
	"shared_by":"admin","shared_at":"2026-12-17T10:00:00Z"}}`

// Sharing posts the receiving organization and reads back a waiting share.
func TestSharePerson(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("POST /api/v1/organizations/org-1/people/p-1/shares", 200, shareJSON)
	share, err := client.SharePerson(t.Context(), "org-1", "p-1", "org-2")
	if err != nil {
		t.Fatal(err)
	}
	if body := f.last().Body; body["organization_id"] != "org-2" {
		t.Errorf("body = %v", body)
	}
	if share.ID != "s-1" || share.To.Name != "Beta" || share.Person.Username != "rina" || share.Accepted() {
		t.Errorf("share = %+v", share)
	}
	if _, err := client.SharePerson(t.Context(), "org-1", "p-1", ""); err == nil {
		t.Error("a share with no organization was accepted")
	}
}

// Both directions come back, and an accepted share says so.
func TestListAndAcceptPersonShares(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/organizations/org-2/people-shares", 200, `{"outgoing":[],
		"incoming":[{"id":"s-1","person":{"id":"p-1","username":"rina"},"from":{"id":"org-1","name":"Acme"},
		"to":{"id":"org-2","name":"Beta"},"shared_by":"admin","shared_at":"2026-12-17T10:00:00Z"}]}`)
	f.respond("POST /api/v1/organizations/org-2/people-shares/s-1/accept", 200, `{"share":{"id":"s-1",
		"person":{"id":"p-1","username":"rina"},"from":{"id":"org-1"},"to":{"id":"org-2"},"shared_by":"admin",
		"shared_at":"2026-12-17T10:00:00Z","accepted_by":"boss","accepted_at":"2026-12-17T11:00:00Z"}}`)
	shares, err := client.ListPersonShares(t.Context(), "org-2")
	if err != nil {
		t.Fatal(err)
	}
	if len(shares.Incoming) != 1 || shares.Incoming[0].From.Name != "Acme" {
		t.Errorf("shares = %+v", shares)
	}
	share, err := client.AcceptPersonShare(t.Context(), "org-2", "s-1")
	if err != nil {
		t.Fatal(err)
	}
	if !share.Accepted() || share.AcceptedBy != "boss" {
		t.Errorf("share = %+v", share)
	}
}

// A dry run says so in the query and reads back what ending would take.
func TestEndPersonShare(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("DELETE /api/v1/organizations/org-2/people-shares/s-1", 200, `{"share":{"id":"s-1"},
		"groups":2,"projects":1,"applied":false}`)
	ending, err := client.EndPersonShare(t.Context(), "org-2", "s-1", true)
	if err != nil {
		t.Fatal(err)
	}
	if last := f.last(); last.Method != http.MethodDelete || last.Query.Get("dry_run") != "true" {
		t.Errorf("sent %s %s?%s", last.Method, last.Path, last.Query.Encode())
	}
	if ending.Applied || ending.Groups != 2 || ending.Projects != 1 {
		t.Errorf("ending = %+v", ending)
	}
}
