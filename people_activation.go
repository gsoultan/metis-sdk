package metis

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"
)

// What deactivating a person does with the open tasks they hold.
const (
	// HeldWorkKeep leaves them with the person. Nobody can act on them until
	// somebody hands them over; [Client.ListStrandedTasks] lists them.
	HeldWorkKeep = "keep"
	// HeldWorkRelease puts them back on offer to whoever the step offers
	// them to.
	HeldWorkRelease = "release"
	// HeldWorkHandOver gives them to the one account named in To.
	HeldWorkHandOver = "hand_over"
	// HeldWorkOfferAgain offers each to whoever its step's rule finds now;
	// a task whose step names no rule is released. It needs an engine with
	// POST /api/v1/tasks/{id}/offer-again.
	HeldWorkOfferAgain = "offer_again"
	// HeldWorkForward offers each task to the people and units named in
	// People and Units, as [Client.ForwardTask] does, and to nobody else.
	// It needs an engine with POST /api/v1/tasks/{id}/forward.
	HeldWorkForward = "forward"
)

// HeldWork says what deactivating a person does with the tasks they hold.
type HeldWork struct {
	// Do is one of the HeldWork* constants. Empty keeps the tasks.
	Do string `json:"do,omitempty"`
	// To is the account the tasks go to, for HeldWorkHandOver.
	To string `json:"to,omitempty"`
	// People and Units are who the tasks are offered to, for
	// HeldWorkForward: usernames, and unit (group) names.
	People []string `json:"people,omitempty"`
	Units  []string `json:"units,omitempty"`
	// Reason is kept on each moved task's history. Required to move them.
	Reason string `json:"reason,omitempty"`
}

// HeldTask is one open task a person holds.
type HeldTask struct {
	TaskID     string    `json:"task_id"`
	Name       string    `json:"name"`
	InstanceID string    `json:"instance_id,omitempty"`
	Since      time.Time `json:"since,omitzero"`
	// OfferedOnly is set for a task nobody holds that is offered to this
	// person alone, so nobody else could take it once they are deactivated.
	// Deactivating moves it too: HeldWorkHandOver and HeldWorkForward as
	// for a held task, anything else offers it again.
	OfferedOnly bool `json:"offered_only,omitempty"`
}

// KeptTask is a held task that stayed with a deactivated person: every one
// when the work was kept, and any whose move the server refused, with Why.
type KeptTask struct {
	HeldTask
	Why string `json:"why,omitempty"`
}

// ActivationResult is what [Client.SetParticipantActive] did.
type ActivationResult struct {
	// Moved counts the held tasks handed over or released.
	Moved int        `json:"moved"`
	Kept  []KeptTask `json:"kept,omitempty"`
}

// Participant is a person in a project's People: who its processes can give
// work to, separate from the accounts that administer metis.
type Participant struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	// ExternalID is the person's id in your own application, when the
	// directory was imported with one. Unique within the project.
	ExternalID  string `json:"external_id,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
	Email       string `json:"email,omitempty"`
	// Active is false for somebody deactivated: they cannot sign in and get
	// no new work.
	Active bool `json:"active"`
	// Fields are the person's values for the project's person fields, by
	// key. See [PersonField].
	Fields map[string]string `json:"fields,omitempty"`
	// Groups names the teams the person is in, alphabetically: what a task's
	// candidate groups are matched against. Empty from an engine older than
	// the one with PUT /api/v1/participants/{id}/groups.
	Groups []string `json:"groups,omitempty"`
	// Away is a time they are away, when one is set. See
	// [Client.SetParticipantAway].
	Away *Away `json:"away,omitempty"`
	// Roles are the work roles the person holds; DirectoryRoles are those a
	// directory sync gave, which the next sync can take away.
	Roles          []string `json:"roles,omitempty"`
	DirectoryRoles []string `json:"directory_roles,omitempty"`
	// LastSync says which saved source last wrote them, and when.
	LastSync
}

// ListParticipants lists a project's People.
func (c *Client) ListParticipants(ctx context.Context, projectID string) ([]Participant, error) {
	if projectID == "" {
		return nil, errors.New("metis: ListParticipants needs a project ID")
	}
	var out struct {
		Participants []Participant `json:"participants"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/participants?"+url.Values{"project_id": {projectID}}.Encode(), nil, &out)
	return out.Participants, err
}

// ListHeldTasks lists the open tasks a person of the project holds: what
// deactivating them has to settle. participantID is the person's ID in the
// project's People, as [Client.ListParticipants] returns it.
//
// It needs the designer role or above, and a Metis server that has
// GET /api/v1/participants/{id}/held-tasks: an older one answers 404
// ([IsNotFound]).
func (c *Client) ListHeldTasks(ctx context.Context, projectID, participantID string) ([]HeldTask, error) {
	if projectID == "" || participantID == "" {
		return nil, errors.New("metis: ListHeldTasks needs a project ID and a participant ID")
	}
	var out struct {
		Tasks []HeldTask `json:"tasks"`
	}
	path := "/api/v1/participants/" + url.PathEscape(participantID) + "/held-tasks?" + url.Values{"project_id": {projectID}}.Encode()
	err := c.do(ctx, http.MethodGet, path, nil, &out)
	return out.Tasks, err
}

// SetParticipantActive deactivates (active false) or reactivates a person
// of the project. A deactivated person cannot sign in and gets no new work.
//
// Deactivating settles the tasks they hold as work says: handed to one
// account, released, or kept (work nil). A move without a reason is refused
// before anything changes. A task whose move the server refuses stays with
// them and is named in the result's Kept, with why. Reactivating moves
// nothing back, and work is ignored.
//
//	res, err := client.SetParticipantActive(ctx, projectID, budiID, false, &metis.HeldWork{
//		Do: metis.HeldWorkHandOver, To: "sari", Reason: "Budi has left",
//	})
func (c *Client) SetParticipantActive(ctx context.Context, projectID, participantID string, active bool, work *HeldWork) (ActivationResult, error) {
	if projectID == "" || participantID == "" {
		return ActivationResult{}, errors.New("metis: SetParticipantActive needs a project ID and a participant ID")
	}
	body := struct {
		Active bool      `json:"active"`
		Work   *HeldWork `json:"work,omitempty"`
	}{Active: active}
	if !active {
		body.Work = work
	}
	var out struct {
		Result ActivationResult `json:"result"`
	}
	path := "/api/v1/participants/" + url.PathEscape(participantID) + "/active?" + url.Values{"project_id": {projectID}}.Encode()
	err := c.do(ctx, http.MethodPut, path, body, &out)
	return out.Result, err
}

// RemoveParticipant takes a person off one project's list of People.
//
// A person is the organization's, not a project's, so removing them never
// deletes them: they stay in the organization's People, for the other
// projects that reach them and for any project that picks them later.
// Deleting a person is the organization's call, through
// [Client.DeleteOrganizationPerson].
//
// A project that reaches the person through its groups or through everyone
// cannot take them out this way, and the server refuses with [IsInvalid]:
// change the project's people scope ([Client.SetPeopleScope]) instead. A
// person the project does not have answers [IsNotFound].
//
// It needs the designer role or above. Before metis v1.1.0 the server
// deleted the person's record for every project instead.
func (c *Client) RemoveParticipant(ctx context.Context, projectID, participantID string) error {
	if projectID == "" || participantID == "" {
		return errors.New("metis: RemoveParticipant needs a project ID and a participant ID")
	}
	path := "/api/v1/participants/" + url.PathEscape(participantID) + "?" + url.Values{"project_id": {projectID}}.Encode()
	return c.do(ctx, http.MethodDelete, path, nil, nil)
}

// TeamsChange is what SetParticipantTeams did.
type TeamsChange struct {
	// Groups is the person's teams afterwards, alphabetically.
	Groups []string `json:"groups"`
	// Created counts the teams the project did not have before.
	Created int `json:"created"`
	// TeamWork is what was done with the tasks they held through a team
	// they left, when [Client.SetParticipantTeamsMovingWork] asked.
	TeamWork *ActivationResult `json:"team_work,omitempty"`
}

// SetParticipantTeams makes a person's teams exactly the ones named. Teams
// left out are left; teams the project does not have yet are created. An
// empty list takes the person out of every team. Names are trimmed and
// repeats dropped; a blank name is refused.
//
// It needs a metis server with PUT /api/v1/participants/{id}/groups: an
// older one answers 404.
//
//	change, err := client.SetParticipantTeams(ctx, projectID, rinaID, []string{"head-finance", "mgr-finance-surabaya"})
func (c *Client) SetParticipantTeams(ctx context.Context, projectID, participantID string, teams []string) (TeamsChange, error) {
	if projectID == "" || participantID == "" {
		return TeamsChange{}, errors.New("metis: SetParticipantTeams needs a project ID and a participant ID")
	}
	return c.setTeams(ctx, projectID, participantID, teams, nil)
}

// SetParticipantTeamsMovingWork is [Client.SetParticipantTeams] that also
// does what work says with the open tasks the person holds through a team
// they leave: offered to that team. Their other tasks stay. A move needs a
// reason; a plan that cannot be carried out changes nothing.
//
//	change, err := client.SetParticipantTeamsMovingWork(ctx, projectID, rinaID, []string{"payroll"},
//		metis.HeldWork{Do: metis.HeldWorkOfferAgain, Reason: "Rina left approvers"})
func (c *Client) SetParticipantTeamsMovingWork(ctx context.Context, projectID, participantID string, teams []string, work HeldWork) (TeamsChange, error) {
	if projectID == "" || participantID == "" {
		return TeamsChange{}, errors.New("metis: SetParticipantTeamsMovingWork needs a project ID and a participant ID")
	}
	return c.setTeams(ctx, projectID, participantID, teams, &work)
}

func (c *Client) setTeams(ctx context.Context, projectID, participantID string, teams []string, work *HeldWork) (TeamsChange, error) {
	if teams == nil {
		teams = []string{}
	}
	body := struct {
		Groups []string  `json:"groups"`
		Work   *HeldWork `json:"work,omitempty"`
	}{Groups: teams, Work: work}
	var out TeamsChange
	path := "/api/v1/participants/" + url.PathEscape(participantID) + "/groups?" + url.Values{"project_id": {projectID}}.Encode()
	err := c.do(ctx, http.MethodPut, path, body, &out)
	return out, err
}
