package session

import (
	"slices"
	"strings"

	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
)

func DefaultPreferences() gateway.UserPreferences {
	return gateway.UserPreferences{
		Theme:     "auto",
		Palette:   "pig",
		CodeTheme: "github",
		UISize:    14,
		CodeSize:  13,
		Locale:    "zh-CN",
		ChatWidth: "comfortable",
		Notify:    true,
	}
}

func NormalizePreferences(p gateway.UserPreferences) gateway.UserPreferences {
	if p.Theme == "" {
		p.Theme = "auto"
	}
	if p.UISize < 12 || p.UISize > 16 {
		p.UISize = 14
	}
	if p.CodeSize < 10 || p.CodeSize > 16 {
		p.CodeSize = 13
	}
	if p.ChatWidth == "" {
		p.ChatWidth = "comfortable"
	}
	if p.Locale == "" {
		p.Locale = "zh-CN"
	}
	return p
}

func ThemeOverrideFor(theme string) int {
	switch theme {
	case "light":
		return 1
	case "dark":
		return 2
	default:
		return 0
	}
}

func ChatMaxWidth(chatWidth string) float32 {
	switch chatWidth {
	case "wide":
		return 960
	case "full":
		return 1400
	default:
		return 780
	}
}

func ModelFavoriteKey(provider, id string) string {
	return strings.TrimSpace(provider) + "/" + strings.TrimSpace(id)
}

func IsFavoriteModel(prefs gateway.UserPreferences, provider, id string) bool {
	return slices.Contains(prefs.FavoriteModels, ModelFavoriteKey(provider, id))
}
