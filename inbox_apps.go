package metis

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// InboxApp is a key an organization gives one third-party app, such as an HR
// portal or a chat bot, to show its people their tasks and let them act. One
// key acts for many people: each call names the person with
// [Client.ActingAs]. The key itself is never listed; Prefix tells keys apart.
type InboxApp struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Prefix string `json:"prefix"`
	// AllPeople lets the app act for anybody active in the organization.
	// Otherwise only for people in Units, and in the units inside them when
	// IncludeInside is set.
	AllPeople     bool     `json:"all_people"`
	Units         []string `json:"units,omitempty"`
	IncludeInside bool     `json:"include_inside"`
	// CanClaim lets it claim and release tasks; CanComplete lets it
	// complete them. Reading the person's inbox is always allowed.
	CanClaim    bool       `json:"can_claim"`
	CanComplete bool       `json:"can_complete"`
	CreatedBy   string     `json:"created_by,omitempty"`
	CreatedAt   time.Time  `json:"created_at,omitzero"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	RevokedAt   *time.Time `json:"revoked_at,omitempty"`
}

// InboxAppDraft is a new inbox app as an administrator describes it.
type InboxAppDraft struct {
	Name          string     `json:"name"`
	AllPeople     bool       `json:"all_people"`
	Units         []string   `json:"units,omitempty"`
	IncludeInside bool       `json:"include_inside"`
	CanClaim      bool       `json:"can_claim"`
	CanComplete   bool       `json:"can_complete"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
}

// CreateInboxApp makes an inbox app for the organization the client acts in
// and returns it with its key, shown this once: store it where the app reads
// it, and pass it to [WithInboxAppKey] there. It needs an administrator of
// the organization and an engine with inbox apps; an older engine answers
// 404 ([IsNotFound]).
//
// An app with neither AllPeople nor Units acts for nobody, and is refused
// with 400 ([IsInvalid]).
func (c *Client) CreateInboxApp(ctx context.Context, draft InboxAppDraft) (*InboxApp, string, error) {
	if strings.TrimSpace(draft.Name) == "" {
		return nil, "", errors.New("metis: CreateInboxApp needs a name — say which app the key is for")
	}
	return c.madeInboxApp(ctx, "/api/v1/inbox-apps", draft)
}

// RotateInboxApp makes a second key for an app, with the same settings and
// the end date given (nil for none). The old key keeps working until it is
// revoked with [Client.RevokeInboxApp], so the app can move over first.
func (c *Client) RotateInboxApp(ctx context.Context, appID string, expiresAt *time.Time) (*InboxApp, string, error) {
	if appID == "" {
		return nil, "", errors.New("metis: RotateInboxApp needs an app ID")
	}
	body := map[string]any{}
	if expiresAt != nil {
		body["expires_at"] = expiresAt
	}
	return c.madeInboxApp(ctx, "/api/v1/inbox-apps/"+url.PathEscape(appID)+"/rotate", body)
}

func (c *Client) madeInboxApp(ctx context.Context, path string, body any) (*InboxApp, string, error) {
	var out struct {
		App   *InboxApp `json:"app"`
		Token string    `json:"token"`
	}
	if err := c.do(ctx, http.MethodPost, path, body, &out); err != nil {
		return nil, "", err
	}
	if out.App == nil || out.Token == "" {
		return nil, "", errors.New("metis: the server made no inbox app key")
	}
	return out.App, out.Token, nil
}

// ListInboxApps returns the organization's inbox apps, revoked ones
// included, never their keys.
func (c *Client) ListInboxApps(ctx context.Context) ([]InboxApp, error) {
	var out struct {
		Apps []InboxApp `json:"apps"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/inbox-apps", nil, &out)
	return out.Apps, err
}

// RevokeInboxApp stops an inbox app's key working, at once.
func (c *Client) RevokeInboxApp(ctx context.Context, appID string) error {
	if appID == "" {
		return errors.New("metis: RevokeInboxApp needs an app ID")
	}
	return c.do(ctx, http.MethodDelete, "/api/v1/inbox-apps/"+url.PathEscape(appID), nil, nil)
}

// PersonalKeyPolicy is how an organization lets its people make their own API
// keys ([Client.CreatePersonAPIKey]): at all, and for how many days at most
// (7, 14 or 30).
type PersonalKeyPolicy struct {
	KeysOn    bool       `json:"keys_on"`
	MaxDays   int        `json:"max_days"`
	UpdatedBy string     `json:"updated_by,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// GetPersonalKeyPolicy returns the organization's rule for its people's own
// keys. One that never set it has keys on, 30 days at most. It needs an
// administrator of the organization.
func (c *Client) GetPersonalKeyPolicy(ctx context.Context) (*PersonalKeyPolicy, error) {
	var out struct {
		Policy *PersonalKeyPolicy `json:"policy"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v1/inbox-apps/personal-keys", nil, &out); err != nil {
		return nil, err
	}
	if out.Policy == nil {
		return nil, errors.New("metis: the server answered without a policy")
	}
	return out.Policy, nil
}

// SetPersonalKeyPolicy turns the organization's people's own keys on or off
// and sets how many days one lives at most: 7, 14 or 30. A shorter limit
// brings forward the end of every key already made; off stops every key at
// once, until keys are turned on again.
func (c *Client) SetPersonalKeyPolicy(ctx context.Context, keysOn bool, maxDays int) (*PersonalKeyPolicy, error) {
	if maxDays != 7 && maxDays != 14 && maxDays != 30 {
		return nil, errors.New("metis: SetPersonalKeyPolicy takes 7, 14 or 30 days")
	}
	var out struct {
		Policy *PersonalKeyPolicy `json:"policy"`
	}
	if err := c.do(ctx, http.MethodPut, "/api/v1/inbox-apps/personal-keys",
		map[string]any{"keys_on": keysOn, "max_days": maxDays}, &out); err != nil {
		return nil, err
	}
	if out.Policy == nil {
		return nil, errors.New("metis: the server answered without a policy")
	}
	return out.Policy, nil
}

// ForwardTask offers a task to several people and units at once: it leaves
// whoever held it, and anybody named, or in a unit named, may claim it. people
// are usernames, units are unit (group) names; at most 50 in all. reason is
// required and kept on the task's history.
//
// It needs an administrator, and an engine with
// POST /api/v1/tasks/{id}/forward; an older one answers 404 ([IsNotFound]).
// A closed task, a task waiting to be handed back, or somebody the step
// cannot go to (deactivated, or barred by separation of duties) is refused
// with the reason, and nothing changes.
func (c *Client) ForwardTask(ctx context.Context, taskID string, people, units []string, reason string) error {
	if taskID == "" {
		return errors.New("metis: ForwardTask needs a task ID")
	}
	if len(people)+len(units) == 0 {
		return errors.New("metis: ForwardTask needs at least one person or unit to offer the task to")
	}
	if strings.TrimSpace(reason) == "" {
		return errors.New("metis: ForwardTask needs a reason — it is kept on the task's history")
	}
	return c.do(ctx, http.MethodPost, "/api/v1/tasks/"+url.PathEscape(taskID)+"/forward",
		map[string]any{"people": people, "units": units, "reason": reason}, nil)
}
