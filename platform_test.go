package metis

import (
	"net/http"
	"testing"
	"time"
)

func TestPlatformStandingReadsTheSignedInAccount(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/platform/me", 200, `{"role":"SUPER_ADMIN","ownership_offered":true}`)

	got, err := client.PlatformStanding(t.Context())
	if err != nil {
		t.Fatalf("standing: %v", err)
	}
	if got.Role != PlatformSuperAdmin || !got.OwnershipOffered || !got.OnTeam() {
		t.Errorf("got %+v, want a super administrator with an offer", got)
	}
}

func TestAnAccountOffTheTeamIsNotOnIt(t *testing.T) {
	if (PlatformStanding{}).OnTeam() {
		t.Error("an empty standing is on the team")
	}
	if !(PlatformStanding{NamedByOperator: true}).OnTeam() {
		t.Error("an account the operator names is not on the team")
	}
}

func TestListPlatformTeam(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/platform/team", 200,
		`{"members":[{"account_id":"a1","username":"rina","role":"OWNER","added_at":"2026-12-01T09:00:00Z"},`+
			`{"account_id":"a2","username":"budi","role":"SUPER_ADMIN","granted_by":"rina","added_at":"2026-12-02T09:00:00Z"}]}`)

	members, err := client.ListPlatformTeam(t.Context())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(members) != 2 || members[0].Role != PlatformOwner || members[1].GrantedBy != "rina" || members[1].AddedAt.IsZero() {
		t.Errorf("got %+v, want the owner and a super administrator rina added", members)
	}
}

func TestThePlatformTeamCallsSendTheAccount(t *testing.T) {
	cases := []struct {
		name   string
		route  string
		call   func(c *Client) error
		method string
		path   string
		body   bool
	}{
		{"add", "POST /api/v1/platform/team", func(c *Client) error { return c.AddSuperAdmin(t.Context(), "a 2") },
			http.MethodPost, "/api/v1/platform/team", true},
		{"remove", "DELETE /api/v1/platform/team/a 2", func(c *Client) error { return c.RemoveSuperAdmin(t.Context(), "a 2") },
			http.MethodDelete, "/api/v1/platform/team/a 2", false},
		{"offer", "POST /api/v1/platform/ownership/offer", func(c *Client) error { return c.OfferPlatformOwnership(t.Context(), "a 2") },
			http.MethodPost, "/api/v1/platform/ownership/offer", true},
		{"withdraw", "DELETE /api/v1/platform/ownership/offer", func(c *Client) error { return c.WithdrawPlatformOwnershipOffer(t.Context()) },
			http.MethodDelete, "/api/v1/platform/ownership/offer", false},
		{"accept", "POST /api/v1/platform/ownership/accept", func(c *Client) error { return c.AcceptPlatformOwnership(t.Context()) },
			http.MethodPost, "/api/v1/platform/ownership/accept", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, client := newFakeServer(t)
			f.respond(tc.route, 200, `{}`)
			if err := tc.call(client); err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			last := f.last()
			if last.Method != tc.method || last.Path != tc.path {
				t.Errorf("sent %s %s, want %s %s", last.Method, last.Path, tc.method, tc.path)
			}
			if tc.body && last.Body["account_id"] != "a 2" {
				t.Errorf("body = %v, want the account id", last.Body)
			}
		})
	}
}

func TestThePlatformTeamCallsNeedAnAccount(t *testing.T) {
	_, client := newFakeServer(t)
	for name, err := range map[string]error{
		"add":    client.AddSuperAdmin(t.Context(), ""),
		"remove": client.RemoveSuperAdmin(t.Context(), ""),
		"offer":  client.OfferPlatformOwnership(t.Context(), ""),
	} {
		if err == nil {
			t.Errorf("%s with no account id was sent", name)
		}
	}
}

func TestListPlatformOrganizations(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/platform/organizations", 200,
		`{"organizations":[{"id":"o1","name":"Acme","created_at":"2026-12-01T09:00:00Z"},`+
			`{"id":"o2","name":"Beta","created_at":"2026-12-01T09:00:00Z","suspended_at":"2026-12-04T09:00:00Z",`+
			`"suspended_by":"rina","suspension_reason":"unpaid invoices"}]}`)

	orgs, err := client.ListPlatformOrganizations(t.Context())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(orgs) != 2 || orgs[0].Suspended() || !orgs[1].Suspended() || orgs[1].SuspensionReason != "unpaid invoices" {
		t.Errorf("got %+v, want Acme open and Beta suspended", orgs)
	}
}

func TestSuspendAndReactivateAnOrganization(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("POST /api/v1/platform/organizations/o 1/suspend", 200, `{}`)
	f.respond("POST /api/v1/platform/organizations/o 1/reactivate", 200, `{}`)

	if err := client.SuspendOrganization(t.Context(), "o 1", "unpaid invoices"); err != nil {
		t.Fatalf("suspend: %v", err)
	}
	if last := f.last(); last.Method != http.MethodPost || last.Path != "/api/v1/platform/organizations/o 1/suspend" ||
		last.Body["reason"] != "unpaid invoices" {
		t.Errorf("sent %s %s %v, want the suspension with its reason", last.Method, last.Path, last.Body)
	}
	if err := client.ReactivateOrganization(t.Context(), "o 1"); err != nil {
		t.Fatalf("reactivate: %v", err)
	}
	if last := f.last(); last.Path != "/api/v1/platform/organizations/o 1/reactivate" {
		t.Errorf("sent %s, want the reactivation", last.Path)
	}
}

func TestSuspendingNeedsAnOrganizationAndAReason(t *testing.T) {
	_, client := newFakeServer(t)
	for name, err := range map[string]error{
		"no organization": client.SuspendOrganization(t.Context(), "", "why"),
		"no reason":       client.SuspendOrganization(t.Context(), "o1", ""),
		"reactivate":      client.ReactivateOrganization(t.Context(), ""),
	} {
		if err == nil {
			t.Errorf("%s was sent", name)
		}
	}
}

func TestAssignToOrganization(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("POST /api/v1/platform/organizations/o 1/assignment", 200,
		`{"id":"a1","organization_id":"o 1","role":"ADMIN","reason":"ticket 42",`+
			`"assigned_at":"2026-12-05T09:00:00Z","expires_at":"2026-12-12T09:00:00Z"}`)

	made, err := client.AssignToOrganization(t.Context(), "o 1", "ADMIN", "ticket 42", 0)
	if err != nil {
		t.Fatalf("assign: %v", err)
	}
	if made.Role != "ADMIN" || made.ExpiresAt.Sub(made.AssignedAt) != 7*24*time.Hour {
		t.Errorf("got %+v, want an ADMIN assignment of seven days", made)
	}
	last := f.last()
	if last.Body["role"] != "ADMIN" || last.Body["reason"] != "ticket 42" {
		t.Errorf("body = %v, want the role and the reason", last.Body)
	}
	if _, sent := last.Body["days"]; sent {
		t.Errorf("body = %v, want no days for the usual length", last.Body)
	}

	if _, err := client.AssignToOrganization(t.Context(), "o 1", "OPERATOR", "audit", 30); err != nil {
		t.Fatalf("assign for 30 days: %v", err)
	}
	if days, ok := f.last().Body["days"].(float64); !ok || days != 30 {
		t.Errorf("body = %v, want 30 days", f.last().Body)
	}
}

func TestTheAssignmentCalls(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("DELETE /api/v1/platform/organizations/o 1/assignment", 200, `{}`)
	f.respond("GET /api/v1/platform/assignments", 200, `{"assignments":[{"id":"a1","organization_name":"Beta"}]}`)
	f.respond("GET /api/v1/platform/organizations/o 1/assignments", 200,
		`{"assignments":[{"id":"a2","username":"rina","ended_at":"2026-12-05T10:00:00Z"}]}`)
	f.respond("GET /api/v1/organizations/platform-access", 200, `{"assignments":[{"id":"a3"}]}`)

	if err := client.EndAssignment(t.Context(), "o 1"); err != nil {
		t.Fatalf("end: %v", err)
	}
	if mine, err := client.ListMyAssignments(t.Context()); err != nil || len(mine) != 1 || mine[0].OrganizationName != "Beta" {
		t.Errorf("mine = %+v, %v", mine, err)
	}
	if record, err := client.ListOrganizationAssignments(t.Context(), "o 1"); err != nil || len(record) != 1 || record[0].EndedAt == nil {
		t.Errorf("record = %+v, %v", record, err)
	}
	if seen, err := client.ListPlatformAccess(t.Context()); err != nil || len(seen) != 1 {
		t.Errorf("access = %+v, %v", seen, err)
	}
}

func TestTheAssignmentCallsNeedWhatTheyName(t *testing.T) {
	_, client := newFakeServer(t)
	_, noReason := client.AssignToOrganization(t.Context(), "o1", "ADMIN", "", 0)
	_, noRole := client.AssignToOrganization(t.Context(), "o1", "", "why", 0)
	_, noRecord := client.ListOrganizationAssignments(t.Context(), "")
	for name, err := range map[string]error{
		"no reason": noReason, "no role": noRole, "no organization to end": client.EndAssignment(t.Context(), ""),
		"no organization to list": noRecord,
	} {
		if err == nil {
			t.Errorf("%s was sent", name)
		}
	}
}

func TestCreateSuperAdmin(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("POST /api/v1/platform/team/accounts", 200, `{"account_id":"a9"}`)
	id, err := client.CreateSuperAdmin(t.Context(), NewSuperAdmin{Username: "rina", Password: "a long password"})
	if err != nil || id != "a9" {
		t.Fatalf("create: %q, %v", id, err)
	}
	if body := f.last().Body; body["username"] != "rina" || body["password"] != "a long password" {
		t.Errorf("body = %v", body)
	}
	if _, err := client.CreateSuperAdmin(t.Context(), NewSuperAdmin{Username: "rina"}); err == nil {
		t.Error("an account with no password was sent")
	}
}

func TestCreatePlatformOrganization(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("POST /api/v1/platform/organizations", 200,
		`{"organization":{"id":"o1","name":"Globex","created_at":"2026-12-05T09:00:00Z"},"administrator_id":"u1"}`)

	org, admin, err := client.CreatePlatformOrganization(t.Context(), "Globex", "second tenant",
		OrganizationAdministrator{Username: "gina", Password: "secret-secret"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if org.ID != "o1" || org.Name != "Globex" || admin != "u1" {
		t.Errorf("got %+v and %q, want Globex and its administrator", org, admin)
	}
	last := f.last()
	sent, ok := last.Body["administrator"].(map[string]any)
	if last.Body["name"] != "Globex" || !ok || sent["username"] != "gina" || sent["password"] != "secret-secret" {
		t.Errorf("body = %v, want the name and the new administrator", last.Body)
	}
	if _, named := sent["account_id"]; named {
		t.Errorf("body = %v, want no account id for a new administrator", last.Body)
	}
}

func TestAddOrganizationAdministrator(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("POST /api/v1/platform/organizations/o 1/administrators", 200, `{"account_id":"u7"}`)

	id, err := client.AddOrganizationAdministrator(t.Context(), "o 1", OrganizationAdministrator{AccountID: "u7"})
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if last := f.last(); id != "u7" || last.Body["account_id"] != "u7" || len(last.Body) != 1 {
		t.Errorf("got %q, sent %v, want the account named alone", id, last.Body)
	}
}

func TestDeletePlatformOrganization(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("DELETE /api/v1/platform/organizations/o 1", 200, `{}`)

	if err := client.DeletePlatformOrganization(t.Context(), "o 1", "Globex"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if last := f.last(); last.Method != http.MethodDelete || last.Body["confirm_name"] != "Globex" {
		t.Errorf("sent %s %v, want the delete with the typed name", last.Method, last.Body)
	}
}

func TestRunningOrganizationsChecksWhatItSends(t *testing.T) {
	_, client := newFakeServer(t)
	_, _, noName := client.CreatePlatformOrganization(t.Context(), "", "", OrganizationAdministrator{AccountID: "u1"})
	_, _, both := client.CreatePlatformOrganization(t.Context(), "X", "", OrganizationAdministrator{AccountID: "u1", Username: "x"})
	_, noPassword := client.AddOrganizationAdministrator(t.Context(), "o1", OrganizationAdministrator{Username: "x"})
	_, noOrg := client.AddOrganizationAdministrator(t.Context(), "", OrganizationAdministrator{AccountID: "u1"})
	for name, err := range map[string]error{
		"no name":         noName,
		"both kinds":      both,
		"no password":     noPassword,
		"no organization": noOrg,
		"no typed name":   client.DeletePlatformOrganization(t.Context(), "o1", ""),
		"delete nothing":  client.DeletePlatformOrganization(t.Context(), "", "X"),
	} {
		if err == nil {
			t.Errorf("%s was sent", name)
		}
	}
}

func TestPlatformOverview(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/platform/overview", 200, `{"at":"2026-12-05T09:00:00Z",`+
		`"servers":[{"id":"m1","name":"web-1","role":"all","last_seen_at":"2026-12-05T08:59:50Z"}],`+
		`"databases":[{"name":"main","size_bytes":1048576,"connections":12,"max_connections":100}],`+
		`"jobs":{"waiting":3,"oldest_waiting_since":"2026-12-05T08:58:00Z","running":1},`+
		`"organizations":[{"id":"o1","name":"Acme","members":4,"administrators":1,"projects":2,"running_processes":7,"waiting_tasks":5}]}`)

	got, err := client.PlatformOverview(t.Context())
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	if len(got.Servers) != 1 || got.Servers[0].Name != "web-1" || got.Databases[0].SizeBytes != 1<<20 ||
		got.Jobs.Waiting != 3 || got.Jobs.OldestWaitingSince == nil || got.Organizations[0].RunningProcesses != 7 {
		t.Errorf("got %+v", got)
	}
	if last := f.last(); last.Method != http.MethodGet {
		t.Errorf("sent %s, want GET", last.Method)
	}
}
