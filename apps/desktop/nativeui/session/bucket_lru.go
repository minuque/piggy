package session

import (
	"slices"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const keepRecentBuckets = 5

func (b *Bucket) heavy() bool {
	return b.Transcript != nil || b.HistoryReady || len(b.History) > 0 || len(b.FullToolOutputs) > 0
}

func (b *Bucket) releaseHistory() {
	b.Transcript = nil
	b.History = nil
	b.DiskItems = nil
	b.FileVersion = ""
	b.HasMore = false
	b.HistoryStart = 0
	b.LoadingOlder = false
	b.ExternalTurn = false
	b.HistoryReady = false
	b.HistoryFailed = false
	b.HistoryError = ""
	b.HistoryReqSeq++
	b.FullToolOutputs = make(map[string]gateway.TranscriptItem)
	b.ToolStartedAt = make(map[string]int64)
	b.CallSeenAt = make(map[string]int64)
}

func (h *Hub) TrimBuckets() {
	var idle []*Bucket
	for id, b := range h.Buckets {
		if id == h.ActiveSessionID || IsDraftSessionID(id) || b.Attached || h.ShouldStayAttached(id) || !b.heavy() {
			continue
		}
		idle = append(idle, b)
	}
	if len(idle) <= keepRecentBuckets {
		return
	}
	slices.SortFunc(idle, func(a, b *Bucket) int { return int(b.lastViewed - a.lastViewed) })
	for _, b := range idle[keepRecentBuckets:] {
		b.releaseHistory()
	}
}
