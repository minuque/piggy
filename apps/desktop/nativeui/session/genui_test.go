package session

import (
	"encoding/json"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const genuiAskInput = `{"question":"选哪个？","elements":[{"type":"text","text":"看图"},{"type":"choice","id":"pick","label":"方案","options":[{"label":"A"},{"label":"B"}]}]}`

const genuiSurfaceJSON = `{"version":1,"question":"选哪个？","elements":[{"id":"e0","type":"text","text":"看图"},{"type":"choice","id":"pick","label":"方案","options":[{"label":"A"},{"label":"B"}]}]}`

func genuiItems(tool, input, details, status string) []gateway.TranscriptItem {
	items := []gateway.TranscriptItem{
		{ID: "u", Role: "user", Timestamp: 1, Content: []gateway.ContentPart{{Type: "text", Text: "看看"}}},
		{ID: "a", Role: "assistant", Status: "complete", Timestamp: 2, Content: []gateway.ContentPart{
			{Type: "toolCall", ToolCallID: "c", ToolName: tool, Input: json.RawMessage(input)},
		}},
	}
	if status == "" {
		return items
	}
	return append(items, gateway.TranscriptItem{
		ID: "r", Role: "tool", ToolCallID: "c", ToolName: tool, Status: status, Timestamp: 3, IsError: status == "error", Details: json.RawMessage(details),
	})
}

func TestRedrawnDrawingKeepsOneWaitingSlot(t *testing.T) {
	const input = `{"elements":[{"type":"svg","id":"d","alt":"图","svg":"<svg/>"}]}`
	const redraw = `{"redraw":true}`
	const shown = `{"genui":{"version":1,"elements":[{"type":"svg","id":"d","alt":"图","svg":"<svg/>"}]}}`
	waiting := func(s *imageTurn, what string, redraw bool) {
		t.Helper()
		slots := s.slots()
		if len(slots) != 1 || slots[0].Key != "d1:drawing" || slots[0].Kind != MediaDrawing || slots[0].State != ImageSlotWaiting || slots[0].Redraw != redraw {
			t.Fatalf("%s: slots = %+v", what, slots)
		}
	}
	s := &imageTurn{live: true}
	s.user("u1")
	s.items = append(s.items, gateway.TranscriptItem{ID: "w", Role: "assistant", Status: "streaming", Timestamp: 1, Content: []gateway.ContentPart{
		{Type: "toolCall", ToolCallID: "d1", ToolName: gateway.RenderUIToolName, Input: json.RawMessage(`{"elements":[{"type":"svg","alt":"图"}]}`)},
	}})
	waiting(s, "arguments still streaming", false)
	s.items = s.items[:1]
	s.call("d1", gateway.RenderUIToolName, input, "", "", false)
	waiting(s, "first try is being checked", false)
	s.items = s.items[:1]
	for _, id := range []string{"d1", "d2"} {
		s.call(id, gateway.RenderUIToolName, input, redraw, "Not shown", false)
		waiting(s, id+" was sent back", true)
		s.say("t-" + id)
		waiting(s, "text after "+id, true)
	}
	s.call("d3", gateway.RenderUIToolName, `{}`, "", "", false)
	waiting(s, "third try has no arguments yet", true)
	s.items = s.items[:len(s.items)-2]
	s.call("d3", gateway.RenderUIToolName, input, "", "", false)
	waiting(s, "third try is running", true)

	stopped := &imageTurn{items: s.items}
	stopped.expect(t, "the turn was stopped")

	moved := &imageTurn{live: true, items: s.items[:len(s.items)-2]}
	moved.call("ls", "bash", `{}`, "", "ok", false)
	moved.expect(t, "the model gave up and moved on")

	s.items = s.items[:len(s.items)-2]
	s.call("d3", gateway.RenderUIToolName, input, shown, "shown", false)
	s.expect(t, "the drawing is shown")
	if card := genuiRow(BuildTimelineRows(s.items, nil, nil, true, false, false)); card == nil || card.CallID != "d3" {
		t.Fatalf("card = %+v", card)
	}
}

func genuiRow(rows []TimelineRow) *GenuiCard {
	for i := range rows {
		if rows[i].Role == "genui" {
			return rows[i].Genui
		}
	}
	return nil
}

func TestGenuiCardStates(t *testing.T) {
	outcome := func(raw string) string { return `{"genui":` + genuiSurfaceJSON + `,"outcome":` + raw + `}` }
	pending := `{"genui":` + genuiSurfaceJSON + `}`
	shown := `{"genui":{"version":1,"title":"延迟","elements":[{"id":"e0","type":"video","alt":"演示"}]}}`
	cases := []struct {
		name, tool, input, details, status string
		live, external                     bool
		want                               GenuiState
		none                               bool
	}{
		{name: "shown", tool: gateway.RenderUIToolName, input: `{}`, details: shown, status: "complete", want: GenuiShown},
		{name: "waiting", tool: gateway.AskWithUIToolName, input: genuiAskInput, details: pending, status: "running", live: true, want: GenuiWaiting},
		{name: "submitted", tool: gateway.AskWithUIToolName, input: genuiAskInput, details: outcome(`{"status":"submitted","values":{"pick":{"kind":"choice","selected":["B"]}}}`), status: "complete", want: GenuiSubmitted},
		{name: "declined", tool: gateway.AskWithUIToolName, input: genuiAskInput, details: outcome(`{"status":"declined"}`), status: "complete", want: GenuiDeclined},
		{name: "replied", tool: gateway.AskWithUIToolName, input: genuiAskInput, details: outcome(`{"status":"replied","text":"都不要"}`), status: "complete", want: GenuiReplied},
		{name: "interrupted", tool: gateway.AskWithUIToolName, input: genuiAskInput, details: outcome(`{"status":"interrupted"}`), status: "complete", want: GenuiInterrupted},
		{name: "unknown outcome", tool: gateway.AskWithUIToolName, input: genuiAskInput, details: outcome(`{"status":"later"}`), status: "complete", want: GenuiInterrupted},
		{name: "lost while waiting", tool: gateway.AskWithUIToolName, input: genuiAskInput, details: pending, status: "running", want: GenuiInterrupted},
		{name: "no result after a crash", tool: gateway.AskWithUIToolName, input: genuiAskInput, want: GenuiInterrupted},
		{name: "arguments still running", tool: gateway.AskWithUIToolName, input: genuiAskInput, live: true, none: true},
		{name: "running in another process", tool: gateway.AskWithUIToolName, input: genuiAskInput, external: true, none: true},
		{name: "unreadable arguments", tool: gateway.AskWithUIToolName, input: `"{\"question\":"`, none: true},
		{name: "duplicate ids in arguments", tool: gateway.AskWithUIToolName, input: `{"question":"q","elements":[{"id":"a","type":"text"},{"id":"a","type":"text"}]}`, none: true},
		{name: "failed", tool: gateway.AskWithUIToolName, input: genuiAskInput, details: `{}`, status: "error", none: true},
		{name: "render without result", tool: gateway.RenderUIToolName, input: genuiAskInput, none: true},
		{name: "newer version", tool: gateway.RenderUIToolName, input: `{}`, details: `{"genui":{"version":2,"elements":[{"id":"a","type":"text"}]}}`, status: "complete", none: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rows := BuildTimelineRows(genuiItems(tc.tool, tc.input, tc.details, tc.status), nil, nil, tc.live, tc.external, false)
			card := genuiRow(rows)
			if (card == nil) != tc.none {
				t.Fatalf("card = %+v, want none = %v", card, tc.none)
			}
			if rows[1].Role != "tools" || len(rows[1].Steps) != 1 {
				t.Fatalf("tool step missing before the card: %+v", rows)
			}
			if card == nil {
				return
			}
			if card.State != tc.want || card.CallID != "c" || rows[2].ID != "genui:c" {
				t.Fatalf("state = %v id = %q, want %v", card.State, rows[2].ID, tc.want)
			}
			if tc.tool == gateway.AskWithUIToolName && (card.Surface.Elements[0].ID != "e0" || card.Surface.Elements[1].ID != "pick" || card.Surface.Question != "选哪个？") {
				t.Fatalf("surface = %+v", card.Surface)
			}
		})
	}
}

func TestGenuiRowStaysWhileTurnStreams(t *testing.T) {
	items := genuiItems(gateway.AskWithUIToolName, genuiAskInput, `{"genui":`+genuiSurfaceJSON+`}`, "running")
	st := NewTranscriptState(gateway.SessionSnapshot{ID: "s", Phase: "turn", Revision: 1, Transcript: items})
	hub := NewHub(nil, "", HubHooks{})
	hub.ActiveSessionID = "s"
	hub.Transcript = st
	var timeline Timeline
	sync := func() *GenuiCard {
		hub.TranscriptItems = st.Items()
		rows, _ := timeline.Sync(hub, "zh-Hans")
		return genuiRow(rows)
	}
	waiting := sync()
	if waiting == nil || waiting.State != GenuiWaiting {
		t.Fatalf("waiting card = %+v", waiting)
	}
	done := items[2]
	done.Status = "complete"
	done.Details = json.RawMessage(`{"genui":` + genuiSurfaceJSON + `,"outcome":{"status":"submitted","values":{"pick":{"kind":"choice","selected":["A"]}}}}`)
	st.ApplyProgress(gateway.TranscriptProgress{Type: "item_finished", Item: &done})
	submitted := sync()
	if submitted == nil || submitted.State != GenuiSubmitted || !SameGenuiSurface(waiting.Surface, submitted.Surface) || SameGenuiCard(waiting, submitted) {
		t.Fatalf("submitted card = %+v", submitted)
	}
	st.ApplyProgress(gateway.TranscriptProgress{Type: "item_started", Item: &gateway.TranscriptItem{ID: "a2", Role: "assistant", Status: "streaming", Timestamp: 4, Content: []gateway.ContentPart{{Type: "text", Text: "好"}}}})
	for range 3 {
		st.ApplyProgress(gateway.TranscriptProgress{Type: "assistant_delta", MessageID: "a2", Kind: "text", Delta: "的"})
		if card := sync(); card != submitted {
			t.Fatalf("streaming text rebuilt the card: %p != %p", card, submitted)
		}
	}
}

func TestGenuiReplyShowsAttachmentsWithoutEnvelope(t *testing.T) {
	text := `看这份\n\n<attached_files>\n- a.png — image/png — 8\n- b.md — text/markdown — 9 — C:\\tmp\\b.md\n</attached_files>`
	items := genuiItems(gateway.AskWithUIToolName, genuiAskInput, `{"genui":`+genuiSurfaceJSON+`,"outcome":{"status":"replied","text":"`+text+`"}}`, "complete")
	items[2].Content = []gateway.ContentPart{{Type: "text", Text: "model text"}, {Type: "image", Data: "aGk=", MimeType: "image/png"}}
	rows := BuildTimelineRows(items, nil, nil, false, false, false)
	card := genuiRow(rows)
	if card == nil || card.Reply == nil {
		t.Fatalf("card = %+v", card)
	}
	if card.Reply.CopyText != "看这份" || len(card.Images) != 1 || len(card.Reply.ExtraFiles) != 1 || card.Reply.ExtraFiles[0].Path != `C:\tmp\b.md` {
		t.Fatalf("reply = %+v images = %d", card.Reply, len(card.Images))
	}
	if len(rows[1].Steps[0].Tool.Images) != 0 {
		t.Fatal("the image of the reply also shows on the tool step")
	}
}

func TestGenuiAnswerKeepsEmptyFields(t *testing.T) {
	for want, outcome := range map[string]gateway.GenuiOutcome{
		`{"status":"submitted","values":{},"text":""}`: {Status: gateway.GenuiSubmitted, Values: map[string]gateway.GenuiValue{}},
		`{"status":"replied","text":""}`:               {Status: gateway.GenuiReplied},
	} {
		if got, err := json.Marshal(outcome); err != nil || string(got) != want {
			t.Fatalf("got %s, want %s", got, want)
		}
	}
}
