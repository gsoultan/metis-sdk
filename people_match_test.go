package metis

import (
	"encoding/base64"
	"reflect"
	"strings"
	"testing"
)

// A rule written as an element is read back from the diagram as the same
// rule, and a value is escaped rather than breaking the document.
func TestPeopleMatchElementReadsBack(t *testing.T) {
	rule := PeopleMatch{
		Where: []MatchCondition{
			{Field: "grade", Op: MatchAtLeast, Value: "Manager"},
			{Field: "department", Op: MatchSameAsStarter},
			{Field: "location", Op: MatchOneOf, Values: []string{"Jakarta", "R&D <lab>"}},
			{Field: MatchUsername, Op: MatchSameAsStarter, StarterField: "reports_to"},
		},
		FallbackTeam: "finance-approvers", StarterDetails: StarterNow, ExcludeDeciders: true,
	}
	element, err := rule.Element()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(element, "R&amp;D &lt;lab&gt;") {
		t.Fatalf("value not escaped: %s", element)
	}
	doc := `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL" xmlns:metis="https://github.com/gsoultan/metis/schema/bpmn">
  <process id="p">
    <startEvent id="start"/>
    <userTask id="approve" name="Approve"><extensionElements>` + element + `</extensionElements></userTask>
    <endEvent id="end"/>
    <sequenceFlow id="f1" sourceRef="start" targetRef="approve"/>
    <sequenceFlow id="f2" sourceRef="approve" targetRef="end"/>
  </process>
</definitions>`
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/definitions/def-1/export", 200, `{"xml": "`+base64.StdEncoding.EncodeToString([]byte(doc))+`"}`)
	flows, err := client.ListUserTasksInOrder(t.Context(), "def-1")
	if err != nil || len(flows) != 1 || flows[0].Step("approve") == nil {
		t.Fatalf("flows = %v, %v", flows, err)
	}
	got := flows[0].Step("approve").Assignment.Match
	if got == nil || !reflect.DeepEqual(*got, rule) {
		t.Fatalf("read back %+v; want %+v", got, rule)
	}
	if _, err := (PeopleMatch{}).Element(); err == nil {
		t.Error("a rule with no conditions was written")
	}
}
