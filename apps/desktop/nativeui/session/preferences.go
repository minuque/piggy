package session

import (
	"math"
	"slices"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func DefaultPreferences() gateway.UserPreferences {
	return gateway.UserPreferences{
		Theme:               "auto",
		Palette:             "piggy",
		CodeTheme:           "github",
		UIFont:              "Geist",
		UISize:              13,
		MarkdownFont:        "LXGW WenKai Mono",
		MarkdownSize:        15,
		MarkdownLineHeight:  1.6,
		CodeFont:            "JetBrains Mono NL",
		CodeSize:            13,
		Locale:              "zh-CN",
		ChatWidth:           60,
		Notify:              true,
		SidebarMode:         "folders",
		SidebarWorkingShelf: true,
	}
}

func NormalizePreferences(p gateway.UserPreferences) gateway.UserPreferences {
	d := DefaultPreferences()
	if p.Theme == "" {
		p.Theme = "auto"
	}
	if p.UISize < 12 || p.UISize > 16 {
		p.UISize = d.UISize
	}
	if p.MarkdownSize < 12 || p.MarkdownSize > 20 {
		p.MarkdownSize = d.MarkdownSize
	}
	p.MarkdownLineHeight = NormalizeMarkdownLineHeight(p.MarkdownLineHeight)
	if p.CodeSize < 10 || p.CodeSize > 16 {
		p.CodeSize = d.CodeSize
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
		return DefaultPreferences().MarkdownLineHeight
	}
	return math.Round(v*10) / 10
}

func NormalizeChatWidth(v int) int {
	if v < 40 || v > 100 {
		return DefaultPreferences().ChatWidth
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
