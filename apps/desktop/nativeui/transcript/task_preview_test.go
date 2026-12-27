package transcript

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestTaskPreviewCollapsesOnlyLongPrompts(t *testing.T) {
	for name, tc := range map[string]struct {
		prompt string
		toggle bool
	}{
		"short": {"跑完整 e2e", false},
		"long":  {strings.Repeat("只读分析扩展机制与交互层，引用具体文件和行号。", 20), true},
	} {
		t.Run(name, func(t *testing.T) {
			ts := theme.NewThemeState()
			hub := session.NewHub(nil, "", session.HubHooks{})
			st := NewState(hub, nil)
			item := session.WorkItem{Kind: session.WorkSubagent, Title: "searcher", Status: session.WorkDone, Prompt: tc.prompt, Summary: "没有发现问题"}
			tt := ui.NewTester(func() { viewTaskPreviewDialog(ts, st, hub) }, 1280, 900)
			defer tt.Close()
			st.openTaskPreview(item, func() session.WorkItem { return item }, ui.Element{})
			for range 3 {
				tt.Frame()
			}
			err := tt.Click(locales.UserMessageShowMore())
			if (err == nil) != tc.toggle {
				t.Fatalf("toggle present = %v, want %v: %v", err == nil, tc.toggle, err)
			}
			if !tc.toggle {
				return
			}
			tt.Frame()
			if err := tt.Click(locales.UserMessageShowLess()); err != nil {
				t.Fatalf("expanded prompt cannot be collapsed: %v", err)
			}
		})
	}
}

func TestTaskPreviewFindsPromptOfReportedSubagent(t *testing.T) {
	hub := session.NewHub(nil, "", session.HubHooks{})
	spawn := func(id, task string) gateway.ContentPart {
		input, _ := json.Marshal(map[string]string{"name": "reviewer", "task": task})
		return gateway.ContentPart{Type: "toolCall", ToolCallID: id, ToolName: "subagent_spawn", Input: input}
	}
	spawned := func(id, sessionID string) gateway.TranscriptItem {
		return gateway.TranscriptItem{Role: "tool", ToolCallID: id, ToolName: "subagent_spawn", Details: json.RawMessage(`{"subject":{"name":"reviewer","sessionId":"` + sessionID + `"}}`)}
	}
	hub.TranscriptItems = []gateway.TranscriptItem{
		{Role: "assistant", Content: []gateway.ContentPart{spawn("c1", "审查输入法"), spawn("c2", "审查主题")}},
		spawned("c1", "s1"),
		spawned("c2", "s2"),
	}
	st := NewState(hub, nil)
	st.PreviewWork(hub, session.WorkItem{Kind: session.WorkSubagent, SessionID: "s1", Title: "reviewer"})
	if got := st.currentPreviewItem().Prompt; got != "审查输入法" {
		t.Fatalf("prompt = %q, want the task given to session s1", got)
	}
}
