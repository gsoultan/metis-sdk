package metis

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"
)

// OrganizationRef names an organization.
type OrganizationRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// PersonShare lets another organization give work to somebody whose home is
// one organization. The home organization shares; the other organization
// accepts before the person appears there. Either side can end it. Only the
// person's name, username and email cross to the other organization.
type PersonShare struct {
	ID         string          `json:"id"`
	Person     PersonRef       `json:"person"`
	Email      string          `json:"email,omitempty"`
	From       OrganizationRef `json:"from"`
	To         OrganizationRef `json:"to"`
	SharedBy   string          `json:"shared_by"`
	SharedAt   time.Time       `json:"shared_at"`
	AcceptedBy string          `json:"accepted_by,omitempty"`
	// AcceptedAt is nil while the share waits for the other organization.
	AcceptedAt *time.Time `json:"accepted_at,omitempty"`
	// Unit is the unit the person is shared through, nil for a share of the
	// person alone. Such a share ends when they leave the unit, or with the
	// unit's share, and cannot be ended on its own.
	Unit *UnitRef `json:"unit,omitempty"`
}

// Accepted reports whether the other organization took the share.
func (s PersonShare) Accepted() bool { return s.AcceptedAt != nil }

// PersonShares is an organization's shares: the people it shares with
// others, and the people others share with it.
type PersonShares struct {
	Outgoing []PersonShare `json:"outgoing"`
	Incoming []PersonShare `json:"incoming"`
}

// ShareEnding is what ending a share takes from the organization the person
// was shared with. Their home organization keeps everything of its own.
type ShareEnding struct {
	Share PersonShare `json:"share"`
	// Groups counts the receiving organization's groups the person leaves.
	Groups int `json:"groups"`
	// Projects counts its projects whose list the person leaves.
	Projects int `json:"projects"`
	// Applied is false for a dry run.
	Applied bool `json:"applied"`
}

// SharePerson shares one of the organization's own people with another
// organization. The share waits until that organization accepts it. It
// needs an administrator of the sharing organization.
func (c *Client) SharePerson(ctx context.Context, organizationID, personID, toOrganizationID string) (PersonShare, error) {
	if organizationID == "" || personID == "" || toOrganizationID == "" {
		return PersonShare{}, errors.New("metis: SharePerson needs an organization ID, a person ID and the organization to share with")
	}
	body := struct {
		To string `json:"organization_id"`
	}{To: toOrganizationID}
	var out struct {
		Share PersonShare `json:"share"`
	}
	err := c.do(ctx, http.MethodPost, organizationPath(organizationID, "/people/"+url.PathEscape(personID)+"/shares"), body, &out)
	return out.Share, err
}

// ListPersonShares lists the people an organization shares with others and
// the people others share with it, accepted or waiting.
func (c *Client) ListPersonShares(ctx context.Context, organizationID string) (PersonShares, error) {
	if organizationID == "" {
		return PersonShares{}, errors.New("metis: ListPersonShares needs an organization ID")
	}
	var out PersonShares
	err := c.do(ctx, http.MethodGet, organizationPath(organizationID, "/people-shares"), nil, &out)
	return out, err
}

// AcceptPersonShare takes a share another organization made with this one;
// the person then appears among its people. Only the receiving organization
// can accept.
func (c *Client) AcceptPersonShare(ctx context.Context, organizationID, shareID string) (PersonShare, error) {
	if organizationID == "" || shareID == "" {
		return PersonShare{}, errors.New("metis: AcceptPersonShare needs an organization ID and a share ID")
	}
	var out struct {
		Share PersonShare `json:"share"`
	}
	err := c.do(ctx, http.MethodPost, organizationPath(organizationID, "/people-shares/"+url.PathEscape(shareID)+"/accept"), nil, &out)
	return out.Share, err
}

// EndPersonShare ends a share from either side. The person leaves the
// receiving organization's groups and project lists. With dryRun it changes
// nothing and reports what ending it would take.
func (c *Client) EndPersonShare(ctx context.Context, organizationID, shareID string, dryRun bool) (ShareEnding, error) {
	if organizationID == "" || shareID == "" {
		return ShareEnding{}, errors.New("metis: EndPersonShare needs an organization ID and a share ID")
	}
	path := organizationPath(organizationID, "/people-shares/"+url.PathEscape(shareID))
	if dryRun {
		path += "?dry_run=true"
	}
	var out ShareEnding
	err := c.do(ctx, http.MethodDelete, path, nil, &out)
	return out, err
}
