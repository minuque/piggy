package transcript

import (
	"slices"

	"github.com/minuque/piggy/apps/desktop/nativeui/session"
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

func isCardSlot(sl *RowSlot) bool {
	switch sl.Role {
	case "ask", "task", "shell":
		return true
	case "extension":
		card := sl.Row.Peek().ExtCard
		return card != nil && (card.Kind == "kv_card" || card.Kind == "diff_summary")
	default:
		return false
	}
}

func isDividerEventSlot(sl *RowSlot) bool {
	if sl.Role != "event" {
		return false
	}
	switch sl.Row.Peek().EventKind {
	case "compaction", "context_handoff", "branch_summary", "model_change", "setting_change":
		return true
	default:
		return false
	}
}

func isProcessSlot(sl *RowSlot) bool {
	switch sl.Role {
	case "tools", "retry", "alert", "turn-tail", "system":
		return true
	case "event":
		return !isUserLikeSlot(sl) && !isDividerEventSlot(sl)
	case "extension":
		return !isCardSlot(sl)
	default:
		return false
	}
}

func rowGapTop(hub *session.Hub, rows []*RowSlot, sl *RowSlot, hint int) float32 {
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
	if prev.Role == "history-older" {
		return theme.Space4
	}
	if isUserLikeSlot(sl) {
		return theme.Space10
	}
	if isUserLikeSlot(prev) {
		return theme.Space7
	}
	if isCardSlot(prev) || isCardSlot(sl) {
		return theme.Space4
	}
	if isDividerEventSlot(prev) || isDividerEventSlot(sl) {
		return theme.Space4
	}
	if prev.Role == "tools" {
		if isExpanded(hub, prev.ID) {
			return theme.Space3
		}
	}
	if isProcessSlot(prev) && isProcessSlot(sl) {
		return theme.SpaceHalf
	}
	if isProcessSlot(prev) && sl.Role == "assistant" {
		return theme.Space3
	}
	if prev.Role == "assistant" && isProcessSlot(sl) {
		return theme.Space2
	}
	return theme.Space2
}
