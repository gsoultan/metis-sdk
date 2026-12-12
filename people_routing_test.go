package metis

import (
	"encoding/base64"
	"reflect"
	"testing"
	"time"
)

var hrRules = PeopleMatch{
	Team: "HR", Pick: PickFirst, EscalateAfter: "PT8H", SkipAway: true, ExcludeDeciders: true, FallbackTeam: "HR",
	Rules: []MatchRule{
		{
			Name:  "Long leave",
			When:  []RequestCondition{{Variable: "days", Op: MatchAbove, Value: "10"}},
			Where: []MatchCondition{{Field: "max_leave_days", Op: MatchAbove, Value: "10"}},
		},
		{Where: []MatchCondition{{Field: "location", Op: MatchFromVariable, Variable: "hrLocation"}}},
		{Name: "Two up", Where: []MatchCondition{{Field: MatchUsername, Op: MatchSameAsStarter, StarterField: "reports_to", Levels: 2}}},
		{Name: "Anyone in HR"},
	},
}

// Rules in order, with request conditions, numbers and levels, are written
// as an element and read back from the diagram as the same match.
func TestRulesInOrderReadBack(t *testing.T) {
	element, err := hrRules.Element()
	if err != nil {
		t.Fatal(err)
	}
	doc := `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL" xmlns:metis="https://github.com/gsoultan/metis/schema/bpmn">
  <process id="p">
    <startEvent id="start"/>
    <userTask id="hr" name="HR approves"><extensionElements>` + element + `</extensionElements></userTask>
    <endEvent id="end"/>
    <sequenceFlow id="f1" sourceRef="start" targetRef="hr"/>
    <sequenceFlow id="f2" sourceRef="hr" targetRef="end"/>
  </process>
</definitions>`
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/definitions/def-1/export", 200, `{"xml": "`+base64.StdEncoding.EncodeToString([]byte(doc))+`"}`)
	flows, err := client.ListUserTasksInOrder(t.Context(), "def-1")
	if err != nil || len(flows) != 1 || flows[0].Step("hr") == nil {
		t.Fatalf("flows = %v, %v", flows, err)
	}
	got := flows[0].Step("hr").Assignment.Match
	if got == nil || !reflect.DeepEqual(*got, hrRules) {
		t.Fatalf("read back %+v;\nwant %+v", got, hrRules)
	}
	bad := PeopleMatch{Rules: []MatchRule{{When: []RequestCondition{{Op: MatchIs, Value: "x"}}}}}
	if _, err := bad.Element(); err == nil {
		t.Error("a request condition testing nothing was written")
	}
}

// Trying a match sends it with the engine's names and reads the outcome.
func TestPreviewMatch(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("POST /api/v1/people-match/preview", 200, `{"outcome":{"usernames":["tono"],"rule":"department is Sales","rule_number":2,
		"tried":[{"number":1,"name":"Long leave","why":"not for this request: days is 3"}]}}`)
	out, err := client.PreviewMatch(t.Context(), "proj-1", hrRules, "dana", Variables{"days": 3})
	if err != nil {
		t.Fatal(err)
	}
	if out.RuleNumber != 2 || len(out.Usernames) != 1 || len(out.Tried) != 1 || out.Tried[0].Name != "Long leave" {
		t.Errorf("outcome = %+v", out)
	}
	last := f.last()
	match, _ := last.Body["match"].(map[string]any)
	rules, _ := match["rules"].([]any)
	if last.Query.Get("project_id") != "proj-1" || last.Body["starter"] != "dana" || len(rules) != 4 ||
		match["escalate_after"] != "PT8H" || match["skip_away"] != true || match["fallback_group"] != "HR" {
		t.Fatalf("body = %v", last.Body)
	}
	first, _ := rules[0].(map[string]any)
	when, _ := first["when"].([]any)
	cond, _ := when[0].(map[string]any)
	if cond["variable"] != "days" || cond["op"] != "above" {
		t.Errorf("first rule = %v", first)
	}
	third, _ := rules[2].(map[string]any)
	where, _ := third["where"].([]any)
	up, _ := where[0].(map[string]any)
	if up["starter_field"] != "reports_to" || up["levels"] != float64(2) {
		t.Errorf("third rule = %v", third)
	}
}

// Who a later step would go to, and offering a task again, with a reason.
func TestWhoWouldGetAndOfferTaskAgain(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/instances/i-1/steps/hr/candidates", 200, `{"candidates":{"step":"hr","name":"HR approves","match":{"usernames":["rina"],"rule_number":2}}}`)
	got, err := client.WhoWouldGet(t.Context(), "i-1", "hr")
	if err != nil || got.Match == nil || got.Match.Usernames[0] != "rina" || got.Name != "HR approves" {
		t.Fatalf("candidates = %+v, %v", got, err)
	}
	f.respond("POST /api/v1/tasks/t-1/offer-again", 200, `{"outcome":{"usernames":["agus","rina"]}}`)
	out, err := client.OfferTaskAgain(t.Context(), "t-1", WithReason("Rina joined HR"))
	if err != nil || len(out.Usernames) != 2 {
		t.Fatalf("offer again = %+v, %v", out, err)
	}
	if f.last().Body["reason"] != "Rina joined HR" {
		t.Errorf("body = %v", f.last().Body)
	}
}

// Marking somebody away sends when, and back sends null.
func TestSetParticipantAway(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("PUT /api/v1/participants/p-1/away", 200, `{}`)
	until := time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)
	if err := client.SetParticipantAway(t.Context(), "proj-1", "p-1", &Away{Until: until, Note: "leave"}); err != nil {
		t.Fatal(err)
	}
	away, _ := f.last().Body["away"].(map[string]any)
	if away["until"] != "2027-01-10T00:00:00Z" || away["note"] != "leave" || away["from"] != nil {
		t.Errorf("body = %v", f.last().Body)
	}
	if err := client.SetParticipantAway(t.Context(), "proj-1", "p-1", nil); err != nil {
		t.Fatal(err)
	}
	if body := f.last().Body; len(body) != 1 || body["away"] != nil {
		t.Errorf("back sent %v", body)
	}
}

// The chain above and below somebody, and moving work off a team left.
func TestManagersReportsAndTeamWork(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/participants/p-1/managers", 200, `{"field":"reports_to","people":[{"username":"agus","level":1,"active":true},{"username":"tono","level":2,"active":true}]}`)
	f.respond("GET /api/v1/participants/p-1/reports", 200, `{"field":"reports_to","people":[],"ends":"stopped after 20 levels"}`)
	up, err := client.Managers(t.Context(), "proj-1", "p-1", "")
	if err != nil || len(up.People) != 2 || up.People[1].Level != 2 {
		t.Fatalf("managers = %+v, %v", up, err)
	}
	if q := f.last().Query; q.Get("project_id") != "proj-1" || q.Has("field") {
		t.Errorf("managers query = %v", q)
	}
	down, err := client.Reports(t.Context(), "proj-1", "p-1", "line_manager", 0)
	if err != nil || down.Ends == "" {
		t.Fatalf("reports = %+v, %v", down, err)
	}
	if q := f.last().Query; q.Get("depth") != "all" || q.Get("field") != "line_manager" {
		t.Errorf("reports query = %v", q)
	}

	f.respond("PUT /api/v1/participants/p-1/groups", 200, `{"groups":["payroll"],"created":0,"team_work":{"moved":1}}`)
	change, err := client.SetParticipantTeamsMovingWork(t.Context(), "proj-1", "p-1", []string{"payroll"},
		HeldWork{Do: HeldWorkOfferAgain, Reason: "left approvers"})
	if err != nil || change.TeamWork == nil || change.TeamWork.Moved != 1 {
		t.Fatalf("teams = %+v, %v", change, err)
	}
	work, _ := f.last().Body["work"].(map[string]any)
	if work["do"] != "offer_again" || work["reason"] != "left approvers" {
		t.Errorf("body = %v", f.last().Body)
	}
	if _, err := client.SetParticipantTeams(t.Context(), "proj-1", "p-1", nil); err != nil {
		t.Fatal(err)
	}
	body := f.last().Body
	if g, ok := body["groups"].([]any); body["work"] != nil || !ok || len(g) != 0 {
		t.Errorf("plain teams body = %v", body)
	}
}
