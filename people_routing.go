package metis

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// MatchOutcome is who a [PeopleMatch] offered a task to, or would, and why.
type MatchOutcome struct {
	// Usernames are the people who matched, alphabetically. Empty when
	// nobody did.
	Usernames []string `json:"usernames,omitempty"`
	// FallbackGroup is the team offered the task instead, when nobody
	// matched and the match names one.
	FallbackGroup string `json:"fallback_group,omitempty"`
	// Nobody says why nobody matched, when nobody did.
	Nobody string `json:"nobody,omitempty"`
	// Rule is the rule in words, with the values it was read as.
	Rule string `json:"rule,omitempty"`
	// RuleNumber is the rule that chose, counted from 1; zero when nobody
	// matched or the match offers to everyone any rule finds.
	RuleNumber int    `json:"rule_number,omitempty"`
	RuleName   string `json:"rule_name,omitempty"`
	// Tried says, for each rule tried before the one that chose, why it
	// chose nobody.
	Tried []RuleTried `json:"tried,omitempty"`
}

// RuleTried is a rule that offered the task to nobody, and why.
type RuleTried struct {
	Number int    `json:"number"`
	Name   string `json:"name,omitempty"`
	Why    string `json:"why"`
}

// PreviewMatch tries a [PeopleMatch] as a run started now by starter, with
// variables as the request, would: who it offers the task to and why.
// Nothing is offered. starter may be empty for a match that reads no
// starter. It needs the designer role and an engine with
// POST /api/v1/people-match/preview; an older one answers 404.
//
//	out, err := client.PreviewMatch(ctx, projectID, rule, "dana", metis.Variables{"amount": 5000})
func (c *Client) PreviewMatch(ctx context.Context, projectID string, match PeopleMatch, starter string, variables Variables) (MatchOutcome, error) {
	if projectID == "" {
		return MatchOutcome{}, errors.New("metis: PreviewMatch needs a project ID")
	}
	body := map[string]any{"match": match.wire(), "starter": starter, "variables": variables}
	var out struct {
		Outcome MatchOutcome `json:"outcome"`
	}
	err := c.do(ctx, http.MethodPost, "/api/v1/people-match/preview?"+url.Values{"project_id": {projectID}}.Encode(), body, &out)
	return out.Outcome, err
}

// StepCandidates is who a step of a running instance would be offered to if
// the run reached it now. Nothing is offered: the task is made, and its
// people chosen, only when the run gets there.
type StepCandidates struct {
	Step string `json:"step"`
	Name string `json:"name,omitempty"`
	// Match is the outcome, for a step offered to people who match a rule.
	Match *MatchOutcome `json:"match,omitempty"`
	// Assignee, CandidateUsers and CandidateGroups are the step's own
	// names, a lone variable such as ${approver} read from the run.
	Assignee        string   `json:"assignee,omitempty"`
	CandidateUsers  []string `json:"candidate_users,omitempty"`
	CandidateGroups []string `json:"candidate_groups,omitempty"`
	// DecidedBy names the decision table that picks the step's people when
	// its task is made. It is not run ahead of time.
	DecidedBy string `json:"decided_by,omitempty"`
}

// WhoWouldGet says who a later step of a running instance would be offered
// to if the run reached it now, such as the next approver while an earlier
// step is still open. It needs an engine with
// GET /api/v1/instances/{id}/steps/{step}/candidates; a step that is not a
// user or manual task answers 400.
func (c *Client) WhoWouldGet(ctx context.Context, instanceID, stepID string) (StepCandidates, error) {
	if instanceID == "" || stepID == "" {
		return StepCandidates{}, errors.New("metis: WhoWouldGet needs an instance ID and a step ID")
	}
	var out struct {
		Candidates StepCandidates `json:"candidates"`
	}
	path := "/api/v1/instances/" + url.PathEscape(instanceID) + "/steps/" + url.PathEscape(stepID) + "/candidates"
	err := c.do(ctx, http.MethodGet, path, nil, &out)
	return out.Candidates, err
}

// OfferTaskAgain offers an open task to whoever its step's rule finds now,
// after People changed: a promotion, a move, somebody leaving. Whoever held
// it lets go of it. Anybody but the holder must say why with [WithReason].
// A step that names its people without a rule answers 400: release or hand
// it over instead. It needs an engine with POST /api/v1/tasks/{id}/offer-again.
//
//	out, err := client.OfferTaskAgain(ctx, taskID, metis.WithReason("Rina joined HR Jakarta"))
func (c *Client) OfferTaskAgain(ctx context.Context, taskID string, opts ...HandOverOption) (MatchOutcome, error) {
	if taskID == "" {
		return MatchOutcome{}, errors.New("metis: OfferTaskAgain needs a task ID")
	}
	var out struct {
		Outcome MatchOutcome `json:"outcome"`
	}
	err := c.do(ctx, http.MethodPost, "/api/v1/tasks/"+url.PathEscape(taskID)+"/offer-again", handOverBody(nil, opts), &out)
	return out.Outcome, err
}

// Away is a time somebody is away: on leave, out sick, travelling.
type Away struct {
	// From is when it starts; zero means from now.
	From time.Time `json:"from,omitzero"`
	// Until is when they are back. Required.
	Until time.Time `json:"until"`
	// Note says why, for whoever reads People. Rules never read it.
	Note string `json:"note,omitempty"`
}

// SetParticipantAway marks a person of the project away, or with away nil
// back. A [PeopleMatch] with SkipAway leaves them out of tasks made while
// they are away; none of their tasks move. It needs the designer role and
// an engine with PUT /api/v1/participants/{id}/away.
func (c *Client) SetParticipantAway(ctx context.Context, projectID, participantID string, away *Away) error {
	if projectID == "" || participantID == "" {
		return errors.New("metis: SetParticipantAway needs a project ID and a participant ID")
	}
	body := struct {
		Away *Away `json:"away"`
	}{Away: away}
	path := "/api/v1/participants/" + url.PathEscape(participantID) + "/away?" + url.Values{"project_id": {projectID}}.Encode()
	return c.do(ctx, http.MethodPut, path, body, nil)
}

// ChainPerson is one person in a reporting chain.
type ChainPerson struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name,omitempty"`
	// Level is how far from the person asked about: 1 is the direct
	// manager, or a direct report.
	Level  int  `json:"level"`
	Active bool `json:"active"`
}

// PeopleChain is the people above or below somebody, by a person field.
type PeopleChain struct {
	Field  string        `json:"field"`
	People []ChainPerson `json:"people"`
	// Ends says why the chain stops short, when it does: a loop, a name not
	// in People, or the depth limit.
	Ends string `json:"ends,omitempty"`
}

// Managers follows field (empty means "reports_to"), a person field, up from
// a person of the project: their manager, their manager's manager, to the
// top. It needs an engine with GET /api/v1/participants/{id}/managers.
func (c *Client) Managers(ctx context.Context, projectID, participantID, field string) (PeopleChain, error) {
	return c.chain(ctx, projectID, participantID, "managers", url.Values{"field": {field}})
}

// Reports lists the people below a person of the project by field (empty
// means "reports_to"): their direct reports with depth 1, and every level
// with depth 0.
func (c *Client) Reports(ctx context.Context, projectID, participantID, field string, depth int) (PeopleChain, error) {
	d := "all"
	if depth > 0 {
		d = strconv.Itoa(depth)
	}
	return c.chain(ctx, projectID, participantID, "reports", url.Values{"field": {field}, "depth": {d}})
}

func (c *Client) chain(ctx context.Context, projectID, participantID, which string, q url.Values) (PeopleChain, error) {
	if projectID == "" || participantID == "" {
		return PeopleChain{}, errors.New("metis: a reporting chain needs a project ID and a participant ID")
	}
	q.Set("project_id", projectID)
	if q.Get("field") == "" {
		q.Del("field")
	}
	var out PeopleChain
	err := c.do(ctx, http.MethodGet, "/api/v1/participants/"+url.PathEscape(participantID)+"/"+which+"?"+q.Encode(), nil, &out)
	return out, err
}

// wire is the match as the engine's JSON names it.
func (m PeopleMatch) wire() map[string]any {
	out := map[string]any{}
	set := func(k string, v any, ok bool) {
		if ok {
			out[k] = v
		}
	}
	set("where", conditionsWire(m.Where), len(m.Where) > 0)
	set("pick", m.Pick, m.Pick != "")
	set("team", m.Team, m.Team != "")
	set("include_starter", true, m.IncludeStarter)
	set("exclude_deciders", true, m.ExcludeDeciders)
	set("fallback_group", m.FallbackTeam, m.FallbackTeam != "")
	set("starter_details", m.StarterDetails, m.StarterDetails != "")
	set("escalate_after", m.EscalateAfter, m.EscalateAfter != "")
	set("skip_away", true, m.SkipAway)
	if len(m.Rules) > 0 {
		var rules []map[string]any
		for _, r := range m.Rules {
			rule := map[string]any{"where": conditionsWire(r.Where)}
			if r.Name != "" {
				rule["name"] = r.Name
			}
			if len(r.When) > 0 {
				raw, _ := json.Marshal(r.When)
				var when []map[string]any
				_ = json.Unmarshal(raw, &when)
				rule["when"] = when
			}
			rules = append(rules, rule)
		}
		out["rules"] = rules
	}
	return out
}

func conditionsWire(cs []MatchCondition) []matchConditionWire {
	out := make([]matchConditionWire, 0, len(cs))
	for _, c := range cs {
		out = append(out, matchConditionWire(c))
	}
	return out
}

// matchConditionWire is a MatchCondition with the engine's JSON names.
type matchConditionWire struct {
	Field        string   `json:"field"`
	Op           string   `json:"op"`
	Value        string   `json:"value,omitempty"`
	Values       []string `json:"values,omitempty"`
	StarterField string   `json:"starter_field,omitempty"`
	Variable     string   `json:"variable,omitempty"`
	To           string   `json:"to,omitempty"`
	Levels       int      `json:"levels,omitempty"`
}
