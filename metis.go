package metis

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// Client talks to one metis server as one authenticated principal.
//
// It is safe for concurrent use. The zero value is not usable; construct with
// NewClient.
type Client struct {
	baseURL string
	http    *http.Client

	retry RetryPolicy

	mu    sync.RWMutex
	token string
	orgID string
	// me is who the token signs in, once known: from Login, or read on
	// first use by CurrentUser. A new token forgets it.
	me *User
	// person is set when the token is a person's (from LoginPerson or
	// WithPersonToken): the task calls then go to the People routes.
	person bool
	// actAs names the person an inbox app's key acts for, sent on every
	// request. Set by ActingAs.
	actAs string
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient replaces the underlying HTTP client — for custom TLS,
// proxies, or instrumentation. A nil client is ignored and the default kept.
//
// The replacement's own Timeout is what bounds each request from then on. One
// left at zero waits on a wedged server for as long as the caller's context
// allows, so give it one, or pass contexts with deadlines.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) {
		if h != nil {
			c.http = h
		}
	}
}

// WithToken supplies a token obtained elsewhere, instead of calling Login.
// Useful when the token comes from a secret store rather than a password.
//
// For a program the token is its organization's integration API key
// (`mik_…`), which an administrator of the organization makes in the web app
// under the organization's API keys tab. A staff sign-in token works too, until
// it expires. A person's own key (`mpk_…`) goes to [WithPersonToken] instead:
// sent with WithToken, the staff routes refuse it.
func WithToken(token string) Option {
	return func(c *Client) { c.token = token; c.person = false }
}

// WithPersonToken uses a person's API key (see [Client.CreatePersonAPIKey]).
// The task calls, [Client.Inbox], [Client.GetTask], [Client.ClaimTask],
// [Client.UnclaimTask] and [Client.CompleteTask], then work as that person,
// as they do after [Client.LoginPerson].
func WithPersonToken(key string) Option {
	return func(c *Client) { c.token = key; c.person = true }
}

// WithInboxAppKey supplies an inbox app's key (`mib_…`), which an
// organization's administrator makes with [Client.CreateInboxApp]. One key
// acts for many people, one at a time: the client it makes reaches nothing
// until [Client.ActingAs] names who each call is for.
//
//	app := metis.NewClient(baseURL, metis.WithInboxAppKey(os.Getenv("METIS_INBOX_APP_KEY")))
//	tasks, err := app.ActingAs("ada@example.com").Inbox(ctx)
func WithInboxAppKey(key string) Option {
	return func(c *Client) { c.token = key; c.person = true }
}

// ActingAs returns a client that acts for the named person with this
// client's inbox app key: their person id, username or email. It sends the
// name in the Metis-Act-As header on every request, and the server signs the
// request in as that person, so the inbox, claim, release and complete calls
// work their tasks with their rights and no more. The returned client shares
// this one's connection; this client is left as it was.
//
// The server refuses with 403 ([IsUnauthorized]) a name that matches nobody
// in the organization, two people (use the person id), somebody deactivated,
// or somebody outside the units the app was limited to. It needs an engine
// with inbox apps.
func (c *Client) ActingAs(who string) *Client {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return &Client{
		baseURL: c.baseURL,
		http:    c.http,
		retry:   c.retry,
		token:   c.token,
		orgID:   c.orgID,
		person:  true,
		actAs:   who,
	}
}

// signedInAsPerson says whether the client's token is a person's.
func (c *Client) signedInAsPerson() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.person
}

// maxResponseBytes caps how much of one response body is read.
const maxResponseBytes = 8 << 20

// defaultTimeout bounds every request. Without it a wedged server holds the
// caller's goroutine forever, and integrations inherit the outage.
const defaultTimeout = 30 * time.Second

// NewClient builds a client for the Metis at baseURL, e.g.
// "https://bpm.example.com".
//
// baseURL is either metis-server's address, the one people open the web app
// on, or the engine's own API address. Both answer the same API: every call
// this client makes is under /api/v1, which metis-server forwards to the
// engine unchanged, Authorization and X-Organization-ID included.
//
// The /api/v1 prefix is added by the client. A baseURL that already ends in
// /api/v1, as an API address copied from elsewhere often does, is read as the
// address in front of it rather than doubled.
func NewClient(baseURL string, opts ...Option) *Client {
	c := &Client{
		baseURL: trimBaseURL(baseURL),
		http:    &http.Client{Timeout: defaultTimeout},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// actAsHeader names the person an inbox app's request acts for.
const actAsHeader = "Metis-Act-As"

// apiPrefix is where the whole API lives, on the engine and on metis-server.
const apiPrefix = "/api/v1"

// trimBaseURL drops trailing slashes and a trailing /api/v1, so both
// "https://bpm.example.com/" and "https://bpm.example.com/api/v1" name the
// same Metis and no request goes to /api/v1/api/v1.
func trimBaseURL(baseURL string) string {
	trimmed := strings.TrimRight(baseURL, "/")
	return strings.TrimRight(strings.TrimSuffix(trimmed, apiPrefix), "/")
}

// APIError is a non-2xx answer from the server, carrying the HTTP status and
// the server's message.
//
// Reach for the predicates below rather than comparing StatusCode yourself —
// they say what the status means here, and "unauthorized" is two codes:
//
//	switch {
//	case metis.IsNotFound(err):     // gone, or never yours
//	case metis.IsUnauthorized(err): // token missing, expired, or not allowed
//	case metis.IsInvalid(err):      // your request was wrong; retrying will not help
//	case metis.IsConflict(err):     // someone changed it since you read it
//	case metis.IsServerError(err):  // the engine faltered; worth retrying
//	}
type APIError struct {
	// StatusCode is the HTTP status. The server uses 400, 401, 403, 404, 409
	// and 500; 409 only refuses a save that would overwrite newer work.
	StatusCode int
	// Message is the server's own explanation, or the response text when the
	// answer was not the usual JSON — a proxy's error page, say.
	Message string
	// RetryAfter is how long the answer asked the caller to wait before trying
	// again, read from its Retry-After header. Zero when it did not say.
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	return fmt.Sprintf("metis: server returned %d: %s", e.StatusCode, e.Message)
}

// statusIs reports whether err is an APIError with one of the given statuses.
func statusIs(err error, statuses ...int) bool {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	return slices.Contains(statuses, apiErr.StatusCode)
}

// IsNotFound reports whether err is the server saying a resource does not
// exist — which, under tenant scoping, is also what "not yours" looks like.
// Another organization's instance is a 404 and not a 403, deliberately: a 403
// would confirm that it exists.
func IsNotFound(err error) bool {
	return statusIs(err, http.StatusNotFound)
}

// IsConflict reports whether err is the server refusing a change because what
// it would change moved on since the caller read it, such as a process draft
// someone else saved. Read it again before retrying.
func IsConflict(err error) bool {
	return statusIs(err, http.StatusConflict)
}

// IsUnauthorized reports whether err means the token is missing, expired, or
// not allowed to do this. It covers both 401 and 403, because from a caller's
// side the fix is the same one: authenticate again, or ask for the right.
func IsUnauthorized(err error) bool {
	return statusIs(err, http.StatusUnauthorized, http.StatusForbidden)
}

// IsInvalid reports whether the server rejected the request as the caller's own
// mistake — a malformed ID, a missing field, a process key that is not
// deployed. Retrying the same request will fail the same way; fix the call.
func IsInvalid(err error) bool {
	return statusIs(err, http.StatusBadRequest)
}

// IsServerError reports whether the engine itself faltered (any 5xx). Unlike
// the others this one is worth retrying, with a delay — it is the failure that
// may simply not be there a second time.
//
// It is deliberately false for a transport failure, which is not an answer from
// the server at all. To retry both, check this or a network error:
//
//	if metis.IsServerError(err) || !errors.As(err, new(*metis.APIError)) {
//		// no answer, or a bad one: try again later
//	}
func IsServerError(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode >= 500
}

// Login authenticates with a username and password and stores the token on
// the client for every later call.
//
// A server that asks staff for a code from an authenticator app answers a
// correct password with a [*SecondFactorError] rather than a session; the
// error matches [ErrSecondFactorRequired]. Pass its Challenge and the code
// to [Client.LoginWithCode]. Programs that run unattended use their
// organization's integration API key instead, with [WithToken], and are never
// asked for a code.
func (c *Client) Login(ctx context.Context, username, password string) error {
	var out signInAnswer
	err := c.do(ctx, http.MethodPost, "/api/v1/login", map[string]string{
		"username": username,
		"password": password,
	}, &out)
	if err != nil {
		return err
	}
	return c.keepSession(out)
}

// SetOrganization selects which of the caller's organizations later requests
// act in. Only needed for accounts that belong to more than one — the server
// validates the choice against the caller's actual memberships.
func (c *Client) SetOrganization(organizationID string) {
	c.mu.Lock()
	c.orgID = organizationID
	c.mu.Unlock()
}

// do runs one JSON request. in may be nil for no body; out may be nil to
// discard the response body. A read is sent again as the client's
// [RetryPolicy] allows; anything else is sent once.
func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	var encoded []byte
	if in != nil {
		var err error
		encoded, err = json.Marshal(in)
		if err != nil {
			return fmt.Errorf("metis: encode request: %w", err)
		}
	}

	attempts := 1
	if method == http.MethodGet {
		attempts = max(c.retry.Attempts, 1)
	}
	for attempt := 1; ; attempt++ {
		err := c.send(ctx, method, path, encoded, out)
		if err == nil || attempt >= attempts || !retryable(ctx, err) {
			return err
		}
		if err := sleep(ctx, c.retry.delay(attempt, err)); err != nil {
			return err
		}
	}
}

// send runs one attempt of a request. encoded is the JSON body, nil for none.
func (c *Client) send(ctx context.Context, method, path string, encoded []byte, out any) error {
	var body io.Reader
	if encoded != nil {
		body = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("metis: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if encoded != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	c.mu.RLock()
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if c.orgID != "" {
		req.Header.Set("X-Organization-ID", c.orgID)
	}
	if c.actAs != "" {
		req.Header.Set(actAsHeader, c.actAs)
	}
	c.mu.RUnlock()

	resp, err := c.http.Do(req)
	if err != nil {
		return &transportError{err: fmt.Errorf("metis: %s %s: %w", method, path, err)}
	}
	defer resp.Body.Close()

	// Bounded read: an error page should not become an unbounded allocation.
	// One byte past the cap is read so an oversized body can be told apart
	// from one that is exactly the cap.
	payload, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return &transportError{err: fmt.Errorf("metis: read response: %w", err)}
	}

	if resp.StatusCode >= 400 {
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    serverMessage(payload),
			RetryAfter: retryAfter(resp.Header.Get("Retry-After"), time.Now()),
		}
	}
	if len(payload) > maxResponseBytes {
		// A cut-off body decodes as "unexpected end of JSON input", which reads
		// like a server bug. Say what happened, and what to do about it.
		return fmt.Errorf("metis: %s %s: response is larger than %d MiB and was not read; ask for a smaller page", method, path, maxResponseBytes>>20)
	}
	if out == nil || len(payload) == 0 {
		return nil
	}
	if err := json.Unmarshal(payload, out); err != nil {
		return fmt.Errorf("metis: decode response: %w", err)
	}
	return nil
}

// serverMessage extracts the server's {"error": "..."} body, falling back to
// the raw text so a proxy's HTML error page is still visible, just truncated.
func serverMessage(payload []byte) string {
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(payload, &body); err == nil && body.Error != "" {
		return body.Error
	}
	text := strings.TrimSpace(string(payload))
	if len(text) > 300 {
		text = text[:300] + "…"
	}
	if text == "" {
		return "(no body)"
	}
	return text
}
