package session

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestDescribeDailyTool(t *testing.T) {
	cases := []struct{ name, tool, input, details, verb, live, target string }{
		{"读取", "daily_read", `{}`, `{"subject":{"date":"2026-03-04","exists":true,"comments":2}}`, "已读取每日笔记", "正在读取每日笔记", "2026-03-04"},
		{"列出", "daily_list", `{}`, `{"subject":{"count":3}}`, "已列出每日笔记", "正在列出每日笔记", "3 篇"},
		{"搜索", "daily_list", `{"query":"缓存"}`, `{"subject":{"query":"缓存","count":1}}`, "已搜索每日笔记", "正在搜索每日笔记", "缓存 · 1 篇"},
		{"修改中", "daily_edit", `{"date":"2026-03-04","mode":"append","text":"- [ ] 甲\n- [ ] 乙"}`, ``, "已修改每日笔记", "正在修改每日笔记", "2026-03-04 · - [ ] 甲"},
		{"人正在写", "daily_edit", `{"mode":"replace","oldText":"甲","newText":"乙"}`, `{"subject":{"date":"2026-03-04","mode":"replace","status":"human_editing_paragraph"}}`, "每日笔记未修改", "正在修改每日笔记", "2026-03-04 · 你正在编辑这一段"},
		{"版本不对", "daily_edit", `{"mode":"replace","oldText":"甲","newText":"乙"}`, `{"subject":{"date":"2026-03-04","mode":"replace","status":"rev_mismatch"}}`, "每日笔记未修改", "正在修改每日笔记", "2026-03-04 · 笔记已有新改动"},
		{"批注", "daily_comment_resolve", `{"comment":"c1"}`, `{"subject":{"date":"2026-03-04","quote":"这句"}}`, "已解决批注", "正在解决批注", "2026-03-04 · 这句"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := describeTool(&ToolCallEntry{ToolName: c.tool, Verb: c.tool, Input: json.RawMessage(c.input), Details: json.RawMessage(c.details)})
			if got.Verb != c.verb || got.LiveVerb != c.live || got.Target != c.target {
				t.Fatalf("got %q %q %q", got.Verb, got.LiveVerb, got.Target)
			}
		})
	}
	if _, ok := DailyOf(&ToolCallEntry{ToolName: "read"}); ok {
		t.Fatal("read is not a daily tool")
	}
}

type dailyClient struct {
	gateway.GatewayClient
}

func (dailyClient) OnEvent(func(gateway.ServerEvent)) {}
func (dailyClient) OnDisconnect(func(error))          {}

func (dailyClient) DoJSON(_ context.Context, _, _ string, _, out any) error {
	return json.Unmarshal([]byte(`{"summary":{"todoOpen":2,"commentOpen":1}}`), out)
}

func TestDailyEventsReachTheNoteAndTheBadge(t *testing.T) {
	changed := make(chan struct{}, 4)
	var got gateway.DailyNote
	var comments []gateway.DailyComment
	h := NewHub(dailyClient{}, "", HubHooks{
		OnSessionsChange: func() { changed <- struct{}{} },
		OnDailyNote:      func(n gateway.DailyNote) { got = n },
		OnDailyComments:  func(_ string, list []gateway.DailyComment) { comments = list },
	})
	defer func() { h.dailyTimer.Stop() }()
	raw := `{"type":"daily_note_updated","date":"` + Today() + `","exists":true,"content":"甲","rev":"r1","updatedAt":5,"source":"agent"}`
	var ev gateway.ServerEvent
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatal(err)
	}
	h.HandleServerEvent(ev)
	if got != (gateway.DailyNote{Date: Today(), Exists: true, Content: "甲", Rev: "r1", UpdatedAt: 5}) {
		t.Fatalf("note = %+v", got)
	}
	select {
	case <-changed:
	case <-time.After(5 * time.Second):
		t.Fatal("the badge did not refresh")
	}
	if h.Daily != (DailyBadge{Date: Today(), TodoOpen: 2, CommentOpen: 1}) {
		t.Fatalf("badge = %+v", h.Daily)
	}
	h.HandleServerEvent(gateway.ServerEvent{Type: "daily_comments_updated", DailyEvent: gateway.DailyEvent{Date: "2020-01-01", Comments: []gateway.DailyComment{{ID: "a", Resolved: true}, {ID: "b"}}}})
	if open := OpenComments(comments); len(open) != 1 || open[0].ID != "b" {
		t.Fatalf("open = %+v", open)
	}
}
