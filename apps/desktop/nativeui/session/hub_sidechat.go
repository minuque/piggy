package session

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const NewSideChatTarget = "new"

func NewSideHub(parent *Hub, hooks HubHooks) *Hub {
	side := &Hub{
		Hooks:  hooks,
		parent: parent,
		Prefs:  parent.Prefs,
		CatalogState: CatalogState{
			Drafts:       make(map[string]gateway.SessionMetadata),
			Finished:     make(map[string]string),
			Cards:        make(map[string]gateway.SessionCard),
			Archives:     make(map[string]int64),
			WorkspaceGit: make(map[string]gateway.WorkspaceGit),
		},
		ExtensionRuntimeState: ExtensionRuntimeState{
			ExtStatus:   make(map[string]string),
			answeredExt: make(map[string]string),
		},
		ActiveViewState: ActiveViewState{
			ExpandedTools:    make(map[string]bool),
			ExpandedThinking: make(map[string]bool),
			contextFetch:     make(map[string]bool),
		},
		Buckets:     make(map[string]*Bucket),
		savedDrafts: make(map[string]savedDraft),
	}
	parent.side = side
	side.mirror()
	return side
}

func (h *Hub) mirror() {
	p := h.parent
	h.Client = p.Client
	h.DefaultCwd, h.HomeCwd = p.DefaultCwd, p.HomeCwd
	h.ConnectionState = p.ConnectionState
	h.Models, h.ScopedModels = p.Models, p.ScopedModels
	h.DefaultModel, h.DefaultThinking = p.DefaultModel, p.DefaultThinking
	h.Prefs, h.ThemeOverride = p.Prefs, p.ThemeOverride
	h.HideThinkingBlock, h.Keybindings = p.HideThinkingBlock, p.Keybindings
	h.Cards, h.Archives, h.WorkspaceGit = p.Cards, p.Archives, p.WorkspaceGit
	h.Sessions = slices.Clone(p.SideChats)
}

func (h *Hub) syncSide() {
	if h.side == nil {
		return
	}
	h.side.mirror()
	h.side.emitStateChanged()
}

func (h *Hub) sideChat(id string) (gateway.SessionMetadata, bool) {
	i := slices.IndexFunc(h.SideChats, func(s gateway.SessionMetadata) bool { return s.ID == id })
	if i < 0 {
		return gateway.SessionMetadata{}, false
	}
	return h.SideChats[i], true
}

func (h *Hub) IsSideChat(id string) bool {
	_, ok := h.sideChat(id)
	return ok
}

func (h *Hub) SideChatsOf(parentID string) []gateway.SessionMetadata {
	var out []gateway.SessionMetadata
	for _, s := range h.SideChats {
		if s.SideChatParentID == parentID {
			out = append(out, s)
		}
	}
	sortSessionMetadata(out)
	return out
}

func (h *Hub) CanSideChat(id string) bool {
	if id == "" || IsDraftSessionID(id) || h.IsDispatcher(id) || h.IsSubagent(id) || h.IsSideChat(id) {
		return false
	}
	_, ok := h.SessionByID(id)
	return ok
}

func (h *Hub) SideDraftID(parentID string) string {
	cwd := h.DefaultCwd
	if s, ok := h.SessionByID(parentID); ok && s.Cwd != "" {
		cwd = s.Cwd
	}
	return DraftSessionID(cwd) + sideDraftSeparator + parentID
}

func (h *Hub) SideParentID(id string) string {
	if h.parent != nil {
		return h.parent.SideParentID(id)
	}
	if IsDraftSessionID(id) {
		_, parentID, _ := strings.Cut(id, sideDraftSeparator)
		return parentID
	}
	s, _ := h.sideChat(id)
	return s.SideChatParentID
}

func closesTurnItem(it gateway.TranscriptItem) bool {
	if it.Role != "assistant" {
		return false
	}
	if it.StopReason == "stop" || it.StopReason == "length" || (it.StopReason == "" && it.Status == "complete") {
		return !slices.ContainsFunc(it.Content, func(part gateway.ContentPart) bool { return part.Type == "toolCall" })
	}
	return false
}

func (h *Hub) SideInheritedParentTitle(id string) string {
	parent := h.parent
	if parent == nil {
		parent = h
	}
	if IsDraftSessionID(id) {
		parentID := parent.SideParentID(id)
		p, ok := parent.SessionByID(parentID)
		if !ok {
			return ""
		}
		if b := parent.PeekBucket(parentID); b != nil && b.HistoryReady && !b.HasMore && !slices.ContainsFunc(b.Items(), closesTurnItem) {
			return ""
		}
		return parent.SessionTitle(p)
	}
	meta, ok := parent.sideChat(id)
	if !ok || meta.SideChatForkEntryID == "" {
		return ""
	}
	p, ok := parent.SessionByID(meta.SideChatParentID)
	if !ok {
		return ""
	}
	return parent.SessionTitle(p)
}

func (h *Hub) ResolveSideChat(parentID, target string) string {
	if target == NewSideChatTarget {
		return h.SideDraftID(parentID)
	}
	for _, id := range []string{target, h.activeSideChat[parentID]} {
		if id != "" && h.SideParentID(id) == parentID {
			return id
		}
	}
	if list := h.SideChatsOf(parentID); len(list) > 0 {
		return list[0].ID
	}
	return h.SideDraftID(parentID)
}

func (h *Hub) rememberSideChat(parentID, id string) {
	if h.activeSideChat == nil {
		h.activeSideChat = make(map[string]string)
	}
	h.activeSideChat[parentID] = id
}

func (h *Hub) HasRememberedSideChat(parentID string) bool {
	return h.IsSideChat(h.activeSideChat[parentID]) || len(h.SideChatsOf(parentID)) > 0
}

func (h *Hub) SideChatRunning(parentID string) bool {
	return slices.ContainsFunc(h.SideChatsOf(parentID), func(s gateway.SessionMetadata) bool { return h.IsSessionRunning(s.ID) })
}

func (h *Hub) ShowSideChat(id string) {
	parentID := h.SideParentID(id)
	if h.parent == nil || parentID == "" {
		return
	}
	if IsDraftSessionID(id) {
		if _, ok := h.Drafts[id]; !ok {
			now := time.Now().UnixMilli()
			h.Drafts[id] = gateway.SessionMetadata{ID: id, CreatedAt: now, UpdatedAt: now, Cwd: DraftSessionCwd(id)}
		}
		h.Bucket(id).HistoryReady = true
	}
	h.parent.rememberSideChat(parentID, id)
	h.SelectSession(id)
}

func (h *Hub) upsertSideChat(meta gateway.SessionMetadata) {
	if i := slices.IndexFunc(h.SideChats, func(s gateway.SessionMetadata) bool { return s.ID == meta.ID }); i >= 0 {
		h.SideChats[i] = meta
	} else {
		h.SideChats = append(h.SideChats, meta)
	}
	h.emitSessionsChanged()
}

func (h *Hub) parentModel() (gateway.ModelRef, string, bool) {
	if h.parent == nil {
		return gateway.ModelRef{}, "", false
	}
	b := h.parent.PeekBucket(h.parent.SideParentID(h.ActiveSessionID))
	if b == nil || b.Transcript == nil || b.Transcript.Snapshot.Model.ID == "" {
		return gateway.ModelRef{}, "", false
	}
	return b.Transcript.Snapshot.Model, b.Transcript.Snapshot.ThinkingLevel, true
}

func (h *Hub) draftSessionCreator(draftID, cwd string) func(context.Context) (*gateway.SessionSnapshot, error) {
	client, parent := h.Client, h.parent
	if parent == nil {
		return func(ctx context.Context) (*gateway.SessionSnapshot, error) {
			return client.CreateSession(ctx, cwd)
		}
	}
	parentID := parent.SideParentID(draftID)
	model, thinking, _ := h.ActiveModel()
	return func(ctx context.Context) (*gateway.SessionSnapshot, error) {
		snap, meta, err := client.CreateSideChat(ctx, parentID, "", &model, thinking)
		if err != nil {
			return nil, err
		}
		created := *meta
		created.SideChat, created.SideChatParentID = true, parentID
		h.RunUI(func() {
			parent.rememberSideChat(parentID, created.ID)
			parent.upsertSideChat(created)
		})
		return snap, nil
	}
}

func (h *Hub) forwardToSide(ev gateway.ServerEvent) bool {
	if h.side == nil {
		return false
	}
	id := ev.SessionID
	var snap gateway.SessionSnapshot
	switch ev.Type {
	case "session_snapshot":
		if json.Unmarshal(ev.Snapshot, &snap) != nil {
			return false
		}
		id = snap.ID
	case "session_progress", "session_history", "session_file_changed", "session_released":
	default:
		return false
	}
	if id == "" || !h.IsSideChat(id) && h.side.PeekBucket(id) == nil {
		return false
	}
	if i := slices.IndexFunc(h.SideChats, func(s gateway.SessionMetadata) bool { return s.ID == id }); i >= 0 && snap.Name != "" && h.SideChats[i].SessionName != snap.Name {
		h.SideChats[i].SessionName = snap.Name
		h.emitSessionsChanged()
	}
	h.side.HandleServerEvent(ev)
	return true
}
