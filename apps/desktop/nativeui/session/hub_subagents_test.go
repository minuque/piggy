package session

import (
	"slices"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func subagentMeta(id, name, outcome string, updatedAt int64, model string) gateway.SessionMetadata {
	return gateway.SessionMetadata{
		ID: id, ParentSessionID: "main", Subagent: true, SessionName: name, UpdatedAt: updatedAt,
		SubagentInfo: &gateway.SubagentInfo{Name: name, Outcome: outcome, Model: &gateway.ModelRef{Provider: "p", ID: model}},
	}
}

func subagentHub(hooks HubHooks) *Hub {
	h := NewHub(nil, "", hooks)
	failed := subagentMeta("f", "失败的", "failed", 1, "m1")
	failed.SubagentInfo.Error = "429"
	h.ApplyServerSnapshot(gateway.ServerSnapshot{
		Sessions: []gateway.SessionMetadata{
			{ID: "main", SessionName: "主会话"},
			subagentMeta("old", "归档的", "idle", 9, "m1"),
			subagentMeta("d1", "完成的", "idle", 3, "m2"),
			subagentMeta("d2", "停止的", "stopped", 4, "m1"),
			subagentMeta("r", "运行的", "failed", 2, "m1"),
			failed,
			{ID: "other", ParentSessionID: "别的会话", Subagent: true},
		},
		RunningSessions: map[string]int64{"r": 100},
	})
	h.HandleServerEvent(gateway.ServerEvent{Type: "session_archives_changed", Archives: map[string]int64{"old": 1}})
	h.ActiveSessionID = "main"
	h.ApplySessionSnapshot(gateway.SessionSnapshot{ID: "main", Phase: "idle", Attached: true, Revision: 1, Model: gateway.ModelRef{Provider: "p", ID: "m1"}})
	return h
}

func TestActiveSubagentRowsGroupByState(t *testing.T) {
	h := subagentHub(HubHooks{})
	want := []SubagentRow{
		{ID: "f", Name: "失败的", Group: SubagentFailed, Error: "429", UpdatedAt: 1},
		{ID: "r", Name: "运行的", Group: SubagentRunning, UpdatedAt: 2},
		{ID: "d2", Name: "停止的", Group: SubagentDone, Stopped: true, UpdatedAt: 4},
		{ID: "d1", Name: "完成的", Model: "m2", Group: SubagentDone, UpdatedAt: 3},
		{ID: "old", Name: "归档的", Group: SubagentArchived, UpdatedAt: 9},
	}
	if got := h.ActiveSubagentRows(); !slices.Equal(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}

	h.HandleServerEvent(gateway.ServerEvent{Type: "session_archives_changed", Archives: map[string]int64{}})
	if got := h.ActiveSubagentRows(); slices.ContainsFunc(got, func(r SubagentRow) bool { return r.Group == SubagentArchived }) {
		t.Fatalf("restored subagent still archived: %+v", got)
	}
}

func TestSubagentUpdatedKeepsItOutOfTheSessionList(t *testing.T) {
	var events []string
	h := subagentHub(HubHooks{OnSessionEvent: func(kind, id, _, _ string) { events = append(events, kind+":"+id) }})
	next := subagentMeta("r", "运行的", "idle", 20, "m1")
	h.HandleServerEvent(gateway.ServerEvent{Type: "subagent_updated", Session: &next})
	h.HandleServerEvent(gateway.ServerEvent{Type: "session_running_changed", SessionID: "r"})
	fresh := subagentMeta("new", "新的", "idle", 30, "m1")
	h.HandleServerEvent(gateway.ServerEvent{Type: "subagent_updated", Session: &fresh})

	if len(h.Sessions) != 1 || !h.IsSubagent("new") {
		t.Fatalf("sessions=%d subagent=%v", len(h.Sessions), h.IsSubagent("new"))
	}
	if ids := subagentRowIDs(h); !slices.Equal(ids, []string{"f", "new", "r", "d2", "d1", "old"}) {
		t.Fatalf("rows = %v", ids)
	}
	if len(events) != 0 {
		t.Fatalf("a finished subagent must not notify the user: %v", events)
	}
}

func subagentRowIDs(h *Hub) []string {
	var ids []string
	for _, row := range h.ActiveSubagentRows() {
		ids = append(ids, row.ID)
	}
	return ids
}

func TestActiveSubagentAndParent(t *testing.T) {
	h := subagentHub(HubHooks{})
	if _, _, ok := h.ActiveSubagent(); ok {
		t.Fatal("main session is not a subagent")
	}
	if _, ok := h.ParentOf("main"); ok {
		t.Fatal("main session has no parent")
	}
	h.ActiveSessionID = "old"
	if name, archived, ok := h.ActiveSubagent(); name != "归档的" || !archived || !ok {
		t.Fatalf("got %q %v %v", name, archived, ok)
	}
	if p, ok := h.ParentOf("old"); !ok || p.ID != "main" {
		t.Fatalf("parent = %+v %v", p, ok)
	}
}

func TestSubagentForFindsTheSession(t *testing.T) {
	h := subagentHub(HubHooks{})
	reused := subagentMeta("again", "归档的", "idle", 1, "m1")
	h.HandleServerEvent(gateway.ServerEvent{Type: "subagent_updated", Session: &reused})
	cases := []struct {
		name, from string
		subject    SubagentSubject
		want       string
	}{
		{"结果里有会话", "main", SubagentSubject{Name: "归档的", SessionID: "old"}, "old"},
		{"等待中只有名字", "main", SubagentSubject{Name: "运行的"}, "r"},
		{"重名时取未归档的", "main", SubagentSubject{Name: "归档的"}, "again"},
		{"子代理之间按同一主会话找", "d1", SubagentSubject{Name: "运行的"}, "r"},
		{"发给主代理没有子会话", "d1", SubagentSubject{Name: "main", SessionID: "main"}, ""},
		{"已删除的会话", "main", SubagentSubject{Name: "运行的", SessionID: "gone"}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := h.SubagentFor(c.from, c.subject); got != c.want {
				t.Fatalf("got %q want %q", got, c.want)
			}
		})
	}
}
