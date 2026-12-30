package app

import (
	"github.com/egoist/mygo"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func resetGeneral(st *State, hub *session.Hub) {
	mygo.App.SetLocale("")
	st.PatchPreferences(hub, map[string]any{"showMetrics": session.DefaultPreferences().ShowMetrics})
}

func resetAppearance(st *State, hub *session.Hub) {
	d := session.DefaultPreferences()
	st.PatchPreferences(hub, map[string]any{
		"theme":               d.Theme,
		"lightTheme":          d.LightTheme,
		"darkTheme":           d.DarkTheme,
		"glass":               d.Glass,
		"sidebarMode":         d.SidebarMode,
		"sidebarWorkingShelf": d.SidebarWorkingShelf,
		"composerRichText":    d.ComposerRichText,
		"chatMaxWidth":        d.ChatMaxWidth,
		"uiFont":              d.UIFont,
		"uiSize":              d.UISize,
		"markdownFont":        d.MarkdownFont,
		"markdownSize":        d.MarkdownSize,
		"codeFont":            d.CodeFont,
		"codeSize":            d.CodeSize,
	})
}

func resetNotifications(st *State, hub *session.Hub) {
	d := session.DefaultPreferences()
	st.PatchPreferences(hub, map[string]any{
		"sessionNotify":         d.SessionNotify,
		"notify":                d.Notify,
		"notifyComplete":        d.NotifyComplete,
		"notifyInput":           d.NotifyInput,
		"notifyError":           d.NotifyError,
		"notifySound":           d.NotifySound,
		"notifyVolume":          d.NotifyVolume,
		"notifyCompleteSound":   d.NotifyCompleteSound,
		"notifyInputSound":      d.NotifyInputSound,
		"notifyErrorSound":      d.NotifyErrorSound,
		"notifySessionPosition": d.NotifySessionPosition,
		"notifyToastPosition":   d.NotifyToastPosition,
	})
}

func resetCore(st *State, hub *session.Hub) {
	st.PatchPiSettings(hub, map[string]any{
		"compaction":         map[string]any{"enabled": nil, "reserveTokens": nil},
		"steeringMode":       nil,
		"followUpMode":       nil,
		"hideThinkingBlock":  nil,
		"cacheWarming":       nil,
		"images":             map[string]any{"autoResize": nil, "blockImages": nil},
		"transport":          nil,
		"httpProxy":          nil,
		"httpIdleTimeoutMs":  nil,
		"retry":              map[string]any{"enabled": nil, "maxRetries": nil},
		"shellPath":          nil,
		"shellCommandPrefix": nil,
		"thinkingBudgets":    map[string]any{"minimal": nil, "low": nil, "medium": nil, "high": nil},
		"codemode":           map[string]any{"mode": nil, "inlineBudget": nil},
	})
	st.SetSkillCommands(hub, true)
}
