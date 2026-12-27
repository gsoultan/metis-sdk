package metis

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// PeopleSource is where a project's people are read from, for
// [Client.ImportPeople] and [Client.CheckPeopleImport]: a JSON endpoint of
// your application, or a query against your own PostgreSQL database.
type PeopleSource struct {
	// Kind is "http" or "postgres".
	Kind string `json:"kind"`

	// An endpoint answering a JSON array of people, or an object with the
	// array under data, items, results, users or participants. Headers
	// authenticate the call and are never returned.
	URL     string            `json:"url,omitempty"`
	Method  string            `json:"method,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`

	// A query against your database. Needs the Query author role. The query
	// runs read-only.
	DSN   string `json:"dsn,omitempty"`
	Query string `json:"query,omitempty"`

	// Mapping names your fields the way metis reads them, keyed by metis's
	// name: external_id, username, display_name, email, groups, active, and
	// where a person sits: unit, title, reports_to, roles ([MapUnit]). A
	// nested JSON field is named by its path, "profile.full_name". A field
	// not mapped is read under metis's own name. A person field is mapped
	// as "field.<key>", such as "field.department"; only the fields mapped
	// are read, and the others keep the values people have.
	Mapping map[string]string `json:"mapping,omitempty"`

	// MoveOpenTasks lets a person renamed in your application carry the
	// open tasks naming their old username over to the new one. Without it
	// such a rename is reported in Problems and not applied.
	MoveOpenTasks bool `json:"move_open_tasks,omitempty"`

	// Confirmations answer, row by row, whether a row a check listed as
	// [ImportConfirm] is the shared person it offered ([CheckedPerson]
	// Candidate). A row with no answer is left out and reported.
	Confirmations []SharedConfirmation `json:"confirmations,omitempty"`
}

// SharedConfirmation answers "is this one of the people shared with you?"
// for one row: the row whose username in your source is Username, and the
// candidate PersonID the check offered. Same links the row to them, and
// records the row's external ID and email as your organization's own for
// them, so later imports find them with no question. Not same imports the
// row as somebody new, unless the username is theirs.
type SharedConfirmation struct {
	Username string `json:"username"`
	PersonID string `json:"person_id"`
	Same     bool   `json:"same"`
}

// SharedCandidate is the shared person a row may be.
type SharedCandidate struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name,omitempty"`
	// Email is their address at their home organization.
	Email string          `json:"email,omitempty"`
	From  OrganizationRef `json:"from"`
	// Hint is what the row has in common with them: "username", "email" or
	// "username and email".
	Hint string `json:"hint"`
	// SameUsername says the row cannot be somebody else: tasks name people
	// by username.
	SameUsername bool `json:"same_username,omitempty"`
}

// ImportProblem is a row that was not imported, and why.
type ImportProblem struct {
	Line     int    `json:"line"`
	Username string `json:"username,omitempty"`
	Reason   string `json:"reason"`
}

// PeopleImport is what [Client.ImportPeople] did.
type PeopleImport struct {
	Created    int `json:"created"`
	Updated    int `json:"updated"`
	Unchanged  int `json:"unchanged"`
	Renamed    int `json:"renamed"`
	TasksMoved int `json:"tasks_moved"`
	Groups     int `json:"groups"`
	// Linked counts people another project of the organization already had,
	// put on this project's list rather than made again.
	Linked int `json:"linked,omitempty"`
	// Shared counts rows that named somebody another organization shares
	// with this one: put on the project's list and in its groups, never made
	// again and never changed, because their home organization decides who
	// they are. Notes say where a row differed from their home record.
	Shared int `json:"shared,omitempty"`
	// Confirm counts rows left out because they may be somebody shared with
	// the organization and nobody said whether they are. Each is also in
	// Problems; answer them with [PeopleSource] Confirmations.
	Confirm int `json:"confirm,omitempty"`
	// Moved, Changes and Notes report where people were placed, when the
	// mapping names a unit, title, manager or roles (see [MapUnit]).
	Moved      int             `json:"moved,omitempty"`
	Changes    []ImportChange  `json:"changes,omitempty"`
	ChangesCut bool            `json:"changes_cut,omitempty"`
	Notes      []ImportProblem `json:"notes,omitempty"`
	Problems   []ImportProblem `json:"problems,omitempty"`
}

// The outcomes a [CheckedPerson] can have.
const (
	ImportNew       = "new"
	ImportUnchanged = "unchanged"
	ImportUpdate    = "update"
	ImportLinked    = "linked"
	ImportRenamed   = "renamed"
	// ImportShared is a row that names somebody another organization shares
	// with this one, found by your own ID or email for them or by your
	// confirmation; Detail says which organization and how.
	ImportShared = "shared"
	// ImportConfirm is a row that may be somebody another organization
	// shares with this one: same username or home email. Candidate says
	// who; it is not imported until a SharedConfirmation answers.
	ImportConfirm  = "confirm"
	ImportConflict = "conflict"
	ImportInvalid  = "invalid"
)

// CheckedPerson is one row of a check and what importing it would do.
type CheckedPerson struct {
	Line        int    `json:"line"`
	Outcome     string `json:"outcome"`
	Username    string `json:"username,omitempty"`
	ExternalID  string `json:"external_id,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
	Email       string `json:"email,omitempty"`
	// Detail says what would change, or why the row cannot be imported.
	Detail string `json:"detail,omitempty"`
	// OpenTasks is, for a rename, how many open tasks name the old username.
	OpenTasks int `json:"open_tasks,omitempty"`
	// Candidate is, for an ImportConfirm row, the shared person it may be.
	Candidate *SharedCandidate `json:"candidate,omitempty"`
	// Lines are every line that named the person, when the source lists
	// them once per position; Line is the first.
	Lines []int `json:"lines,omitempty"`
	// Positions are where the rows put the person, the main one first, when
	// the mapping names a unit.
	Positions []CheckedPosition `json:"positions,omitempty"`
}

// CheckedPosition is one position a checked row gives a person.
type CheckedPosition struct {
	Unit      string `json:"unit"`
	Title     string `json:"title,omitempty"`
	ReportsTo string `json:"reports_to,omitempty"`
	Main      bool   `json:"main,omitempty"`
}

// PeopleImportCheck is what importing a source would do, worked out without
// writing anything.
type PeopleImportCheck struct {
	// Read is how many rows the source returned.
	Read int `json:"read"`
	// Counts are the rows by outcome (ImportNew, ImportUpdate, …).
	Counts map[string]int `json:"counts"`
	// Fields are the names your source used, for building a Mapping.
	Fields []string `json:"fields"`
	// Sample is the first record as your source sent it.
	Sample map[string]string `json:"sample,omitempty"`
	// Rows are every row that is not unchanged, in source order, up to a
	// limit the server sets; Truncated says it was reached.
	Rows      []CheckedPerson `json:"rows"`
	Truncated bool            `json:"truncated,omitempty"`
}

type peopleImportRequest struct {
	ProjectID string `json:"project_id"`
	PeopleSource
}

// ImportPeople reads a project's people from src. People are matched on
// their external ID first and their username after, so somebody renamed in
// your application is renamed in metis rather than added twice. A row that
// cannot be imported is reported in Problems and the rest still import.
//
// A row naming somebody another organization shares with this one, accepted,
// reaches that person instead of making a second, but only by what your
// organization recorded for them: your external ID, then your email for
// them. A username or home email in common is only a hint, since each
// organization can have its own address for somebody: the row is left out
// and counted in Confirm until src.Confirmations answers it. Linked people
// are counted in Shared.
//
// It needs the designer role or above, and a metis server that knows
// external IDs and mappings: an older one ignores them.
func (c *Client) ImportPeople(ctx context.Context, projectID string, src PeopleSource) (PeopleImport, error) {
	if projectID == "" {
		return PeopleImport{}, errors.New("metis: ImportPeople needs a project ID")
	}
	var out PeopleImport
	err := c.do(ctx, http.MethodPost, "/api/v1/participants/import", peopleImportRequest{projectID, src}, &out)
	return out, err
}

// CheckPeopleImport works out what [Client.ImportPeople] would do with the
// same source and writes nothing.
//
// It needs a metis server that has POST /api/v1/participants/import/check:
// an older one answers 404 ([IsNotFound]).
func (c *Client) CheckPeopleImport(ctx context.Context, projectID string, src PeopleSource) (PeopleImportCheck, error) {
	if projectID == "" {
		return PeopleImportCheck{}, errors.New("metis: CheckPeopleImport needs a project ID")
	}
	var out PeopleImportCheck
	err := c.do(ctx, http.MethodPost, "/api/v1/participants/import/check", peopleImportRequest{projectID, src}, &out)
	return out, err
}

// FindParticipantByExternalID finds the person in a project with your
// application's id for them, and so the username metis assigns their work
// to. It answers false when nobody in the project has that id.
func (c *Client) FindParticipantByExternalID(ctx context.Context, projectID, externalID string) (Participant, bool, error) {
	if projectID == "" || externalID == "" {
		return Participant{}, false, errors.New("metis: FindParticipantByExternalID needs a project ID and an external ID")
	}
	var out struct {
		Participants []Participant `json:"participants"`
	}
	query := url.Values{"project_id": {projectID}, "external_id": {externalID}}.Encode()
	if err := c.do(ctx, http.MethodGet, "/api/v1/participants?"+query, nil, &out); err != nil {
		return Participant{}, false, err
	}
	// Compared here too: a server that does not know external IDs ignores
	// the filter and answers everybody.
	for _, person := range out.Participants {
		if person.ExternalID == externalID {
			return person, true, nil
		}
	}
	return Participant{}, false, nil
}
