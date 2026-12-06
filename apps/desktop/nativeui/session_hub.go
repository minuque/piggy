package nativeui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const maxPromptHistory = 50

type PendingPrompt struct {
	ID              string
	Text            string
	AttachmentBatch string
	Attachments     []StagedAttachment
}

type SessionBucket struct {
	ID                string
	Draft             string
	PromptHistory     []string
	HistoryCursor     int
	HistorySavedDraft string
	AttachmentBatch   string
	Attachments       []StagedAttachment
	QueuedPrompts     []PendingPrompt

	Transcript      *TranscriptState
	History         []TranscriptItem
	DiskItems       []TranscriptItem
	Timings         []TurnTiming
	FileVersion     string
	HasMore         bool
	ExternalTurn    bool
	HistoryReady    bool
	HistoryFailed   bool
	HistoryError    string
	HistoryReqSeq   int
	Attached        bool
	LiveRunning     bool
	ContextUsage    *ContextUsageEstimate
	ExtStatus       map[string]string
	ExtWidgets      map[string][]string
	ExpandedTools   map[string]bool
	ExpandedThink   map[string]bool
	ToolStartedAt   map[string]int64
	FullToolOutputs map[string]TranscriptItem
}

func newSessionBucket(id string) *SessionBucket {
	return &SessionBucket{
		ID:              id,
		HistoryCursor:   -1,
		ExtStatus:       make(map[string]string),
		ExtWidgets:      make(map[string][]string),
		ExpandedTools:   make(map[string]bool),
		ExpandedThink:   make(map[string]bool),
		ToolStartedAt:   make(map[string]int64),
		FullToolOutputs: make(map[string]TranscriptItem),
	}
}

func (b *SessionBucket) items() []TranscriptItem {
	if b == nil {
		return nil
	}
	if b.Transcript != nil {
		return b.Transcript.Items()
	}
	return b.History
}

func (b *SessionBucket) phase() string {
	if b == nil || b.Transcript == nil || b.Transcript.Snapshot.Phase == "" {
		return "idle"
	}
	return b.Transcript.Snapshot.Phase
}

func snapshotIsRunning(snap SessionSnapshot) bool {
	if snap.Phase != "" && snap.Phase != "idle" {
		return true
	}
	for _, task := range snap.Tasks {
		if task.Status == "running" || task.Status == "queued" {
			return true
		}
	}
	return false
}

func (b *SessionBucket) shouldStayAttached() bool {
	if b == nil {
		return false
	}
	return b.LiveRunning || len(b.QueuedPrompts) > 0
}

func (b *SessionBucket) recordToolStarts(items []TranscriptItem) {
	now := time.Now().UnixMilli()
	for _, item := range items {
		if item.Role == "tool" && item.Status == "running" && item.ToolCallID != "" {
			if _, ok := b.ToolStartedAt[item.ToolCallID]; !ok {
				started := item.Timestamp
				if started <= 0 {
					started = now
				}
				b.ToolStartedAt[item.ToolCallID] = started
			}
		}
	}
}

func (b *SessionBucket) recordToolStartFromProgress(p TranscriptProgress) {
	if p.Item == nil {
		return
	}
	b.recordToolStarts([]TranscriptItem{*p.Item})
}

func (w *Workbench) bucket(id string) *SessionBucket {
	if id == "" {
		return nil
	}
	if b, ok := w.buckets[id]; ok {
		return b
	}
	b := newSessionBucket(id)
	w.buckets[id] = b
	return b
}

func (w *Workbench) peekBucket(id string) *SessionBucket {
	if id == "" {
		return nil
	}
	return w.buckets[id]
}

func (w *Workbench) activeBucket() *SessionBucket {
	return w.bucket(w.activeSessionID)
}

func (w *Workbench) saveActiveToBucket() {
	b := w.peekBucket(w.activeSessionID)
	if b == nil {
		return
	}
	b.Draft = w.draft
	b.AttachmentBatch = w.attachmentBatch
	b.Attachments = slices.Clone(w.attachments)
	b.ExtStatus = w.extStatus
	b.ExtWidgets = w.extWidgets
	b.ExpandedTools = w.expandedTools
	b.ExpandedThink = w.expandedThinking
	if w.transcript != nil && w.transcript.Snapshot.ID == b.ID {
		b.Transcript = w.transcript
	}
	b.ContextUsage = w.contextUsage
}

func (w *Workbench) syncActiveFromBucket() {
	b := w.activeBucket()
	if b == nil {
		w.draft = ""
		w.attachmentBatch = ""
		w.attachments = nil
		w.transcript = nil
		w.transcriptItems = nil
		w.contextUsage = nil
		w.extStatus = make(map[string]string)
		w.extWidgets = make(map[string][]string)
		w.expandedTools = make(map[string]bool)
		w.expandedThinking = make(map[string]bool)
		return
	}
	w.draft = b.Draft
	w.attachmentBatch = b.AttachmentBatch
	w.attachments = slices.Clone(b.Attachments)
	w.transcript = b.Transcript
	w.transcriptItems = b.items()
	w.contextUsage = b.ContextUsage
	w.extStatus = b.ExtStatus
	w.extWidgets = b.ExtWidgets
	w.expandedTools = b.ExpandedTools
	w.expandedThinking = b.ExpandedThink
}

func (w *Workbench) sessionPhase(id string) string {
	b := w.peekBucket(id)
	if b != nil {
		return b.phase()
	}
	return "idle"
}

func (w *Workbench) currentPhase() string {
	if w.transcript != nil && w.transcript.Snapshot.Phase != "" {
		return w.transcript.Snapshot.Phase
	}
	return w.sessionPhase(w.activeSessionID)
}

func (w *Workbench) isSessionRunning(id string) bool {
	b := w.peekBucket(id)
	if b != nil && b.LiveRunning {
		return true
	}
	if id == w.activeSessionID && w.currentPhase() != "idle" {
		return true
	}
	return false
}

func (w *Workbench) isSessionAwaitingAnswer(id string) bool {
	for i := range w.extDialogs {
		if w.extDialogs[i].SessionID == id {
			return true
		}
	}
	for _, s := range w.sessions {
		if s.ID == id && s.AwaitingAnswer {
			return true
		}
	}
	return false
}

func (w *Workbench) anySessionRunning() bool {
	if w.currentPhase() != "idle" {
		return true
	}
	for _, b := range w.buckets {
		if b.LiveRunning {
			return true
		}
	}
	return false
}

func (w *Workbench) syncCloseGuard() {
	if w.onCloseGuard != nil {
		w.onCloseGuard(w.anySessionRunning())
	}
}

func (w *Workbench) activeTimings() []TurnTiming {
	b := w.peekBucket(w.activeSessionID)
	if b == nil {
		return nil
	}
	return b.Timings
}

func (w *Workbench) activeExternalTurn() bool {
	b := w.peekBucket(w.activeSessionID)
	if b == nil {
		return false
	}
	return b.ExternalTurn
}

func (w *Workbench) applySessionSnapshot(snap SessionSnapshot) {
	b := w.bucket(snap.ID)
	if b == nil {
		return
	}
	wasRunning := b.LiveRunning
	if b.Transcript == nil || b.Transcript.Snapshot.ID != snap.ID {
		b.Transcript = NewTranscriptState(snap)
		if len(b.History) > 0 {
			b.Transcript.SetHistory(b.History)
		} else if snap.ID == w.activeSessionID && len(w.transcriptItems) > 0 {
			b.Transcript.SetHistory(w.transcriptItems)
		}
	} else {
		b.Transcript.ApplySnapshot(snap)
	}
	b.recordToolStarts(snap.Transcript)
	b.LiveRunning = snapshotIsRunning(snap)
	if snap.Attached {
		b.Attached = true
	}
	if snap.ID == w.activeSessionID {
		w.transcript = b.Transcript
		w.transcriptItems = b.items()
		w.syncWatchedSession()
	}
	if wasRunning != b.LiveRunning {
		w.rebuildFilteredSessions()
	}
	w.syncCloseGuard()

	if snap.Phase == "idle" && len(b.QueuedPrompts) > 0 {
		w.drainNextQueuedPrompt(snap.ID)
		return
	}
	if snap.ID != w.activeSessionID && b.Attached && !b.LiveRunning {
		w.retireBackgroundSession(snap.ID)
	}
	if wasRunning && !b.LiveRunning {
		w.loadSessionHistory(snap.ID, true)
		if snap.ID == w.activeSessionID {
			w.refreshContextUsage(snap.ID)
		}
	}
}

func (w *Workbench) applySessionProgress(sessionID string, progress TranscriptProgress) {
	b := w.peekBucket(sessionID)
	if b == nil {
		if sessionID == w.activeSessionID && w.transcript != nil {
			w.transcript.ApplyProgress(progress)
			w.transcriptItems = w.transcript.Items()
		}
		return
	}
	if b.Transcript == nil {
		return
	}
	b.Transcript.ApplyProgress(progress)
	b.recordToolStartFromProgress(progress)
	if sessionID == w.activeSessionID {
		w.transcript = b.Transcript
		w.transcriptItems = b.items()
	}
}

func (w *Workbench) retireBackgroundSession(sessionID string) {
	b := w.peekBucket(sessionID)
	if b == nil || sessionID == w.activeSessionID || b.shouldStayAttached() || !b.Attached {
		return
	}
	b.Attached = false
	if w.client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = w.client.DetachSession(ctx, sessionID)
	}()
}

func (w *Workbench) syncWatchedSession() {
	if w.client == nil || !w.connected {
		w.watchedSessionID = ""
		return
	}
	target := ""
	if w.activeSessionID != "" {
		b := w.peekBucket(w.activeSessionID)
		if b == nil || !b.Attached {
			target = w.activeSessionID
		}
	}
	if target == w.watchedSessionID {
		return
	}
	prev := w.watchedSessionID
	w.watchedSessionID = target
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if prev != "" {
			_ = w.client.UnwatchSession(ctx, prev)
		}
		if target != "" {
			_ = w.client.WatchSession(ctx, target)
		}
	}()
}

func (w *Workbench) loadSessionHistory(sessionID string, force bool) {
	if w.client == nil || sessionID == "" {
		return
	}
	b := w.bucket(sessionID)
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
		page, err := w.client.TranscriptPage(ctx, sessionID, known, after)
		w.runUI(func() {
			cur := w.peekBucket(sessionID)
			if cur == nil || cur.HistoryReqSeq != reqSeq {
				return
			}
			if err != nil {
				if !cur.HistoryReady {
					cur.HistoryFailed = true
					cur.HistoryError = err.Error()
				}
				if w.activeSessionID == sessionID {
					w.loadingSession = false
				}
				return
			}
			if page == nil {
				return
			}
			if !page.Unchanged {
				var merged []TranscriptItem
				if len(page.Append) > 0 {
					merged = append(slices.Clone(cur.DiskItems), page.Append...)
				} else {
					merged = slices.Clone(page.Items)
				}
				cur.DiskItems = merged
				cur.History = merged
				cur.Timings = slices.Clone(page.Timings)
				cur.HasMore = page.HasMore
				cur.FileVersion = page.Version
				cur.ExternalTurn = page.ExternalTurn
				cur.HistoryReady = true
				cur.HistoryFailed = false
				cur.HistoryError = ""
				if cur.Transcript != nil && cur.Transcript.Snapshot.ID == sessionID {
					cur.Transcript.SetHistory(merged)
				}
			}
			if w.activeSessionID == sessionID {
				w.loadingSession = false
				w.transcriptItems = cur.items()
			}
		})
	}()
}

func (w *Workbench) selectSession(sessionID string) {
	if sessionID == "" || sessionID == w.activeSessionID {
		return
	}
	prev := w.activeSessionID
	w.saveActiveToBucket()

	detachPrev := false
	if prev != "" {
		prevBucket := w.peekBucket(prev)
		if prevBucket != nil && prevBucket.Attached && !prevBucket.shouldStayAttached() {
			prevBucket.Attached = false
			detachPrev = true
		}
	}

	w.activeSessionID = sessionID
	w.composerKey++
	w.composerTrigger = nil
	w.mentionResults = nil
	w.lastMentionQuery = ""
	w.transcriptList = ui.ListState{}

	b := w.bucket(sessionID)
	w.syncActiveFromBucket()
	alreadyAttached := b.Attached
	w.loadingSession = !b.HistoryReady && len(w.transcriptItems) == 0
	w.attaching = !alreadyAttached
	w.rebuildFilteredSessions()

	if w.client == nil {
		w.loadingSession = false
		w.attaching = false
		return
	}

	if detachPrev {
		go func(id string) {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			_ = w.client.DetachSession(ctx, id)
		}(prev)
	}

	w.loadSessionHistory(sessionID, !b.HistoryReady)

	if alreadyAttached {
		w.attaching = false
		w.syncWatchedSession()
		w.refreshContextUsage(sessionID)
		if b.Transcript != nil {
			w.refreshWorkspaceCommands(b.Transcript.Snapshot.Cwd, sessionID)
		}
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		snap, err := w.client.AttachSession(ctx, sessionID, false)
		if err != nil {
			w.runUI(func() {
				if w.activeSessionID == sessionID {
					w.loadingSession = false
					w.attaching = false
					w.noticeText = "打开会话失败：" + err.Error()
					w.noticeKind = "error"
					w.syncWatchedSession()
				}
			})
			return
		}
		w.runUI(func() {
			cur := w.bucket(sessionID)
			cur.Attached = true
			if w.activeSessionID == sessionID {
				w.loadingSession = false
				w.attaching = false
				w.applySessionSnapshot(*snap)
				w.refreshContextUsage(sessionID)
				w.refreshWorkspaceCommands(snap.Cwd, sessionID)
			} else {
				w.applySessionSnapshot(*snap)
			}
		})
	}()
}

func (w *Workbench) createSession(cwd string) {
	if w.client == nil {
		return
	}
	if cwd == "" {
		cwd = w.activeCwd()
	}
	prev := w.activeSessionID
	w.saveActiveToBucket()
	detachPrev := false
	if prev != "" {
		prevBucket := w.peekBucket(prev)
		if prevBucket != nil && prevBucket.Attached && !prevBucket.shouldStayAttached() {
			prevBucket.Attached = false
			detachPrev = true
		}
	}
	w.loadingSession = true
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if detachPrev {
			_ = w.client.DetachSession(ctx, prev)
		}
		snap, err := w.client.CreateSession(ctx, cwd)
		if err != nil {
			w.runUI(func() {
				w.loadingSession = false
				w.noticeText = "创建会话失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		w.runUI(func() {
			w.loadingSession = false
			w.activeSessionID = snap.ID
			w.composerKey++
			w.composerTrigger = nil
			w.mentionResults = nil
			w.lastMentionQuery = ""
			w.transcriptList = ui.ListState{}
			b := w.bucket(snap.ID)
			b.Attached = true
			b.HistoryReady = true
			w.syncActiveFromBucket()
			w.applySessionSnapshot(*snap)
			w.refreshWorkspaceCommands(snap.Cwd, snap.ID)
			w.rebuildFilteredSessions()
		})
	}()
}

func (w *Workbench) pickAndCreateSession() {
	if w.pickDirectory == nil {
		w.createSession("")
		return
	}
	go func() {
		dir, err := w.pickDirectory()
		if err != nil || strings.TrimSpace(dir) == "" {
			return
		}
		w.runUI(func() {
			w.createSession(dir)
		})
	}()
}

func (w *Workbench) pushPromptHistory(sessionID, text string) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" || sessionID == "" {
		return
	}
	b := w.bucket(sessionID)
	if len(b.PromptHistory) > 0 && b.PromptHistory[len(b.PromptHistory)-1] == trimmed {
		b.HistoryCursor = -1
		return
	}
	b.PromptHistory = append(b.PromptHistory, trimmed)
	if len(b.PromptHistory) > maxPromptHistory {
		b.PromptHistory = b.PromptHistory[len(b.PromptHistory)-maxPromptHistory:]
	}
	b.HistoryCursor = -1
	b.HistorySavedDraft = ""
}

func (w *Workbench) navigatePromptHistory(dir int) (string, bool) {
	b := w.peekBucket(w.activeSessionID)
	if b == nil || len(b.PromptHistory) == 0 {
		return "", false
	}
	if dir < 0 {
		if b.HistoryCursor == -1 {
			b.HistorySavedDraft = w.draft
			b.HistoryCursor = len(b.PromptHistory) - 1
		} else if b.HistoryCursor > 0 {
			b.HistoryCursor--
		} else {
			return "", false
		}
		return b.PromptHistory[b.HistoryCursor], true
	}
	if b.HistoryCursor == -1 {
		return "", false
	}
	if b.HistoryCursor < len(b.PromptHistory)-1 {
		b.HistoryCursor++
		return b.PromptHistory[b.HistoryCursor], true
	}
	b.HistoryCursor = -1
	return b.HistorySavedDraft, true
}

func (w *Workbench) enqueuePrompt(sessionID, text, batch string, atts []StagedAttachment) {
	b := w.bucket(sessionID)
	if b == nil {
		return
	}
	w.queueSeq++
	b.QueuedPrompts = append(b.QueuedPrompts, PendingPrompt{
		ID:              fmt.Sprintf("q-%d", w.queueSeq),
		Text:            text,
		AttachmentBatch: batch,
		Attachments:     slices.Clone(atts),
	})
}

func (w *Workbench) removeQueuedPrompt(sessionID, queueID string, discard bool) *PendingPrompt {
	b := w.peekBucket(sessionID)
	if b == nil {
		return nil
	}
	for i, item := range b.QueuedPrompts {
		if item.ID == queueID {
			removed := item
			b.QueuedPrompts = append(b.QueuedPrompts[:i], b.QueuedPrompts[i+1:]...)
			if discard && removed.AttachmentBatch != "" && w.client != nil {
				go func(batch string) {
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer cancel()
					_ = w.client.DiscardAttachments(ctx, batch)
				}(removed.AttachmentBatch)
			}
			return &removed
		}
	}
	return nil
}

func (w *Workbench) drainNextQueuedPrompt(sessionID string) {
	if w.client == nil || sessionID == "" {
		return
	}
	b := w.peekBucket(sessionID)
	if b == nil || len(b.QueuedPrompts) == 0 || b.phase() != "idle" {
		return
	}
	next := b.QueuedPrompts[0]
	b.QueuedPrompts = b.QueuedPrompts[1:]
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		snap, err := w.client.Prompt(ctx, sessionID, next.Text, next.AttachmentBatch)
		if err != nil {
			w.runUI(func() {
				w.noticeText = "排队消息发送失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		if snap != nil {
			w.runUI(func() {
				w.applySessionSnapshot(*snap)
				if w.activeSessionID == sessionID {
					w.refreshContextUsage(sessionID)
				}
			})
		}
	}()
}

func (w *Workbench) startEditQueuedPrompt(sessionID, queueID string) {
	b := w.peekBucket(sessionID)
	if b == nil {
		return
	}
	for _, item := range b.QueuedPrompts {
		if item.ID == queueID {
			w.editingQueueID = queueID
			w.draft = item.Text
			w.composerKey++
			w.saveActiveToBucket()
			return
		}
	}
}

func (w *Workbench) cancelEditQueuedPrompt() {
	if w.editingQueueID == "" {
		return
	}
	w.editingQueueID = ""
	w.draft = ""
	w.composerKey++
	w.saveActiveToBucket()
}

func (w *Workbench) steerQueuedPrompt(sessionID, queueID string) {
	removed := w.removeQueuedPrompt(sessionID, queueID, false)
	if removed == nil || w.client == nil {
		return
	}
	if w.editingQueueID == queueID {
		w.editingQueueID = ""
		w.draft = ""
		w.composerKey++
	}
	msg := strings.TrimSpace(removed.Text)
	if msg == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		snap, err := w.client.Steer(ctx, sessionID, msg)
		if err != nil {
			w.runUI(func() {
				w.noticeText = "引导发送失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		if snap != nil {
			w.runUI(func() {
				w.applySessionSnapshot(*snap)
			})
		}
	}()
}

func (w *Workbench) submitText(raw string) {
	w.submitTextWithMode(raw, false)
}

func (w *Workbench) submitTextWithMode(raw string, forceSteer bool) {
	msg := strings.TrimSpace(raw)
	if w.activeSessionID == "" || w.client == nil {
		return
	}
	sessionID := w.activeSessionID
	if w.editingQueueID != "" {
		if b := w.peekBucket(sessionID); b != nil {
			for i := range b.QueuedPrompts {
				if b.QueuedPrompts[i].ID == w.editingQueueID {
					if msg == "" && b.QueuedPrompts[i].AttachmentBatch == "" {
						w.removeQueuedPrompt(sessionID, w.editingQueueID, true)
					} else {
						b.QueuedPrompts[i].Text = msg
					}
					break
				}
			}
		}
		w.editingQueueID = ""
		w.draft = ""
		w.composerKey++
		w.composerTrigger = nil
		w.mentionResults = nil
		w.saveActiveToBucket()
		if w.currentPhase() == "idle" {
			w.drainNextQueuedPrompt(sessionID)
		}
		return
	}
	if msg == "/compact" {
		w.draft = ""
		w.composerKey++
		w.composerTrigger = nil
		w.saveActiveToBucket()
		w.runCompact("")
		return
	}
	if msg == "/reload" {
		w.draft = ""
		w.composerKey++
		w.composerTrigger = nil
		w.saveActiveToBucket()
		w.runReload()
		return
	}
	if msg == "/new" {
		w.draft = ""
		w.composerKey++
		w.composerTrigger = nil
		w.saveActiveToBucket()
		w.createSession("")
		return
	}
	phase := w.currentPhase()
	batch := ""
	stagedAtts := slices.Clone(w.attachments)
	if (!forceSteer || phase != "turn") && len(w.attachments) > 0 {
		batch = w.attachmentBatch
	}
	if msg == "" && batch == "" {
		return
	}
	w.pushPromptHistory(sessionID, msg)
	w.draft = ""
	w.composerKey++
	w.composerTrigger = nil
	w.mentionResults = nil
	if batch != "" {
		w.clearAttachments(false)
	}
	w.saveActiveToBucket()

	if phase == "turn" && !forceSteer {
		w.enqueuePrompt(sessionID, msg, batch, stagedAtts)
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var (
			snap *SessionSnapshot
			err  error
		)
		if phase == "turn" {
			snap, err = w.client.Steer(ctx, sessionID, msg)
		} else {
			snap, err = w.client.Prompt(ctx, sessionID, msg, batch)
		}
		if err != nil {
			w.runUI(func() {
				w.noticeText = "发送失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		if snap != nil {
			w.runUI(func() {
				w.applySessionSnapshot(*snap)
				if w.activeSessionID == sessionID {
					w.refreshContextUsage(sessionID)
				}
			})
		}
	}()
}

func (w *Workbench) abortTurn() {
	if w.activeSessionID == "" || w.client == nil {
		return
	}
	sessionID := w.activeSessionID
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		snap, err := w.client.Abort(ctx, sessionID)
		if err != nil {
			w.runUI(func() {
				w.noticeText = "停止失败：" + err.Error()
				w.noticeKind = "error"
			})
			return
		}
		if snap != nil {
			w.runUI(func() {
				w.applySessionSnapshot(*snap)
			})
		}
	}()
}
