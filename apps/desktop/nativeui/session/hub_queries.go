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

func (h *Hub) CanDeleteSession(id string) bool {
	if id == h.ActiveSessionID || h.IsSessionRunning(id) {
		return false
	}
	b := h.PeekBucket(id)
	return b == nil || !b.ShouldStayAttached()
}

func (h *Hub) IsSessionRunning(id string) bool {
	b := h.PeekBucket(id)
	if b != nil && b.LiveRunning {
		return true
	}
	if id == h.ActiveSessionID && h.CurrentPhase() != "idle" {
		return true
	}
	return false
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
	return false
}

func (h *Hub) AnySessionRunning() bool {
	if h.CurrentPhase() != "idle" {
		return true
	}
	for _, b := range h.Buckets {
		if b.LiveRunning {
			return true
		}
	}
	return false
}

func (h *Hub) SyncCloseGuard() {
	if h.Hooks.OnCloseGuard != nil {
		h.Hooks.OnCloseGuard(h.AnySessionRunning())
	}
}

func (h *Hub) ActiveTimings() []gateway.TurnTiming {
	b := h.PeekBucket(h.ActiveSessionID)
	if b == nil {
		return nil
	}
	return b.Timings
}

func (h *Hub) ActiveExternalTurn() bool {
	b := h.PeekBucket(h.ActiveSessionID)
	if b == nil {
		return false
	}
	return b.ExternalTurn
}

func (h *Hub) ActiveCwd() string {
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
	return h.DefaultCwd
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
	if strings.TrimSpace(s.SessionName) != "" {
		return strings.TrimSpace(s.SessionName)
	}
	if card, ok := h.Cards[s.ID]; ok && strings.TrimSpace(card.FirstMessage) != "" {
		first := strings.ReplaceAll(strings.TrimSpace(card.FirstMessage), "\n", " ")
		runes := []rune(first)
		if len(runes) > 36 {
			return string(runes[:36]) + "…"
		}
		return first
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
	base := filepath.Base(cwd)
	if base == "" || base == "." || base == string(filepath.Separator) {
		return cwd
	}
	return base
}

func (h *Hub) ChildSessionsOf(parentID string) []gateway.SessionMetadata {
	var out []gateway.SessionMetadata
	for _, s := range h.Sessions {
		if s.ParentSessionID == parentID {
			out = append(out, s)
		}
	}
	return out
}
