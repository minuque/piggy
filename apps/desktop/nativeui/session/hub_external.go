package session

import (
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func (h *Hub) followExternal(sessionID string, err error) bool {
	if !gateway.HasCode(err, gateway.CodeSessionLocked) {
		return false
	}
	h.Bucket(sessionID).ExternalTurn = true
	if sessionID == h.ActiveSessionID {
		h.SyncWatchedSession()
		h.emitTimelineChanged()
		h.emitStateChanged()
	}
	return true
}

func sendError(err error) string {
	if gateway.HasCode(err, gateway.CodeSessionChangedElsewhere) {
		return locales.ErrSessionChangedElsewhere()
	}
	return locales.ErrSend(err.Error())
}

func (h *Hub) releaseSession(ev gateway.ServerEvent) {
	id := ev.SessionID
	b := h.PeekBucket(id)
	if b == nil {
		return
	}
	b.Attached = false
	b.waitingAsk = ""
	if b.Transcript != nil {
		last := b.Transcript.Snapshot
		idle := gateway.SessionSnapshot{ID: last.ID, Name: last.Name, Cwd: last.Cwd, Model: last.Model, ThinkingLevel: last.ThinkingLevel, Phase: "idle"}
		b.Transcript = NewTranscriptState(idle)
		b.Transcript.Disconnect()
		b.Transcript.SetHistory(b.History)
		h.applyExtensionUI(b, idle)
	}
	if id == h.ActiveSessionID {
		h.Transcript = b.Transcript
		h.TranscriptItems = b.Items()
	}
	if ev.Interrupted {
		delete(h.runningSince, id)
		h.MarkFinished(id, "error")
		h.emitSessionEvent("error", id, h.sessionNotificationTitle(id), locales.NotifySessionYielded())
		h.emitSessionsChanged()
		h.SyncCloseGuard()
	}
	h.restoreDraft(id, ev.Restored)
	if id != h.ActiveSessionID {
		return
	}
	if ev.Interrupted {
		h.Notify("error", locales.NotifySessionYielded())
	}
	h.emitTimelineChanged()
	h.emitStateChanged()
	h.ReattachAfterConnect(id)
}
