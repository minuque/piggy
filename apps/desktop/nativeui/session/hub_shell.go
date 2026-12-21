package session

import (
	"context"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func ParseShellLine(text string) (line string, exclude bool, ok bool) {
	rest, ok := cutBang(strings.TrimSpace(text))
	if !ok {
		return "", false, false
	}
	if quiet, found := cutBang(rest); found {
		return strings.TrimSpace(quiet), true, true
	}
	return strings.TrimSpace(rest), false, true
}

func cutBang(text string) (string, bool) {
	for _, bang := range []string{"!", "！"} {
		if rest, found := strings.CutPrefix(text, bang); found {
			return rest, true
		}
	}
	return text, false
}

func (h *Hub) RunShell(line string, exclude bool) {
	sessionID := h.ActiveSessionID
	if h.Client == nil || sessionID == "" || line == "" {
		return
	}
	if h.CurrentPhase() != "idle" {
		h.Notify("warning", locales.ErrShellBusy())
		return
	}
	h.emitScrollToEnd()
	isDraft := IsDraftSessionID(sessionID)
	var draftModel gateway.ModelRef
	var draftThinking string
	if b := h.PeekBucket(sessionID); isDraft && b != nil {
		draftModel, draftThinking = b.DraftModel, b.DraftThinking
	}
	go func() {
		if isDraft {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			created, err := h.Client.CreateSession(ctx, DraftSessionCwd(sessionID))
			if err != nil {
				h.RunUI(func() {
					h.Notify("error", locales.ErrCreateSession(err.Error()))
				})
				return
			}
			draftID := sessionID
			sessionID = created.ID
			h.RunUI(func() {
				h.adoptCreatedDraft(draftID, created)
			})
			if draftModel.ID != "" && draftModel != created.Model {
				h.applyDraftSetting(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
					return h.Client.SetModel(ctx, sessionID, draftModel)
				}, locales.ErrSwitchModel)
			}
			if draftThinking != "" && draftThinking != created.ThinkingLevel {
				h.applyDraftSetting(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
					return h.Client.SetThinkingLevel(ctx, sessionID, draftThinking)
				}, locales.ErrSwitchThinking)
			}
		}
		snap, err := h.runAttachedSessionCommand(context.Background(), sessionID, func() (*gateway.SessionSnapshot, error) {
			return h.Client.Shell(context.Background(), sessionID, line, exclude)
		})
		h.RunUI(func() {
			if err != nil {
				h.Notify("error", locales.ErrShell(err.Error()))
				return
			}
			if snap != nil {
				h.ApplySessionSnapshot(*snap)
			}
			if h.ActiveSessionID == sessionID {
				h.RefreshContextUsage(sessionID)
			}
		})
	}()
}
