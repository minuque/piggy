package shared

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type PaneLayout int

const (
	PaneScroll PaneLayout = iota
	PaneSplit
	PaneFull
)

type SettingEntry struct {
	RowKey   string
	Title    func() string
	Group    func() string
	Keywords []string
}

type TabModule struct {
	Key           string
	Icon          string
	Label         func() string
	Keywords      []string
	Entries       func() []SettingEntry
	Scoped        bool
	Layout        PaneLayout
	PaneKey       string
	NavBadge      func(ts *theme.ThemeState, act Actions) (s.Color, bool)
	HeaderTitle   func(ts *theme.ThemeState, hub *session.Hub, act Actions) bool
	HeaderSuffix  func(ts *theme.ThemeState, hub *session.Hub, act Actions)
	HeaderActions func(ts *theme.ThemeState, hub *session.Hub, act Actions)
	Load          func(hub *session.Hub, scope string, quiet bool)
	OnEnter       func(hub *session.Hub, quiet bool)
	OnLeave       func(hub *session.Hub, quiet bool)
	OnReset       func(hub *session.Hub)
	ResetDefaults func(hub *session.Hub)
	OnClose       func(hub *session.Hub)
	Render        func(ts *theme.ThemeState, hub *session.Hub, act Actions)
}

const (
	paneInsetY = theme.Space5
	paneInsetX = theme.Space7
)

func PanePadding() s.Attr {
	return s.Padding(paneInsetY, paneInsetX)
}

func SplitPanePadding() s.Attr {
	return s.Padding(paneInsetY, paneInsetX, paneInsetY, theme.SpaceHalf)
}

func PaneSearch(content func()) {
	ui.Box().Style(s.Width(s.Fill), s.Padding(paneInsetY, paneInsetX, 0, paneInsetX), s.NoShrink(true)).Children(content)
}

func ScrollPane(key string, content func()) ui.Element {
	return ui.ScrollView().Key(key).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MinHeight(s.Percent(100)), PanePadding(), s.Gap(theme.Space5)).Children(content)
	})
}
