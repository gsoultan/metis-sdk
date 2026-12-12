package metis

import (
	"bytes"
	"encoding/xml"
	"errors"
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
)

// MatchUsername is the field a condition names to test a person's username,
// which is not a person field: the starter's manager is
// {Field: MatchUsername, Op: MatchSameAsStarter, StarterField: "reports_to"}.
const MatchUsername = "username"

// When a [PeopleMatch] reads the starter's details.
const (
	// StarterAtStart reads them as the run recorded them when it started.
	// The default.
	StarterAtStart = "at_start"
	// StarterNow reads them from People when the task is made.
	StarterNow = "now"
)

// PeopleMatch offers a user task to every active person of the project whose
// person fields satisfy all of Where, worked out when the task is made.
// Nobody matching, or more than 200, offers it to FallbackTeam, or to nobody
// named when there is none.
//
// A step carries it in its BPMN as the extension element [PeopleMatch.Element]
// writes; the engine checks it against the project's fields when the process
// is deployed. It needs an engine with people matching.
type PeopleMatch struct {
	Where []MatchCondition
	// IncludeStarter lets the starter be offered their own request. Off by
	// default.
	IncludeStarter bool
	// ExcludeDeciders leaves out whoever already completed a task on the run.
	ExcludeDeciders bool
	FallbackTeam    string
	// StarterDetails is StarterAtStart (empty) or StarterNow.
	StarterDetails string
}

// MatchCondition is one test of a person's field.
type MatchCondition struct {
	Field        string
	Op           string
	Value        string
	Values       []string
	StarterField string
	Variable     string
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
	if len(m.Where) == 0 {
		return "", errors.New("metis: a PeopleMatch needs at least one condition")
	}
	var b bytes.Buffer
	b.WriteString("<metis:match")
	attr(&b, "fallbackTeam", m.FallbackTeam)
	attr(&b, "starterDetails", m.StarterDetails)
	if m.IncludeStarter {
		attr(&b, "includeStarter", "true")
	}
	if m.ExcludeDeciders {
		attr(&b, "excludeDeciders", "true")
	}
	b.WriteString(">")
	for _, c := range m.Where {
		if c.Field == "" || c.Op == "" {
			return "", errors.New("metis: a MatchCondition needs a field and a test")
		}
		b.WriteString("<metis:where")
		attr(&b, "field", c.Field)
		attr(&b, "op", c.Op)
		attr(&b, "value", c.Value)
		attr(&b, "starterField", c.StarterField)
		attr(&b, "variable", c.Variable)
		if len(c.Values) == 0 {
			b.WriteString("/>")
			continue
		}
		b.WriteString(">")
		for _, v := range c.Values {
			b.WriteString("<metis:value>")
			if err := xml.EscapeText(&b, []byte(v)); err != nil {
				return "", err
			}
			b.WriteString("</metis:value>")
		}
		b.WriteString("</metis:where>")
	}
	b.WriteString("</metis:match>")
	return b.String(), nil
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
			}
			for _, w := range m.Children {
				if w.XMLName.Local != "where" {
					continue
				}
				c := MatchCondition{Field: w.Field, Op: w.Op, Value: w.Value, StarterField: w.StarterField, Variable: w.Variable}
				for _, v := range w.Children {
					if v.XMLName.Local == "value" {
						c.Values = append(c.Values, strings.TrimSpace(v.Text))
					}
				}
				rule.Where = append(rule.Where, c)
			}
			return rule
		}
	}
	return nil
}
