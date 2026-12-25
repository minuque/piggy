package dailynotes

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewComments(ts *theme.ThemeState, s *State, n *note) {
	ui.Column().Key("daily-comments").Label(locales.DailyComments()).Style(
		style.Width(300),
		style.MaxWidth(style.Percent(45)),
		style.NoShrink(true),
		style.Height(style.Fill),
		style.BorderWidth(0, 0, 0, 1),
		style.BorderColor(style.Palette.Border),
	).Children(func() {
		ui.ScrollView().Style(style.Grow(1), style.Width(style.Fill), style.MinHeight(0)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.Space3), style.Gap(theme.Space3)).Children(func() {
				ui.Dynamic(func() {
					open := session.OpenComments(n.comments.Get())
					if len(open) == 0 {
						kit.EmptyState(kit.EmptyStateSpec{
							Key: "daily-comments-empty", Size: kit.EmptyCard, Kind: kit.EmptyAllDone,
							Icon: "message-square", Title: locales.DailyCommentsEmpty(),
						})
					}
					for _, c := range open {
						viewComment(ts, s, n, c)
					}
				})
			})
		})
	})
}

func viewComment(ts *theme.ThemeState, s *State, n *note, c gateway.DailyComment) {
	ui.Column().Key("daily-comment:"+c.ID).Style(
		style.Width(style.Fill),
		style.Padding(theme.Space2),
		style.Gap(theme.Space2),
		style.Radius(theme.RadiusMD),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSubtle),
		style.Background(theme.SurfaceCard),
	).Children(func() {
		ui.ButtonBase().Key("daily-quote:"+c.ID).Label(c.Quote).Style(
			style.Width(style.Fill),
			style.Padding(0, 0, 0, theme.Space2),
			style.BorderWidth(0, 0, 0, 2),
			style.BorderColor(style.Palette.Warning),
			style.Justify(style.Start),
			style.Cursor(style.CursorPointer),
		).OnClick(func() { s.revealQuote(n, c.Quote) }).Children(func() {
			ui.Text(c.Quote).Style(
				theme.Text(theme.TextSM),
				style.TextColor(style.Palette.TextMuted),
				style.MaxLines(3),
				style.Width(style.Fill),
			)
		})
		ui.Text(c.Body).Selectable().Style(style.FontSize(ts.UISize), style.Width(style.Fill))
		ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space1), style.Justify(style.End)).Children(func() {
			if s.known(c.SessionID) {
				theme.SmallIconButton("link", locales.DispatchOpen()).Key("daily-comment-open:" + c.ID).
					OnClick(func() { s.Actions.OpenSession(c.SessionID) })
			}
			theme.SmallIconButton("send", locales.DailyCommentDispatch()).Key("daily-comment-send:" + c.ID).
				OnClick(func() { s.dispatchComment(c) })
			theme.SmallIconButton("check", locales.DailyCommentResolve()).Key("daily-comment-resolve:" + c.ID).
				OnClick(func() { s.setResolved(c, true) })
			theme.SmallIconButton("trash", locales.CommonDelete()).Key("daily-comment-delete:" + c.ID).
				OnClick(func() { s.removeComment(c) })
		})
	})
}

func viewCount(icon string, count int) {
	if count == 0 {
		return
	}
	ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		theme.StaticIcon(icon, theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextXS))
		ui.Text(strconv.Itoa(count)).Style(
			theme.Text(theme.TextXS),
			style.FontFeatures("tnum"),
			style.TextColor(style.Palette.TextMuted),
		)
	})
}
