package metis

import (
	"net/http"
	"testing"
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
