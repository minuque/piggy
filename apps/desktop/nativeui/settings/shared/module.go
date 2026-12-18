package shared

import (
	s "github.com/egoist/mygo/style"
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
	HideRefresh   bool
	NavBadge      func(ts *theme.ThemeState, act Actions) (s.Color, bool)
	HeaderTitle   func(ts *theme.ThemeState, hub *session.Hub, act Actions) bool
	HeaderSuffix  func(ts *theme.ThemeState, hub *session.Hub, act Actions)
	HeaderActions func(ts *theme.ThemeState, hub *session.Hub, act Actions)
	Load          func(hub *session.Hub, scope string, quiet bool)
	OnEnter       func(hub *session.Hub, quiet bool)
	OnLeave       func(hub *session.Hub, quiet bool)
	OnReset       func(hub *session.Hub)
	OnRefresh     func(hub *session.Hub, act Actions)
	OnClose       func(hub *session.Hub)
	Render        func(ts *theme.ThemeState, hub *session.Hub, act Actions)
}
