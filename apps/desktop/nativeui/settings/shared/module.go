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

type TabModule struct {
	Key           string
	Icon          string
	Label         func() string
	Keywords      []string
	Scoped        bool
	ScopeAllLabel func() string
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

func ScrollPane(key string, content func()) {
	ui.ScrollView().Key(key).Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space5, theme.Space7, theme.Space8, theme.Space7), s.Gap(theme.Space5)).Children(content)
	})
}
