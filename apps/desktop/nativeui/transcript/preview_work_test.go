package transcript

import (
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func TestPreviewWorkOpensSessionInsteadOfDialog(t *testing.T) {
	hub := session.NewHub(nil, "", session.HubHooks{})
	st := NewState(hub, nil)
	var opened []string
	st.OnOpenSession = func(id string) { opened = append(opened, id) }

	st.PreviewWork(hub, session.WorkItem{Kind: session.WorkSubagent, SessionID: "s1", Title: "reviewer"})
	if len(opened) != 1 || opened[0] != "s1" || st.taskPreview.open.Peek() {
		t.Fatalf("a task with a session page must open it, opened = %v, dialog = %v", opened, st.taskPreview.open.Peek())
	}

	st.PreviewWork(hub, session.WorkItem{Kind: session.WorkBashTask, SessionID: "s1", Title: "跑测试", Command: "go test"})
	if len(opened) != 1 || !st.taskPreview.open.Peek() {
		t.Fatalf("a bash task has no page, it must stay in the dialog, opened = %v", opened)
	}
}
