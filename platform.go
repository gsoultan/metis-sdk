package metis

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"
)

// The platform team runs a metis installation above every organization: its
// one owner, and the super administrators the owner adds. A place on the team
// is not a role, and no organization's administrator can grant it. Only the
// owner adds and removes super administrators, and hands the ownership on.

// The places on the platform team.
const (
	PlatformOwner      = "OWNER"
	PlatformSuperAdmin = "SUPER_ADMIN"
)

// PlatformStanding is what the signed-in account is on the platform.
type PlatformStanding struct {
	// Role is [PlatformOwner], [PlatformSuperAdmin], or empty for an account
	// that is not on the team.
	Role string `json:"role,omitempty"`
	// NamedByOperator is an account the installation's operator names in
	// METIS_PLATFORM_ADMINS, which has the owner's authority.
	NamedByOperator bool `json:"named_by_operator,omitempty"`
	// OwnershipOffered is an offer of the ownership waiting for this account
	// to accept it with [Client.AcceptPlatformOwnership].
	OwnershipOffered bool `json:"ownership_offered,omitempty"`
}

// OnTeam reports whether the account may reach the platform at all.
func (s PlatformStanding) OnTeam() bool { return s.Role != "" || s.NamedByOperator }

// PlatformTeamMember is an account's place on the platform team.
type PlatformTeamMember struct {
	AccountID          string     `json:"account_id"`
	Username           string     `json:"username"`
	DisplayName        string     `json:"display_name,omitempty"`
	Email              string     `json:"email,omitempty"`
	Role               string     `json:"role"`
	GrantedBy          string     `json:"granted_by,omitempty"`
	AddedAt            time.Time  `json:"added_at"`
	OwnershipOfferedAt *time.Time `json:"ownership_offered_at,omitempty"`
}

// PlatformStanding says what the signed-in account is on the platform. Any
// signed-in account may ask.
func (c *Client) PlatformStanding(ctx context.Context) (PlatformStanding, error) {
	var out PlatformStanding
	err := c.do(ctx, http.MethodGet, "/api/v1/platform/me", nil, &out)
	return out, err
}

// ListPlatformTeam lists the platform team, the owner first. For the team.
func (c *Client) ListPlatformTeam(ctx context.Context) ([]PlatformTeamMember, error) {
	var out struct {
		Members []PlatformTeamMember `json:"members"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/platform/team", nil, &out)
	return out.Members, err
}

// AddSuperAdmin puts an account on the platform team. The owner's alone.
func (c *Client) AddSuperAdmin(ctx context.Context, accountID string) error {
	if accountID == "" {
		return errors.New("metis: AddSuperAdmin needs an account ID")
	}
	return c.do(ctx, http.MethodPost, "/api/v1/platform/team", map[string]string{"account_id": accountID}, nil)
}

// RemoveSuperAdmin takes a super administrator off the platform team. The
// owner's alone; the owner leaves only by handing the ownership on.
func (c *Client) RemoveSuperAdmin(ctx context.Context, accountID string) error {
	if accountID == "" {
		return errors.New("metis: RemoveSuperAdmin needs an account ID")
	}
	return c.do(ctx, http.MethodDelete, "/api/v1/platform/team/"+url.PathEscape(accountID), nil, nil)
}

// OfferPlatformOwnership offers the ownership to a super administrator,
// withdrawing any offer standing. The owner's alone; it changes nothing until
// the super administrator accepts.
func (c *Client) OfferPlatformOwnership(ctx context.Context, accountID string) error {
	if accountID == "" {
		return errors.New("metis: OfferPlatformOwnership needs an account ID")
	}
	return c.do(ctx, http.MethodPost, "/api/v1/platform/ownership/offer", map[string]string{"account_id": accountID}, nil)
}

// WithdrawPlatformOwnershipOffer withdraws the offer standing. The owner's
// alone.
func (c *Client) WithdrawPlatformOwnershipOffer(ctx context.Context) error {
	return c.do(ctx, http.MethodDelete, "/api/v1/platform/ownership/offer", nil, nil)
}

// AcceptPlatformOwnership makes the signed-in account, which the ownership was
// offered to, the owner. The owner becomes a super administrator.
func (c *Client) AcceptPlatformOwnership(ctx context.Context) error {
	return c.do(ctx, http.MethodPost, "/api/v1/platform/ownership/accept", nil, nil)
}

// PlatformOrganization is an organization as the platform team sees it.
type PlatformOrganization struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	// SuspendedAt is set while the organization is suspended.
	SuspendedAt      *time.Time `json:"suspended_at,omitempty"`
	SuspendedBy      string     `json:"suspended_by,omitempty"`
	SuspensionReason string     `json:"suspension_reason,omitempty"`
}

// Suspended reports whether the platform team suspended the organization.
func (o PlatformOrganization) Suspended() bool { return o.SuspendedAt != nil }

// ListPlatformOrganizations lists every organization on the installation,
// suspended or not. For the team.
func (c *Client) ListPlatformOrganizations(ctx context.Context) ([]PlatformOrganization, error) {
	var out struct {
		Organizations []PlatformOrganization `json:"organizations"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/platform/organizations", nil, &out)
	return out.Organizations, err
}

// SuspendOrganization closes an organization and pauses its processes until
// it is reactivated: nobody works in it, its due work waits, and its external
// tasks are not offered. A worker can still finish a task it already holds.
// The reason is required, at most 1024 characters. For the team.
func (c *Client) SuspendOrganization(ctx context.Context, organizationID, reason string) error {
	if organizationID == "" {
		return errors.New("metis: SuspendOrganization needs an organization ID")
	}
	if reason == "" {
		return errors.New("metis: SuspendOrganization needs a reason")
	}
	return c.do(ctx, http.MethodPost, "/api/v1/platform/organizations/"+url.PathEscape(organizationID)+"/suspend",
		map[string]string{"reason": reason}, nil)
}

// ReactivateOrganization opens a suspended organization again; what waited
// runs. For the team.
func (c *Client) ReactivateOrganization(ctx context.Context, organizationID string) error {
	if organizationID == "" {
		return errors.New("metis: ReactivateOrganization needs an organization ID")
	}
	return c.do(ctx, http.MethodPost, "/api/v1/platform/organizations/"+url.PathEscape(organizationID)+"/reactivate", nil, nil)
}
