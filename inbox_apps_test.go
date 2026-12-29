package metis

import (
	"testing"
)

// A client made with an inbox app's key acts for nobody until ActingAs names
// somebody; the named client sends the name on every call and works the
// People routes, and the client it came from stays as it was.
func TestAnInboxAppActsForThePersonItNames(t *testing.T) {
	f, client := newFakeServer(t)
	WithInboxAppKey("mib_app-key")(client)
	f.respond("POST /api/v1/people/tasks/t-1/complete", 200, `{}`)
	f.respond("GET /api/v1/people/me", 200, `{"person":{"id":"p-1","username":"ada"}}`)

	ada := client.ActingAs("ada@example.com")
	if err := ada.CompleteTask(t.Context(), "t-1", Variables{"approved": true}); err != nil {
		t.Fatalf("complete as ada: %v", err)
	}
	got := f.last()
	if got.Auth != "Bearer mib_app-key" || got.ActAs != "ada@example.com" || got.Path != "/api/v1/people/tasks/t-1/complete" {
		t.Fatalf("sent %+v, want the app's key, ada named, on the People route", got)
	}
	if _, err := client.CurrentPerson(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := f.last().ActAs; got != "" {
		t.Errorf("the app's own client named %q, want nobody", got)
	}
}

func TestInboxAppAdministration(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("POST /api/v1/inbox-apps", 200, `{"app":{"id":"a-1","name":"Portal","prefix":"mib_abcd1234","units":["Finance"]},"token":"mib_secret"}`)
	f.respond("GET /api/v1/inbox-apps", 200, `{"apps":[{"id":"a-1","name":"Portal","prefix":"mib_abcd1234"}]}`)
	f.respond("POST /api/v1/inbox-apps/a-1/rotate", 200, `{"app":{"id":"a-2","name":"Portal","prefix":"mib_efgh5678"},"token":"mib_second"}`)
	f.respond("DELETE /api/v1/inbox-apps/a-1", 200, `{}`)

	app, key, err := client.CreateInboxApp(t.Context(), InboxAppDraft{Name: "Portal", Units: []string{"Finance"}, IncludeInside: true, CanClaim: true})
	if err != nil || app.ID != "a-1" || key != "mib_secret" {
		t.Fatalf("create = %+v %q %v", app, key, err)
	}
	body := f.last().Body
	if body["name"] != "Portal" || body["include_inside"] != true || body["can_claim"] != true || body["can_complete"] != false {
		t.Errorf("create sent %+v", body)
	}
	if apps, err := client.ListInboxApps(t.Context()); err != nil || len(apps) != 1 || apps[0].Prefix != "mib_abcd1234" {
		t.Errorf("list = %+v %v", apps, err)
	}
	if app, key, err := client.RotateInboxApp(t.Context(), "a-1", nil); err != nil || app.ID != "a-2" || key != "mib_second" {
		t.Errorf("rotate = %+v %q %v", app, key, err)
	}
	if err := client.RevokeInboxApp(t.Context(), "a-1"); err != nil {
		t.Errorf("revoke: %v", err)
	}
	before := f.count()
	if _, _, err := client.CreateInboxApp(t.Context(), InboxAppDraft{}); err == nil {
		t.Error("an app with no name was accepted")
	}
	if f.count() != before {
		t.Error("an app with no name was sent")
	}
}

func TestPersonalKeyPolicyAndKeyLength(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/inbox-apps/personal-keys", 200, `{"policy":{"keys_on":true,"max_days":30}}`)
	f.respond("PUT /api/v1/inbox-apps/personal-keys", 200, `{"policy":{"keys_on":false,"max_days":7}}`)
	f.respond("POST /api/v1/people/keys", 200, `{"key":{"id":"k-1","name":"sheet","expires_at":"2027-01-04T00:00:00Z"},"token":"mpk_x"}`)

	if p, err := client.GetPersonalKeyPolicy(t.Context()); err != nil || !p.KeysOn || p.MaxDays != 30 {
		t.Fatalf("get = %+v %v", p, err)
	}
	if p, err := client.SetPersonalKeyPolicy(t.Context(), false, 7); err != nil || p.KeysOn || p.MaxDays != 7 {
		t.Fatalf("set = %+v %v", p, err)
	}
	if body := f.last().Body; body["keys_on"] != false || body["max_days"] != float64(7) {
		t.Errorf("set sent %+v", body)
	}
	before := f.count()
	if _, err := client.SetPersonalKeyPolicy(t.Context(), true, 10); err == nil || f.count() != before {
		t.Error("ten days was sent or accepted")
	}

	key, _, err := client.CreatePersonAPIKeyFor(t.Context(), "sheet", 7)
	if err != nil || key.ExpiresAt == nil {
		t.Fatalf("create a seven-day key = %+v %v", key, err)
	}
	if body := f.last().Body; body["days"] != float64(7) {
		t.Errorf("create sent %+v", body)
	}
	if _, _, err := client.CreatePersonAPIKey(t.Context(), "sheet"); err != nil {
		t.Fatal(err)
	}
	if _, sent := f.last().Body["days"]; sent {
		t.Error("a key of the longest life sent days")
	}
}

func TestForwardTask(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("POST /api/v1/tasks/t-1/forward", 200, `{}`)
	if err := client.ForwardTask(t.Context(), "t-1", []string{"sari", "tono"}, []string{"Finance"}, "Budi has left"); err != nil {
		t.Fatalf("forward: %v", err)
	}
	body := f.last().Body
	if body["reason"] != "Budi has left" || len(body["people"].([]any)) != 2 || len(body["units"].([]any)) != 1 {
		t.Errorf("forward sent %+v", body)
	}
	before := f.count()
	for name, call := range map[string]func() error{
		"no one":    func() error { return client.ForwardTask(t.Context(), "t-1", nil, nil, "why") },
		"no reason": func() error { return client.ForwardTask(t.Context(), "t-1", []string{"sari"}, nil, " ") },
	} {
		if err := call(); err == nil {
			t.Errorf("a forward to %s was accepted", name)
		}
	}
	if f.count() != before {
		t.Error("a refused forward was sent")
	}
}
