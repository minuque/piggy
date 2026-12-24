package transcript

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestPreviewWorkFollowsDispatch(t *testing.T) {
	hub := session.NewHub(nil, "", session.HubHooks{})
	hub.ActiveSessionID = "s-main"
	hub.Models = []gateway.ModelMetadata{{Provider: "anthropic", ID: "claude-x", Name: "Claude X"}}
	hub.Dispatches = []gateway.DispatchRecord{{
		ID: "d1", ChildSessionID: "c1", Title: "升级依赖", Prompt: "升到最新", Status: gateway.DispatchRunning,
		Model: &gateway.ModelRef{Provider: "anthropic", ID: "claude-x"},
	}}
	hub.HandleServerEvent(gateway.ServerEvent{Type: "session_running_changed", SessionID: "c1", RunningSince: 1})
	st := NewState(hub, nil)
	st.PreviewWork(hub, session.WorkItem{Kind: session.WorkDispatch, TaskID: "d1", SessionID: "c1", Title: "升级依赖"})

	got := st.currentPreviewItem()
	if !st.taskPreview.open.Peek() || !got.CanStop || got.ModelName != "Claude X" || got.Prompt != "升到最新" {
		t.Fatalf("unexpected running preview %+v", got)
	}
	hub.Dispatches[0].Status, hub.Dispatches[0].Question = gateway.DispatchWaiting, "要不要一起升 React？"
	if got = st.currentPreviewItem(); got.Status != session.WorkWaiting || got.Detail != "要不要一起升 React？" || got.CanStop {
		t.Fatalf("unexpected waiting preview %+v", got)
	}
}
