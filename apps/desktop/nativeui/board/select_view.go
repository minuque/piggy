package board

import (
	"fmt"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func optionRowStyle(picked, focused func() bool) s.Attr {
	return s.Of(
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space3),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusLG),
		s.Align(s.Center),
		s.BorderWidth(1),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg), s.BorderColor(s.Palette.Border)),
		s.Background(func() s.Color {
			if picked() {
				return theme.SelectedBg
			}
			if focused() {
				return theme.HoverBg
			}
			return s.Transparent
		}),
		s.BorderColor(func() s.Color {
			if picked() {
				return s.Palette.Accent.Alpha(0.55)
			}
			if focused() {
				return s.Palette.Border
			}
			return theme.BorderSubtle
		}),
	)
}

func viewOptionControl(multiple bool, picked func() bool) ui.Element {
	on := ui.NewSignal(ui.Untrack(picked))
	ui.Watch(picked, func(v, _ bool) { on.Set(v) })
	if multiple {
		return ui.Checkbox(on, "")
	}
	return ui.Radio(on, true, "")
}

func optionLabelStyle(picked func() bool) s.Attr {
	return s.Of(
		theme.Text(theme.TextLG),
		s.FontWeight(func() s.Weight {
			if picked() {
				return 500
			}
			return 400
		}),
	)
}

func viewOptionKey(idx int, picked func() bool) {
	if idx >= 9 {
		return
	}
	ui.Text(strconv.Itoa(idx+1)).Style(
		theme.Text(theme.TextXS),
		s.MinWidth(20),
		s.TextAlign(s.Center),
		s.Padding(theme.SpaceHalf, theme.Space1),
		s.Radius(theme.RadiusXS),
		s.NoShrink(true),
		s.BorderWidth(1),
		s.Background(s.Palette.Text.Alpha(0.03)),
		s.BorderColor(func() s.Color {
			if picked() {
				return s.Palette.Accent.Alpha(0.35)
			}
			return theme.BorderSubtle
		}),
		s.TextColor(func() s.Color {
			if picked() {
				return s.Palette.Accent
			}
			return s.Palette.TextMuted
		}),
	)
}

func viewQuestionTitle(question string, multiple bool) {
	ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space2), s.Align(s.Start), s.Padding(theme.Space1, 0, 0, 0)).Children(func() {
		theme.StaticIcon("message-circle-question", 16, s.Palette.TextMuted).Style(s.Margin(theme.Space1, 0, 0, 0))
		ui.Text(question).Style(s.FontWeight(600), theme.Text(theme.TextLG), s.MinWidth(0))
		if multiple {
			ui.Text(locales.BoardMultiple()).Style(
				theme.Text(theme.TextXS),
				s.FontWeight(500),
				s.Padding(theme.SpaceHalf, theme.Space2),
				s.Margin(theme.SpaceHalf, 0, 0, 0),
				s.Radius(theme.RadiusMD),
				s.NoShrink(true),
				s.TextColor(s.Palette.TextMuted),
				s.Background(s.Palette.SurfaceHover),
			)
		}
	})
}

func viewSelect(st *State, b *session.Board, q session.BoardQuestion, submit, cancel func()) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Start)).Children(func() {
		viewQuestionTitle(q.Question, false)
		theme.CloseButton(locales.CommonCancel()).Key("board-cancel").OnClick(cancel)
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
		for idx, opt := range q.Options {
			picked := func() bool { return st.FocusIdx.Get() == idx }
			row := ui.Radio(st.FocusIdx, idx, "").Key(fmt.Sprintf("radio:%s:%d", b.ID, idx)).Label(opt.Label).TabStop(false).KeepFocus().Style(optionRowStyle(picked, picked))
			row.Children(func() {
				ui.Text(opt.Label).Style(optionLabelStyle(picked), s.Grow(1), s.MinWidth(0))
				viewOptionKey(idx, picked)
			})
			row.OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress && ev.Clicks == 2 {
					st.FocusIdx.Set(idx)
					submit()
				}
			})
		}
	})
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		if n := min(len(q.Options), 9); n > 0 {
			ui.Text(locales.BoardSelectHint(n)).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0))
		} else {
			ui.Spacer()
		}
		kit.SecondaryButton(locales.CommonCancel()).Key("board-select-cancel").OnClick(cancel)
		kit.PrimaryButton(locales.BoardConfirm()).Key("board-select-confirm").OnClick(submit)
	})
}
