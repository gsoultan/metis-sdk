package metis

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// The parts a person can have in one of an organization's groups.
const (
	// GroupRoleMember is somebody in the group.
	GroupRoleMember = "member"
	// GroupRoleHead leads it. A group can have more than one head.
	GroupRoleHead = "head"
)

// OrganizationGroup is one of an organization's groups: a division,
// department, team or any kind the organization uses. Groups nest.
type OrganizationGroup struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Kind is a label such as Division, Department or Team. Empty for none.
	Kind string `json:"kind,omitempty"`
	// ParentID is the group this one sits in; empty at the top.
	ParentID string `json:"parent_id,omitempty"`
	// ProjectID is the project the group was made in; empty for a group made
	// for the whole organization.
	ProjectID string `json:"project_id,omitempty"`
	// Members counts the people in the group itself, not in groups inside it.
	Members int         `json:"members"`
	Heads   []PersonRef `json:"heads"`
	// FormerNames are the names the group had before it was renamed. A
	// process naming one still reaches the group, until it is forgotten with
	// [Client.ForgetGroupFormerName].
	FormerNames []string `json:"former_names,omitempty"`
}

// SharedLink is what an organization recorded to find somebody another
// organization shares with it: its own ID and email for them, and who
// linked them, when and through which import ("import (csv)", "sync from HR
// database"). LinkedAt is nil until an import recorded either.
type SharedLink struct {
	ExternalID string     `json:"external_id,omitempty"`
	Email      string     `json:"email,omitempty"`
	LinkedAt   *time.Time `json:"linked_at,omitempty"`
	LinkedBy   string     `json:"linked_by,omitempty"`
	LinkedVia  string     `json:"linked_via,omitempty"`
}

// PositionsElsewhere is a person's place in an organization their home
// shares them with: that organization's ID and email for them and their
// positions there. Whom those positions report to is left out.
type PositionsElsewhere struct {
	Organization OrganizationRef  `json:"organization"`
	ExternalID   string           `json:"external_id,omitempty"`
	Email        string           `json:"email,omitempty"`
	Positions    []PersonPosition `json:"positions"`
}

// GroupChange is a change to a group's name, where it sits or what kind it
// is. A nil field is left as it is; set at most one of ParentID and ToTop to
// move it.
type GroupChange struct {
	// Name renames the group. The old name is kept as a former name, so
	// processes naming it still reach the group.
	Name *string `json:"name,omitempty"`
	// Kind sets the kind; an empty string clears it.
	Kind *string `json:"kind,omitempty"`
	// ParentID moves the group inside another one.
	ParentID string `json:"parent_id,omitempty"`
	// ToTop moves the group to the top.
	ToTop bool `json:"to_top,omitempty"`
}

// NewGroup is a group to make for the whole organization.
type NewGroup struct {
	// Name is what a process names in its candidate groups. No other group
	// of the organization may have it.
	Name        string `json:"name"`
	Kind        string `json:"kind,omitempty"`
	Description string `json:"description,omitempty"`
	// ParentID is the group it sits in; empty for the top.
	ParentID string `json:"parent_id,omitempty"`
}

// GroupMember is a person's position in one group.
type GroupMember struct {
	Person PersonRef `json:"person"`
	// Role is GroupRoleMember or GroupRoleHead.
	Role string `json:"role"`
	// Main says this is the person's main group: the one "the starter's
	// department" means. A person has at most one in an organization.
	Main bool `json:"main"`
	// Title is the person's title in this position, such as Accountant.
	Title string `json:"title,omitempty"`
	// ReportsTo is who the person reports to in this position.
	ReportsTo *PersonRef `json:"reports_to,omitempty"`
	// ValidFrom and ValidUntil bound when the position is held; nil for no
	// bound.
	ValidFrom  *time.Time `json:"valid_from,omitempty"`
	ValidUntil *time.Time `json:"valid_until,omitempty"`
	// Held says the person holds the position now. One past ValidUntil is
	// still listed but no longer counts for who does a task.
	Held bool `json:"held"`
}

// Position is what a person's place in a group is set to by
// [Client.SetOrganizationGroupPosition].
type Position struct {
	// Role is GroupRoleMember or GroupRoleHead; empty for a member.
	Role string `json:"role,omitempty"`
	// Main makes this the person's only main group in the organization.
	Main  bool   `json:"main"`
	Title string `json:"title,omitempty"`
	// ReportsToID is the ID of the person they report to here: another
	// person of the organization, never themselves.
	ReportsToID string     `json:"reports_to_id,omitempty"`
	ValidFrom   *time.Time `json:"valid_from,omitempty"`
	ValidUntil  *time.Time `json:"valid_until,omitempty"`
}

// PersonPosition is one position a person holds, as the organization's
// people list shows it.
type PersonPosition struct {
	GroupID    string     `json:"group_id"`
	GroupName  string     `json:"group_name"`
	Head       bool       `json:"head"`
	Main       bool       `json:"main"`
	Title      string     `json:"title,omitempty"`
	ReportsTo  *PersonRef `json:"reports_to,omitempty"`
	ValidFrom  *time.Time `json:"valid_from,omitempty"`
	ValidUntil *time.Time `json:"valid_until,omitempty"`
	Held       bool       `json:"held"`
	// FromDirectory marks a position a directory sync gave: the next sync
	// moves or ends it.
	FromDirectory bool `json:"from_directory,omitempty"`
}

// OrganizationPerson is one of an organization's people with the groups they
// are in.
type OrganizationPerson struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name,omitempty"`
	Email       string `json:"email,omitempty"`
	ExternalID  string `json:"external_id,omitempty"`
	Active      bool   `json:"active"`
	// ProjectID is the project the person was made in. It is empty for a
	// person another organization shares.
	ProjectID string `json:"project_id,omitempty"`
	// Groups are the IDs of the groups the person is in; MainGroup is the one
	// marked main, if any.
	Groups    []string `json:"groups"`
	MainGroup string   `json:"main_group,omitempty"`
	// Positions are the positions the person holds in the organization's
	// groups, by group name.
	Positions []PersonPosition `json:"positions"`
	// Roles are the work roles the person holds, by name.
	Roles []string `json:"roles"`
	// SharedFrom is set for a person whose home is another organization that
	// shares them with this one.
	SharedFrom *OrganizationRef `json:"shared_from,omitempty"`
	// ReportsTo is who the person reports to in their main position, the
	// manager a rule means by "the starter's manager"; nil for nobody.
	ReportsTo *PersonRef `json:"reports_to,omitempty"`
	// Projects are the organization's projects that can give the person
	// work, as each project's people scope says. Engines before the release
	// that adds it leave it empty.
	Projects []Project `json:"projects"`
	// Fields are the person's values for the organization's person fields,
	// keyed by the field's key, such as "grade". Values of a field the
	// caller may not read are left out. For a person another organization
	// shares they are the values this organization keeps for them, never
	// their home's.
	Fields map[string]string `json:"fields,omitempty"`
	// FormerNames are the usernames the person had before an import or a
	// sync renamed them. A process naming one still reaches them, until it is
	// forgotten with [Client.ForgetPersonFormerName].
	FormerNames []string `json:"former_names,omitempty"`
	// Link is, for a person another organization shares, what this
	// organization recorded to find them. Nil for its own people.
	Link *SharedLink `json:"link,omitempty"`
	// Elsewhere are, for the organization's own people, their places in the
	// organizations it shares them with, read only. Only their home sees
	// them.
	Elsewhere []PositionsElsewhere `json:"elsewhere,omitempty"`
}

// DuplicatePeople is a set of an organization's person records that are
// probably one person, made once in each of several projects.
type DuplicatePeople struct {
	// Reason is the strongest thing they share: "external_id", "username" or
	// "email".
	Reason string `json:"reason"`
	// Conflicts names what the records disagree on: "username", "email",
	// "external_id", "display_name" or "field:<key>".
	Conflicts []string          `json:"conflicts"`
	People    []DuplicatePerson `json:"people"`
}

// DuplicatePerson is one record of a [DuplicatePeople] set.
type DuplicatePerson struct {
	PersonRef
	Email      string `json:"email,omitempty"`
	ExternalID string `json:"external_id,omitempty"`
	ProjectID  string `json:"project_id"`
}

// ListOrganizationPeopleOptions selects one page of an organization's
// people.
type ListOrganizationPeopleOptions struct {
	// Search keeps the people whose username, display name or email contains
	// it, ignoring case.
	Search string
	// Page is 1-based. Zero means the first page.
	Page int
	// PageSize is how many people per page. Zero means the server's default.
	PageSize int
}

func organizationPath(organizationID string, rest string) string {
	return "/api/v1/organizations/" + url.PathEscape(organizationID) + rest
}

// ListOrganizationGroups returns every group of an organization, by name.
func (c *Client) ListOrganizationGroups(ctx context.Context, organizationID string) ([]OrganizationGroup, error) {
	if organizationID == "" {
		return nil, errors.New("metis: ListOrganizationGroups needs an organization ID")
	}
	var out struct {
		Groups []OrganizationGroup `json:"groups"`
	}
	err := c.do(ctx, http.MethodGet, organizationPath(organizationID, "/people-groups"), nil, &out)
	return out.Groups, err
}

// CreateOrganizationGroup makes a group that belongs to the organization and
// no one project, so every project of it can name the group. A name any of
// the organization's groups already has is refused.
func (c *Client) CreateOrganizationGroup(ctx context.Context, organizationID string, group NewGroup) (OrganizationGroup, error) {
	if organizationID == "" {
		return OrganizationGroup{}, errors.New("metis: CreateOrganizationGroup needs an organization ID")
	}
	if group.Name == "" {
		return OrganizationGroup{}, errors.New("metis: CreateOrganizationGroup needs a name")
	}
	var out struct {
		Group OrganizationGroup `json:"group"`
	}
	err := c.do(ctx, http.MethodPost, organizationPath(organizationID, "/people-groups"), group, &out)
	return out.Group, err
}

// DeleteOrganizationGroup removes one of the organization's groups. The
// groups inside it move up and its memberships end. It is refused while a
// project's people scope gives work to the group or a task waiting to be
// claimed is offered to it.
func (c *Client) DeleteOrganizationGroup(ctx context.Context, organizationID, groupID string) error {
	if organizationID == "" || groupID == "" {
		return errors.New("metis: DeleteOrganizationGroup needs an organization ID and a group ID")
	}
	return c.do(ctx, http.MethodDelete, organizationPath(organizationID, "/people-groups/"+url.PathEscape(groupID)), nil, nil)
}

// ChangeOrganizationGroup renames a group, moves it or sets its kind, and
// returns it as it is now. A move that would put a group inside itself, or deeper than the
// server allows, is refused.
func (c *Client) ChangeOrganizationGroup(ctx context.Context, organizationID, groupID string, change GroupChange) (OrganizationGroup, error) {
	if organizationID == "" || groupID == "" {
		return OrganizationGroup{}, errors.New("metis: ChangeOrganizationGroup needs an organization ID and a group ID")
	}
	var out struct {
		Group OrganizationGroup `json:"group"`
	}
	err := c.do(ctx, http.MethodPatch, organizationPath(organizationID, "/people-groups/"+url.PathEscape(groupID)), change, &out)
	return out.Group, err
}

// OrganizationGroupMembers lists the people in one group, by username.
func (c *Client) OrganizationGroupMembers(ctx context.Context, organizationID, groupID string) ([]GroupMember, error) {
	if organizationID == "" || groupID == "" {
		return nil, errors.New("metis: OrganizationGroupMembers needs an organization ID and a group ID")
	}
	var out struct {
		Members []GroupMember `json:"members"`
	}
	err := c.do(ctx, http.MethodGet, organizationPath(organizationID, "/people-groups/"+url.PathEscape(groupID)+"/members"), nil, &out)
	return out.Members, err
}

// SetOrganizationGroupMember puts a person in a group as a member or a head,
// or changes their part in it. With main, the group becomes their only main
// group in the organization.
func (c *Client) SetOrganizationGroupMember(ctx context.Context, organizationID, groupID, personID, role string, main bool) error {
	if organizationID == "" || groupID == "" || personID == "" {
		return errors.New("metis: SetOrganizationGroupMember needs an organization ID, a group ID and a person ID")
	}
	return c.SetOrganizationGroupPosition(ctx, organizationID, groupID, personID, Position{Role: role, Main: main})
}

// SetOrganizationGroupPosition puts a person in a group, or changes their
// position in it: role, main, title, who they report to and when they hold
// it. Every field is set as given, so an empty title clears it.
func (c *Client) SetOrganizationGroupPosition(ctx context.Context, organizationID, groupID, personID string, position Position) error {
	if organizationID == "" || groupID == "" || personID == "" {
		return errors.New("metis: SetOrganizationGroupPosition needs an organization ID, a group ID and a person ID")
	}
	if position.Role == "" {
		position.Role = GroupRoleMember
	}
	if position.ReportsToID != "" && position.ReportsToID == personID {
		return errors.New("metis: a person cannot report to themselves")
	}
	return c.do(ctx, http.MethodPut, organizationPath(organizationID, "/people-groups/"+url.PathEscape(groupID)+"/members/"+url.PathEscape(personID)), position, nil)
}

// RemoveOrganizationGroupMember takes a person out of a group. Not being in
// it is not an error.
func (c *Client) RemoveOrganizationGroupMember(ctx context.Context, organizationID, groupID, personID string) error {
	if organizationID == "" || groupID == "" || personID == "" {
		return errors.New("metis: RemoveOrganizationGroupMember needs an organization ID, a group ID and a person ID")
	}
	return c.do(ctx, http.MethodDelete, organizationPath(organizationID, "/people-groups/"+url.PathEscape(groupID)+"/members/"+url.PathEscape(personID)), nil, nil)
}

// ListOrganizationPeople returns one page of an organization's people, by
// username, with the groups each is in.
func (c *Client) ListOrganizationPeople(ctx context.Context, organizationID string, opts ListOrganizationPeopleOptions) ([]OrganizationPerson, PageInfo, error) {
	if organizationID == "" {
		return nil, PageInfo{}, errors.New("metis: ListOrganizationPeople needs an organization ID")
	}
	query := url.Values{"page": {fmt.Sprint(max(opts.Page, 1))}}
	if opts.PageSize > 0 {
		query.Set("page_size", fmt.Sprint(opts.PageSize))
	}
	if opts.Search != "" {
		query.Set("q", opts.Search)
	}
	var out struct {
		People []OrganizationPerson `json:"people"`
		PageInfo
	}
	err := c.do(ctx, http.MethodGet, organizationPath(organizationID, "/people?"+query.Encode()), nil, &out)
	return out.People, out.PageInfo, err
}

// FindDuplicatePeople lists the sets of an organization's person records
// that are probably one person. It changes nothing.
func (c *Client) FindDuplicatePeople(ctx context.Context, organizationID string) ([]DuplicatePeople, error) {
	if organizationID == "" {
		return nil, errors.New("metis: FindDuplicatePeople needs an organization ID")
	}
	var out struct {
		Duplicates []DuplicatePeople `json:"duplicates"`
	}
	err := c.do(ctx, http.MethodGet, organizationPath(organizationID, "/people/duplicates"), nil, &out)
	return out.Duplicates, err
}

// DeleteOrganizationPerson removes a person from the organization, and so
// from every project and group. It is the one way to delete a person:
// removing them from a project only takes them off that project.
func (c *Client) DeleteOrganizationPerson(ctx context.Context, organizationID, personID string) error {
	if organizationID == "" || personID == "" {
		return errors.New("metis: DeleteOrganizationPerson needs an organization ID and a person ID")
	}
	return c.do(ctx, http.MethodDelete, organizationPath(organizationID, "/people/"+url.PathEscape(personID)), nil, nil)
}

// UnlinkSharedPerson forgets the organization's own ID and email for
// somebody another organization shares with it, and who linked them, so its
// next import asks again whether a row is them. They stay on its projects,
// in its groups and with its field values. An administrator's to do.
func (c *Client) UnlinkSharedPerson(ctx context.Context, organizationID, personID string) error {
	if organizationID == "" || personID == "" {
		return errors.New("metis: UnlinkSharedPerson needs an organization ID and a person ID")
	}
	return c.do(ctx, http.MethodDelete, organizationPath(organizationID, "/people/"+url.PathEscape(personID)+"/link"), nil, nil)
}

// PeopleMerge names records that are one person: Keep stays, and the records
// in Merge are folded into it. They must all have Keep's username.
type PeopleMerge struct {
	Keep  string   `json:"keep"`
	Merge []string `json:"merge"`
}

// PeopleMergeResult says what a merge does, or did.
type PeopleMergeResult struct {
	Kept   PersonRef   `json:"kept"`
	Merged []PersonRef `json:"merged"`
	// Filled names what the kept record had empty and takes from a merged
	// one: "display_name", "email", "external_id", "password" or
	// "field:<key>".
	Filled []string `json:"filled"`
	// Dropped names what a merged record had that differs from the kept one
	// and is not kept. Merging loses these values.
	Dropped []string `json:"dropped"`
	// Projects counts the projects that now list the kept record.
	Projects int `json:"projects"`
	// Groups counts the group memberships moved to the kept record.
	Groups int `json:"groups"`
	// Devices and APIKeys count the sign-in devices and API keys moved.
	Devices int `json:"devices"`
	APIKeys int `json:"api_keys"`
	// Applied is false for a dry run.
	Applied bool `json:"applied"`
}

// MergeOrganizationPeople folds records that are one person into the one to
// keep. With dryRun it changes nothing and reports what the merge would do,
// so it can be shown before it is made. Later imports of a merged record
// land on the kept one.
func (c *Client) MergeOrganizationPeople(ctx context.Context, organizationID string, merge PeopleMerge, dryRun bool) (PeopleMergeResult, error) {
	if organizationID == "" || merge.Keep == "" || len(merge.Merge) == 0 {
		return PeopleMergeResult{}, errors.New("metis: MergeOrganizationPeople needs an organization ID, a record to keep and records to merge")
	}
	path := organizationPath(organizationID, "/people/merge")
	if dryRun {
		path += "?dry_run=true"
	}
	var out PeopleMergeResult
	err := c.do(ctx, http.MethodPost, path, merge, &out)
	return out, err
}
