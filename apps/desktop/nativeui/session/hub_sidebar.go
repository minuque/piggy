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
	runes := []rune(line)
	if len(runes) > 36 {
		return string(runes[:36]) + "…"
	}
	return line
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
		return
	}
	delete(h.Drafts, id)
	delete(h.Buckets, id)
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

func (h *Hub) AllSessions() []gateway.SessionMetadata {
	out := make([]gateway.SessionMetadata, 0, len(h.Sessions)+len(h.Drafts))
	out = append(out, h.Sessions...)
	for _, d := range h.Drafts {
		out = append(out, d)
	}
	sortSessionMetadata(out)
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
	if IsDraftSessionID(id) {
		return "draft"
	}
	if b := h.PeekBucket(id); b != nil && strings.TrimSpace(b.Draft) != "" {
		return "draft"
	}
	return ""
}

func (h *Hub) RunningSince(id string) int64 {
	b := h.PeekBucket(id)
	if b == nil || !b.LiveRunning {
		return 0
	}
	return b.RunningStartedAt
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

type FamilyMember struct {
	Session   gateway.SessionMetadata
	Title     string
	Project   string
	State     string
	Depth     int
	Archived  bool
	IsCurrent bool
	IsParent  bool
}

type SessionFamilyInfo struct {
	RootID  string
	Parent  *FamilyMember
	Members []FamilyMember
}

func (h *Hub) SessionFamily(id string) SessionFamilyInfo {
	cur, ok := h.SessionByID(id)
	if !ok || IsDraftSessionID(id) {
		return SessionFamilyInfo{}
	}
	byID := make(map[string]gateway.SessionMetadata, len(h.Sessions))
	children := make(map[string][]gateway.SessionMetadata)
	for _, s := range h.Sessions {
		byID[s.ID] = s
		if s.ParentSessionID != "" {
			children[s.ParentSessionID] = append(children[s.ParentSessionID], s)
		}
	}
	rootID := cur.ID
	seenUp := map[string]bool{rootID: true}
	for {
		node, exists := byID[rootID]
		if !exists || node.ParentSessionID == "" || seenUp[node.ParentSessionID] {
			break
		}
		if _, parentExists := byID[node.ParentSessionID]; !parentExists {
			break
		}
		rootID = node.ParentSessionID
		seenUp[rootID] = true
	}
	for k := range children {
		sortSessionMetadata(children[k])
	}
	var members []FamilyMember
	visited := make(map[string]bool)
	var walk func(nodeID string, depth int)
	walk = func(nodeID string, depth int) {
		if visited[nodeID] {
			return
		}
		node, exists := byID[nodeID]
		if !exists {
			return
		}
		visited[nodeID] = true
		_, archived := h.Archives[node.ID]
		members = append(members, FamilyMember{
			Session:   node,
			Title:     h.SessionTitle(node),
			Project:   ProjectName(node.Cwd),
			State:     h.SessionState(node.ID),
			Depth:     depth,
			Archived:  archived,
			IsCurrent: node.ID == id,
			IsParent:  cur.ParentSessionID != "" && node.ID == cur.ParentSessionID,
		})
		for _, ch := range children[nodeID] {
			walk(ch.ID, depth+1)
		}
	}
	walk(rootID, 0)
	if len(members) <= 1 {
		return SessionFamilyInfo{}
	}
	var parent *FamilyMember
	for i := range members {
		if members[i].IsParent {
			m := members[i]
			parent = &m
			break
		}
	}
	return SessionFamilyInfo{
		RootID:  rootID,
		Parent:  parent,
		Members: members,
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

func (h *Hub) ExportSession(id, format string, saveFn func(defaultName, filterName, ext string, data []byte) error) {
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
	if b != nil && (strings.TrimSpace(b.Draft) != "" || len(b.Attachments) > 0) {
		return
	}
	delete(h.Drafts, id)
	delete(h.Buckets, id)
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
	if id == "" || outcome == "" {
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
