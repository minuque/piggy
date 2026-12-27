package transcript

import (
	"fmt"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func turnRows(turns int) []*RowSlot {
	var slots []*RowSlot
	for i := range turns {
		slots = append(slots,
			newRowSlot(session.TimelineRow{ID: fmt.Sprintf("u-%d", i), Role: "user", Text: fmt.Sprintf("问题 #%d", i)}),
			newRowSlot(session.TimelineRow{ID: fmt.Sprintf("a-%d", i), Role: "assistant", Text: fmt.Sprintf("回答 #%d\n\n第二段\n\n第三段", i)}),
		)
	}
	return slots
}

func TestMinimapItemsPairUserWithLastReply(t *testing.T) {
	slots := turnRows(2)
	extra := newRowSlot(session.TimelineRow{ID: "a-1b", Role: "assistant", Text: "补充"})
	slots = append(slots, extra)
	items := minimapItems(slots)
	if len(items) != 2 {
		t.Fatalf("items=%d, want 2", len(items))
	}
	if items[0].Row != 0 || items[0].Reply != slots[1] {
		t.Fatalf("first item row=%d reply=%v", items[0].Row, items[0].Reply)
	}
	if items[1].Row != 2 || items[1].Reply != extra {
		t.Fatalf("second item must take the last reply of its turn")
	}
	if got := minimapCurrent(items, [2]int{3, 5}); got != 1 {
		t.Fatalf("current above view=%d, want 1", got)
	}
	if got := minimapCurrent(items, [2]int{0, 2}); got != 0 {
		t.Fatalf("current in view=%d, want 0", got)
	}
}
