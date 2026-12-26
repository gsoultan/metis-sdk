package metis

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// What can still need a person, as [PersonUse.Kind] says.
const (
	// PersonUseOpenTask: open tasks they hold, are offered or delegated.
	PersonUseOpenTask = "open_task"
	// PersonUseModel: a live process model that names them on a step.
	PersonUseModel = "model"
	// PersonUseDecision: a live decision table that names them in a rule.
	PersonUseDecision = "decision"
	// PersonUsePerson: another person whose person field, such as who they
	// report to, names them.
	PersonUsePerson = "person"
	// PersonUseRun: runs they started that have not finished.
	PersonUseRun = "run"
)

// MaxPeopleCleanUp is the most people one [Client.CleanUpPeople] call takes.
const MaxPeopleCleanUp = 500

// PersonUse is one thing in a project that still needs a person.
type PersonUse struct {
	// Kind is one of the PersonUse* constants.
	Kind string `json:"kind"`
	// Name is the model or decision key, or the other person's username.
	Name string `json:"name,omitempty"`
	// Count is how many, for open tasks and runs.
	Count int `json:"count,omitempty"`
}

// PersonUsage is one of a project's people and what still needs them. A
// person with no Uses can be cleaned up.
type PersonUsage struct {
	ID          string      `json:"id"`
	Username    string      `json:"username"`
	DisplayName string      `json:"display_name,omitempty"`
	Active      bool        `json:"active"`
	Uses        []PersonUse `json:"uses"`
}

// PeopleCleanUp is what [Client.CleanUpPeople] did.
type PeopleCleanUp struct {
	// Removed are the usernames taken out of the project's People.
	Removed []string `json:"removed"`
	// Kept are the people asked for and left, with why.
	Kept []KeptPerson `json:"kept,omitempty"`
}

// KeptPerson is somebody a clean-up left in People.
type KeptPerson struct {
	ID       string      `json:"id"`
	Username string      `json:"username,omitempty"`
	Why      string      `json:"why"`
	Uses     []PersonUse `json:"uses,omitempty"`
}

// ListPersonUsage lists a project's people, each with what still needs
// them: open tasks, live process models and decision tables that name them,
// people who report to them, and unfinished runs they started.
//
// It needs the designer role or above, and a Metis server that has
// GET /api/v1/participants/uses: an older one answers 404 ([IsNotFound]).
func (c *Client) ListPersonUsage(ctx context.Context, projectID string) ([]PersonUsage, error) {
	if projectID == "" {
		return nil, errors.New("metis: ListPersonUsage needs a project ID")
	}
	var out struct {
		People []PersonUsage `json:"people"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/participants/uses?"+url.Values{"project_id": {projectID}}.Encode(), nil, &out)
	return out.People, err
}

// CleanUpPeople takes the named people out of a project's People if nothing
// needs them now. The server checks each again, so anybody needed since the
// list was read is kept, and so is anybody whose removal it refuses; the
// result says why. Removal keeps their record: an import that names them
// again brings them back.
//
//	usage, err := client.ListPersonUsage(ctx, projectID)
//	var unused []string
//	for _, p := range usage {
//		if len(p.Uses) == 0 {
//			unused = append(unused, p.ID)
//		}
//	}
//	done, err := client.CleanUpPeople(ctx, projectID, unused)
//
// At most [MaxPeopleCleanUp] people a call. It needs the designer role or
// above, and a Metis server that has POST /api/v1/participants/clean-up.
func (c *Client) CleanUpPeople(ctx context.Context, projectID string, participantIDs []string) (PeopleCleanUp, error) {
	switch {
	case projectID == "":
		return PeopleCleanUp{}, errors.New("metis: CleanUpPeople needs a project ID")
	case len(participantIDs) == 0:
		return PeopleCleanUp{}, errors.New("metis: CleanUpPeople needs at least one person")
	case len(participantIDs) > MaxPeopleCleanUp:
		return PeopleCleanUp{}, errors.New("metis: CleanUpPeople takes at most 500 people a call")
	}
	var out struct {
		Result PeopleCleanUp `json:"result"`
	}
	err := c.do(ctx, http.MethodPost, "/api/v1/participants/clean-up", map[string]any{"project_id": projectID, "ids": participantIDs}, &out)
	return out.Result, err
}
