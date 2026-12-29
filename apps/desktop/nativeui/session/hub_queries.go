package session

import (
	"path/filepath"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func (h *Hub) SessionPhase(id string) string {
	b := h.PeekBucket(id)
	if b != nil {
		return b.Phase()
	}
	return "idle"
}

func (h *Hub) CurrentPhase() string {
	if h.Transcript != nil && h.Transcript.Snapshot.Phase != "" {
		return h.Transcript.Snapshot.Phase
	}
	return h.SessionPhase(h.ActiveSessionID)
}

func (h *Hub) AwaitingTurn() bool {
	b := h.PeekBucket(h.ActiveSessionID)
	return b != nil && b.sendingEcho != ""
}

func (h *Hub) CanDeleteSession(id string) bool {
	if h.ShouldStayAttached(id) || h.SideChatRunning(id) {
		return false
	}
	return h.side == nil || !h.side.ShouldStayAttached(id)
}

func (h *Hub) IsSessionAwaitingAnswer(id string) bool {
	for i := range h.ExtDialogs {
		if h.ExtDialogs[i].SessionID == id {
			return true
		}
	}
	if b := h.PeekBucket(id); b != nil && b.waitingAsk != "" {
		return true
	}
	for _, s := range h.Sessions {
		if s.ID == id && s.AwaitingAnswer {
			return true
		}
	}
	return h.IsDispatcher(id) && h.Dispatcher.AwaitingAnswer
}

func (h *Hub) SyncCloseGuard() {
	if h.Hooks.OnCloseGuard != nil {
		h.Hooks.OnCloseGuard(h.AnySessionRunning())
	}
}

func (h *Hub) ActiveExternalTurn() bool {
	b := h.PeekBucket(h.ActiveSessionID)
	if b == nil {
		return false
	}
	return b.ExternalTurn
}

func (h *Hub) SetHomeCwd(cwd string) {
	clean := ""
	if trimmed := strings.TrimSpace(cwd); trimmed != "" {
		clean = filepath.Clean(trimmed)
	}
	if h.HomeCwd == clean {
		return
	}
	h.HomeCwd = clean
	if h.ActiveSessionID == "" && clean != "" {
		h.RefreshWorkspaceCommands(clean, "")
	}
	h.emitStateChanged()
}

func (h *Hub) ActiveNoProject() bool {
	if IsNoProjectDraft(h.ActiveSessionID) {
		return true
	}
	s, ok := h.SessionByID(h.ActiveSessionID)
	return ok && s.Ephemeral && s.ProjectCwd == "" && !s.Dispatcher
}

func (h *Hub) HomeTargetCwd() string {
	if IsNoProjectDraft(h.ActiveSessionID) {
		return ""
	}
	if IsDraftSessionID(h.ActiveSessionID) {
		if cwd := DraftSessionCwd(h.ActiveSessionID); cwd != "" {
			return cwd
		}
	}
	if strings.TrimSpace(h.HomeCwd) != "" {
		return h.HomeCwd
	}
	var bestCwd string
	var bestTS int64
	for _, s := range h.Sessions {
		if strings.TrimSpace(s.ProjectDir()) == "" || h.Archives[s.ID] > 0 || s.ParentSessionID != "" {
			continue
		}
		ts := s.UpdatedAt
		if ts == 0 {
			ts = s.CreatedAt
		}
		if bestCwd == "" || ts > bestTS {
			bestCwd = s.ProjectDir()
			bestTS = ts
		}
	}
	if bestCwd != "" {
		return bestCwd
	}
	for _, p := range h.Prefs.PinnedProjects {
		if strings.TrimSpace(p) != "" {
			return filepath.Clean(p)
		}
	}
	return ""
}

func (h *Hub) ActiveCwd() string {
	if h.IsDispatcher(h.ActiveSessionID) || IsNoProjectDraft(h.ActiveSessionID) {
		return ""
	}
	if IsDraftSessionID(h.ActiveSessionID) {
		if cwd := DraftSessionCwd(h.ActiveSessionID); cwd != "" {
			return cwd
		}
	}
	if h.Transcript != nil && h.Transcript.Snapshot.Cwd != "" {
		return h.Transcript.Snapshot.Cwd
	}
	for _, s := range h.Sessions {
		if s.ID == h.ActiveSessionID && s.Cwd != "" {
			return s.Cwd
		}
	}
	return h.HomeTargetCwd()
}

func (h *Hub) SessionTitle(s gateway.SessionMetadata) string {
	if IsDraftSessionID(s.ID) {
		if b := h.PeekBucket(s.ID); b != nil {
			if first := firstDraftLine(b.Draft); first != "" {
				return first
			}
		}
		if saved, ok := h.savedDrafts[s.ID]; ok {
			if first := firstDraftLine(saved.Draft); first != "" {
				return first
			}
		}
		return locales.NewSession()
	}
	if s.Dispatcher {
		return locales.DispatcherTitle()
	}
	if strings.TrimSpace(s.SessionName) != "" {
		return strings.TrimSpace(s.SessionName)
	}
	if card, ok := h.Cards[s.ID]; ok && strings.TrimSpace(card.FirstMessage) != "" {
		return strings.ReplaceAll(strings.TrimSpace(card.FirstMessage), "\n", " ")
	}
	if s.SideChat {
		return locales.SideChatNew()
	}
	if len(s.ID) > 8 {
		return locales.SessionFallbackTitle(s.ID[:8])
	}
	return locales.NewSession()
}

func ProjectName(cwd string) string {
	if strings.TrimSpace(cwd) == "" {
		return locales.NoFolder()
	}
	base := mentionBaseName(cwd)
	if strings.HasSuffix(base, ":") {
		return cwd
	}
	return base
}
