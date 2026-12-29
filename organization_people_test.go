package metis

import (
	"encoding/json"
	"net/http"
	"testing"
)

// Groups are listed for the organization named, with nesting and heads.
func TestListOrganizationGroups(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/organizations/org-1/people-groups", 200,
		`{"groups":[{"id":"g-1","name":"Sales","kind":"Department","members":2,"heads":[{"id":"p-1","username":"ada"}]},
		{"id":"g-2","name":"Closers","parent_id":"g-1","project_id":"proj-1","members":1,"heads":[]}]}`)
	groups, err := client.ListOrganizationGroups(t.Context(), "org-1")
	if err != nil || len(groups) != 2 || groups[0].Heads[0].Username != "ada" || groups[1].ParentID != "g-1" || groups[0].ProjectID != "" {
		t.Fatalf("groups = %+v, %v", groups, err)
	}
	if _, err := client.ListOrganizationGroups(t.Context(), ""); err == nil {
		t.Error("no organization was accepted")
	}
}

// A change sends only what is set, and reads the group back.
func TestChangeOrganizationGroup(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("PATCH /api/v1/organizations/org-1/people-groups/g-2", 200, `{"group":{"id":"g-2","name":"Closers","kind":"Team","parent_id":"g-1","members":0,"heads":[]}}`)
	kind := "Team"
	group, err := client.ChangeOrganizationGroup(t.Context(), "org-1", "g-2", GroupChange{Kind: &kind, ParentID: "g-1"})
	if err != nil || group.Kind != "Team" {
		t.Fatalf("group = %+v, %v", group, err)
	}
	body := f.last().Body
	if body["kind"] != "Team" || body["parent_id"] != "g-1" || body["to_top"] != nil {
		t.Errorf("body = %v", body)
	}
}

// Members are read, set with a role and main, and removed.
func TestOrganizationGroupMembers(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/organizations/org-1/people-groups/g-1/members", 200, `{"members":[{"person":{"id":"p-1","username":"ada"},"role":"head","main":true}]}`)
	f.respond("PUT /api/v1/organizations/org-1/people-groups/g-1/members/p-2", 200, `{}`)
	f.respond("DELETE /api/v1/organizations/org-1/people-groups/g-1/members/p-2", 200, `{}`)

	members, err := client.OrganizationGroupMembers(t.Context(), "org-1", "g-1")
	if err != nil || len(members) != 1 || members[0].Role != GroupRoleHead || !members[0].Main {
		t.Fatalf("members = %+v, %v", members, err)
	}
	if err := client.SetOrganizationGroupMember(t.Context(), "org-1", "g-1", "p-2", "", false); err != nil {
		t.Fatal(err)
	}
	if last := f.last(); last.Method != http.MethodPut || last.Body["role"] != GroupRoleMember || last.Body["main"] != false {
		t.Errorf("sent %s with %v", last.Method, last.Body)
	}
	if err := client.RemoveOrganizationGroupMember(t.Context(), "org-1", "g-1", "p-2"); err != nil {
		t.Fatal(err)
	}
	if f.last().Method != http.MethodDelete {
		t.Errorf("removed with %s", f.last().Method)
	}
	if err := client.SetOrganizationGroupMember(t.Context(), "org-1", "g-1", "", GroupRoleHead, true); err == nil {
		t.Error("no person was accepted")
	}
}

// People are paged on the server, and the page facts are read back.
func TestListOrganizationPeople(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/organizations/org-1/people", 200,
		`{"people":[{"id":"p-1","username":"ada","active":true,"project_id":"proj-1","groups":["g-1"],"main_group":"g-1",
		"reports_to":{"id":"p-2","username":"rina"},"projects":[{"id":"proj-1","name":"Order fulfilment"}],"fields":{"grade":"Staff"}}],
		"total":31,"page":2,"page_size":10,"has_more":true}`)
	people, page, err := client.ListOrganizationPeople(t.Context(), "org-1", ListOrganizationPeopleOptions{Search: "ad", Page: 2, PageSize: 10})
	if err != nil || len(people) != 1 || people[0].MainGroup != "g-1" || page.Total != 31 || !page.HasMore {
		t.Fatalf("people = %+v, page = %+v, %v", people, page, err)
	}
	if ada := people[0]; ada.ReportsTo == nil || ada.ReportsTo.Username != "rina" || len(ada.Projects) != 1 || ada.Projects[0].Name != "Order fulfilment" {
		t.Errorf("ada = %+v, want reporting to rina and working in Order fulfilment", ada)
	}
	if people[0].Fields["grade"] != "Staff" {
		t.Errorf("ada's fields = %v, want her grade", people[0].Fields)
	}
	q := f.last().Query
	if q.Get("q") != "ad" || q.Get("page") != "2" || q.Get("page_size") != "10" {
		t.Errorf("query = %s", q.Encode())
	}
}

// Duplicates are read with why they match and what they disagree on.
func TestFindDuplicatePeople(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/organizations/org-1/people/duplicates", 200,
		`{"duplicates":[{"reason":"email","conflicts":["username"],"people":[
		{"id":"p-1","username":"ada","email":"ada@example.com","project_id":"proj-1"},
		{"id":"p-2","username":"ada.l","email":"ada@example.com","project_id":"proj-2"}]}]}`)
	sets, err := client.FindDuplicatePeople(t.Context(), "org-1")
	if err != nil || len(sets) != 1 || sets[0].Reason != "email" || sets[0].People[1].Username != "ada.l" {
		t.Fatalf("sets = %+v, %v", sets, err)
	}
}

// Deleting a person goes to the organization.
func TestDeleteOrganizationPerson(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("DELETE /api/v1/organizations/org-1/people/p-1", 200, `{}`)
	if err := client.DeleteOrganizationPerson(t.Context(), "org-1", "p-1"); err != nil {
		t.Fatal(err)
	}
	if f.last().Method != http.MethodDelete || f.last().Path != "/api/v1/organizations/org-1/people/p-1" {
		t.Errorf("sent %s %s", f.last().Method, f.last().Path)
	}
	if err := client.DeleteOrganizationPerson(t.Context(), "org-1", ""); err == nil {
		t.Error("no person was accepted")
	}
}

// A group is made for the organization and deleted again.
func TestCreateAndDeleteOrganizationGroup(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("POST /api/v1/organizations/org-1/people-groups", 200, `{"group":{"id":"g-9","name":"Board","kind":"Division","members":0,"heads":[]}}`)
	f.respond("DELETE /api/v1/organizations/org-1/people-groups/g-9", 200, `{}`)
	group, err := client.CreateOrganizationGroup(t.Context(), "org-1", NewGroup{Name: "Board", Kind: "Division"})
	if err != nil || group.ID != "g-9" || group.ProjectID != "" {
		t.Fatalf("group = %+v, %v", group, err)
	}
	if body := f.last().Body; body["name"] != "Board" || body["kind"] != "Division" || body["parent_id"] != nil {
		t.Errorf("body = %v", body)
	}
	if err := client.DeleteOrganizationGroup(t.Context(), "org-1", "g-9"); err != nil {
		t.Fatal(err)
	}
	if f.last().Method != http.MethodDelete {
		t.Errorf("deleted with %s", f.last().Method)
	}
	if _, err := client.CreateOrganizationGroup(t.Context(), "org-1", NewGroup{}); err == nil {
		t.Error("a group with no name was accepted")
	}
}

// A dry run says so in the query, sends both sides and reads the plan back.
func TestMergeOrganizationPeople(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("POST /api/v1/organizations/org-1/people/merge", 200, `{"kept":{"id":"p-1","username":"rina"},
		"merged":[{"id":"p-2","username":"rina"}],"filled":["email"],"dropped":["display_name"],
		"projects":2,"groups":1,"devices":0,"api_keys":1,"applied":false}`)
	result, err := client.MergeOrganizationPeople(t.Context(), "org-1", PeopleMerge{Keep: "p-1", Merge: []string{"p-2"}}, true)
	if err != nil {
		t.Fatal(err)
	}
	last := f.last()
	if last.Method != http.MethodPost || last.Query.Get("dry_run") != "true" {
		t.Errorf("sent %s %s?%s", last.Method, last.Path, last.Query.Encode())
	}
	if last.Body["keep"] != "p-1" {
		t.Errorf("body = %v", last.Body)
	}
	if result.Applied || result.Kept.ID != "p-1" || len(result.Merged) != 1 || result.Filled[0] != "email" || result.APIKeys != 1 {
		t.Errorf("result = %+v", result)
	}
	if _, err := client.MergeOrganizationPeople(t.Context(), "org-1", PeopleMerge{Keep: "p-1"}, false); err == nil {
		t.Error("nothing to merge was accepted")
	}
}

// A shared person's link reads, and unlinking goes to the person's link.
func TestASharedPersonsLinkAndUnlinking(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("DELETE /api/v1/organizations/org-1/people/p-1/link", 200, `{}`)
	if err := client.UnlinkSharedPerson(t.Context(), "org-1", "p-1"); err != nil {
		t.Fatal(err)
	}
	if f.last().Method != http.MethodDelete || f.last().Path != "/api/v1/organizations/org-1/people/p-1/link" {
		t.Errorf("sent %s %s", f.last().Method, f.last().Path)
	}
	if err := client.UnlinkSharedPerson(t.Context(), "", "p-1"); err == nil {
		t.Error("no organization was accepted")
	}

	var person OrganizationPerson
	if err := json.Unmarshal([]byte(`{"id":"p-1","username":"budi","active":true,
		"link":{"external_id":"GX-0204","email":"budi@globex.test","linked_at":"2026-12-27T10:00:00Z","linked_by":"admin","linked_via":"import (csv)"},
		"elsewhere":[{"organization":{"id":"o-2","name":"Initech"},"external_id":"IN-3310","positions":[{"group_id":"g-1","group_name":"Board","head":false,"main":true,"held":true}]}]}`), &person); err != nil {
		t.Fatal(err)
	}
	if person.Link == nil || person.Link.ExternalID != "GX-0204" || person.Link.LinkedAt == nil || person.Link.LinkedVia != "import (csv)" {
		t.Errorf("link = %+v", person.Link)
	}
	if len(person.Elsewhere) != 1 || person.Elsewhere[0].Organization.Name != "Initech" || person.Elsewhere[0].Positions[0].GroupName != "Board" {
		t.Errorf("elsewhere = %+v", person.Elsewhere)
	}
}
