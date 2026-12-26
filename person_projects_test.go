package metis

import (
	"net/http"
	"testing"
)

// A person's inbox gathers every project that gives them work, and skips
// the ones with nothing open.
func TestPersonInboxGathersEveryProject(t *testing.T) {
	f, client := newFakeServer(t)
	WithPersonToken("key")(client)
	f.respond("GET /api/v1/people/projects", 200, `{"projects":[
		{"id":"home","name":"Purchases","organization":{"id":"acme","name":"Acme"},"home":true,"open":1},
		{"id":"leave","name":"Leave","organization":{"id":"acme","name":"Acme"},"open":0},
		{"id":"board","name":"Board","organization":{"id":"globex","name":"Globex"},"open":1}]}`)
	f.mux.HandleFunc("GET /api/v1/people/tasks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("project_id") {
		case "home":
			_, _ = w.Write([]byte(`{"tasks":[{"id":"t-home","status":"claimed","created_at":"2026-12-02T00:00:00Z"}]}`))
		case "board":
			_, _ = w.Write([]byte(`{"tasks":[{"id":"t-board","status":"unclaimed","created_at":"2026-12-01T00:00:00Z"}]}`))
		default:
			t.Errorf("listed project %q", r.URL.Query().Get("project_id"))
			_, _ = w.Write([]byte(`{"tasks":[]}`))
		}
	})

	projects, err := client.ListPersonProjects(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 3 || !projects[0].Home || projects[2].Organization.Name != "Globex" {
		t.Fatalf("projects = %+v", projects)
	}
	inbox, err := client.Inbox(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(inbox) != 2 || inbox[0].ID != "t-board" || inbox[1].ID != "t-home" {
		t.Fatalf("inbox = %+v, want both projects' tasks, oldest first", inbox)
	}
	if _, _, err := client.ListPersonProjectTasks(t.Context(), "board", PageOptions{Page: 2}); err != nil {
		t.Fatal(err)
	}
	if q := f.last().Query; q.Get("project_id") != "board" || q.Get("page") != "2" {
		t.Errorf("query = %v", q)
	}
}
