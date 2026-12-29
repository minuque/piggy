package session

import (
	"context"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func (h *Hub) OpenTree(sessionID string) {
	if sessionID == "" || IsDraftSessionID(sessionID) {
		return
	}
	if h.IsSideChat(sessionID) {
		h.SelectSession(sessionID)
		if h.side != nil && h.side.Hooks.OnOpenTree != nil {
			h.side.Hooks.OnOpenTree()
		}
		return
	}
	if h.Hooks.OnOpenTree == nil {
		return
	}
	h.SelectSession(sessionID)
	h.Hooks.OnOpenTree()
}

func (h *Hub) LoadTree(sessionID string, done func(gateway.SessionTreeView, error)) {
	if h.Client == nil || sessionID == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var tree *gateway.SessionTreeView
		_, err := h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
			t, err := h.Client.SessionTree(ctx, sessionID)
			tree = t
			return nil, err
		})
		h.RunUI(func() {
			if err != nil || tree == nil {
				done(gateway.SessionTreeView{}, err)
				return
			}
			done(*tree, nil)
		})
	}()
}

func (h *Hub) NavigateTree(sessionID, entryID string, summarize bool, done func(error)) {
	if h.Client == nil || sessionID == "" || entryID == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		editorText := ""
		snap, err := h.runAttachedSessionCommand(ctx, sessionID, func() (*gateway.SessionSnapshot, error) {
			s, text, err := h.Client.NavigateTree(ctx, sessionID, entryID, summarize)
			editorText = text
			return s, err
		})
		h.RunUI(func() {
			if err != nil {
				h.Notify("error", locales.ErrNavigateTree(err.Error()))
				done(err)
				return
			}
			if snap != nil {
				h.ApplySessionSnapshot(*snap)
			}
			h.LoadSessionHistory(sessionID, true)
			if editorText != "" && h.ActiveSessionID == sessionID {
				h.Draft = editorText
				h.emitComposerReset()
			}
			if h.ActiveSessionID == sessionID {
				h.RefreshContextUsage(sessionID)
			}
			done(nil)
		})
	}()
}
