package metis

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// WorkRole is a role an organization gives its people for routing work,
// such as Approver or Buyer. It grants no access; a step offers work to
// the people holding it, with {Field: MatchRoles, Op: MatchIs, Value: name}.
type WorkRole struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Holders counts the people holding the role.
	Holders int `json:"holders"`
}

// WorkRoleChange renames a role or changes its description. A nil field is
// left as it is.
type WorkRoleChange struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

// ListWorkRoles returns an organization's work roles, by name.
func (c *Client) ListWorkRoles(ctx context.Context, organizationID string) ([]WorkRole, error) {
	if organizationID == "" {
		return nil, errors.New("metis: ListWorkRoles needs an organization ID")
	}
	var out struct {
		Roles []WorkRole `json:"roles"`
	}
	err := c.do(ctx, http.MethodGet, organizationPath(organizationID, "/people-roles"), nil, &out)
	return out.Roles, err
}

// CreateWorkRole makes a work role. No other role of the organization may
// have the name, in any case.
func (c *Client) CreateWorkRole(ctx context.Context, organizationID, name, description string) (WorkRole, error) {
	if organizationID == "" || name == "" {
		return WorkRole{}, errors.New("metis: CreateWorkRole needs an organization ID and a name")
	}
	var out struct {
		Role WorkRole `json:"role"`
	}
	body := map[string]string{"name": name, "description": description}
	err := c.do(ctx, http.MethodPost, organizationPath(organizationID, "/people-roles"), body, &out)
	return out.Role, err
}

// ChangeWorkRole renames a role or changes its description, and returns it
// as it is now. Tasks already offered keep their people.
func (c *Client) ChangeWorkRole(ctx context.Context, organizationID, roleID string, change WorkRoleChange) (WorkRole, error) {
	if organizationID == "" || roleID == "" {
		return WorkRole{}, errors.New("metis: ChangeWorkRole needs an organization ID and a role ID")
	}
	var out struct {
		Role WorkRole `json:"role"`
	}
	err := c.do(ctx, http.MethodPatch, organizationPath(organizationID, "/people-roles/"+url.PathEscape(roleID)), change, &out)
	return out.Role, err
}

// DeleteWorkRole removes a role and takes it from everyone holding it.
func (c *Client) DeleteWorkRole(ctx context.Context, organizationID, roleID string) error {
	if organizationID == "" || roleID == "" {
		return errors.New("metis: DeleteWorkRole needs an organization ID and a role ID")
	}
	return c.do(ctx, http.MethodDelete, organizationPath(organizationID, "/people-roles/"+url.PathEscape(roleID)), nil, nil)
}

// SetPersonWorkRoles sets the work roles a person holds in the organization,
// by name, replacing the ones they had, and returns them. Every name must be
// a role the organization made; no names takes every role away.
func (c *Client) SetPersonWorkRoles(ctx context.Context, organizationID, personID string, roles []string) ([]string, error) {
	if organizationID == "" || personID == "" {
		return nil, errors.New("metis: SetPersonWorkRoles needs an organization ID and a person ID")
	}
	if roles == nil {
		roles = []string{}
	}
	var out struct {
		Roles []string `json:"roles"`
	}
	err := c.do(ctx, http.MethodPut, organizationPath(organizationID, "/people/"+url.PathEscape(personID)+"/roles"), map[string]any{"roles": roles}, &out)
	return out.Roles, err
}
