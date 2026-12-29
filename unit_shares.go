package metis

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"
)

// UnitRef names one of an organization's units.
type UnitRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// UnitShare lets another organization give work to everybody in one of an
// organization's units, the units inside it included. Once the other
// organization accepts, each person who joins the unit is shared and each who
// leaves stops being shared.
type UnitShare struct {
	ID         string          `json:"id"`
	Unit       UnitRef         `json:"unit"`
	From       OrganizationRef `json:"from"`
	To         OrganizationRef `json:"to"`
	SharedBy   string          `json:"shared_by"`
	SharedAt   time.Time       `json:"shared_at"`
	AcceptedBy string          `json:"accepted_by,omitempty"`
	// AcceptedAt is nil while the share waits for the other organization.
	AcceptedAt *time.Time `json:"accepted_at,omitempty"`
	// People counts the home organization's people in the unit now.
	People int `json:"people"`
	// NotShared is who in the unit the share does not reach, and why.
	NotShared []UnitShareGap `json:"not_shared,omitempty"`
}

// Accepted reports whether the other organization took the share.
func (s UnitShare) Accepted() bool { return s.AcceptedAt != nil }

// UnitShareGap is somebody in a shared unit the share does not reach: the
// other organization already has somebody of their username.
type UnitShareGap struct {
	Person PersonRef `json:"person"`
	Reason string    `json:"reason"`
}

// UnitShares is an organization's unit shares, both ways.
type UnitShares struct {
	Outgoing []UnitShare `json:"outgoing"`
	Incoming []UnitShare `json:"incoming"`
}

// UnitShareEnding is what ending a unit share takes from the organization it
// was made with.
type UnitShareEnding struct {
	Share UnitShare `json:"share"`
	// People counts who stops being shared. Anyone also shared on their own
	// stays shared.
	People int `json:"people"`
	// Groups counts the receiving organization's unit memberships that go.
	Groups int `json:"groups"`
	// Projects counts the places on its projects' lists that go.
	Projects int `json:"projects"`
	// Applied is false for a dry run.
	Applied bool `json:"applied"`
}

// ShareUnit shares one of the organization's units with another
// organization. Nobody is shared until that organization accepts. It needs
// an administrator of the sharing organization.
func (c *Client) ShareUnit(ctx context.Context, organizationID, unitID, toOrganizationID string) (UnitShare, error) {
	if organizationID == "" || unitID == "" || toOrganizationID == "" {
		return UnitShare{}, errors.New("metis: ShareUnit needs an organization ID, a unit ID and the organization to share with")
	}
	body := struct {
		To string `json:"organization_id"`
	}{To: toOrganizationID}
	var out struct {
		Share UnitShare `json:"share"`
	}
	err := c.do(ctx, http.MethodPost, organizationPath(organizationID, "/people-groups/"+url.PathEscape(unitID)+"/shares"), body, &out)
	return out.Share, err
}

// ListUnitShares lists the units an organization shares with others and the
// units others share with it, accepted or waiting.
func (c *Client) ListUnitShares(ctx context.Context, organizationID string) (UnitShares, error) {
	if organizationID == "" {
		return UnitShares{}, errors.New("metis: ListUnitShares needs an organization ID")
	}
	var out UnitShares
	err := c.do(ctx, http.MethodGet, organizationPath(organizationID, "/unit-shares"), nil, &out)
	return out, err
}

// AcceptUnitShare takes a unit share another organization made with this
// one, and shares everybody in the unit. Only the receiving organization can
// accept.
func (c *Client) AcceptUnitShare(ctx context.Context, organizationID, shareID string) (UnitShare, error) {
	if organizationID == "" || shareID == "" {
		return UnitShare{}, errors.New("metis: AcceptUnitShare needs an organization ID and a share ID")
	}
	var out struct {
		Share UnitShare `json:"share"`
	}
	err := c.do(ctx, http.MethodPost, organizationPath(organizationID, "/unit-shares/"+url.PathEscape(shareID)+"/accept"), nil, &out)
	return out.Share, err
}

// EndUnitShare ends a unit share from either side. With dryRun it changes
// nothing and reports what ending it would take.
func (c *Client) EndUnitShare(ctx context.Context, organizationID, shareID string, dryRun bool) (UnitShareEnding, error) {
	if organizationID == "" || shareID == "" {
		return UnitShareEnding{}, errors.New("metis: EndUnitShare needs an organization ID and a share ID")
	}
	path := organizationPath(organizationID, "/unit-shares/"+url.PathEscape(shareID))
	if dryRun {
		path += "?dry_run=true"
	}
	var out UnitShareEnding
	err := c.do(ctx, http.MethodDelete, path, nil, &out)
	return out, err
}
