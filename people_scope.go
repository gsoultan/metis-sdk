package metis

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// The ways a project can say which of its organization's people it gives
// work to.
const (
	// PeopleScopeEveryone is everybody in the organization.
	PeopleScopeEveryone = "everyone"
	// PeopleScopeGroups is the people in the chosen groups and in the groups
	// inside them, and the people chosen by name.
	PeopleScopeGroups = "groups"
	// PeopleScopePicked is the people chosen by name. A person made in the
	// project is chosen when they are made.
	PeopleScopePicked = "picked"
)

// PeopleScope is which of the organization's people a project can give work
// to: who its inbox, people matches and People sign-in reach.
type PeopleScope struct {
	// Mode is one of the PeopleScope* constants.
	Mode string `json:"mode"`
	// Groups are the chosen groups' IDs, read in groups mode.
	Groups []string `json:"groups"`
	// People are the IDs of the people chosen by name.
	People []string `json:"people"`
}

// PersonRef names a person without the rest of their record.
type PersonRef struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name,omitempty"`
}

// PeopleScopeImpact is what a change of [PeopleScope] does.
type PeopleScopeImpact struct {
	Scope PeopleScope `json:"scope"`
	// Before and After count the people the project reaches.
	Before int `json:"before"`
	After  int `json:"after"`
	// Added counts the people the change lets in.
	Added int `json:"added"`
	// LeftOut names the first 50 people the change takes out, by username;
	// LeftOutCount counts all of them.
	LeftOut      []PersonRef `json:"left_out"`
	LeftOutCount int         `json:"left_out_count"`
	// OpenTasks counts the project's unfinished tasks assigned to somebody
	// the change takes out. They are not moved.
	OpenTasks int `json:"open_tasks"`
	// Applied is false for a dry run.
	Applied bool `json:"applied"`
}

// GetPeopleScope reads which of the organization's people a project can give
// work to.
func (c *Client) GetPeopleScope(ctx context.Context, projectID string) (PeopleScope, error) {
	if projectID == "" {
		return PeopleScope{}, errors.New("metis: GetPeopleScope needs a project ID")
	}
	var out struct {
		Scope PeopleScope `json:"scope"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/participants/scope?"+url.Values{"project_id": {projectID}}.Encode(), nil, &out)
	return out.Scope, err
}

// SetPeopleScope changes which of the organization's people a project can
// give work to, and reports what changed. With dryRun it changes nothing and
// reports what the change would do, so it can be shown before it is made.
func (c *Client) SetPeopleScope(ctx context.Context, projectID string, scope PeopleScope, dryRun bool) (PeopleScopeImpact, error) {
	if projectID == "" {
		return PeopleScopeImpact{}, errors.New("metis: SetPeopleScope needs a project ID")
	}
	q := url.Values{"project_id": {projectID}}
	if dryRun {
		q.Set("dry_run", "true")
	}
	if scope.Groups == nil {
		scope.Groups = []string{}
	}
	if scope.People == nil {
		scope.People = []string{}
	}
	var out PeopleScopeImpact
	err := c.do(ctx, http.MethodPut, "/api/v1/participants/scope?"+q.Encode(), scope, &out)
	return out, err
}
