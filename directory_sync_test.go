package metis

import (
	"testing"
)

// Syncing a source reads back where people were placed.
func TestSyncParticipantSourceReadsMovesAndNotes(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("POST /api/v1/participant-sources/src-1/sync", 200, `{"created":1,"updated":2,"groups":0,"moved":1,
		"changes":[{"username":"dewi","change":"moved from Payables to Finance"}],
		"notes":[{"line":3,"username":"bima","reason":"Legal is not a unit"}]}`)

	got, err := client.SyncParticipantSource(t.Context(), "src-1")
	if err != nil {
		t.Fatal(err)
	}
	if f.last().Path != "/api/v1/participant-sources/src-1/sync" {
		t.Errorf("sent to %s", f.last().Path)
	}
	if got.Moved != 1 || len(got.Changes) != 1 || got.Changes[0].Username != "dewi" || len(got.Notes) != 1 {
		t.Errorf("sync = %+v", got)
	}
}

// Syncing one person names them in the path, escaped.
func TestSyncPersonFromSourceNamesThePerson(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("POST /api/v1/participant-sources/src-1/people/dewi s/sync", 200, `{"created":0,"updated":1,"groups":0,
		"changes":[{"username":"dewi s","change":"title Accountant → Head of Payables"}]}`)

	got, err := client.SyncPersonFromSource(t.Context(), "src-1", "dewi s")
	if err != nil {
		t.Fatal(err)
	}
	if got.Updated != 1 || len(got.Changes) != 1 {
		t.Errorf("sync = %+v", got)
	}
	if _, err := client.SyncPersonFromSource(t.Context(), "src-1", ""); err == nil {
		t.Error("an empty username should be refused before any call")
	}
}

// A person read back says which source last wrote them and which roles and
// positions came from it.
func TestAParticipantSaysWhereItWasSyncedFrom(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/participants", 200, `{"participants":[{"id":"p-1","username":"dewi","active":true,
		"roles":["Approver","Buyer"],"directory_roles":["Approver"],
		"synced_from":"src-1","synced_at":"2026-12-25T10:00:00Z"}]}`)

	people, err := client.ListParticipants(t.Context(), "proj-1")
	if err != nil {
		t.Fatal(err)
	}
	dewi := people[0]
	if dewi.SyncedFrom != "src-1" || dewi.SyncedAt == nil || len(dewi.DirectoryRoles) != 1 || len(dewi.Roles) != 2 {
		t.Errorf("participant = %+v", dewi)
	}
}
