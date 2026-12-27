package metis

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// RenameOrganizationGroup gives a group a new name and returns it as it is
// now. The old name becomes one of its FormerNames: a process naming it is
// still offered to the group, and the group's open tasks move to the new
// name. A name another group has, or had, is refused.
func (c *Client) RenameOrganizationGroup(ctx context.Context, organizationID, groupID, name string) (OrganizationGroup, error) {
	if name == "" {
		return OrganizationGroup{}, errors.New("metis: RenameOrganizationGroup needs a name")
	}
	return c.ChangeOrganizationGroup(ctx, organizationID, groupID, GroupChange{Name: &name})
}

// ForgetGroupFormerName lets one of a group's former names go. Processes
// naming it then reach nobody, and another group can be given it. A name
// that is not one of the group's is not found.
func (c *Client) ForgetGroupFormerName(ctx context.Context, organizationID, groupID, name string) error {
	if organizationID == "" || groupID == "" || name == "" {
		return errors.New("metis: ForgetGroupFormerName needs an organization ID, a group ID and a name")
	}
	path := "/people-groups/" + url.PathEscape(groupID) + "/former-names/" + url.PathEscape(name)
	return c.do(ctx, http.MethodDelete, organizationPath(organizationID, path), nil, nil)
}

// ForgetPersonFormerName lets one of a person's former usernames go.
// Processes naming it then reach nobody, and somebody else can be given it.
// A name that is not one of the person's is not found.
func (c *Client) ForgetPersonFormerName(ctx context.Context, organizationID, personID, name string) error {
	if organizationID == "" || personID == "" || name == "" {
		return errors.New("metis: ForgetPersonFormerName needs an organization ID, a person ID and a name")
	}
	path := "/people/" + url.PathEscape(personID) + "/former-names/" + url.PathEscape(name)
	return c.do(ctx, http.MethodDelete, organizationPath(organizationID, path), nil, nil)
}
