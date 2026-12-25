package header

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type Access struct {
	SessionID string
	Readonly  bool
	Busy      bool
	CanMove   bool
}

func (st *State) SyncAccess(hub *session.Hub) {
	id := hub.ActiveSessionID
	if !hub.ActiveReadonly() {
		st.Access.Set(Access{})
		return
	}
	st.Access.Set(Access{
		SessionID: id,
		Readonly:  true,
		Busy:      hub.CurrentPhase() != "idle" || hub.IsSessionRunning(id),
		CanMove:   hub.CanMoveToWorktree(id),
	})
}

func viewAccess(hub *session.Hub, access Access, folded func() bool) {
	btn := ui.ButtonBase().Key("header-readonly").Label(locales.SessionReadonly()).Style(
		style.Height(theme.ControlSM),
		style.Padding(0, theme.Space2),
		style.Gap(theme.Space1),
		style.Radius(theme.RadiusSM),
		style.Align(style.Center),
		style.NoShrink(true),
		style.Cursor(style.CursorPointer),
		style.TextColor(style.Palette.TextMuted),
		style.Hover(style.Background(theme.HoverBg), style.TextColor(style.Palette.Text)),
	)
	btn.Tooltip(func() string {
		if folded() {
			return locales.SessionReadonly()
		}
		return ""
	})
	btn.Children(func() {
		theme.StaticIconFor(btn, "eye", theme.IconMD, style.Palette.TextMuted, style.Palette.Text).Style(theme.TextIcon(theme.TextSM))
		ui.Show(func() bool { return !folded() }, func() {
			ui.Text(locales.SessionReadonly()).Style(theme.Text(theme.TextSM), style.FontWeight(theme.WeightMedium))
		})
		theme.StaticIconFor(btn, "chevron-down", theme.IconMD, style.Palette.TextMuted, style.Palette.Text).Style(theme.TextIcon(theme.TextSM))
	})
	btn.Menu(func(m *ui.Menu) {
		kit.StyleMenu(m)
		kit.MenuItem(m, locales.SessionMakeWritable(), "pencil", func() {
			hub.MakeSessionWritable(access.SessionID)
		}).Disabled(access.Busy)
		if access.CanMove {
			kit.MenuItem(m, locales.SessionMoveWorktree(), "git-fork", func() {
				hub.MoveSessionToWorktree(access.SessionID)
			}).Disabled(access.Busy)
		}
	})
}
