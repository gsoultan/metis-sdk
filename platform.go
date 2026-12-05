package metis

import (
	"context"
	"errors"
	"fmt"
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

// NewSuperAdmin is an account the owner creates straight onto the platform
// team, in no organization: its home is Global.
type NewSuperAdmin struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name,omitempty"`
	Email       string `json:"email,omitempty"`
	Password    string `json:"password"`
}

// CreateSuperAdmin creates an account that belongs to no organization and
// makes it a super administrator, returning its id. It reaches every platform
// page and works in an organization only while assigned to it
// ([Client.AssignToOrganization]). The owner's alone.
func (c *Client) CreateSuperAdmin(ctx context.Context, account NewSuperAdmin) (string, error) {
	if account.Username == "" || account.Password == "" {
		return "", errors.New("metis: CreateSuperAdmin needs a username and a password")
	}
	var out struct {
		AccountID string `json:"account_id"`
	}
	err := c.do(ctx, http.MethodPost, "/api/v1/platform/team/accounts", account, &out)
	return out.AccountID, err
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

// OrganizationAdministrator is who the platform team makes an organization's
// administrator: an account that exists, by AccountID, or a new one made in
// the organization with Username and Password. Never both.
type OrganizationAdministrator struct {
	AccountID   string `json:"account_id,omitempty"`
	Username    string `json:"username,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
	Email       string `json:"email,omitempty"`
	Password    string `json:"password,omitempty"`
}

func (a OrganizationAdministrator) check(call string) error {
	switch {
	case a.AccountID != "" && (a.Username != "" || a.Password != "" || a.DisplayName != "" || a.Email != ""):
		return fmt.Errorf("metis: %s names an account that exists or describes a new one, not both", call)
	case a.AccountID == "" && (a.Username == "" || a.Password == ""):
		return fmt.Errorf("metis: %s needs an account ID, or a username and a password", call)
	}
	return nil
}

// CreatePlatformOrganization creates an organization with its first
// administrator, returning the organization and the administrator's account
// id. The caller does not join it. For the team.
func (c *Client) CreatePlatformOrganization(ctx context.Context, name, description string,
	admin OrganizationAdministrator) (PlatformOrganization, string, error) {
	if name == "" {
		return PlatformOrganization{}, "", errors.New("metis: CreatePlatformOrganization needs a name")
	}
	if err := admin.check("CreatePlatformOrganization"); err != nil {
		return PlatformOrganization{}, "", err
	}
	var out struct {
		Organization    PlatformOrganization `json:"organization"`
		AdministratorID string               `json:"administrator_id"`
	}
	err := c.do(ctx, http.MethodPost, "/api/v1/platform/organizations", map[string]any{
		"name": name, "description": description, "administrator": admin,
	}, &out)
	return out.Organization, out.AdministratorID, err
}

// AddOrganizationAdministrator makes an account an administrator of the
// organization without the caller joining it: a new account is made in it,
// one elsewhere joins it, and a member gains the role beside its own. Its
// other administrators are told. Returns the account id. For the team.
func (c *Client) AddOrganizationAdministrator(ctx context.Context, organizationID string,
	admin OrganizationAdministrator) (string, error) {
	if organizationID == "" {
		return "", errors.New("metis: AddOrganizationAdministrator needs an organization ID")
	}
	if err := admin.check("AddOrganizationAdministrator"); err != nil {
		return "", err
	}
	var out struct {
		AccountID string `json:"account_id"`
	}
	err := c.do(ctx, http.MethodPost,
		"/api/v1/platform/organizations/"+url.PathEscape(organizationID)+"/administrators", admin, &out)
	return out.AccountID, err
}

// DeletePlatformOrganization deletes a suspended organization that has no
// project left, with its memberships and groups. confirmName must be its name
// exactly, as the person deleting it typed it. For the team.
func (c *Client) DeletePlatformOrganization(ctx context.Context, organizationID, confirmName string) error {
	if organizationID == "" {
		return errors.New("metis: DeletePlatformOrganization needs an organization ID")
	}
	if confirmName == "" {
		return errors.New("metis: DeletePlatformOrganization needs the organization's name, typed")
	}
	return c.do(ctx, http.MethodDelete, "/api/v1/platform/organizations/"+url.PathEscape(organizationID),
		map[string]string{"confirm_name": confirmName}, nil)
}

// The usual and the longest time a platform team member is assigned to an
// organization.
const (
	PlatformAssignmentDefaultDays = 7
	PlatformAssignmentMaxDays     = 90
)

// PlatformAssignment lets a platform team member into one organization, with
// one role, until it expires or is ended.
type PlatformAssignment struct {
	ID               string     `json:"id"`
	AccountID        string     `json:"account_id"`
	Username         string     `json:"username,omitempty"`
	OrganizationID   string     `json:"organization_id"`
	OrganizationName string     `json:"organization_name,omitempty"`
	Role             string     `json:"role"`
	Reason           string     `json:"reason"`
	AssignedAt       time.Time  `json:"assigned_at"`
	ExpiresAt        time.Time  `json:"expires_at"`
	EndedAt          *time.Time `json:"ended_at,omitempty"`
}

// AssignToOrganization lets the signed-in team member into an organization
// with one built-in role, for days days (0 is the usual
// [PlatformAssignmentDefaultDays], at most [PlatformAssignmentMaxDays]). The
// reason is required: the organization's administrators are told it. While
// it is open, choose the organization with [Client.SetOrganization] or the
// X-Organization-ID header as any other. For the team.
func (c *Client) AssignToOrganization(ctx context.Context, organizationID, role, reason string, days int) (PlatformAssignment, error) {
	var out PlatformAssignment
	if organizationID == "" || role == "" || reason == "" {
		return out, errors.New("metis: AssignToOrganization needs an organization ID, a role and a reason")
	}
	body := map[string]any{"role": role, "reason": reason}
	if days != 0 {
		body["days"] = days
	}
	err := c.do(ctx, http.MethodPost, "/api/v1/platform/organizations/"+url.PathEscape(organizationID)+"/assignment", body, &out)
	return out, err
}

// EndAssignment ends the signed-in account's assignment to an organization
// before its time.
func (c *Client) EndAssignment(ctx context.Context, organizationID string) error {
	if organizationID == "" {
		return errors.New("metis: EndAssignment needs an organization ID")
	}
	return c.do(ctx, http.MethodDelete, "/api/v1/platform/organizations/"+url.PathEscape(organizationID)+"/assignment", nil, nil)
}

// ListMyAssignments is the signed-in team member's open assignments.
func (c *Client) ListMyAssignments(ctx context.Context) ([]PlatformAssignment, error) {
	return c.assignments(ctx, "/api/v1/platform/assignments")
}

// ListOrganizationAssignments is who of the team was let into an
// organization, ended or not, newest first. For the team.
func (c *Client) ListOrganizationAssignments(ctx context.Context, organizationID string) ([]PlatformAssignment, error) {
	if organizationID == "" {
		return nil, errors.New("metis: ListOrganizationAssignments needs an organization ID")
	}
	return c.assignments(ctx, "/api/v1/platform/organizations/"+url.PathEscape(organizationID)+"/assignments")
}

// ListPlatformAccess is who of the platform team was let into the
// organization the client is for. For its administrators.
func (c *Client) ListPlatformAccess(ctx context.Context) ([]PlatformAssignment, error) {
	return c.assignments(ctx, "/api/v1/organizations/platform-access")
}

func (c *Client) assignments(ctx context.Context, path string) ([]PlatformAssignment, error) {
	var out struct {
		Assignments []PlatformAssignment `json:"assignments"`
	}
	err := c.do(ctx, http.MethodGet, path, nil, &out)
	return out.Assignments, err
}

// PlatformOverview is what the platform team's landing page shows, as it
// stood at At.
type PlatformOverview struct {
	At            time.Time                   `json:"at"`
	Servers       []PlatformServer            `json:"servers"`
	Databases     []PlatformDatabase          `json:"databases"`
	Jobs          PlatformJobs                `json:"jobs"`
	Organizations []PlatformOrganizationUsage `json:"organizations"`
}

// PlatformServer is one machine that reported in.
type PlatformServer struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Address    string    `json:"address,omitempty"`
	Role       string    `json:"role"`
	Version    string    `json:"version,omitempty"`
	StartedAt  time.Time `json:"started_at"`
	LastSeenAt time.Time `json:"last_seen_at"`
}

// PlatformDatabase is the main database ("main") or an environment's (its
// id), as PostgreSQL reported it. Error says why one could not be read.
type PlatformDatabase struct {
	Name           string `json:"name"`
	SizeBytes      int64  `json:"size_bytes"`
	Connections    int64  `json:"connections"`
	MaxConnections int64  `json:"max_connections"`
	PoolInUse      int32  `json:"pool_in_use"`
	PoolSize       int32  `json:"pool_size"`
	Error          string `json:"error,omitempty"`
}

// PlatformJobs is the background work in the main database.
type PlatformJobs struct {
	Waiting            int64      `json:"waiting"`
	OldestWaitingSince *time.Time `json:"oldest_waiting_since,omitempty"`
	Running            int64      `json:"running"`
	Failed             int64      `json:"failed"`
}

// PlatformOrganizationUsage is one organization's share of the installation.
type PlatformOrganizationUsage struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Suspended        bool   `json:"suspended,omitempty"`
	Members          int64  `json:"members"`
	Administrators   int64  `json:"administrators"`
	Projects         int64  `json:"projects"`
	RunningProcesses int64  `json:"running_processes"`
	WaitingTasks     int64  `json:"waiting_tasks"`
}

// PlatformOverview reads the platform team's landing page: the servers, the
// databases, the background work and each organization's use. For the team.
func (c *Client) PlatformOverview(ctx context.Context) (PlatformOverview, error) {
	var out PlatformOverview
	err := c.do(ctx, http.MethodGet, "/api/v1/platform/overview", nil, &out)
	return out, err
}
