package metis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// ProcessDraft is work on a process that is saved but not deployed. Saving a
// draft runs nothing and starts no version: [Client.ImportDefinition] and the
// designer's Deploy do that. A project keeps one draft per process key, and a
// process may have a draft and a live version at the same time.
type ProcessDraft struct {
	ID         string `json:"id"`
	ProjectID  string `json:"project_id"`
	ProcessKey string `json:"process_key"`
	Name       string `json:"name"`
	// Revision counts the saves. Pass it back to [Client.SaveProcessDraft]
	// so a save made by someone else since you read the draft is refused
	// instead of overwritten.
	Revision int64 `json:"revision"`
	// SavedBy is the display name of whoever saved it last.
	SavedBy string `json:"saved_by"`
	// Content is the designer's canvas, as the designer wrote it. It is
	// empty in what [Client.ListProcessDrafts] and [Client.SaveProcessDraft]
	// return; [Client.GetProcessDraft] fills it.
	Content   json.RawMessage `json:"content,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// ListProcessDrafts returns a project's drafts, most recently saved first,
// without their content. It needs the designer or admin role.
func (c *Client) ListProcessDrafts(ctx context.Context, projectID string) ([]ProcessDraft, error) {
	if projectID == "" {
		return nil, errors.New("metis: ListProcessDrafts needs a project ID")
	}
	var out struct {
		Drafts []ProcessDraft `json:"drafts"`
	}
	err := c.do(ctx, http.MethodGet, draftsPath(projectID, ""), nil, &out)
	return out.Drafts, err
}

// GetProcessDraft returns one process's draft with its content. A process
// with no draft is refused, which [IsNotFound] reports.
func (c *Client) GetProcessDraft(ctx context.Context, projectID, processKey string) (*ProcessDraft, error) {
	if projectID == "" || processKey == "" {
		return nil, errors.New("metis: GetProcessDraft needs a project ID and a process key")
	}
	var out struct {
		Draft ProcessDraft `json:"draft"`
	}
	if err := c.do(ctx, http.MethodGet, draftsPath(projectID, processKey), nil, &out); err != nil {
		return nil, err
	}
	return &out.Draft, nil
}

// SaveProcessDraftRequest is what [Client.SaveProcessDraft] stores.
type SaveProcessDraftRequest struct {
	// Name is the process's display name; empty means the process key.
	Name string `json:"name"`
	// Revision is the draft's revision as you last read it, or 0 to start a
	// draft for a process that has none.
	Revision int64 `json:"revision"`
	// Content is a JSON object, at most just under 2 MiB.
	Content json.RawMessage `json:"content"`
}

// SaveProcessDraft stores a process's draft and returns it, without its
// content, at its new revision.
//
// A save is refused with a conflict, which [IsConflict] reports, when the
// draft moved on since Revision: someone else saved it, or it was deployed or
// discarded. Read it again with [Client.GetProcessDraft] rather than saving
// over their work. It needs the designer or admin role.
func (c *Client) SaveProcessDraft(ctx context.Context, projectID, processKey string, req SaveProcessDraftRequest) (*ProcessDraft, error) {
	if projectID == "" || processKey == "" {
		return nil, errors.New("metis: SaveProcessDraft needs a project ID and a process key")
	}
	if len(req.Content) == 0 {
		return nil, errors.New("metis: SaveProcessDraft needs content")
	}
	var out struct {
		Draft ProcessDraft `json:"draft"`
	}
	if err := c.do(ctx, http.MethodPut, draftsPath(projectID, processKey), req, &out); err != nil {
		return nil, err
	}
	return &out.Draft, nil
}

// DeleteProcessDraft discards a process's draft. Deployed versions are not
// touched. A revision above zero discards the draft only if it is still at
// that revision and is refused with a conflict otherwise; zero discards
// whatever is there. Discarding a process with no draft succeeds.
func (c *Client) DeleteProcessDraft(ctx context.Context, projectID, processKey string, revision int64) error {
	if projectID == "" || processKey == "" {
		return errors.New("metis: DeleteProcessDraft needs a project ID and a process key")
	}
	path := draftsPath(projectID, processKey)
	if revision > 0 {
		path += "?" + url.Values{"revision": {strconv.FormatInt(revision, 10)}}.Encode()
	}
	return c.do(ctx, http.MethodDelete, path, nil, nil)
}

func draftsPath(projectID, processKey string) string {
	path := fmt.Sprintf("/api/v1/projects/%s/process-drafts", url.PathEscape(projectID))
	if processKey != "" {
		path += "/" + url.PathEscape(processKey)
	}
	return path
}
