package board

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (st *State) GenuiHintShown() bool {
	return st.Genui.Get().CallID != "" && !st.HasActive()
}

func ViewGenuiHint(st *State, reveal func(callID string)) {
	ui.DynamicOn(st.Genui.Get, func(waiting session.WaitingQuestion) {
		question := session.PlainLine(waiting.Question)
		ui.ButtonBase().Key("genui-hint").Label(locales.GenuiWaiting()+" "+question).Tooltip(locales.GenuiJump()).Style(
			s.Width(s.Fill),
			s.MinHeight(theme.ControlXL),
			s.Padding(0, theme.Space4),
			s.Gap(theme.Space2),
			s.Align(s.Center),
			s.Justify(s.Start),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
		).OnClick(func() { reveal(waiting.CallID) }).Children(func() {
			theme.StaticIcon("message-circle-question", theme.IconMD, theme.Cyan).Style(theme.TextIcon(theme.TextMD))
			ui.Text(locales.GenuiWaiting()).Style(theme.Text(theme.TextMD), styleStrongWeight(), s.TextColor(theme.TextStrong), s.NoShrink(true))
			kit.CutTip(ui.Text(question).Style(
				theme.Text(theme.TextMD),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
				s.Grow(1),
				s.MinWidth(0),
			))
			theme.StaticIcon("arrow-up", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
		})
	})
}
