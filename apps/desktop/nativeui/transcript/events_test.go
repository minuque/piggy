package transcript

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestAbortedTurnStatusAndNoDuplicateAfterAbortedTools(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	tsNow := time.Now().UnixMilli()
	abortedTools := newRowSlot(session.TimelineRow{ID: "g1", Role: "tools", SummaryLabel: "已停止", Aborted: true})
	emptyAborted := newRowSlot(session.TimelineRow{ID: "a1", Role: "assistant", Text: "", Aborted: true, Timestamp: tsNow})
	aloneAborted := newRowSlot(session.TimelineRow{ID: "a2", Role: "assistant", Text: "", Aborted: true, Timestamp: tsNow})
	replyAborted := newRowSlot(session.TimelineRow{ID: "a3", Role: "assistant", Text: "我先看这里。", Aborted: true, Timestamp: tsNow, LastInTurn: true})

	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(640)).Children(func() {
			viewTimelineSlotWithContext(ts, st, nil, emptyAborted, nil, func() *RowSlot { return abortedTools })
			viewTimelineSlotWithContext(ts, st, nil, aloneAborted, nil, nil)
			viewTimelineSlotWithContext(ts, st, nil, replyAborted, nil, nil)
		})
	}, 700, 400)
	defer tt.Close()
	tt.Frame()

	if count := len(tt.Texts()); count == 0 {
		t.Fatal("expected texts rendered")
	}
	var stoppedCount int
	for _, txt := range tt.Texts() {
		if strings.HasPrefix(txt, "已停止 · ") {
			stoppedCount++
		}
	}
	if stoppedCount != 2 {
		t.Fatalf("expected exactly 2 stopped labels (alone + reply, not duplicate after aborted tools), got %d in %q", stoppedCount, tt.Texts())
	}
}
