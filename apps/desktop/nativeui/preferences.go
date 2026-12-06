package nativeui

import (
	"context"
	"slices"
	"strings"
	"time"
)

func defaultUserPreferences() UserPreferences {
	return UserPreferences{
		Theme:     "auto",
		Palette:   "pig",
		CodeTheme: "github",
		Locale:    "zh-CN",
		ChatWidth: "comfortable",
		Notify:    true,
	}
}

func (w *Workbench) applyPreferences(p UserPreferences) {
	if p.Theme == "" {
		p.Theme = "auto"
	}
	if p.ChatWidth == "" {
		p.ChatWidth = "comfortable"
	}
	if p.Locale == "" {
		p.Locale = "zh-CN"
	}
	w.prefs = p
	w.settings.Prefs = p
	switch p.Theme {
	case "light":
		w.themeOverride = 1
	case "dark":
		w.themeOverride = 2
	default:
		w.themeOverride = 0
	}
}

func (w *Workbench) loadPreferences() {
	if w.client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		prefs, _, err := w.client.Preferences(ctx)
		if err != nil || prefs == nil {
			return
		}
		w.runUI(func() {
			w.applyPreferences(*prefs)
		})
	}()
}

func (w *Workbench) chatMaxWidth() float32 {
	switch w.prefs.ChatWidth {
	case "wide":
		return 960
	case "full":
		return 1400
	default:
		return 780
	}
}

func modelFavoriteKey(provider, id string) string {
	return strings.TrimSpace(provider) + "/" + strings.TrimSpace(id)
}

func (w *Workbench) isFavoriteModel(provider, id string) bool {
	key := modelFavoriteKey(provider, id)
	return slices.Contains(w.prefs.FavoriteModels, key)
}

func (w *Workbench) toggleFavoriteModel(provider, id string) {
	key := modelFavoriteKey(provider, id)
	next := slices.Clone(w.prefs.FavoriteModels)
	if idx := slices.Index(next, key); idx >= 0 {
		next = append(next[:idx], next[idx+1:]...)
	} else {
		next = append(next, key)
	}
	w.prefs.FavoriteModels = next
	w.settings.Prefs.FavoriteModels = next
	w.patchPreferences(map[string]any{"favoriteModels": next})
}
