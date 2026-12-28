package metis

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"
)

// The mapping keys that say where a person sits. Map them in a source's
// [PeopleSource.Mapping] and each person is given a main position in the
// unit of that name, with that title and manager, and the work roles named;
// a later sync moves or ends what an earlier one gave, and leaves alone what
// was given by hand. A unit, manager or role the organization does not have
// changes nothing and is listed in the summary's notes. They are read only
// when mapped.
const (
	MapUnit      = "unit"
	MapTitle     = "title"
	MapReportsTo = "reports_to" // the manager's username
	MapRoles     = "roles"      // a list, or names split by ";"
)

// ImportChange is what a sync changed about where one person sits.
type ImportChange struct {
	Username string `json:"username"`
	Change   string `json:"change"`
}

// SourceSync is what syncing a saved participant source did.
type SourceSync struct {
	Created     int `json:"created"`
	Updated     int `json:"updated"`
	Unchanged   int `json:"unchanged"`
	Groups      int `json:"groups"`
	Deactivated int `json:"deactivated"`
	// Linked and Shared are as in [PeopleImport]. A sync never deactivates
	// a shared person: their home organization decides that.
	Linked int `json:"linked,omitempty"`
	Shared int `json:"shared,omitempty"`
	// Confirm counts rows a sync left out because they may be somebody
	// shared with the organization: a sync never links on a hint, so an
	// import with Confirmations answers them.
	Confirm int `json:"confirm,omitempty"`
	// Moved counts the people the directory put in another unit.
	Moved int `json:"moved"`
	// Changes say, person by person, what changed about their unit, title,
	// manager and roles, up to a limit; ChangesCut says it was reached.
	Changes    []ImportChange `json:"changes,omitempty"`
	ChangesCut bool           `json:"changes_cut,omitempty"`
	// Notes are people written, but with something the organization lacks
	// (a unit, manager or role), left as it was.
	Notes    []ImportProblem `json:"notes,omitempty"`
	Problems []ImportProblem `json:"problems,omitempty"`
}

// SyncParticipantSource reads a saved participant source now, as its
// schedule would. It needs an administrator, and answers a conflict while
// the same source is already syncing.
func (c *Client) SyncParticipantSource(ctx context.Context, sourceID string) (SourceSync, error) {
	if sourceID == "" {
		return SourceSync{}, errors.New("metis: SyncParticipantSource needs a source ID")
	}
	var out SourceSync
	err := c.do(ctx, http.MethodPost, "/api/v1/participant-sources/"+url.PathEscape(sourceID)+"/sync", nil, &out)
	return out, err
}

// SyncPersonFromSource reads a saved participant source now and writes only
// the one person, found by username or, when the source renamed them, by
// external ID. Nobody else is touched and nobody is deactivated. A person
// the source does not name answers not found ([IsNotFound]), as does an
// engine older than this call.
func (c *Client) SyncPersonFromSource(ctx context.Context, sourceID, username string) (SourceSync, error) {
	if sourceID == "" || username == "" {
		return SourceSync{}, errors.New("metis: SyncPersonFromSource needs a source ID and a username")
	}
	var out SourceSync
	path := "/api/v1/participant-sources/" + url.PathEscape(sourceID) + "/people/" + url.PathEscape(username) + "/sync"
	err := c.do(ctx, http.MethodPost, path, nil, &out)
	return out, err
}

// LastSync says which saved source last wrote a person, and when. Both are
// empty for somebody no source has synced.
type LastSync struct {
	SyncedFrom string     `json:"synced_from,omitempty"`
	SyncedAt   *time.Time `json:"synced_at,omitempty"`
}
