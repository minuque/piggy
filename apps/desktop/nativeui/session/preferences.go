package session

import (
	"math"
	"slices"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func DefaultPreferences() gateway.UserPreferences {
	return gateway.UserPreferences{
		Theme:              "auto",
		Palette:            "piggy",
		CodeTheme:          "github",
		UISize:             14,
		MarkdownSize:       14,
		MarkdownLineHeight: 1.5,
		CodeSize:           13,
		Locale:             "zh-CN",
		ChatWidth:           50,
		Notify:              true,
		SidebarMode:         "folders",
		SidebarWorkingShelf: true,
	}
}

func NormalizePreferences(p gateway.UserPreferences) gateway.UserPreferences {
	if p.Theme == "" {
		p.Theme = "auto"
	}
	if p.UISize < 12 || p.UISize > 16 {
		p.UISize = 14
	}
	if p.MarkdownSize < 12 || p.MarkdownSize > 20 {
		p.MarkdownSize = 14
	}
	p.MarkdownLineHeight = NormalizeMarkdownLineHeight(p.MarkdownLineHeight)
	if p.CodeSize < 10 || p.CodeSize > 16 {
		p.CodeSize = 13
	}
	p.ChatWidth = NormalizeChatWidth(p.ChatWidth)
	if p.Locale == "" {
		p.Locale = "zh-CN"
	}
	if p.SidebarMode != "folders" && p.SidebarMode != "inbox" {
		p.SidebarMode = "folders"
	}
	return p
}

func NormalizeMarkdownLineHeight(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 1.2 || v > 2.0 {
		return 1.5
	}
	return math.Round(v*10) / 10
}

func NormalizeChatWidth(v int) int {
	if v < 40 || v > 100 {
		return 50
	}
	snapped := ((v + 2) / 5) * 5
	if snapped < 40 {
		return 40
	}
	if snapped > 100 {
		return 100
	}
	return snapped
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

func ChatWidthPercent(chatWidth int) float32 {
	return float32(NormalizeChatWidth(chatWidth))
}

func ModelFavoriteKey(provider, id string) string {
	return strings.TrimSpace(provider) + "/" + strings.TrimSpace(id)
}

func IsFavoriteModel(prefs gateway.UserPreferences, provider, id string) bool {
	return slices.Contains(prefs.FavoriteModels, ModelFavoriteKey(provider, id))
}
