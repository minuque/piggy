package transcript

import (
	"slices"

	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func isAbortedAfterAbortedTools(prev, cur *RowSlot) bool {
	return cur != nil && cur.Role == "assistant" && cur.Text.Get() == "" && cur.Aborted.Get() &&
		prev != nil && prev.Role == "tools" && prev.Row.Get().Aborted
}

func slotIndex(rows []*RowSlot, sl *RowSlot, hint int) int {
	if hint >= 0 && hint < len(rows) && rows[hint] == sl {
		return hint
	}
	return slices.Index(rows, sl)
}

func previousVisibleSlot(rows []*RowSlot, sl *RowSlot, hint int) *RowSlot {
	idx := slotIndex(rows, sl, hint)
	for i := idx - 1; i >= 0; i-- {
		cand := rows[i]
		var before *RowSlot
		if i > 0 {
			before = rows[i-1]
		}
		if isAbortedAfterAbortedTools(before, cand) {
			continue
		}
		return cand
	}
	return nil
}

func isUserLikeSlot(sl *RowSlot) bool {
	if sl.Role == "user" {
		return true
	}
	return sl.Role == "event" && sl.Row.Peek().EventKind == "command"
}

func rowGapTop(rows []*RowSlot, sl *RowSlot, hint int) float32 {
	idx := slotIndex(rows, sl, hint)
	if idx <= 0 {
		return 0
	}
	if isAbortedAfterAbortedTools(rows[idx-1], sl) {
		return 0
	}
	prev := previousVisibleSlot(rows, sl, idx)
	if prev == nil {
		return 0
	}
	if prev.Role == "history-older" || prev.Role == "side-context" {
		return theme.Space3
	}
	if isUserLikeSlot(sl) {
		return theme.Space10
	}
	if isUserLikeSlot(prev) {
		return theme.Space7
	}
	return theme.Space3
}
