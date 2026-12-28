package session

import (
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func (h *Hub) IsSessionRunning(id string) bool {
	return h.runningSince[id] > 0
}

func (h *Hub) AnySessionRunning() bool {
	return len(h.runningSince) > 0
}

func (h *Hub) RunningSince(id string) int64 {
	return h.runningSince[id]
}

func (h *Hub) ShouldStayAttached(id string) bool {
	if h.IsSessionRunning(id) {
		return true
	}
	b := h.PeekBucket(id)
	return b != nil && b.Transcript != nil && len(b.Transcript.Snapshot.Queue) > 0
}

func (h *Hub) MarkRunsLost() {
	h.runsLost = true
}

func (h *Hub) syncRunningSessions(running map[string]int64) {
	for id := range h.runningSince {
		if running[id] == 0 {
			h.setRunningSince(id, 0)
		}
	}
	h.runsLost = false
	for id, since := range running {
		h.setRunningSince(id, since)
	}
}

func (h *Hub) setRunningSince(id string, since int64) {
	if h.side != nil && h.IsSideChat(id) {
		defer h.side.setRunningSince(id, since)
	}
	previous := h.runningSince[id]
	if id == "" || previous == since {
		return
	}
	if since > 0 {
		if h.runningSince == nil {
			h.runningSince = make(map[string]int64)
		}
		h.runningSince[id] = since
		if previous == 0 {
			h.ClearFinished(id)
		}
	} else {
		delete(h.runningSince, id)
		h.settleFinishedRun(id)
	}
	h.emitSessionsChanged()
	h.SyncCloseGuard()
}

func (h *Hub) settleFinishedRun(id string) {
	b := h.PeekBucket(id)
	var snap gateway.SessionSnapshot
	if b != nil {
		b.ReturnedAt = time.Now().UnixMilli()
		b.waitingAsk = ""
		if b.Transcript != nil {
			snap = b.Transcript.Snapshot
		}
	}
	if !h.IsSubagent(id) && !h.IsSideChat(id) {
		h.announceFinishedRun(id, snap)
	}
	if b == nil {
		return
	}
	h.RetireBackgroundSession(id)
	h.LoadSessionHistory(id, true)
	if id == h.ActiveSessionID {
		h.RefreshContextUsage(id)
	}
}

func (h *Hub) announceFinishedRun(id string, snap gateway.SessionSnapshot) {
	title := h.sessionNotificationTitle(id)
	if h.runsLost {
		h.MarkFinished(id, "error")
		h.emitSessionEvent("error", id, title, locales.NotifyTurnInterruptedBody())
	} else if snapshotEndedWithError(snap) || h.dispatchFailed(id) {
		h.MarkFinished(id, "error")
		h.emitSessionEvent("error", id, title, snapshotErrorBody(snap))
	} else {
		h.MarkFinished(id, "complete")
		h.emitSessionEvent("complete", id, title, locales.NotifyTurnDoneBody())
	}
}
