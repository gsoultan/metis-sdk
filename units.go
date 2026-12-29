package metis

import "context"

// Units are the parts of an organization people sit in: divisions,
// departments and teams, each inside the one above. The server's API and the
// first releases of this package called them groups; these names are the
// ones people see, and each one is the group call of the same meaning.

// Unit is one of an organization's units.
type Unit = OrganizationGroup

// NewUnit is a unit to make at the organization level.
type NewUnit = NewGroup

// UnitChange is a new name, a move or a new kind for a unit.
type UnitChange = GroupChange

// UnitMember is a person's part in one unit.
type UnitMember = GroupMember

// The parts a person can have in a unit.
const (
	// UnitRoleMember is somebody in the unit.
	UnitRoleMember = GroupRoleMember
	// UnitRoleHead leads it. A unit can have more than one head.
	UnitRoleHead = GroupRoleHead
)

// PeopleScopeUnits is the people in the chosen units and in the units
// inside them, and the people chosen by name. Its units are in
// [PeopleScope.Groups].
const PeopleScopeUnits = PeopleScopeGroups

// ListUnits returns every unit of an organization, by name.
func (c *Client) ListUnits(ctx context.Context, organizationID string) ([]Unit, error) {
	return c.ListOrganizationGroups(ctx, organizationID)
}

// CreateUnit makes a unit that belongs to the organization and no one
// project, so every project of it can name the unit. A name any of the
// organization's units already has is refused.
func (c *Client) CreateUnit(ctx context.Context, organizationID string, unit NewUnit) (Unit, error) {
	return c.CreateOrganizationGroup(ctx, organizationID, unit)
}

// ChangeUnit renames a unit, moves it or sets its kind, and returns it as it
// is now.
func (c *Client) ChangeUnit(ctx context.Context, organizationID, unitID string, change UnitChange) (Unit, error) {
	return c.ChangeOrganizationGroup(ctx, organizationID, unitID, change)
}

// DeleteUnit removes one of the organization's units. The units inside it
// move up and its memberships end. It is refused while a project gives work
// to the unit or a task waiting to be claimed is offered to it.
func (c *Client) DeleteUnit(ctx context.Context, organizationID, unitID string) error {
	return c.DeleteOrganizationGroup(ctx, organizationID, unitID)
}

// UnitMembers lists the people in one unit, by username.
func (c *Client) UnitMembers(ctx context.Context, organizationID, unitID string) ([]UnitMember, error) {
	return c.OrganizationGroupMembers(ctx, organizationID, unitID)
}

// SetUnitPosition puts a person in a unit, or changes their position in it:
// role, main, title, who they report to and when they hold it.
func (c *Client) SetUnitPosition(ctx context.Context, organizationID, unitID, personID string, position Position) error {
	return c.SetOrganizationGroupPosition(ctx, organizationID, unitID, personID, position)
}

// RemoveUnitMember takes a person out of a unit. Not being in it is not an
// error.
func (c *Client) RemoveUnitMember(ctx context.Context, organizationID, unitID, personID string) error {
	return c.RemoveOrganizationGroupMember(ctx, organizationID, unitID, personID)
}

// RenameUnit renames a unit and keeps its old name as a former name, so
// processes that name it still reach it.
func (c *Client) RenameUnit(ctx context.Context, organizationID, unitID, name string) (Unit, error) {
	return c.RenameOrganizationGroup(ctx, organizationID, unitID, name)
}

// ForgetUnitFormerName stops a unit's former name reaching it.
func (c *Client) ForgetUnitFormerName(ctx context.Context, organizationID, unitID, name string) error {
	return c.ForgetGroupFormerName(ctx, organizationID, unitID, name)
}
