package session

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const keybindingsPath = "/api/v1/platform/keybindings"

func (h *Hub) ApplyKeybindings(v gateway.KeybindingsView) {
	h.Keybindings = v
	if h.Hooks.OnKeybindingsChange != nil {
		h.Hooks.OnKeybindingsChange(v)
	}
}

func (h *Hub) KeyFor(id string) string {
	for _, b := range h.Keybindings.Bindings {
		if b.ID == id {
			return b.Key
		}
	}
	return ""
}

func (h *Hub) PatchKeybinding(id string, key *string) {
	if h.Client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp gateway.KeybindingsView
		var value any
		if key != nil {
			value = *key
		}
		err := h.Client.DoJSON(ctx, http.MethodPatch, keybindingsPath, map[string]any{"id": id, "key": value}, &resp)
		h.RunUI(func() {
			if err != nil {
				h.Notify("error", locales.ErrSaveKeybinding(err.Error()))
				return
			}
			h.ApplyKeybindings(resp)
		})
	}()
}

func (h *Hub) ResetKeybindings() {
	if h.Client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp gateway.KeybindingsView
		err := h.Client.DoJSON(ctx, http.MethodDelete, keybindingsPath, nil, &resp)
		h.RunUI(func() {
			if err != nil {
				h.Notify("error", locales.ErrSaveKeybinding(err.Error()))
				return
			}
			h.ApplyKeybindings(resp)
		})
	}()
}

func (h *Hub) loadKeybindings(ctx context.Context) (gateway.KeybindingsView, bool) {
	var v gateway.KeybindingsView
	return v, h.Client.DoJSON(ctx, http.MethodGet, keybindingsPath, nil, &v) == nil
}

func (h *Hub) ActiveCycleSessions() []string {
	var running, awaiting []string
	for _, sess := range h.Sessions {
		if _, archived := h.Archives[sess.ID]; archived {
			continue
		}
		switch {
		case h.IsSessionAwaitingAnswer(sess.ID):
			awaiting = append(awaiting, sess.ID)
		case h.IsSessionRunning(sess.ID):
			running = append(running, sess.ID)
		}
	}
	return append(running, awaiting...)
}

func cycleIndex(n, cur, step int) int {
	if cur < 0 {
		if step > 0 {
			return 0
		}
		return n - 1
	}
	return ((cur+step)%n + n) % n
}

func (h *Hub) StepActiveSession(step int) {
	ids := h.ActiveCycleSessions()
	if len(ids) == 0 {
		return
	}
	h.SelectSession(ids[cycleIndex(len(ids), slices.Index(ids, h.ActiveSessionID), step)])
}

func (h *Hub) cycleModels() []gateway.ModelMetadata {
	available := h.AvailableModels()
	if h.ScopedModels {
		return available
	}
	var out []gateway.ModelMetadata
	for _, key := range h.Prefs.FavoriteModels {
		for _, m := range available {
			if ModelFavoriteKey(m.Provider, m.ID) == key {
				out = append(out, m)
				break
			}
		}
	}
	return out
}

func (h *Hub) StepModel(step int) {
	cur, _, ok := h.ActiveModel()
	models := h.cycleModels()
	if !ok || len(models) == 0 {
		return
	}
	idx := slices.IndexFunc(models, func(m gateway.ModelMetadata) bool {
		return m.Provider == cur.Provider && m.ID == cur.ID
	})
	next := models[cycleIndex(len(models), idx, step)]
	if next.Provider == cur.Provider && next.ID == cur.ID {
		return
	}
	h.SetModel(gateway.ModelRef{Provider: next.Provider, ID: next.ID})
}

func (h *Hub) StepThinkingLevel() {
	_, level, ok := h.ActiveModel()
	levels := h.ThinkingOptionsForActive()
	if !ok || len(levels) < 2 {
		return
	}
	h.SetThinkingLevel(levels[cycleIndex(len(levels), slices.Index(levels, level), 1)])
}
