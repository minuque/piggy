package transcript

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	askAnswerCollapsedLines = 12
	askAnswerLineHeight     = 1.6
)

func askCollapsedMaxHeight(ts *theme.ThemeState) float32 {
	return ts.FontPx(theme.TextMD) * askAnswerLineHeight * askAnswerCollapsedLines
}

func viewAskRecordRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Radius(theme.RadiusMD),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Border),
				style.Overflow(style.Clip),
			).Children(func() {
				counted := len(row.AskLines) > 1
				ui.Row().Style(
					style.Width(style.Fill),
					style.MinHeight(theme.ControlXL),
					style.Padding(0, theme.Space3),
					style.Gap(theme.Space2),
					style.Align(style.Center),
				).Children(func() {
					title := locales.BoardAnswered()
					if row.AskDeclined {
						title = locales.BoardDeclined()
					}
					theme.StaticIcon("message-circle-question", theme.IconMD, style.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
					ui.Text(title).Style(theme.Text(theme.TextMD), style.FontWeight(theme.WeightMedium), style.Grow(1))
					if counted && !row.AskDeclined {
						answered := 0
						for _, line := range row.AskLines {
							if line.Answered() {
								answered++
							}
						}
						ui.Textf("%d / %d", answered, len(row.AskLines)).Style(theme.Text(theme.TextSM), style.FontFeatures("tnum"), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
					}
				})
				for idx, line := range row.AskLines {
					viewAskRecordLine(ts, st, hub, fmt.Sprintf("ask:%s:%d", slot.ID, idx), line)
				}
				if len(row.AskFiles) > 0 || len(row.Images) > 0 {
					ui.Column().Style(
						style.Width(style.Fill),
						style.Padding(theme.Space2, theme.Space3),
						style.Gap(theme.Space2),
						style.BorderWidth(1, 0, 0, 0),
						style.BorderColor(theme.BorderSubtle),
					).Children(func() {
						if len(row.AskFiles) > 0 {
							viewAttachmentLinks(st, slot.ID+":files", row.AskFiles)
						}
						if len(row.Images) > 0 {
							viewImageThumbnails(st, row.ID+":img", row.Images, locales.ImageLabel(), 120, 90, ui.Cover, false)
						}
					})
				}
			})
		})
	})
}

func viewAskRecordLine(ts *theme.ThemeState, st *State, hub *session.Hub, key string, line session.AskRecordLine) {
	ui.Column().Style(
		style.Width(style.Fill),
		style.Padding(theme.Space2, theme.Space3),
		style.Gap(theme.Space1),
		style.BorderWidth(1, 0, 0, 0),
		style.BorderColor(theme.BorderSubtle),
	).Children(func() {
		ui.Text(line.Question).Style(
			style.Width(style.Fill),
			theme.Text(theme.TextMD),
			style.LineHeight(askAnswerLineHeight),
			style.TextColor(style.Palette.TextMuted),
		)
		viewAskRecordAnswer(ts, st, hub, key, line)
		if len(line.Files) > 0 {
			viewAttachmentLinks(st, key+":files", line.Files)
		}
		if len(line.Images) > 0 {
			viewImageThumbnails(st, key+":img", line.Images, locales.ImageLabel(), 120, 90, ui.Cover, false)
		}
	})
}

func viewAskRecordAnswer(ts *theme.ThemeState, st *State, hub *session.Hub, key string, line session.AskRecordLine) {
	if !line.Answered() {
		if len(line.Files) > 0 || len(line.Images) > 0 {
			return
		}
		ui.Text(locales.BoardSkip()).Style(
			style.Width(style.Fill),
			theme.Text(theme.TextMD),
			style.LineHeight(askAnswerLineHeight),
			style.FontWeight(theme.WeightRegular),
			style.TextColor(style.Palette.TextMuted),
		)
		return
	}
	expandKey := key + ":ans"
	expanded := ui.NewSignal(isExpanded(hub, expandKey))
	overflows := ui.NewSignal(false)
	pickedLine := strings.Join(line.Picked, locales.AskPickedSeparator())
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space1)).Children(func() {
		viewport := ui.Box().Style(
			style.Width(style.Fill),
			style.MaxHeight(func() style.Length {
				if expanded.Get() {
					return style.Auto
				}
				return style.Px(askCollapsedMaxHeight(ts))
			}),
			style.Overflow(style.Clip),
			ui.Animate(kit.HeightTx),
		)
		viewport.Children(func() {
			bodyInner := ui.Column().Style(
				style.Width(style.Fill),
				style.Gap(theme.Space1),
				style.NoShrink(true),
			)
			bodyInner.Children(func() {
				if pickedLine != "" {
					ui.Text(pickedLine).Selectable().Style(
						style.Width(style.Fill),
						theme.Text(theme.TextMD),
						style.LineHeight(askAnswerLineHeight),
						style.FontWeight(theme.WeightRegular),
						style.TextColor(style.Palette.Text),
					)
				}
				if line.Custom != "" {
					ui.Text(line.Custom).Selectable().Style(
						style.Width(style.Fill),
						theme.Text(theme.TextMD),
						style.LineHeight(askAnswerLineHeight),
						style.FontWeight(theme.WeightRegular),
						style.TextColor(style.Palette.Text),
					)
				}
			})
			innerSize := bodyInner.Size()
			ui.Watch(func() float32 { return innerSize.Get().Height }, func(h, _ float32) {
				if h <= 0 {
					return
				}
				overflows.Set(h > askCollapsedMaxHeight(ts)+2)
			})
			ui.Show(func() bool { return !expanded.Get() && overflows.Get() }, func() {
				ui.Box().Style(
					style.Position(style.Absolute),
					style.Left(0),
					style.Right(0),
					style.Bottom(0),
					style.Height(36),
					ui.GradientFill(ui.LinearGradient{
						Angle: 180,
						From:  style.Palette.Background.Alpha(0),
						To:    style.Palette.Background,
					}),
					ui.Animate(kit.FadeTx),
					style.Enter(style.Opacity(0)),
					style.Exit(style.Opacity(0)),
				).PassThrough(true)
			})
		})
		ui.Show(func() bool { return overflows.Get() || expanded.Get() }, func() {
			ui.ButtonBase().
				Key(expandKey).
				Label(func() string {
					if expanded.Get() {
						return locales.UserMessageShowLess()
					}
					return locales.UserMessageShowMore()
				}).
				Style(
					style.AlignSelf(style.Start),
					style.Padding(theme.SpaceHalf, 0),
					style.Radius(theme.RadiusXS),
					style.Cursor(style.CursorPointer),
					style.TextColor(style.Palette.TextMuted),
					style.Hover(style.TextColor(style.Palette.Text)),
				).
				OnClick(func() {
					st.HoldPlace()
					next := !expanded.Peek()
					expanded.Set(next)
					st.setExpanded(hub, expandKey, next)
				}).
				Children(func() {
					ui.Text(func() string {
						if expanded.Get() {
							return locales.UserMessageShowLess()
						}
						return locales.UserMessageShowMore()
					}).Style(theme.Text(theme.TextSM), style.FontWeight(theme.WeightMedium))
				})
		})
	})
}

func viewAttachmentLinks(st *State, key string, files []session.AttachedFile) {
	links := make([]string, len(files))
	for i, f := range files {
		links[i] = partLink(f.Name, "attachment", f.Path, f.Path)
	}
	src := hardLineBreaks(strings.Join(links, "\n"))
	ui.DynamicOn(st.mdFontRev.Get, func(_ uint64) {
		markdown.View(src, &st.UserMDOpts).Key(key)
	})
}
