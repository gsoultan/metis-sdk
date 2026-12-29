package metis

import (
	"testing"
	"time"
)

func TestAnOrganizationsRetention(t *testing.T) {
	f, client := newFakeServer(t)
	change := `{"id":"c-1","kind":"read_notifications","days":30,"effective_at":"2027-01-05T10:00:00Z","reason":"tidy","set_by":"boss","set_at":"2026-12-29T10:00:00Z"}`
	f.respond("PUT /api/v1/organization/retention/read_notifications", 200, `{"change":`+change+`}`)
	f.respond("GET /api/v1/organization/retention", 200, `{"settings":[{"kind":"read_notifications","in_force":null,"waiting":`+change+`,"installation_days":90,"floor_days":7}]}`)
	f.respond("GET /api/v1/organization/retention/read_notifications/history", 200, `{"changes":[`+change+`]}`)

	days := 30
	got, err := client.SetOrganizationRetention(t.Context(), RetentionReadNotifications, &days, "tidy")
	if err != nil || got == nil || *got.Days != 30 || got.EffectiveAt.Before(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("SetOrganizationRetention = %+v, %v", got, err)
	}
	if body := f.last().Body; body["days"] != float64(30) || body["reason"] != "tidy" {
		t.Errorf("sent %#v", body)
	}
	if _, err := client.SetOrganizationRetention(t.Context(), RetentionReadNotifications, nil, "back"); err != nil {
		t.Fatal(err)
	}
	if body := f.last().Body; body["days"] != nil {
		t.Errorf("returning to the installation sent days %#v, want null", body["days"])
	} else if _, sent := body["days"]; !sent {
		t.Error("returning to the installation left days out, want it sent as null")
	}
	if _, err := client.SetOrganizationRetention(t.Context(), RetentionReadNotifications, &days, ""); err == nil {
		t.Error("a change with no reason was sent")
	}

	settings, err := client.OrganizationRetention(t.Context())
	if err != nil || len(settings) != 1 || settings[0].Waiting == nil || settings[0].InForce != nil || settings[0].FloorDays != 7 {
		t.Errorf("OrganizationRetention = %+v, %v", settings, err)
	}
	history, err := client.OrganizationRetentionHistory(t.Context(), RetentionReadNotifications)
	if err != nil || len(history) != 1 || history[0].SetBy != "boss" {
		t.Errorf("OrganizationRetentionHistory = %+v, %v", history, err)
	}
}

func TestTheArchivedAuditLog(t *testing.T) {
	f, client := newFakeServer(t)
	part := `{"id":"a-1","organization_id":"o-1","month":"2024-11-01T00:00:00Z","part":1,"archived_at":"2026-12-29T10:00:00Z","entries":1,"batch_operations":1,"deviation_requests":0,"first_at":"2024-11-15T12:00:00Z","last_at":"2024-11-15T12:00:00Z"}`
	f.respond("GET /api/v1/audit/archive", 200, `{"parts":[`+part+`]}`)
	f.respond("GET /api/v1/audit/archive/a-1", 200, `{"part":`+part+`,
		"entries":[{"id":"e-1","created_at":"2024-11-15T12:00:00Z","seq":7,"project_id":"p-1","type":"instance_cancelled","message":"m","narrative":"boss cancelled it","actor":"boss"}],
		"batch_operations":[{"id":"b-1","project_id":"p-1","kind":"retry","status":"completed","total":1,"succeeded":1,"items":[{"instance_id":"i-1","status":"succeeded"}]}],
		"deviation_requests":[{"id":"r-1","kind":"instance_waive","status":"rejected","project_id":"p-1","instance_id":"i-2","requested_by":"ada","reason":"x","decided_by":"boss","created_at":"2024-11-15T12:00:00Z","expires_at":"2024-11-16T12:00:00Z","self_approved":false,"outcome":{}}]}`)
	f.respond("GET /api/v1/audit/operations", 200, `{"operations":[],"archived_before":"2025-11-01T00:00:00Z"}`)

	parts, err := client.ListAuditArchive(t.Context())
	if err != nil || len(parts) != 1 || parts[0].Month.Month() != time.November || parts[0].Entries != 1 {
		t.Fatalf("ListAuditArchive = %+v, %v", parts, err)
	}
	archive, err := client.OpenAuditArchive(t.Context(), "a-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(archive.Entries) != 1 || archive.Entries[0].Actor != "boss" || archive.Entries[0].Seq != 7 ||
		len(archive.BatchOperations) != 1 || archive.BatchOperations[0].ID != "b-1" || len(archive.BatchOperations[0].Items) != 1 ||
		len(archive.DeviationRequests) != 1 || archive.DeviationRequests[0].DecidedBy != "boss" {
		t.Errorf("OpenAuditArchive = %+v", archive)
	}
	page, err := client.ListOperations(t.Context(), ListOperationsOptions{})
	if err != nil || page.ArchivedBefore == nil || page.ArchivedBefore.Year() != 2025 {
		t.Errorf("the live log's page = %+v, %v; want where it begins", page, err)
	}
}
