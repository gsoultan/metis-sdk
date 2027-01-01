package metis

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// People are the members of a project's own directory: the employees,
// customers or suppliers a process hands work to, as opposed to the Users who
// run Metis. A person signs in to one project, sees only the tasks the
// process gives them, and works those tasks through routes of their own under
// /api/v1/people/. A People token is refused everywhere else, as a User's
// token is refused there.
//
// Two ways in:
//
//   - [Client.LoginPerson], with the person's project, username and password.
//   - One of the person's API keys, made with [Client.CreatePersonAPIKey] and
//     passed to [WithPersonToken]. This is how a person's own system works their
//     tasks for them. A key works tasks; it cannot make or revoke keys.
//
// Everything here needs a Metis server newer than **v0.5.0**, and People
// sign-in has to be switched on there (METIS_PEOPLE_TOKEN_KEY). An older
// server has none of these routes: it answers 404 ([IsNotFound]) to a User's
// token, and 401 ([IsUnauthorized]) to a request with no token it knows,
// which is every People sign-in.
//
// A Person is one of them, as the server knows them once they have signed in.
type Person struct {
	ID          string `json:"id"`
	ProjectID   string `json:"project_id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name,omitempty"`
	Email       string `json:"email,omitempty"`
}

// PersonSession is what signing a person in gives back.
type PersonSession struct {
	Person Person
	// ExpiresAt is when the token stops working. Sign in again after it.
	ExpiresAt time.Time
}

// LoginPerson signs a person in to their project and stores the token on the
// client for every later call, as [Client.Login] does for a User.
//
// The client then speaks as that person: the People calls work, and the rest
// of the API refuses the token. Use a separate client for each.
func (c *Client) LoginPerson(ctx context.Context, projectID, username, password string) (*PersonSession, error) {
	if projectID == "" {
		return nil, errors.New("metis: LoginPerson needs a project ID — a person belongs to one project's directory")
	}
	var out struct {
		Person    *Person   `json:"person"`
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	err := c.do(ctx, http.MethodPost, "/api/v1/people/login", map[string]string{
		"project_id": projectID,
		"username":   username,
		"password":   password,
	}, &out)
	if err != nil {
		return nil, err
	}
	if out.Token == "" || out.Person == nil {
		return nil, errors.New("metis: the person sign-in answered without a token")
	}

	c.mu.Lock()
	c.token = out.Token
	c.person = true
	c.me = nil
	c.mu.Unlock()
	return &PersonSession{Person: *out.Person, ExpiresAt: out.ExpiresAt}, nil
}

// CurrentPerson returns who the client's token signs in, as the directory has
// them now. It works with an API key as well as with a sign-in.
func (c *Client) CurrentPerson(ctx context.Context) (*Person, error) {
	var out struct {
		Person Person `json:"person"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v1/people/me", nil, &out); err != nil {
		return nil, err
	}
	return &out.Person, nil
}

// ListPersonTasks returns a page of the signed-in person's work: the tasks
// they hold and the ones they may take. Who they are is the token's, never
// an argument.
//
// Deprecated: use [Client.Inbox], which works as the person once the client
// signs in with [Client.LoginPerson] or [WithPersonToken].
func (c *Client) ListPersonTasks(ctx context.Context, page PageOptions) ([]UserTask, *PageInfo, error) {
	return c.ListPersonProjectTasks(ctx, "", page)
}

// PersonProject is a project that gives the signed-in person work: their
// home project, another project of their organization that picked them, or
// a project of an organization they are shared with.
type PersonProject struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	Organization OrganizationRef `json:"organization"`
	// Home is the project the person signs in to.
	Home bool `json:"home,omitempty"`
	// Open counts the tasks they hold there or are offered.
	Open int `json:"open"`
	// Email is where that organization's mail to them goes: the address it
	// recorded for them when it is one that shares them, else their own.
	// Empty from engines before the release that adds it.
	Email string `json:"email,omitempty"`
}

// TaskReason is why a task is in the signed-in person's inbox.
type TaskReason struct {
	// ByName says the task names them: it is theirs, or offered to them by
	// name.
	ByName bool `json:"by_name,omitempty"`
	// Positions are their positions in the units the task is offered to,
	// in the task's own organization.
	Positions []TaskPosition `json:"positions,omitempty"`
}

// TaskPosition is a position the person holds in a unit: "Board of
// Commissioners, head, Chair".
type TaskPosition struct {
	GroupID   string `json:"group_id"`
	GroupName string `json:"group_name"`
	// Kind is the unit's label: Division, Committee, Board.
	Kind  string `json:"kind,omitempty"`
	Head  bool   `json:"head,omitempty"`
	Title string `json:"title,omitempty"`
}

// PersonInbox is a page of the signed-in person's work in one project, with
// why each task is theirs.
type PersonInbox struct {
	Tasks []UserTask
	// Because is why each task is theirs, by task ID. Empty from engines
	// before the release that adds it.
	Because map[string]TaskReason
	Page    *PageInfo
}

// ListPersonProjects returns every project that gives the signed-in person
// work, home first, with how many open tasks each holds for them. Engines
// before the release that adds it answer 404 ([IsNotFound]).
func (c *Client) ListPersonProjects(ctx context.Context) ([]PersonProject, error) {
	var out struct {
		Projects []PersonProject `json:"projects"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/people/projects", nil, &out)
	return out.Projects, err
}

// ListPersonProjectTasks returns a page of the signed-in person's work in
// one of the projects [Client.ListPersonProjects] lists; "" is their home
// project. A project that gives them no work answers 404 ([IsNotFound]).
// Reading, claiming and completing a task by its ID works whichever of those
// projects it is in.
func (c *Client) ListPersonProjectTasks(ctx context.Context, projectID string, page PageOptions) ([]UserTask, *PageInfo, error) {
	path := "/api/v1/people/tasks"
	query := page.query()
	if projectID != "" {
		if query == nil {
			query = url.Values{}
		}
		query.Set("project_id", projectID)
	}
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	// This route writes the page's numbers beside the tasks rather than
	// under "page", as the other listings do.
	var out struct {
		Tasks    []UserTask `json:"tasks"`
		Total    int64      `json:"total"`
		Page     int        `json:"page"`
		PageSize int        `json:"page_size"`
		HasMore  bool       `json:"has_more"`
	}
	if err := c.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, nil, err
	}
	info := &PageInfo{Total: out.Total, Page: out.Page, PageSize: out.PageSize, HasMore: out.HasMore}
	return out.Tasks, info, nil
}

// ListPersonInbox is [Client.ListPersonProjectTasks] with why each task is
// theirs: it names them, or it was offered to a unit they hold a position in.
func (c *Client) ListPersonInbox(ctx context.Context, projectID string, page PageOptions) (*PersonInbox, error) {
	path := "/api/v1/people/tasks"
	query := page.query()
	if projectID != "" {
		if query == nil {
			query = url.Values{}
		}
		query.Set("project_id", projectID)
	}
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	var out struct {
		Tasks    []UserTask            `json:"tasks"`
		Because  map[string]TaskReason `json:"because"`
		Total    int64                 `json:"total"`
		Page     int                   `json:"page"`
		PageSize int                   `json:"page_size"`
		HasMore  bool                  `json:"has_more"`
	}
	if err := c.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return &PersonInbox{
		Tasks: out.Tasks, Because: out.Because,
		Page: &PageInfo{Total: out.Total, Page: out.Page, PageSize: out.PageSize, HasMore: out.HasMore},
	}, nil
}

// GetPersonTask returns one of the signed-in person's tasks. A task that is
// not theirs to see answers 404 ([IsNotFound]), as one that does not exist
// does.
//
// Deprecated: use [Client.GetTask], which works as the person once the client
// signs in with [Client.LoginPerson] or [WithPersonToken].
func (c *Client) GetPersonTask(ctx context.Context, taskID string) (*UserTask, error) {
	if taskID == "" {
		return nil, errors.New("metis: GetPersonTask needs a task ID")
	}
	var out struct {
		Task *UserTask `json:"task"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v1/people/tasks/"+url.PathEscape(taskID), nil, &out); err != nil {
		return nil, err
	}
	if out.Task == nil {
		return nil, fmt.Errorf("metis: the server answered for task %s without the task", taskID)
	}
	return out.Task, nil
}

// ClaimPersonTask takes a task for the signed-in person, so nobody else in
// the directory works it at the same time.
//
// Deprecated: use [Client.ClaimTask], which works as the person once the client
// signs in with [Client.LoginPerson] or [WithPersonToken].
func (c *Client) ClaimPersonTask(ctx context.Context, taskID string) error {
	return c.personTaskAction(ctx, "ClaimPersonTask", taskID, "claim", nil)
}

// ReleasePersonTask gives a task the signed-in person holds back, for
// somebody else to take.
//
// Deprecated: use [Client.UnclaimTask], which works as the person once the client
// signs in with [Client.LoginPerson] or [WithPersonToken].
func (c *Client) ReleasePersonTask(ctx context.Context, taskID string) error {
	return c.personTaskAction(ctx, "ReleasePersonTask", taskID, "release", nil)
}

// CompletePersonTask finishes a task as the signed-in person, writing the
// form's variables into the process. As with [Client.CompleteTask], only the
// variables the step's form declares may be set; anything else is refused
// with a 400 ([IsInvalid]). Pass nil when the step asks for nothing.
//
// Deprecated: use [Client.CompleteTask], which works as the person once the client
// signs in with [Client.LoginPerson] or [WithPersonToken].
func (c *Client) CompletePersonTask(ctx context.Context, taskID string, variables Variables) error {
	return c.personTaskAction(ctx, "CompletePersonTask", taskID, "complete",
		map[string]any{"variables": variables})
}

func (c *Client) personTaskAction(ctx context.Context, call, taskID, action string, body any) error {
	if taskID == "" {
		return fmt.Errorf("metis: %s needs a task ID", call)
	}
	return c.do(ctx, http.MethodPost, "/api/v1/people/tasks/"+url.PathEscape(taskID)+"/"+action, body, nil)
}

// PersonAPIKey is one of a person's API keys, as listed. The key itself is
// shown once, when it is made, and never again: what is kept here is enough to
// recognise it.
type PersonAPIKey struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Prefix is the start of the key, to tell keys apart by.
	Prefix     string     `json:"prefix"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	// ExpiresAt is when the key stops working, as it stands now: the
	// organization shortening how long keys live can bring it forward. Nil
	// from an engine older than the one where personal keys end.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// Revoked reports whether the key no longer works.
func (k PersonAPIKey) Revoked() bool { return k.RevokedAt != nil }

// ListPersonAPIKeys returns the signed-in person's API keys, revoked ones
// included. It needs the person's sign-in: an API key cannot list keys.
func (c *Client) ListPersonAPIKeys(ctx context.Context) ([]PersonAPIKey, error) {
	var out struct {
		Keys []PersonAPIKey `json:"keys"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/people/keys", nil, &out)
	return out.Keys, err
}

// CreatePersonAPIKey makes an API key for the signed-in person and returns it
// with the secret token that is the key. The token is shown this once: store
// it where the system that will use it can read it, and pass it to
// [WithPersonToken] there. It needs the person's sign-in: an API key cannot make
// another.
//
// name says which system the key is for, so the person can tell their keys
// apart and revoke the right one.
//
// From the engine release where personal keys end, the key lives as long as
// the organization allows (30 days unless it chose 7 or 14); use
// [Client.CreatePersonAPIKeyFor] for a shorter life. An organization that
// turned personal keys off answers 403 ([IsUnauthorized]).
func (c *Client) CreatePersonAPIKey(ctx context.Context, name string) (*PersonAPIKey, string, error) {
	return c.CreatePersonAPIKeyFor(ctx, name, 0)
}

// CreatePersonAPIKeyFor is [Client.CreatePersonAPIKey] for a key that lives
// days days; 0 for as long as the organization allows. More than it allows
// is refused with 400 ([IsInvalid]). An engine older than the one where
// personal keys end ignores days and makes a key that does not end.
func (c *Client) CreatePersonAPIKeyFor(ctx context.Context, name string, days int) (*PersonAPIKey, string, error) {
	if strings.TrimSpace(name) == "" {
		return nil, "", errors.New("metis: CreatePersonAPIKey needs a name — say which system the key is for")
	}
	if days < 0 {
		return nil, "", errors.New("metis: CreatePersonAPIKeyFor needs days of 0 or more")
	}
	body := map[string]any{"name": name}
	if days > 0 {
		body["days"] = days
	}
	var out struct {
		Key   *PersonAPIKey `json:"key"`
		Token string        `json:"token"`
	}
	if err := c.do(ctx, http.MethodPost, "/api/v1/people/keys", body, &out); err != nil {
		return nil, "", err
	}
	if out.Key == nil || out.Token == "" {
		return nil, "", errors.New("metis: the server made no key")
	}
	return out.Key, out.Token, nil
}

// RevokePersonAPIKey stops one of the signed-in person's API keys working, at
// once. It needs the person's sign-in.
func (c *Client) RevokePersonAPIKey(ctx context.Context, keyID string) error {
	if keyID == "" {
		return errors.New("metis: RevokePersonAPIKey needs a key ID")
	}
	return c.do(ctx, http.MethodDelete, "/api/v1/people/keys/"+url.PathEscape(keyID), nil, nil)
}

// TaskLink is what a task link mailed to a person opens: the task and who it
// is for, without anybody signing in.
type TaskLink struct {
	Task   UserTask
	Person Person
	// ExpiresAt is when the link stops working.
	ExpiresAt time.Time
}

// ReadTaskLink shows the task a task link is for, and changes nothing. token
// is the link's token. This is for a page of your own that people reach from
// the link; it needs no sign-in, and the client's own token is not used to
// decide anything.
//
// The token goes in the request body, never the address, so it stays out of
// access logs.
func (c *Client) ReadTaskLink(ctx context.Context, token string) (*TaskLink, error) {
	if token == "" {
		return nil, errors.New("metis: ReadTaskLink needs the link's token")
	}
	var out struct {
		Task      *UserTask `json:"task"`
		Person    *Person   `json:"person"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if err := c.do(ctx, http.MethodPost, "/api/v1/people/links/read", map[string]string{"token": token}, &out); err != nil {
		return nil, err
	}
	if out.Task == nil || out.Person == nil {
		return nil, errors.New("metis: the server answered the task link without its task")
	}
	return &TaskLink{Task: *out.Task, Person: *out.Person, ExpiresAt: out.ExpiresAt}, nil
}

// CompleteByTaskLink completes the task a link is for, as the link's person,
// and uses the link up. As with [Client.CompletePersonTask], only the
// variables the step's form declares may be set.
func (c *Client) CompleteByTaskLink(ctx context.Context, token string, variables Variables) error {
	if token == "" {
		return errors.New("metis: CompleteByTaskLink needs the link's token")
	}
	return c.do(ctx, http.MethodPost, "/api/v1/people/links/complete", map[string]any{
		"token":     token,
		"variables": variables,
	}, nil)
}
