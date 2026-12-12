package metis

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestProcessDrafts(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("GET /api/v1/projects/p-1/process-drafts", 200, `{"drafts": [{"id": "d-1", "project_id": "p-1",
		"process_key": "expense-approval", "name": "Expense approval", "revision": 3, "saved_by": "Dana"}]}`)
	f.respond("GET /api/v1/projects/p-1/process-drafts/expense-approval", 200, `{"draft": {"id": "d-1",
		"process_key": "expense-approval", "revision": 3, "content": {"format": 1, "nodes": []}}}`)
	f.respond("PUT /api/v1/projects/p-1/process-drafts/expense-approval", 200, `{"draft": {"id": "d-1",
		"process_key": "expense-approval", "revision": 4, "saved_by": "Dana"}}`)
	f.respond("DELETE /api/v1/projects/p-1/process-drafts/expense-approval", 200, `{}`)
	ctx := t.Context()

	drafts, err := client.Project("p-1").ProcessDrafts(ctx)
	if err != nil || len(drafts) != 1 || drafts[0].Revision != 3 || drafts[0].SavedBy != "Dana" {
		t.Fatalf("ProcessDrafts = %+v, %v", drafts, err)
	}

	draft, err := client.GetProcessDraft(ctx, "p-1", "expense-approval")
	if err != nil {
		t.Fatalf("GetProcessDraft: %v", err)
	}
	var canvas map[string]any
	if err := json.Unmarshal(draft.Content, &canvas); err != nil || canvas["format"] != float64(1) {
		t.Errorf("content = %s (%v)", draft.Content, err)
	}

	saved, err := client.Project("p-1").SaveProcessDraft(ctx, "expense-approval", SaveProcessDraftRequest{
		Name: "Expense approval", Revision: 3, Content: draft.Content,
	})
	if err != nil || saved.Revision != 4 {
		t.Fatalf("SaveProcessDraft = %+v, %v", saved, err)
	}
	if req := f.last(); req.Method != http.MethodPut || req.Body["revision"] != float64(3) ||
		req.Body["name"] != "Expense approval" || req.Body["content"] == nil {
		t.Errorf("save sent %s %v", req.Method, req.Body)
	}

	if err := client.DeleteProcessDraft(ctx, "p-1", "expense-approval", 4); err != nil {
		t.Fatalf("DeleteProcessDraft: %v", err)
	}
	if q := f.last().Query; q.Get("revision") != "4" {
		t.Errorf("delete query = %v", q)
	}
	if err := client.Project("p-1").DeleteProcessDraft(ctx, "expense-approval", 0); err != nil {
		t.Fatalf("DeleteProcessDraft without revision: %v", err)
	}
	if q := f.last().Query; q.Has("revision") {
		t.Errorf("delete without revision sent %v", q)
	}
}

func TestProcessDraftConflict(t *testing.T) {
	f, client := newFakeServer(t)
	f.respond("PUT /api/v1/projects/p-1/process-drafts/expense-approval", 409,
		`{"error": "Dana saved this draft at 09:12 UTC on 3 Dec, after you opened it"}`)

	_, err := client.SaveProcessDraft(t.Context(), "p-1", "expense-approval", SaveProcessDraftRequest{
		Revision: 1, Content: json.RawMessage(`{}`),
	})
	if !IsConflict(err) || IsInvalid(err) || IsNotFound(err) {
		t.Fatalf("err = %v, want a conflict", err)
	}
}

func TestProcessDraftsNeedTheirArguments(t *testing.T) {
	_, client := newFakeServer(t)
	ctx := t.Context()
	if _, err := client.ListProcessDrafts(ctx, ""); err == nil {
		t.Error("ListProcessDrafts without a project was sent")
	}
	if _, err := client.GetProcessDraft(ctx, "p-1", ""); err == nil {
		t.Error("GetProcessDraft without a key was sent")
	}
	if _, err := client.SaveProcessDraft(ctx, "p-1", "k", SaveProcessDraftRequest{}); err == nil {
		t.Error("SaveProcessDraft without content was sent")
	}
	if err := client.DeleteProcessDraft(ctx, "", "k", 0); err == nil {
		t.Error("DeleteProcessDraft without a project was sent")
	}
}
