package metis

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// The kinds of value a [PersonField] holds.
const (
	PersonFieldText   = "text"
	PersonFieldChoice = "choice"
	PersonFieldYesNo  = "yes_no"
	// PersonFieldPerson holds the username of another person in the
	// project, such as Reports to.
	PersonFieldPerson = "person"
	// PersonFieldNumber holds a number, such as a spending limit: rules
	// test it with MatchAbove, MatchBelow and MatchBetween.
	PersonFieldNumber = "number"
)

// Who may read the values of a [PersonField].
const (
	VisibleToEveryone  = "everyone"
	VisibleToDesigners = "designers"
	VisibleToAdmins    = "admins"
	VisibleToRoles     = "roles"
)

// FieldVisibility says who may read a field's values. Only an administrator
// may change it.
type FieldVisibility struct {
	// Who is one of the VisibleTo constants; empty means everyone.
	Who string `json:"who,omitempty"`
	// Roles may read the values, for VisibleToRoles.
	Roles []string `json:"roles,omitempty"`
	// ShowInMatches puts the values in the words that say who a task was
	// offered to and why; off, those say "hidden".
	ShowInMatches bool `json:"show_in_matches,omitempty"`
}

// StarterVariable is the variable a run keeps who started it in, as they
// were when it started: "username", "display_name", "teams" and each person
// field by its key. The engine writes it from the caller's sign-in; a start,
// message, signal or task completion that sends it is refused.
const StarterVariable = "starter"

// PersonField is one fact an organization keeps about its People: a
// department, a location, a grade. The organization's projects share it. A
// process refers to it by Key, which cannot change once the field exists.
type PersonField struct {
	// OrganizationID is the organization whose field it is. Set by the
	// engine; ignored when saving.
	OrganizationID string `json:"organization_id,omitempty"`
	Key            string `json:"key"`
	Label          string `json:"label"`
	// Kind is one of the PersonField kind constants. It cannot change once
	// the field exists.
	Kind string `json:"kind"`
	// Options is what a choice field allows, in order: "at or above
	// Manager" reads the order.
	Options []string `json:"options,omitempty"`
	// Position is where the field is shown among the others, from 1.
	Position int `json:"position,omitempty"`
	// Visibility is who may read the values. Nil when saving keeps what the
	// field has.
	Visibility *FieldVisibility `json:"visibility,omitempty"`
}

// ListPersonFields lists the person fields of the project's organization in
// the order they are shown. It needs an engine with GET /api/v1/person-fields; an older one
// answers 404 ([IsNotFound]).
func (c *Client) ListPersonFields(ctx context.Context, projectID string) ([]PersonField, error) {
	if projectID == "" {
		return nil, errors.New("metis: ListPersonFields needs a project ID")
	}
	var out struct {
		Fields []PersonField `json:"fields"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/person-fields?"+url.Values{"project_id": {projectID}}.Encode(), nil, &out)
	return out.Fields, err
}

// SavePersonField defines a field of the project's organization, or changes
// the label, options or place of the one with its key. It needs the designer
// role or above.
//
//	_, err := client.SavePersonField(ctx, projectID, metis.PersonField{
//		Key: "grade", Label: "Grade", Kind: metis.PersonFieldChoice,
//		Options: []string{"Staff", "Supervisor", "Manager"},
//	})
func (c *Client) SavePersonField(ctx context.Context, projectID string, field PersonField) (PersonField, error) {
	if projectID == "" || field.Key == "" {
		return PersonField{}, errors.New("metis: SavePersonField needs a project ID and a field key")
	}
	var out struct {
		Field PersonField `json:"field"`
	}
	err := c.do(ctx, http.MethodPut, personFieldPath(projectID, field.Key), field, &out)
	return out.Field, err
}

// DeletePersonField removes a field of the project's organization and every
// person's value for it.
func (c *Client) DeletePersonField(ctx context.Context, projectID, key string) error {
	if projectID == "" || key == "" {
		return errors.New("metis: DeletePersonField needs a project ID and a field key")
	}
	return c.do(ctx, http.MethodDelete, personFieldPath(projectID, key), nil, nil)
}

// SetParticipantFields sets or clears a person's field values (an empty
// value clears one) and returns all of their values as they now are. Values
// are checked against the fields: a choice must be one of its options, and
// a key the project has no field for is refused. It needs the designer role
// or above; a person never sets their own.
func (c *Client) SetParticipantFields(ctx context.Context, projectID, participantID string, values map[string]string) (map[string]string, error) {
	if projectID == "" || participantID == "" {
		return nil, errors.New("metis: SetParticipantFields needs a project ID and a participant ID")
	}
	body := struct {
		Fields map[string]string `json:"fields"`
	}{Fields: values}
	var out struct {
		Fields map[string]string `json:"fields"`
	}
	path := "/api/v1/participants/" + url.PathEscape(participantID) + "/fields?" + url.Values{"project_id": {projectID}}.Encode()
	err := c.do(ctx, http.MethodPut, path, body, &out)
	return out.Fields, err
}

// ListOrganizationPersonFields lists an organization's person fields, which
// all its projects share, in the order they are shown. It needs an engine
// with GET /api/v1/organizations/{id}/person-fields; an older one answers 404
// ([IsNotFound]).
func (c *Client) ListOrganizationPersonFields(ctx context.Context, organizationID string) ([]PersonField, error) {
	if organizationID == "" {
		return nil, errors.New("metis: ListOrganizationPersonFields needs an organization ID")
	}
	var out struct {
		Fields []PersonField `json:"fields"`
	}
	err := c.do(ctx, http.MethodGet, organizationFieldPath(organizationID, ""), nil, &out)
	return out.Fields, err
}

// SaveOrganizationPersonField is [Client.SavePersonField] for an
// organization named directly.
func (c *Client) SaveOrganizationPersonField(ctx context.Context, organizationID string, field PersonField) (PersonField, error) {
	if organizationID == "" || field.Key == "" {
		return PersonField{}, errors.New("metis: SaveOrganizationPersonField needs an organization ID and a field key")
	}
	field.OrganizationID = ""
	var out struct {
		Field PersonField `json:"field"`
	}
	err := c.do(ctx, http.MethodPut, organizationFieldPath(organizationID, field.Key), field, &out)
	return out.Field, err
}

// DeleteOrganizationPersonField is [Client.DeletePersonField] for an
// organization named directly.
func (c *Client) DeleteOrganizationPersonField(ctx context.Context, organizationID, key string) error {
	if organizationID == "" || key == "" {
		return errors.New("metis: DeleteOrganizationPersonField needs an organization ID and a field key")
	}
	return c.do(ctx, http.MethodDelete, organizationFieldPath(organizationID, key), nil, nil)
}

func organizationFieldPath(organizationID, key string) string {
	path := "/api/v1/organizations/" + url.PathEscape(organizationID) + "/person-fields"
	if key != "" {
		path += "/" + url.PathEscape(key)
	}
	return path
}

func personFieldPath(projectID, key string) string {
	return "/api/v1/person-fields/" + url.PathEscape(key) + "?" + url.Values{"project_id": {projectID}}.Encode()
}

// Starter is who started a run, as the run recorded them when it started.
type Starter struct {
	Username    string
	DisplayName string
	Teams       []string
	// Fields are their person-field values by key.
	Fields map[string]string
}

// Starter reads the run's starter variable. ok is false when the run
// records nobody: one started by a timer, a message, an app key, or on an
// engine older than person fields.
func (i Instance) Starter() (starter Starter, ok bool) {
	held, isMap := i.Variables[StarterVariable].(map[string]any)
	if !isMap {
		return Starter{}, false
	}
	starter.Fields = map[string]string{}
	for key, value := range held {
		switch key {
		case "username":
			starter.Username, _ = value.(string)
		case "display_name":
			starter.DisplayName, _ = value.(string)
		case "teams":
			teams, _ := value.([]any)
			for _, team := range teams {
				if name, isText := team.(string); isText {
					starter.Teams = append(starter.Teams, name)
				}
			}
		default:
			if text, isText := value.(string); isText {
				starter.Fields[key] = text
			}
		}
	}
	return starter, starter.Username != ""
}
