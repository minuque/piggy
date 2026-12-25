package session

import (
	"encoding/json"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func extSnapshot(id string, ext *gateway.ExtensionUISnapshot) gateway.SessionSnapshot {
	return gateway.SessionSnapshot{ID: id, Phase: "idle", ExtensionUI: ext}
}

func TestExtensionDialogsFollowSnapshotWithoutDuplicates(t *testing.T) {
	h := NewHub(nil, "", HubHooks{})
	h.ActiveSessionID = "s1"
	dialog := gateway.ExtensionUIRequest{ID: "d1", Method: "select", Title: "Pick", Options: []string{"a", "b"}}

	h.HandleExtensionUIRequest("s1", dialog)
	h.ApplySessionSnapshot(extSnapshot("s1", &gateway.ExtensionUISnapshot{Dialogs: []gateway.ExtensionUIRequest{dialog}}))
	h.HandleExtensionUIRequest("s1", dialog)
	if len(h.ExtDialogs) != 1 {
		t.Fatalf("dialogs = %d, want 1", len(h.ExtDialogs))
	}

	h.ApplySessionSnapshot(extSnapshot("s1", nil))
	if len(h.ExtDialogs) != 0 {
		t.Fatalf("dialog survived a snapshot without it: %+v", h.ExtDialogs)
	}
}

func TestAnsweredExtensionDialogStaysClosedOnStaleSnapshot(t *testing.T) {
	h := NewHub(nil, "", HubHooks{})
	h.ActiveSessionID = "s1"
	dialog := gateway.ExtensionUIRequest{ID: "d1", Method: "confirm", Title: "Go?"}
	stale := extSnapshot("s1", &gateway.ExtensionUISnapshot{Dialogs: []gateway.ExtensionUIRequest{dialog}})

	h.ApplySessionSnapshot(stale)
	h.RespondExtDialog(&h.ExtDialogs[0], gateway.ExtensionUIResponse{ID: "d1"})
	h.ApplySessionSnapshot(stale)
	if len(h.ExtDialogs) != 0 {
		t.Fatalf("answered dialog came back: %+v", h.ExtDialogs)
	}

	h.ApplySessionSnapshot(extSnapshot("s1", nil))
	h.HandleExtensionUIRequest("s1", gateway.ExtensionUIRequest{ID: "d2", Method: "input", Title: "Name"})
	if len(h.ExtDialogs) != 1 || h.ExtDialogs[0].Request.ID != "d2" {
		t.Fatalf("new dialog missing: %+v", h.ExtDialogs)
	}
}

func TestSnapshotRestoresAndClearsExtensionState(t *testing.T) {
	h := NewHub(nil, "", HubHooks{})
	h.ActiveSessionID = "s1"
	snap := extSnapshot("s1", &gateway.ExtensionUISnapshot{
		Statuses: map[string]string{"git": "main"},
		Widgets:  []gateway.ExtensionUIWidget{{Key: "todo", Lines: []string{"1 left"}}},
	})
	snap.ExtensionsOutdated = true

	h.ApplySessionSnapshot(snap)
	if h.ExtStatus["git"] != "main" || len(h.ExtWidgets) != 1 || !h.ExtensionsOutdated {
		t.Fatalf("state not restored: %+v %+v %v", h.ExtStatus, h.ExtWidgets, h.ExtensionsOutdated)
	}

	h.ApplySessionSnapshot(extSnapshot("s1", nil))
	if len(h.ExtStatus) != 0 || len(h.ExtWidgets) != 0 || h.ExtensionsOutdated {
		t.Fatalf("state not cleared after reload: %+v %+v %v", h.ExtStatus, h.ExtWidgets, h.ExtensionsOutdated)
	}
}

func TestSetEditorTextInsertAppendsToDraft(t *testing.T) {
	draft := "hello"
	h := NewHub(nil, "", HubHooks{ReadDraft: func() string { return draft }})
	h.ActiveSessionID = "s1"

	h.HandleExtensionUIRequest("s1", gateway.ExtensionUIRequest{Method: "set_editor_text", Text: " world", Mode: "insert"})
	if h.Draft != "hello world" {
		t.Fatalf("insert draft = %q", h.Draft)
	}
	h.HandleExtensionUIRequest("s1", gateway.ExtensionUIRequest{Method: "set_editor_text", Text: "new"})
	if h.Draft != "new" {
		t.Fatalf("replace draft = %q", h.Draft)
	}
}

func TestExtensionMessageCarriesPiggyUiCardInTimeline(t *testing.T) {
	raw := `{
		"id": "card-1",
		"role": "system",
		"timestamp": 1000,
		"event": {
			"kind": "extension_message",
			"customType": "pr-check",
			"content": [],
			"card": {
				"version": 1,
				"kind": "kv_card",
				"title": "PR 预检摘要",
				"badge": "通过",
				"tone": "success",
				"items": [{"label": "单测", "value": "3.4s", "tone": "info"}],
				"detail": "12 passed"
			}
		}
	}`
	var item gateway.TranscriptItem
	if err := json.Unmarshal([]byte(raw), &item); err != nil {
		t.Fatalf("unmarshal card item: %v", err)
	}
	rows := BuildTimelineRows([]gateway.TranscriptItem{item}, nil, nil, false, false, false)
	if len(rows) != 1 || rows[0].Role != "extension" || rows[0].ExtCard == nil {
		t.Fatalf("expected extension card row, got: %+v", rows)
	}
	if rows[0].ExtCard.Kind != "kv_card" || len(rows[0].ExtCard.Items) != 1 || rows[0].ExtCard.Items[0].Tone != "info" {
		t.Fatalf("unexpected ExtCard: %+v", rows[0].ExtCard)
	}
}
