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
