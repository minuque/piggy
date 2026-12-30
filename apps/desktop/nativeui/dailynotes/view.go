package dailynotes

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type Frame struct {
	LeftPad    func(ui.TitleBar) float32
	Window     *kit.WindowActions
	ViewSwitch func()
	Enter      func() style.Attr
}

func Header(ts *theme.ThemeState, s *State, frame Frame) {
	bar := ui.Current().TitleBar()
	ui.Row().Style(
		style.Width(style.Fill),
		style.Height(func() style.Length { return style.Px(max(bar.Get().Height, float32(42))) }),
		style.Padding(func() style.Edges {
			b := bar.Get()
			return style.Pad(0, b.Right+theme.Space2, 0, frame.LeftPad(b))
		}),
		style.Gap(theme.Space1),
		style.Align(style.Center),
		style.BorderColor(style.Palette.Border),
		style.BorderWidth(0, 0, 1, 0),
	).DragWindow().Children(func() {
		theme.SmallIconButton("chevron-left", locales.DailyPrevious()).Key("daily-previous").OnClick(func() { s.Step(-1) })
		kit.SmallGhostButton(locales.DailyToday()).Key("daily-today").
			Disabled(func() bool { return s.Date() == session.Today() }).
			OnClick(func() { s.Show("") })
		theme.SmallIconButton("chevron-right", locales.DailyNext()).Key("daily-next").OnClick(func() { s.Step(1) })
		day := ui.ButtonBase().Key("daily-date").Label(func() string { return locales.DailyHistory() + " · " + s.Date() }).Style(
			style.Height(theme.ControlMD),
			style.Padding(0, theme.Space2),
			style.Gap(theme.Space1),
			style.Radius(theme.RadiusSM),
			style.Align(style.Center),
			style.NoShrink(true),
			style.Cursor(style.CursorPointer),
			style.Hover(style.Background(theme.HoverBg)),
		).OnClick(func() { s.history.open.Set(!s.history.open.Peek()) })
		day.Children(func() {
			ui.Text(s.Date).Style(
				style.FontSize(ts.UISize),
				style.FontWeight(theme.WeightSemibold),
				style.FontFeatures("tnum"),
				style.SingleLine(true),
			)
			kit.DisclosureChevron(day, s.history.open.Get, theme.IconMD).Style(theme.InlineIcon(ts.UISize.Get))
		})
		viewHistory(ts, s, day)
		ui.DynamicOn(s.current.Get, func(n *note) {
			if n != nil {
				viewPhase(s, n)
			}
		})
		ui.Box().Style(style.Grow(1), style.MinWidth(0))
		kit.WindowControlsWith(frame.Window, frame.ViewSwitch)
	})
}

func viewPhase(s *State, n *note) {
	ui.DynamicOn(n.phase.Get, func(p Phase) {
		text, color := "", style.Palette.TextMuted
		switch p {
		case Saving:
			text = locales.DailySaving()
		case SaveFailed:
			text, color = locales.DailySaveFailed(), style.Palette.Danger
		case Conflicted:
			text, color = locales.DailyConflict(), style.Palette.Warning
		default:
			return
		}
		kit.CutTip(ui.Text(text).Key("daily-phase").Style(
			theme.Text(theme.TextSM),
			style.TextColor(color),
			style.SingleLine(true),
			style.MinWidth(0),
		))
		if p == SaveFailed {
			kit.SmallGhostButton(locales.CommonRetry()).Key("daily-save-retry").OnClick(func() { s.save(n) })
		}
	})
}

func Body(ts *theme.ThemeState, s *State, frame Frame) {
	ui.Row().Key("daily-notes").Style(
		style.Width(style.Fill),
		style.Grow(1),
		style.MinHeight(0),
		style.Align(style.Stretch),
		frame.Enter(),
	).Children(func() {
		ui.DynamicOn(s.current.Get, func(n *note) {
			if n == nil {
				return
			}
			ui.Column().Key("daily-note:"+n.date).Style(
				style.Grow(1),
				style.MinWidth(0),
				style.Height(style.Fill),
				style.Align(style.Center),
				style.Padding(0, theme.Space4),
			).Children(func() {
				ui.DynamicOn(n.load.Get, func(p LoadPhase) {
					switch p {
					case Ready:
						viewTools(ts, s, n)
						viewEditor(ts, s, n)
					case LoadFailed:
						kit.EmptyState(kit.EmptyStateSpec{
							Key:    "daily-load-failed",
							Size:   kit.EmptyPage,
							Kind:   kit.EmptyFailed,
							Figure: hairline.Query,
							Title:  locales.DailyLoadFailed(),
							Primary: &kit.EmptyAction{
								Label: locales.CommonRetry(), Key: "daily-load-retry", Retry: true,
								Busy:    func() bool { return n.load.Get() == Loading },
								OnClick: func() { s.fetch(n) },
							},
						})
					}
				})
			})
			ui.Show(s.CommentsOpen, func() { viewComments(ts, s, n) })
		})
	})
}

func viewTools(ts *theme.ThemeState, s *State, n *note) {
	hasSelection := func() bool {
		n.doc.Formatting()
		return ui.Untrack(func() bool { return selectedQuote(n) != "" })
	}
	hasExcerpt := func() bool {
		n.doc.Formatting()
		return ui.Untrack(func() bool { return excerptOf(n.doc).text != "" })
	}
	ui.Toolbar(func() {
		ui.Spacer()
		comment := toolButton("daily-comment", "quote", locales.NoteAdd()).
			Disabled(func() bool { return !hasSelection() }).
			OnClick(s.startComment)
		viewRemarkEditor(ts, s, comment)
		viewLinkEditor(ts, s, theme.SmallIconButton("link", locales.DailyLink()).Key("daily-link").OnClick(s.startLink))
		toolButton("daily-dispatch", "bot", locales.DailyDispatch()).
			Disabled(func() bool { return s.sending.Get() || !hasExcerpt() }).
			OnClick(s.dispatch)
		theme.IconButtonFunc(
			func() string { return "panel-right" },
			func() string {
				if count := len(session.OpenComments(n.comments.Get())); count > 0 {
					return locales.DailyCommentOpen(count)
				}
				return locales.DailyComments()
			},
			func() bool { return s.CommentsOpen.Get() || len(session.OpenComments(n.comments.Get())) > 0 },
		).Key("daily-comments-toggle").OnClick(func() { s.CommentsOpen.Set(!s.CommentsOpen.Peek()) })
	}).Label(locales.DailyTitle()).Style(
		style.Padding(theme.Space2, 0),
		style.Width(style.Fill),
		style.MaxWidth(ts.ChatWidthLength),
		style.NoShrink(true),
	)
}

func toolButton(key, icon, label string) ui.Element {
	btn := kit.SmallGhostButton("").Key(key).Label(label)
	return btn.Children(func() {
		theme.StaticIconFor(btn, icon, theme.IconMD, style.Palette.TextMuted, style.Palette.Text).Style(theme.TextIcon(theme.TextSM))
		ui.Text(label)
	})
}

type textLook struct {
	body, mono string
	size, line float32
}

func viewEditor(ts *theme.ThemeState, s *State, n *note) {
	c := ui.Current()
	n.lookKey = ui.Untrack(func() string { return s.looks(n) })
	look := func() textLook {
		return textLook{ts.BodyFont(), ts.MonoFont(), ts.MarkdownSize.Get(), ts.BodyLineHeight()}
	}
	box := ui.Column().Style(
		style.Grow(1),
		style.Width(style.Fill),
		style.MaxWidth(ts.ChatWidthLength),
		style.MinHeight(0),
	).ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputCompose:
			if ev.Text != "" {
				s.compose(n, true)
				return
			}
			c.Post(func() { s.compose(n, false) })
		case ui.InputText:
			closes := strings.HasSuffix(ev.Text, ")")
			c.Post(func() {
				s.compose(n, false)
				if closes {
					s.linkTyped(n)
				}
			})
		case ui.InputKeyDown, ui.InputPointerDown:
			s.reportFocus(n)
		}
	})
	box.Children(func() {
		ui.DynamicOn(look, func(look textLook) {
			richtext.EditorBase(n.doc, richtext.EditorOptions{
				Label:         locales.DailyTitle(),
				Placeholder:   locales.DailyPlaceholder(),
				Font:          look.body,
				FontSize:      look.size,
				LineHeight:    look.line,
				OnChange:      func() { s.edited(n) },
				OnLink:        s.openLink,
				OnLinkCommand: s.startLink,
				Spans: func(p int, _ richtext.ParagraphStyle, spans []ui.Span) []ui.Span {
					return s.spans(n, p, spans)
				},
				SpansVersion: n.looks.Get,
				Theme: &richtext.Theme{
					Link:                theme.AccentInk,
					CodeFont:            look.mono,
					CodeBackground:      theme.CodeSurfaceBg,
					CodeBlockBackground: theme.CodeSurfaceBg,
					TableBorder:         theme.BorderSubtle,
					Marker:              style.Palette.TextMuted,
					Checkbox:            style.Palette.Accent,
					Checkmark:           style.Palette.AccentText,
					QuoteBar:            theme.Marker,
					ParagraphSpacing:    0.5,
				},
			}).Key("daily-editor").
				Style(style.Grow(1), style.Width(style.Fill)).
				AutoFocus().
				OnFocus(func(on bool) { c.Post(func() { s.focused(n, on) }) })
		})
	})
}
