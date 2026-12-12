package session

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func sessionSortTime(s gateway.SessionMetadata) int64 {
	if s.UpdatedAt > 0 {
		return s.UpdatedAt
	}
	return s.CreatedAt
}

func sortSessionMetadata(list []gateway.SessionMetadata) {
	slices.SortFunc(list, func(a, b gateway.SessionMetadata) int {
		ta := sessionSortTime(a)
		tb := sessionSortTime(b)
		if tb > ta {
			return 1
		}
		if tb < ta {
			return -1
		}
		return strings.Compare(a.ID, b.ID)
	})
}

func (h *Hub) upsertSessionFromSnapshot(snap gateway.SessionSnapshot) {
	if snap.ID == "" || h.IsSubagent(snap.ID) {
		return
	}
	for i := range h.Sessions {
		if h.Sessions[i].ID == snap.ID {
			if snap.Name != "" {
				h.Sessions[i].SessionName = snap.Name
			}
			if snap.Cwd != "" {
				h.Sessions[i].Cwd = snap.Cwd
			}
			if snap.CreatedAt > 0 && h.Sessions[i].CreatedAt == 0 {
				h.Sessions[i].CreatedAt = snap.CreatedAt
			}
			if snap.UpdatedAt > h.Sessions[i].UpdatedAt {
				h.Sessions[i].UpdatedAt = snap.UpdatedAt
			}
			sortSessionMetadata(h.Sessions)
			return
		}
	}
	h.Sessions = append(h.Sessions, gateway.SessionMetadata{
		ID:          snap.ID,
		CreatedAt:   snap.CreatedAt,
		UpdatedAt:   snap.UpdatedAt,
		SessionName: snap.Name,
		Cwd:         snap.Cwd,
	})
	sortSessionMetadata(h.Sessions)
}

func (h *Hub) ApplyServerSnapshot(snap gateway.ServerSnapshot) {
	h.Sessions, h.Subagents = nil, nil
	for _, s := range snap.Sessions {
		if s.Subagent {
			h.Subagents = append(h.Subagents, s)
		} else {
			h.Sessions = append(h.Sessions, s)
		}
	}
	if h.ActiveSessionID != "" && h.Transcript != nil && h.Transcript.Snapshot.ID == h.ActiveSessionID {
		if b := h.PeekBucket(h.ActiveSessionID); b != nil && b.Attached {
			h.upsertSessionFromSnapshot(h.Transcript.Snapshot)
		}
	}
	sortSessionMetadata(h.Sessions)
	h.pruneFinished()
	h.Models = slices.Clone(snap.Models)
	h.ScopedModels = snap.ScopedModels
	h.DefaultModel, h.DefaultThinking = gateway.ModelRef{}, ""
	if snap.DefaultModel != nil {
		h.DefaultModel = gateway.ModelRef{Provider: snap.DefaultModel.Provider, ID: snap.DefaultModel.ID}
		h.DefaultThinking = snap.DefaultModel.ThinkingLevel
	}
	if snap.WorkspaceGit != nil {
		h.WorkspaceGit = snap.WorkspaceGit
	}
	h.emitSessionsChanged()
	h.emitStateChanged()
}

func (h *Hub) HandleServerEvent(ev gateway.ServerEvent) {
	switch ev.Type {
	case "server_snapshot":
		var snap gateway.ServerSnapshot
		if json.Unmarshal(ev.Snapshot, &snap) == nil {
			h.ApplyServerSnapshot(snap)
			go h.RefreshCards()
		}
	case "session_snapshot":
		var snap gateway.SessionSnapshot
		if json.Unmarshal(ev.Snapshot, &snap) == nil {
			h.ApplySessionSnapshot(snap)
		}
	case "session_progress":
		if ev.Progress != nil && ev.SessionID != "" {
			h.ApplySessionProgress(ev.SessionID, *ev.Progress)
		}
	case "session_file_changed":
		if ev.SessionID != "" {
			h.LoadSessionHistory(ev.SessionID, true)
		}
	case "preferences_changed":
		if ev.Preferences != nil {
			h.ApplyPreferences(*ev.Preferences)
		}
	case "keybindings_changed":
		if ev.Keybindings != nil {
			h.ApplyKeybindings(*ev.Keybindings)
		}
	case "extension_ui_request":
		if ev.Request == nil {
			return
		}
		h.HandleExtensionUIRequest(ev.SessionID, *ev.Request)
	case "workspace_git_changed":
		for k, v := range ev.Changes {
			if v == nil {
				delete(h.WorkspaceGit, k)
			} else {
				h.WorkspaceGit[k] = *v
			}
		}
		h.emitStateChanged()
	case "session_archives_changed":
		if ev.Archives != nil {
			h.Archives = ev.Archives
			h.emitSessionsChanged()
		}
	}
}

func (h *Hub) HandleExtensionUIRequest(sessionID string, req gateway.ExtensionUIRequest) {
	switch req.Method {
	case "select", "confirm", "input", "editor":
		h.ExtDialogs = append(h.ExtDialogs, PendingExtensionDialog{
			SessionID: sessionID,
			Request:   req,
		})
		body := strings.TrimSpace(req.Title)
		if body == "" {
			body = strings.TrimSpace(req.Message)
		}
		h.emitSessionEvent("input", sessionID, h.sessionNotificationTitle(sessionID), body)
		h.emitStateChanged()
	case "notify":
		h.Notify(req.NotifyType, req.Message)
	case "setStatus":
		if b := h.Bucket(sessionID); b != nil {
			if req.StatusText == nil || *req.StatusText == "" {
				delete(b.ExtStatus, req.StatusKey)
			} else {
				b.ExtStatus[req.StatusKey] = *req.StatusText
			}
			if sessionID == h.ActiveSessionID {
				h.ExtStatus = b.ExtStatus
				h.emitStateChanged()
			}
		}
	case "setWidget":
		if b := h.Bucket(sessionID); b != nil {
			if len(req.WidgetLines) == 0 {
				delete(b.ExtWidgets, req.WidgetKey)
			} else {
				b.ExtWidgets[req.WidgetKey] = slices.Clone(req.WidgetLines)
			}
			if sessionID == h.ActiveSessionID {
				h.ExtWidgets = b.ExtWidgets
				h.emitStateChanged()
			}
		}
	case "set_editor_text":
		if b := h.Bucket(sessionID); b != nil {
			b.Draft = req.Text
		}
		if sessionID == h.ActiveSessionID {
			h.Draft = req.Text
			h.emitComposerReset()
		}
	}
}

func (h *Hub) RefreshCards() {
	if h.Client == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cards, err := h.Client.SessionCards(ctx)
	if err != nil {
		return
	}
	h.RunUI(func() {
		for _, c := range cards {
			h.Cards[c.ID] = c
		}
		h.emitSessionsChanged()
	})
}

func (h *Hub) ApplySessionSnapshot(snap gateway.SessionSnapshot) {
	b := h.Bucket(snap.ID)
	if b == nil {
		return
	}
	wasRunning := b.LiveRunning
	if b.Transcript == nil || b.Transcript.Snapshot.ID != snap.ID {
		b.Transcript = NewTranscriptState(snap)
		if len(b.History) > 0 {
			b.Transcript.SetHistory(b.History)
		} else if snap.ID == h.ActiveSessionID && len(h.TranscriptItems) > 0 {
			b.Transcript.SetHistory(h.TranscriptItems)
		}
	} else {
		b.Transcript.ApplySnapshot(snap)
	}
	b.RecordToolStarts(snap.Transcript)
	b.LiveRunning = SnapshotIsRunning(snap)
	b.dropEchoesInQueue(snap.Queue)
	if !wasRunning && b.LiveRunning {
		b.RunningStartedAt = time.Now().UnixMilli()
		h.ClearFinished(snap.ID)
	}
	if wasRunning && !b.LiveRunning {
		b.RunningStartedAt = 0
		b.ReturnedAt = time.Now().UnixMilli()
		title := h.sessionNotificationTitle(snap.ID)
		if snapshotEndedWithError(snap) {
			h.MarkFinished(snap.ID, "error")
			h.emitSessionEvent("error", snap.ID, title, snapshotErrorBody(snap))
		} else if ask := AskBoard(b.Items()); ask != nil && len(ask.Questions) > 0 {
			h.emitSessionEvent("input", snap.ID, title, ask.Questions[0].Question)
		} else {
			if snap.ID != h.ActiveSessionID {
				h.MarkFinished(snap.ID, "complete")
			}
			h.emitSessionEvent("complete", snap.ID, title, locales.NotifyTurnDoneBody())
		}
	}
	if snap.Attached {
		b.Attached = true
	}
	b.ExternalTurn = snap.UnfinishedTurn
	if snap.ID == h.ActiveSessionID {
		h.Transcript = b.Transcript
		h.TranscriptItems = b.Items()
		h.SyncWatchedSession()
		h.emitTimelineChanged()
		h.emitStateChanged()
	}
	if wasRunning != b.LiveRunning {
		h.emitSessionsChanged()
	}
	h.SyncCloseGuard()

	if wasRunning && !b.LiveRunning {
		if snap.ID != h.ActiveSessionID && b.Attached {
			h.RetireBackgroundSession(snap.ID)
		}
		h.LoadSessionHistory(snap.ID, true)
		if snap.ID == h.ActiveSessionID {
			h.RefreshContextUsage(snap.ID)
		}
	}
}

func (h *Hub) ApplySessionProgress(sessionID string, progress gateway.TranscriptProgress) {
	b := h.PeekBucket(sessionID)
	if b == nil {
		if sessionID == h.ActiveSessionID && h.Transcript != nil {
			h.Transcript.ApplyProgress(progress)
			h.TranscriptItems = h.Transcript.Items()
			h.emitStreamDelta()
		}
		return
	}
	if b.Transcript == nil {
		return
	}
	b.Transcript.ApplyProgress(progress)
	if progress.Type == "item_started" && progress.Item != nil && progress.Item.Role == "user" {
		b.dropOldestEcho()
	}
	b.RecordToolStartFromProgress(progress)
	if sessionID == h.ActiveSessionID {
		h.Transcript = b.Transcript
		h.TranscriptItems = b.Items()
		h.emitStreamDelta()
	}
}

func (h *Hub) RetireBackgroundSession(sessionID string) {
	b := h.PeekBucket(sessionID)
	if b == nil || sessionID == h.ActiveSessionID || b.ShouldStayAttached() || !b.Attached {
		return
	}
	b.Attached = false
	if h.Client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = h.Client.DetachSession(ctx, sessionID)
	}()
}

func (h *Hub) SyncWatchedSession() {
	if h.Client == nil || !h.Connected {
		h.WatchedSessionID = ""
		return
	}
	target := ""
	if h.ActiveSessionID != "" && !IsDraftSessionID(h.ActiveSessionID) {
		b := h.PeekBucket(h.ActiveSessionID)
		if b == nil || !b.Attached {
			target = h.ActiveSessionID
		}
	}
	if target == h.WatchedSessionID {
		return
	}
	prev := h.WatchedSessionID
	h.WatchedSessionID = target
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if prev != "" {
			_ = h.Client.UnwatchSession(ctx, prev)
		}
		if target != "" {
			_ = h.Client.WatchSession(ctx, target)
		}
	}()
}

func (h *Hub) LoadSessionHistory(sessionID string, force bool) {
	if h.Client == nil || sessionID == "" {
		return
	}
	b := h.Bucket(sessionID)
	if !force && b.HistoryReady && !b.HistoryFailed {
		return
	}
	b.HistoryReqSeq++
	reqSeq := b.HistoryReqSeq
	known := ""
	after := ""
	if b.HistoryReady {
		known = b.FileVersion
		if len(b.DiskItems) > 0 {
			last := b.DiskItems[len(b.DiskItems)-1]
			after = fmt.Sprintf("%d:%s", len(b.DiskItems), last.ID)
		}
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		page, err := h.Client.TranscriptPage(ctx, sessionID, known, after)
		h.RunUI(func() {
			cur := h.PeekBucket(sessionID)
			if cur == nil || cur.HistoryReqSeq != reqSeq {
				return
			}
			if err != nil {
				if !cur.HistoryReady {
					cur.HistoryFailed = true
					cur.HistoryError = err.Error()
				}
				if h.ActiveSessionID == sessionID {
					h.LoadingSession = false
					h.emitStateChanged()
				}
				return
			}
			if page == nil {
				return
			}
			if !page.Unchanged {
				var merged []gateway.TranscriptItem
				if page.Append != nil {
					merged = append(slices.Clone(cur.DiskItems), page.Append...)
				} else {
					merged = slices.Clone(page.Items)
				}
				cur.DiskItems = merged
				cur.History = merged
				var newestUser int64
				for _, it := range merged {
					if it.Role == "user" && it.Timestamp > newestUser {
						newestUser = it.Timestamp
					}
				}
				cur.dropEchoesThrough(newestUser)
				cur.Timings = slices.Clone(page.Timings)
				cur.HasMore = page.HasMore
				if page.Version != "" {
					cur.FileVersion = page.Version
				}
				if !cur.Attached {
					cur.ExternalTurn = page.ExternalTurn
				}
				cur.HistoryReady = true
				cur.HistoryFailed = false
				cur.HistoryError = ""
				if cur.Transcript != nil && cur.Transcript.Snapshot.ID == sessionID {
					cur.Transcript.SetHistory(merged)
				}
			}
			if h.ActiveSessionID == sessionID {
				h.LoadingSession = false
				h.TranscriptItems = cur.Items()
				h.emitTimelineChanged()
				h.emitStateChanged()
			}
		})
	}()
}
