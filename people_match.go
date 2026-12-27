package metis

import (
	"bytes"
	"encoding/xml"
	"errors"
	"strconv"
	"strings"
)

// The tests a [MatchCondition] makes of a person's field.
const (
	MatchIs            = "is"              // the field holds Value
	MatchOneOf         = "one_of"          // the field holds one of Values
	MatchAtLeast       = "at_least"        // a choice field holds Value or an option after it
	MatchSameAsStarter = "same_as_starter" // the field holds the starter's StarterField (Field when empty)
	MatchSameAsPerson  = "same_as_person"  // the field holds the same field of the person named in Variable
	MatchIsYes         = "is_yes"          // a yes/no field is yes
	MatchIsNo          = "is_no"           // a yes/no field is no
	MatchAbove         = "above"           // a number field is above Value
	MatchBelow         = "below"           // a number field is below Value
	MatchBetween       = "between"         // a number field is from Value to To, both included
	MatchFromVariable  = "from_variable"   // the field holds the value of the run's variable named in Variable
)

// The tests a [MatchCondition] makes of the organization's groups. Field is
// MatchGroup or MatchGroupRole and Value names a group: the head of the
// starter's division is
// {Field: MatchGroupRole, Op: MatchHeadOfStarters, Value: "Division"}.
// A group with no head is answered by the head of the group above it, and
// the starter is passed over for the head above them unless the match
// includes the starter.
const (
	MatchGroup     = "group"      // the Field of a test of the groups a person is in
	MatchGroupRole = "group_role" // the Field of a test of what a person is in a group

	MatchInGroup        = "in"               // the person is in the group Value itself
	MatchInOrInside     = "in_or_inside"     // the person is in Value or a group inside it
	MatchHeadOf         = "head_of"          // the person heads the group Value
	MatchHeadOfStarters = "head_of_starters" // the person heads the starter's main group, or with Value a kind, the nearest group of that kind above it
)

// How a [PeopleMatch] with several rules picks.
const (
	// PickFirst offers the task to the people the first rule that is for
	// the request, and finds somebody, finds. The default.
	PickFirst = "first"
	// PickAll offers it to everyone any rule finds.
	PickAll = "all"
)

// MatchUsername is the field a condition names to test a person's username,
// which is not a person field: the starter's manager is
// {Field: MatchUsername, Op: MatchSameAsStarter, StarterField: "reports_to"}.
const MatchUsername = "username"

// The details every person has without the project defining a field, from
// their positions and roles. A project that defined its own field under one
// of these keys keeps reading that field.
const (
	// MatchTitle tests the title of every position a person holds now.
	MatchTitle = "title"
	// MatchReportsTo is who a person reports to in their main position, by
	// username.
	MatchReportsTo = "reports_to"
	// MatchRoles tests each work role a person holds.
	MatchRoles = "roles"
)

// When a [PeopleMatch] reads the starter's details.
const (
	// StarterAtStart reads them as the run recorded them when it started.
	// The default.
	StarterAtStart = "at_start"
	// StarterNow reads them from People when the task is made.
	StarterNow = "now"
)

// PeopleMatch offers a user task to the active people of the project whose
// person fields satisfy a rule, worked out when the task is made. Nobody
// matching, or more than 200, offers it to FallbackTeam, or to nobody named
// when there is none.
//
// Where is one rule. Rules, in place of Where, are tried in order: with
// Pick first, the first that is for the request (its When) and finds
// somebody chooses; with Pick all, everyone any rule finds is offered it.
//
// A step carries it in its BPMN as the extension element [PeopleMatch.Element]
// writes; the engine checks it against the project's fields when the process
// is deployed. It needs an engine with people matching.
type PeopleMatch struct {
	Where []MatchCondition
	// Rules are tried in order. Rules wins over Where when both are set.
	// Rules need an engine with ordered rules.
	Rules []MatchRule
	// Pick is PickFirst (empty) or PickAll.
	Pick string
	// Team, when set, offers the task only to members of that team.
	Team string
	// EscalateAfter is how long a task may wait unclaimed before the next
	// rule that finds somebody is offered it, as an ISO 8601 duration such
	// as "PT8H". It needs PickFirst and two or more rules.
	EscalateAfter string
	// SkipAway leaves out people marked away ([Client.SetParticipantAway]).
	SkipAway bool
	// IncludeStarter lets the starter be offered their own request. Off by
	// default.
	IncludeStarter bool
	// ExcludeDeciders leaves out whoever already completed a task on the run.
	ExcludeDeciders bool
	FallbackTeam    string
	// StarterDetails is StarterAtStart (empty) or StarterNow.
	StarterDetails string
}

// MatchRule is one rule of a [PeopleMatch]: when the request is like When,
// offer the task to the people Where finds. An empty When is for every
// request; an empty Where, in a match limited to a Team, is everyone in it.
type MatchRule struct {
	Name  string
	When  []RequestCondition
	Where []MatchCondition
}

// RequestCondition is one test of the request: of a run variable (Variable)
// or of a person field of the starter (Starter, or "username"), with the
// same tests as [MatchCondition].
type RequestCondition struct {
	Variable string   `json:"variable,omitempty"`
	Starter  string   `json:"starter,omitempty"`
	Op       string   `json:"op"`
	Value    string   `json:"value,omitempty"`
	Values   []string `json:"values,omitempty"`
	// To is the upper end of MatchBetween, with Value the lower.
	To string `json:"to,omitempty"`
}

// MatchCondition is one test of a person's field.
type MatchCondition struct {
	Field        string
	Op           string
	Value        string
	Values       []string
	StarterField string
	Variable     string
	// To is the upper end of MatchBetween, with Value the lower.
	To string
	// Levels, with MatchSameAsStarter on a person field such as
	// reports_to, follows it up so many times: 2 is the starter's
	// manager's manager. At most 10.
	Levels int
}

const metisNamespace = "https://github.com/gsoultan/metis/schema/bpmn"

// Element is the rule as the <metis:match> element that goes inside a user
// task's <extensionElements>. The document must declare
// xmlns:metis="https://github.com/gsoultan/metis/schema/bpmn".
//
//	rule := metis.PeopleMatch{Where: []metis.MatchCondition{
//		{Field: "grade", Op: metis.MatchAtLeast, Value: "Manager"},
//		{Field: "department", Op: metis.MatchSameAsStarter},
//	}}
//	element, err := rule.Element()
func (m PeopleMatch) Element() (string, error) {
	if len(m.Where) == 0 && len(m.Rules) == 0 {
		return "", errors.New("metis: a PeopleMatch needs at least one condition or rule")
	}
	var b bytes.Buffer
	b.WriteString("<metis:match")
	attr(&b, "fallbackTeam", m.FallbackTeam)
	attr(&b, "starterDetails", m.StarterDetails)
	attr(&b, "pick", m.Pick)
	attr(&b, "team", m.Team)
	attr(&b, "escalateAfter", m.EscalateAfter)
	if m.IncludeStarter {
		attr(&b, "includeStarter", "true")
	}
	if m.ExcludeDeciders {
		attr(&b, "excludeDeciders", "true")
	}
	if m.SkipAway {
		attr(&b, "skipAway", "true")
	}
	b.WriteString(">")
	if len(m.Rules) == 0 {
		if err := writeWhere(&b, m.Where); err != nil {
			return "", err
		}
	}
	for _, r := range m.Rules {
		b.WriteString("<metis:rule")
		attr(&b, "name", r.Name)
		b.WriteString(">")
		for _, w := range r.When {
			if (w.Variable == "") == (w.Starter == "") || w.Op == "" {
				return "", errors.New("metis: a RequestCondition needs a test and one of a variable or a starter field")
			}
			b.WriteString("<metis:when")
			attr(&b, "variable", w.Variable)
			attr(&b, "starter", w.Starter)
			attr(&b, "op", w.Op)
			attr(&b, "value", w.Value)
			attr(&b, "to", w.To)
			if err := closeWithValues(&b, "metis:when", w.Values); err != nil {
				return "", err
			}
		}
		if err := writeWhere(&b, r.Where); err != nil {
			return "", err
		}
		b.WriteString("</metis:rule>")
	}
	b.WriteString("</metis:match>")
	return b.String(), nil
}

func writeWhere(b *bytes.Buffer, where []MatchCondition) error {
	for _, c := range where {
		if c.Field == "" || c.Op == "" {
			return errors.New("metis: a MatchCondition needs a field and a test")
		}
		b.WriteString("<metis:where")
		attr(b, "field", c.Field)
		attr(b, "op", c.Op)
		attr(b, "value", c.Value)
		attr(b, "starterField", c.StarterField)
		attr(b, "variable", c.Variable)
		attr(b, "to", c.To)
		if c.Levels != 0 {
			attr(b, "levels", strconv.Itoa(c.Levels))
		}
		if err := closeWithValues(b, "metis:where", c.Values); err != nil {
			return err
		}
	}
	return nil
}

// closeWithValues ends an element opened without its ">", with values as
// its <metis:value> children.
func closeWithValues(b *bytes.Buffer, name string, values []string) error {
	if len(values) == 0 {
		b.WriteString("/>")
		return nil
	}
	b.WriteString(">")
	for _, v := range values {
		b.WriteString("<metis:value>")
		if err := xml.EscapeText(b, []byte(v)); err != nil {
			return err
		}
		b.WriteString("</metis:value>")
	}
	b.WriteString("</" + name + ">")
	return nil
}

func attr(b *bytes.Buffer, name, value string) {
	if value == "" {
		return
	}
	b.WriteString(" " + name + `="`)
	_ = xml.EscapeText(b, []byte(value))
	b.WriteString(`"`)
}

// peopleMatchOf reads a step's <metis:match>, nil when it has none.
func peopleMatchOf(e flowElement) *PeopleMatch {
	for _, ext := range e.Children {
		if ext.XMLName.Local != "extensionElements" {
			continue
		}
		for _, m := range ext.Children {
			if m.XMLName.Local != "match" || m.XMLName.Space != metisNamespace {
				continue
			}
			rule := &PeopleMatch{
				FallbackTeam:    m.FallbackTeam,
				StarterDetails:  m.StarterDetails,
				IncludeStarter:  m.IncludeStarter,
				ExcludeDeciders: m.ExcludeDeciders,
				Pick:            m.Pick,
				Team:            m.Team,
				EscalateAfter:   m.EscalateAfter,
				SkipAway:        m.SkipAway,
			}
			for _, child := range m.Children {
				switch child.XMLName.Local {
				case "where":
					rule.Where = append(rule.Where, matchConditionOf(child))
				case "rule":
					r := MatchRule{Name: child.Name}
					for _, part := range child.Children {
						switch part.XMLName.Local {
						case "when":
							r.When = append(r.When, RequestCondition{
								Variable: part.Variable, Starter: part.Starter, Op: part.Op,
								Value: part.Value, To: part.To, Values: valuesOf(part),
							})
						case "where":
							r.Where = append(r.Where, matchConditionOf(part))
						}
					}
					rule.Rules = append(rule.Rules, r)
				}
			}
			return rule
		}
	}
	return nil
}

func matchConditionOf(w flowElement) MatchCondition {
	return MatchCondition{
		Field: w.Field, Op: w.Op, Value: w.Value, StarterField: w.StarterField,
		Variable: w.Variable, To: w.To, Levels: w.Levels, Values: valuesOf(w),
	}
}

func valuesOf(e flowElement) []string {
	var out []string
	for _, v := range e.Children {
		if v.XMLName.Local == "value" {
			out = append(out, strings.TrimSpace(v.Text))
		}
	}
	return out
}
