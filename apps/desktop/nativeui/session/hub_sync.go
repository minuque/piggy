package session

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/internal/benchprobe"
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
	if snap.ID == "" || h.IsSubagent(snap.ID) || h.IsSideChat(snap.ID) {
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
	h.Sessions, h.Subagents, h.SideChats = nil, nil, nil
	for _, s := range snap.Sessions {
		switch {
		case s.Subagent:
			h.Subagents = append(h.Subagents, s)
		case s.SideChat:
			h.SideChats = append(h.SideChats, s)
		default:
			h.Sessions = append(h.Sessions, s)
		}
	}
	if h.ActiveSessionID != "" && h.Transcript != nil && h.Transcript.Snapshot.ID == h.ActiveSessionID {
		if b := h.PeekBucket(h.ActiveSessionID); b != nil && b.Attached {
			h.upsertSessionFromSnapshot(h.Transcript.Snapshot)
		}
	}
	sortSessionMetadata(h.Sessions)
	h.syncRunningSessions(snap.RunningSessions)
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
	if h.ActiveSessionID == "" {
		h.RefreshWorkspaceCommands(h.HomeTargetCwd(), "")
	}
	h.emitSessionsChanged()
	h.emitStateChanged()
}

func (h *Hub) HandleServerEvent(ev gateway.ServerEvent) {
	if h.forwardToSide(ev) {
		return
	}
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
	case "subagent_updated":
		if ev.Session != nil {
			h.upsertSubagent(*ev.Session)
		}
	case "session_board_updated":
		if h.Hooks.OnBoard != nil {
			h.Hooks.OnBoard(ev.Board())
		}
	case "session_running_changed":
		h.setRunningSince(ev.SessionID, ev.RunningSince)
	case "session_progress":
		if ev.Progress != nil && ev.SessionID != "" {
			h.ApplySessionProgress(ev.SessionID, *ev.Progress)
		}
	case "session_history":
		if ev.Page != nil && ev.SessionID != "" {
			h.ApplySessionHistory(ev.SessionID, *ev.Page)
		}
	case "session_file_changed":
		if ev.SessionID != "" {
			h.LoadSessionHistory(ev.SessionID, true)
		}
	case "session_released":
		h.releaseSession(ev)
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
	case "extension_error":
		h.Notify("error", locales.ExtErrorNotice(extensionShortName(ev.Extension), ev.Event, ev.Error))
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
	if b == nil || b.Transcript != nil && b.Transcript.Stale(snap) {
		return
	}
	wasCompacting := b.Transcript != nil && b.Transcript.Snapshot.Phase == "compaction"
	reconnected := b.Transcript != nil && b.Transcript.disconnected
	if b.Transcript == nil || b.Transcript.Snapshot.ID != snap.ID || reconnected {
		b.Transcript = NewTranscriptState(snap)
		if len(b.History) > 0 {
			b.Transcript.SetHistory(b.History)
		} else if !reconnected && snap.ID == h.ActiveSessionID && len(h.TranscriptItems) > 0 {
			b.Transcript.SetHistory(b.withoutEchoes(h.TranscriptItems))
		}
	} else {
		b.Transcript.ApplySnapshot(snap)
	}
	if b.Phase() != "idle" {
		b.sendingEcho = ""
	}
	b.RecordToolStarts(snap.Transcript)
	b.dropEchoesInQueue(snap.Queue, h.AttachmentKey)
	h.settleQueueEdit(b, snap.Queue)
	h.claimSentImages(b, snap.Transcript)
	if snap.Attached {
		b.Attached = true
	}
	nameChanged := false
	if snap.Name != "" {
		for i := range h.Sessions {
			if h.Sessions[i].ID != snap.ID {
				continue
			}
			if h.Sessions[i].SessionName != snap.Name {
				h.Sessions[i].SessionName = snap.Name
				nameChanged = true
			}
			break
		}
	}
	b.ExternalTurn = false
	dialogsChanged := h.applyExtensionUI(b, snap)
	if dialogsChanged && snap.ID != h.ActiveSessionID {
		h.emitStateChanged()
	}
	if snap.ID == h.ActiveSessionID {
		h.Transcript = b.Transcript
		h.TranscriptItems = b.Items()
		h.SyncWatchedSession()
		h.emitTimelineChanged()
		h.emitStateChanged()
	}
	h.noteWaiting(b)
	if nameChanged {
		h.emitSessionsChanged()
	}

	if wasCompacting && snap.Phase != "compaction" && snap.ID == h.ActiveSessionID {
		h.RefreshContextUsage(snap.ID)
	}
}

func (h *Hub) ApplySessionProgress(sessionID string, progress gateway.TranscriptProgress) {
	if progress.Type == "item_finished" && sessionID == h.ActiveSessionID {
		h.RefreshContextUsage(sessionID)
	}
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
	if progress.Item != nil && progress.Item.Role == "user" {
		if progress.Type == "item_started" {
			if e, ok := b.dropOldestEcho(); ok {
				b.noteEchoReplaced(progress.Item.ID, e.item.ID)
			}
		}
		h.claimSentImages(b, []gateway.TranscriptItem{*progress.Item})
	}
	b.RecordToolStartFromProgress(progress)
	if sessionID == h.ActiveSessionID {
		h.Transcript = b.Transcript
		h.TranscriptItems = b.Items()
		h.emitStreamDelta()
		if progress.Type == "assistant_delta" || (progress.Item != nil && progress.Item.Role == "assistant" && len(progress.Item.Content) > 0) {
			benchprobe.End("stream.firstToken")
		}
	}
	if progress.Item != nil && progress.Item.Role == "tool" {
		h.noteWaiting(b)
	}
}

func (h *Hub) RetireBackgroundSession(sessionID string) {
	b := h.PeekBucket(sessionID)
	if b == nil || sessionID == h.ActiveSessionID || h.ShouldStayAttached(sessionID) || !b.Attached {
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
			if h.Client.WatchSession(ctx, target) == nil {
				h.RunUI(func() {
					if h.WatchedSessionID == target {
						h.LoadSessionHistory(target, true)
					}
				})
			}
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
	h.loadHistory(b, sessionID, nil)
}

func (h *Hub) loadHistory(b *Bucket, sessionID string, then func()) {
	b.HistoryReqSeq++
	reqSeq := b.HistoryReqSeq
	after := b.historyAnchor()
	if !b.Attached {
		h.fetchHistoryPage(sessionID, reqSeq, b.historyKnown(), after, then)
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := h.Client.SyncHistory(ctx, sessionID, after)
		h.RunUI(func() {
			cur := h.PeekBucket(sessionID)
			if err == nil || cur == nil || cur.HistoryReqSeq != reqSeq {
				if then != nil {
					then()
				}
				return
			}
			h.fetchHistoryPage(sessionID, reqSeq, cur.historyKnown(), after, then)
		})
	}()
}

func (h *Hub) fetchHistoryPage(sessionID string, reqSeq int, known, after string, then func()) {
	if b := h.PeekBucket(sessionID); b != nil {
		b.historyPending++
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		page, err := h.Client.TranscriptPage(ctx, sessionID, known, after)
		h.RunUI(func() {
			if then != nil {
				defer then()
			}
			cur := h.PeekBucket(sessionID)
			if cur != nil && cur.historyPending > 0 {
				cur.historyPending--
			}
			if cur == nil || cur.HistoryReqSeq != reqSeq {
				return
			}
			if err != nil {
				if !cur.HistoryReady {
					cur.HistoryFailed = true
					cur.HistoryError = err.Error()
				}
				cur.pendingAttachErr = ""
				if h.ActiveSessionID == sessionID {
					h.LoadingSession = false
					h.emitStateChanged()
				}
				return
			}
			if page != nil {
				h.applyHistoryPage(cur, sessionID, *page)
			}
			if cur.pendingAttachErr != "" && cur.historyPending == 0 {
				msg := cur.pendingAttachErr
				cur.pendingAttachErr = ""
				if h.ActiveSessionID == sessionID {
					h.Notify("error", locales.ErrOpenSession(msg))
				}
			}
		})
	}()
}

func (h *Hub) LoadOlderHistory(sessionID string) {
	b := h.PeekBucket(sessionID)
	if h.Client == nil || b == nil || b.LoadingOlder {
		return
	}
	before := b.olderAnchor()
	if before == "" {
		return
	}
	b.LoadingOlder = true
	h.emitStateChanged()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		page, err := h.Client.TranscriptBefore(ctx, sessionID, before)
		h.RunUI(func() {
			cur := h.PeekBucket(sessionID)
			if cur == nil {
				return
			}
			cur.LoadingOlder = false
			switch {
			case err != nil:
				h.Notify("error", locales.ErrLoadEarlierHistory(err.Error()))
			case cur.olderAnchor() != before:
			case page.Prepend == nil:
				h.LoadSessionHistory(sessionID, true)
			default:
				cur.prependHistory(*page)
				if h.ActiveSessionID == sessionID {
					h.TranscriptItems = cur.Items()
					h.emitTimelineChanged()
				}
			}
			h.emitStateChanged()
		})
	}()
}

func (h *Hub) ApplySessionHistory(sessionID string, page gateway.TranscriptPageResponse) {
	b := h.Bucket(sessionID)
	if b == nil {
		return
	}
	b.HistoryReqSeq++
	h.applyHistoryPage(b, sessionID, page)
}

func (h *Hub) applyHistoryPage(cur *Bucket, sessionID string, page gateway.TranscriptPageResponse) {
	settled := false
	if !page.Unchanged {
		var merged []gateway.TranscriptItem
		if page.Append != nil {
			merged = append(slices.Clone(cur.DiskItems), page.Append...)
		} else {
			merged = slices.Clone(page.Items)
			cur.HistoryStart = page.Start
			cur.HasMore = page.HasMore
		}
		cur.DiskItems = merged
		cur.History = merged
		h.claimSentImages(cur, merged)
		var newestUser int64
		for _, it := range merged {
			if it.Role == "user" && it.Timestamp > newestUser {
				newestUser = it.Timestamp
			}
		}
		cur.dropEchoesThrough(newestUser)
		if page.Version != "" {
			cur.FileVersion = page.Version
		}
		if !cur.Attached {
			settled = cur.ExternalTurn && !page.ExternalTurn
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
		if settled {
			h.reattachAfterHistory(sessionID)
		}
	}
}
