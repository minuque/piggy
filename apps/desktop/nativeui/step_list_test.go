package nativeui

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func stepItemsFor(from, to int) []gateway.TranscriptItem {
	var items []gateway.TranscriptItem
	for i := from; i < to; i++ {
		id := fmt.Sprintf("c%d", i)
		input, _ := json.Marshal(map[string]any{"command": fmt.Sprintf("echo step-%03d", i)})
		items = append(items,
			gateway.TranscriptItem{ID: "a-" + id, Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "toolCall", ToolCallID: id, ToolName: "bash", Input: input}}},
			gateway.TranscriptItem{ID: "t-" + id, Role: "tool", Status: "complete", ToolCallID: id, ToolName: "bash", Input: input, Content: []gateway.ContentPart{{Type: "text", Text: strings.Repeat("ok\n", 12)}}},
		)
	}
	return items
}

func stepLabel(i int) string { return fmt.Sprintf("bash echo step-%03d", i) }

func builtSteps(tt *ui.Tester, total int) (n, first, last int) {
	first = -1
	for i := range total {
		if _, ok := tt.Find(stepLabel(i)); ok {
			n++
			last = i
			if first < 0 {
				first = i
			}
		}
	}
	return n, first, last
}

func TestLongToolGroupBuildsOnlyStepsNearTheView(t *testing.T) {
	const calls = 300
	wb := NewWorkbench(WorkbenchOptions{})
	wb.hub.Connected = true
	wb.hub.ActiveSessionID = "s1"
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1", Name: "长工具组", Phase: "turn", Model: gateway.ModelRef{Provider: "p", ID: "m"},
		Transcript: append([]gateway.TranscriptItem{{ID: "u1", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: "跑"}}}}, stepItemsFor(0, calls)...),
	})
	wb.hub.ExpandedTools["tools:1"] = true
	tt := ui.NewTester(wb.View, 1280, 800)
	defer tt.Close()
	tt.Advance(time.Second)

	n, _, last := builtSteps(tt, calls)
	if n == 0 || n > 120 {
		t.Fatalf("built %d of %d steps, want only those within a screen of the view", n, calls)
	}
	if last != calls-1 {
		t.Fatalf("following the end shows step %d, want %d", last, calls-1)
	}

	for _, item := range stepItemsFor(calls, calls+1) {
		wb.hub.ApplySessionProgress("s1", gateway.TranscriptProgress{Type: "item_finished", Item: &item})
	}
	tt.Advance(time.Second)
	if _, _, last := builtSteps(tt, calls+1); last != calls {
		t.Fatalf("a step added while following the end is not shown: last is %d, want %d", last, calls)
	}

	for range 20 {
		tt.Wheel(ui.Point{X: 760, Y: 400}, 0, -200, true, 0)
		tt.Frame()
	}
	tt.Advance(time.Second)
	n, first, last := builtSteps(tt, calls+1)
	if n == 0 || n > 120 || last == calls {
		t.Fatalf("after scrolling up built %d steps %d to %d", n, first, last)
	}
	step, key := -1, ""
	var before ui.Rect
	for i := first; i <= last; i++ {
		if r, ok := tt.Find(stepLabel(i)); ok && r.Y > 250 && r.Y < 450 {
			step, key, before = i, stepLabel(i), r
			break
		}
	}
	if key == "" {
		t.Fatal("no step in the middle of the view")
	}
	after := before
	tt.Click(key)
	for range 12 {
		tt.Advance(30 * time.Millisecond)
		r, ok := tt.Find(key)
		if !ok || r.Y < before.Y-1 || r.Y > before.Y+1 {
			t.Fatalf("opening a step moved it from %v to %v: an open step must not count into the height estimated for the steps not built", before, r)
		}
		after = r
	}
	if !wb.hub.ExpandedTools[fmt.Sprintf("step:tools:1:tl:%d", step)] {
		t.Fatal("the open step was not remembered")
	}

	for range 20 {
		tt.Wheel(ui.Point{X: 760, Y: 60}, 0, -200, true, 0)
		tt.Frame()
	}
	if _, ok := tt.Find(stepLabel(step + 20)); ok {
		t.Fatal("a step never opened stayed built far out of view")
	}
	for range 20 {
		tt.Wheel(ui.Point{X: 760, Y: 60}, 0, 200, true, 0)
		tt.Frame()
	}
	tt.Advance(time.Second)
	back, ok := tt.Find(key)
	if !ok || back.Y < after.Y-1 || back.Y > after.Y+1 {
		t.Fatalf("scrolling away and back moved the open step from %v to %v", after, back)
	}
	tt.Click(key)
	for range 12 {
		tt.Advance(30 * time.Millisecond)
		if r, ok := tt.Find(key); !ok || r.Y < back.Y-1 || r.Y > back.Y+1 {
			t.Fatalf("closing a step moved it from %v to %v", back, r)
		}
	}
}
