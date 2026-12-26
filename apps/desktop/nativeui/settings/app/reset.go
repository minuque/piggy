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
		"markdownLineHeight":  d.MarkdownLineHeight,
		"codeFont":            d.CodeFont,
		"codeSize":            d.CodeSize,
	})
}

func resetNotifications(st *State, hub *session.Hub) {
	d := session.DefaultPreferences()
	st.PatchPreferences(hub, map[string]any{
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
	patch := map[string]any{
		"compaction":         map[string]any{"enabled": nil},
		"shellPath":          nil,
		"shellCommandPrefix": nil,
	}
	if st.Scope(hub) == "global" {
		patch["transport"] = nil
		patch["steeringMode"] = nil
		patch["followUpMode"] = nil
		patch["hideThinkingBlock"] = nil
		patch["httpProxy"] = nil
	} else {
		patch["defaultProvider"] = nil
		patch["defaultModel"] = nil
		patch["defaultThinkingLevel"] = nil
		patch["defaultTools"] = nil
	}
	st.PatchPiSettings(hub, patch)
}
