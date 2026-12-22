package session

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const DraftSessionPrefix = "draft:"

func DraftSessionID(cwd string) string {
	return DraftSessionPrefix + filepath.Clean(strings.TrimSpace(cwd))
}

func IsDraftSessionID(id string) bool {
	return strings.HasPrefix(id, DraftSessionPrefix)
}

func DraftSessionCwd(id string) string {
	if !IsDraftSessionID(id) {
		return ""
	}
	return strings.TrimPrefix(id, DraftSessionPrefix)
}

func firstDraftLine(draft string) string {
	trimmed := strings.TrimSpace(draft)
	if trimmed == "" {
		return ""
	}
	line := strings.ReplaceAll(trimmed, "\r\n", "\n")
	if idx := strings.IndexByte(line, '\n'); idx >= 0 {
		line = strings.TrimSpace(line[:idx])
	}
	return line
}

func (h *Hub) EnsureHomeDraftSilent() string {
	if h.ActiveSessionID != "" {
		return h.ActiveSessionID
	}
	targetCwd := strings.TrimSpace(h.HomeTargetCwd())
	if targetCwd == "" {
		return ""
	}
	targetCwd = filepath.Clean(targetCwd)
	id := DraftSessionID(targetCwd)
	if h.Drafts == nil {
		h.Drafts = make(map[string]gateway.SessionMetadata)
	}
	now := time.Now().UnixMilli()
	if _, exists := h.Drafts[id]; !exists {
		h.Drafts[id] = gateway.SessionMetadata{
			ID:        id,
			CreatedAt: now,
			UpdatedAt: now,
			Cwd:       targetCwd,
		}
	}
	b := h.Bucket(id)
	b.HistoryReady = true
	b.Draft = h.Draft
	b.Pasted = slices.Clone(h.Pasted)
	b.Attachments = slices.Clone(h.Attachments)
	b.lastViewed = time.Now().UnixNano()
	h.ActiveSessionID = id
	h.LoadingSession = false
	h.Attaching = false
	h.emitActiveChanged()
	h.SyncWatchedSession()
	h.RefreshWorkspaceCommands(targetCwd, "")
	h.emitSessionsChanged()
	h.emitStateChanged()
	return id
}

func (h *Hub) OpenDraftSession(cwd string) string {
	targetCwd := strings.TrimSpace(cwd)
	if targetCwd == "" {
		targetCwd = strings.TrimSpace(h.ActiveCwd())
	}
	if targetCwd == "" {
		targetCwd = strings.TrimSpace(h.DefaultCwd)
	}
	targetCwd = filepath.Clean(targetCwd)
	id := DraftSessionID(targetCwd)
	if h.Drafts == nil {
		h.Drafts = make(map[string]gateway.SessionMetadata)
	}
	now := time.Now().UnixMilli()
	if _, exists := h.Drafts[id]; !exists {
		h.Drafts[id] = gateway.SessionMetadata{
			ID:        id,
			CreatedAt: now,
			UpdatedAt: now,
			Cwd:       targetCwd,
		}
	}
	b := h.Bucket(id)
	b.HistoryReady = true
	if h.ActiveSessionID == id {
		h.emitSessionsChanged()
		h.emitStateChanged()
		return id
	}
	h.SelectSession(id)
	return id
}

func (h *Hub) DiscardDraft(id string) {
	if !IsDraftSessionID(id) {
		h.discardSessionDraft(id)
		return
	}
	delete(h.Drafts, id)
	delete(h.Buckets, id)
	delete(h.savedDrafts, id)
	h.scheduleComposerPersist()
	if h.ActiveSessionID == id {
		h.ActiveSessionID = ""
		h.SyncActiveFromBucket()
		h.SyncWatchedSession()
		h.emitComposerReset()
		h.emitTimelineChanged()
		h.emitStateChanged()
	}
	h.emitSessionsChanged()
}

func (h *Hub) discardSessionDraft(id string) {
	if id == "" {
		return
	}
	delete(h.savedDrafts, id)
	b := h.PeekBucket(id)
	if b == nil {
		h.scheduleComposerPersist()
		h.emitSessionsChanged()
		return
	}
	h.endQueueEdit(b, false)
	if id == h.ActiveSessionID {
		h.Draft = ""
		h.Pasted = nil
		h.emitComposerReset()
		h.ClearAttachments(true)
		h.emitSessionsChanged()
		return
	}
	for _, a := range b.Attachments {
		h.dropAttachment(a, nil)
	}
	h.discardStaged(b.AttachmentBatch, nil)
	b.Draft = ""
	b.Pasted = nil
	b.Attachments = nil
	b.AttachmentBatch = ""
	b.restoredRefs = nil
	h.scheduleComposerPersist()
	h.emitSessionsChanged()
}

func (h *Hub) AllSessions() []gateway.SessionMetadata {
	out := make([]gateway.SessionMetadata, 0, len(h.Sessions)+len(h.Drafts))
	out = append(out, h.Sessions...)
	for _, d := range h.Drafts {
		out = append(out, d)
	}
	sortSessionMetadata(out)
	return out
}

func (h *Hub) SearchSessions(query string) []gateway.SessionMetadata {
	q := strings.ToLower(strings.TrimSpace(query))
	all := h.AllSessions()
	out := make([]gateway.SessionMetadata, 0, len(all))
	for _, sess := range all {
		if q != "" {
			title := strings.ToLower(h.SessionTitle(sess))
			proj := strings.ToLower(ProjectName(sess.Cwd))
			cwd := strings.ToLower(sess.Cwd)
			if !strings.Contains(title, q) && !strings.Contains(proj, q) && !strings.Contains(cwd, q) {
				continue
			}
		}
		out = append(out, sess)
	}
	return out
}

func (h *Hub) SessionByID(id string) (gateway.SessionMetadata, bool) {
	if d, ok := h.Drafts[id]; ok {
		return d, true
	}
	for _, s := range h.Sessions {
		if s.ID == id {
			return s, true
		}
	}
	for _, s := range h.Subagents {
		if s.ID == id {
			return s, true
		}
	}
	return gateway.SessionMetadata{}, false
}

func (h *Hub) IsSubagent(id string) bool {
	for _, s := range h.Subagents {
		if s.ID == id {
			return true
		}
	}
	return false
}

func (h *Hub) SubagentTask(parentID, subID string) string {
	b := h.PeekBucket(parentID)
	if b == nil || b.Transcript == nil {
		return ""
	}
	for _, t := range b.Transcript.Snapshot.Tasks {
		if t.Kind == "agent" && t.SessionID == subID && (t.Status == "running" || t.Status == "queued") {
			return t.ID
		}
	}
	return ""
}

func (h *Hub) StopTask(sessionID, taskID string) {
	if h.Client == nil || sessionID == "" || taskID == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := h.Client.StopTask(ctx, sessionID, taskID); err != nil {
			h.RunUI(func() { h.Notify("error", locales.ErrStop(err.Error())) })
		}
	}()
}

func (h *Hub) SubagentsOf(parentID string) []gateway.SessionMetadata {
	var out []gateway.SessionMetadata
	for _, s := range h.Subagents {
		if s.ParentSessionID == parentID {
			out = append(out, s)
		}
	}
	return out
}

func (h *Hub) SessionState(id string) string {
	if h.IsSessionAwaitingAnswer(id) {
		return "waiting"
	}
	if h.IsSessionRunning(id) {
		return "running"
	}
	if state := h.Finished[id]; state == "complete" {
		return "unread"
	} else if state == "error" {
		return "error"
	}
	if IsDraftSessionID(id) || h.SessionHasDraft(id) {
		return "draft"
	}
	return ""
}

func (h *Hub) SessionHasDraft(id string) bool {
	if id == "" || id == h.ActiveSessionID || IsDraftSessionID(id) {
		return false
	}
	if b := h.PeekBucket(id); b != nil {
		return b.QueueEdit != nil || hasDraftContent(b.Draft, b.Pasted, len(b.Attachments))
	}
	saved, ok := h.savedDrafts[id]
	return ok && hasDraftContent(saved.Draft, saved.Pasted, len(saved.Attachments))
}

func (h *Hub) InboxSortTime(s gateway.SessionMetadata) int64 {
	ts := sessionSortTime(s)
	if b := h.PeekBucket(s.ID); b != nil && b.ReturnedAt > ts {
		return b.ReturnedAt
	}
	return ts
}

func StatePriority(state string) int {
	switch state {
	case "waiting":
		return 5
	case "error":
		return 4
	case "running":
		return 3
	case "unread":
		return 2
	case "draft":
		return 1
	default:
		return 0
	}
}

func sanitizeExportName(title, fallback string) string {
	cleaned := strings.TrimSpace(title)
	if cleaned == "" {
		cleaned = fallback
	}
	replacer := strings.NewReplacer(
		"/", "-", "\\", "-", ":", "-", "*", "-", "?", "", "\"", "", "<", "", ">", "", "|", "-",
	)
	cleaned = strings.TrimSpace(replacer.Replace(cleaned))
	runes := []rune(cleaned)
	if len(runes) > 64 {
		cleaned = string(runes[:64])
	}
	if cleaned == "" {
		return "session"
	}
	return cleaned
}

func (h *Hub) ExportSession(id, format string) {
	saveFn := h.Hooks.SaveFile
	if h.Client == nil || id == "" || IsDraftSessionID(id) || saveFn == nil {
		return
	}
	title := id
	if s, ok := h.SessionByID(id); ok {
		title = h.SessionTitle(s)
	}
	ext := "jsonl"
	filterName := "JSONL"
	if format == "html" {
		ext = "html"
		filterName = "HTML"
	}
	fileName := sanitizeExportName(title, id) + "." + ext
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		data, err := h.Client.ExportSession(ctx, id, format)
		if err != nil {
			h.RunUI(func() {
				h.Notify("error", locales.ErrExportSession(err.Error()))
			})
			return
		}
		if err := saveFn(fileName, filterName, ext, data); err != nil {
			if err.Error() == "cancelled" {
				return
			}
			h.RunUI(func() {
				h.Notify("error", locales.ErrExportSession(err.Error()))
			})
			return
		}
		h.RunUI(func() {
			h.Notify("info", locales.ExportSessionDone(fileName))
		})
	}()
}

func snapshotEndedWithError(snap gateway.SessionSnapshot) bool {
	if snap.Activity != nil && snap.Activity.ErrorMessage != "" {
		return true
	}
	for i := len(snap.Transcript) - 1; i >= 0; i-- {
		it := snap.Transcript[i]
		if it.Role == "user" {
			return false
		}
		if it.Role == "assistant" {
			return it.Status == "error" || it.StopReason == "error" || it.ErrorMessage != ""
		}
	}
	return false
}

func snapshotErrorBody(snap gateway.SessionSnapshot) string {
	if snap.Activity != nil && strings.TrimSpace(snap.Activity.ErrorMessage) != "" {
		return strings.TrimSpace(snap.Activity.ErrorMessage)
	}
	for i := len(snap.Transcript) - 1; i >= 0; i-- {
		it := snap.Transcript[i]
		if it.Role == "user" {
			break
		}
		if it.Role == "assistant" && strings.TrimSpace(it.ErrorMessage) != "" {
			return strings.TrimSpace(it.ErrorMessage)
		}
	}
	return locales.NotifyTurnFailedBody()
}

func (h *Hub) sessionNotificationTitle(id string) string {
	if s, ok := h.SessionByID(id); ok {
		return h.SessionTitle(s)
	}
	return locales.SessionFallbackTitle(id)
}

func (h *Hub) cleanupEmptyDraft(id string) {
	if !IsDraftSessionID(id) {
		return
	}
	b := h.PeekBucket(id)
	if b != nil && hasDraftContent(b.Draft, b.Pasted, len(b.Attachments)) {
		return
	}
	delete(h.Drafts, id)
	delete(h.Buckets, id)
	delete(h.savedDrafts, id)
	h.scheduleComposerPersist()
}

func (h *Hub) pruneFinished() {
	if len(h.Finished) == 0 {
		return
	}
	alive := make(map[string]struct{}, len(h.Sessions))
	for _, s := range h.Sessions {
		alive[s.ID] = struct{}{}
	}
	for id := range h.Finished {
		if _, ok := alive[id]; !ok {
			delete(h.Finished, id)
		}
	}
}

func (h *Hub) hasUnreadOrError(id string) bool {
	if h.Finished == nil {
		return false
	}
	_, ok := h.Finished[id]
	return ok
}

func (h *Hub) MarkFinished(id, outcome string) {
	if id == "" || outcome == "" || id == h.ActiveSessionID {
		return
	}
	if h.Finished == nil {
		h.Finished = make(map[string]string)
	}
	h.Finished[id] = outcome
}

func (h *Hub) ClearFinished(id string) bool {
	if !h.hasUnreadOrError(id) {
		return false
	}
	delete(h.Finished, id)
	return true
}

func UniqueCleanPaths(paths []string) []string {
	seen := make(map[string]struct{}, len(paths))
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		cleaned := strings.TrimSpace(p)
		if cleaned == "" {
			continue
		}
		cleaned = filepath.Clean(cleaned)
		key := strings.ToLower(cleaned)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, cleaned)
	}
	return out
}

func ContainsPath(paths []string, target string) bool {
	key := strings.ToLower(filepath.Clean(strings.TrimSpace(target)))
	return slices.ContainsFunc(paths, func(p string) bool {
		return strings.ToLower(filepath.Clean(strings.TrimSpace(p))) == key
	})
}
