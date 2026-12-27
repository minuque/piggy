package session

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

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
