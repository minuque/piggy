package session

import (
	"context"
	"maps"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
)

func (h *Hub) patchArchives(patch func(context.Context) (map[string]int64, error), done func()) {
	if h.Client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		next, err := patch(ctx)
		h.RunUI(func() {
			if err != nil {
				h.Notify("error", locales.ErrArchive(err.Error()))
				return
			}
			if next != nil {
				h.Archives = next
			}
			h.emitSessionsChanged()
			if done != nil {
				done()
			}
		})
	}()
}

func (h *Hub) ToggleArchiveSession(id string) {
	if id == "" || IsDraftSessionID(id) {
		return
	}
	if h.isArchived(id) {
		h.RestoreSessions([]string{id})
		return
	}
	h.patchArchives(func(ctx context.Context) (map[string]int64, error) {
		return h.Client.PatchSessionArchives(ctx, []string{id}, nil)
	}, func() {
		h.actionNotice(locales.SessionArchived(), func() {
			h.patchArchives(func(ctx context.Context) (map[string]int64, error) {
				return h.Client.PatchSessionArchives(ctx, nil, []string{id})
			}, func() { h.Notify("success", locales.SessionRestored()) })
		})
	})
}

func (h *Hub) RestoreSessions(ids []string) {
	archivedAt := make(map[string]int64, len(ids))
	restored := make([]string, 0, len(ids))
	for _, id := range ids {
		if at, ok := h.Archives[id]; ok {
			archivedAt[id] = at
			restored = append(restored, id)
		}
	}
	if len(restored) == 0 {
		return
	}
	h.patchArchives(func(ctx context.Context) (map[string]int64, error) {
		return h.Client.PatchSessionArchives(ctx, nil, restored)
	}, func() {
		text := locales.SessionRestored()
		if len(restored) > 1 {
			text = locales.ArchiveRestored(len(restored))
		}
		h.actionNotice(text, func() {
			maps.DeleteFunc(archivedAt, func(id string, _ int64) bool {
				_, exists := h.SessionByID(id)
				return !exists
			})
			if len(archivedAt) == 0 {
				return
			}
			h.patchArchives(func(ctx context.Context) (map[string]int64, error) {
				return h.Client.RearchiveSessions(ctx, archivedAt)
			}, func() { h.Notify("success", locales.SessionArchived()) })
		})
	})
}

func (h *Hub) actionNotice(text string, undo func()) {
	if h.Hooks.OnActionNotice != nil {
		h.Hooks.OnActionNotice("success", text, locales.CommonUndo(), undo)
	}
}
