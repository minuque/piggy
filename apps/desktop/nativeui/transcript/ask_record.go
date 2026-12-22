package transcript

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const askIndexWidth = 14

func viewAskRecordRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Padding(theme.Space3, theme.Space4),
				style.Gap(theme.Space2),
				style.Radius(theme.RadiusLG),
				style.Background(theme.SurfaceCard),
				style.BorderWidth(1),
				style.BorderColor(theme.BorderSubtle),
			).Children(func() {
				numbered := len(row.AskLines) > 1
				ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
					title, tint := locales.BoardAnswered(), style.Palette.Accent
					if row.AskDeclined {
						title, tint = locales.BoardDeclined(), style.Palette.TextMuted
					}
					theme.StaticIcon("message-circle-question", 16, tint)
					ui.Text(title).Style(theme.Text(theme.TextMD), style.FontWeight(600), style.Grow(1))
					if numbered && !row.AskDeclined {
						answered := 0
						for _, line := range row.AskLines {
							if line.Answered() {
								answered++
							}
						}
						ui.Textf("%d / %d", answered, len(row.AskLines)).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
					}
				})
				ui.Column().Style(style.Width(style.Fill)).Children(func() {
					for idx, line := range row.AskLines {
						viewAskRecordLine(st, fmt.Sprintf("ask:%s:%d", slot.ID, idx), idx, numbered, line)
					}
				})
				if len(row.AskFiles) > 0 {
					viewAttachmentLinks(st, slot.ID+":files", row.AskFiles)
				}
				if len(row.Images) > 0 {
					viewImageThumbnails(st, row.ID+":img", row.Images, locales.ImageLabel(), 120, 90, ui.Cover, false)
				}
			})
		})
	})
}

func viewAskRecordLine(st *State, key string, idx int, numbered bool, line session.AskRecordLine) {
	body := func() {
		ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Gap(theme.Space2), style.Align(style.Start)).Children(func() {
			if numbered {
				ui.Textf("%d.", idx+1).Style(
					style.MinWidth(askIndexWidth),
					theme.Text(theme.TextSM),
					style.FontWeight(500),
					style.TextColor(style.Palette.TextMuted),
					style.NoShrink(true),
					style.Margin(theme.SpaceHalf, 0, 0, 0),
				)
			}
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(theme.Space2)).Children(func() {
				ui.Text(line.Question).Style(theme.Text(theme.TextMD), style.TextColor(style.Palette.TextMuted))
				viewAskRecordAnswer(line)
				if len(line.Files) > 0 {
					viewAttachmentLinks(st, key+":files", line.Files)
				}
				if len(line.Images) > 0 {
					viewImageThumbnails(st, key+":img", line.Images, locales.ImageLabel(), 120, 90, ui.Cover, false)
				}
			})
		})
	}
	top := float32(8)
	if idx == 0 {
		top = 2
	}
	rowStyle := style.Of(style.Width(style.Fill), style.Gap(theme.Space2), style.Align(style.Start), style.Padding(top, 0, theme.Space2, 0))
	if idx > 0 {
		rowStyle = style.Of(rowStyle, style.BorderWidth(1, 0, 0, 0), style.BorderColor(theme.BorderSubtle))
	}
	ui.Row().Style(rowStyle).Children(body)
}

func viewAskRecordAnswer(line session.AskRecordLine) {
	if !line.Answered() {
		if len(line.Files) > 0 || len(line.Images) > 0 {
			return
		}
		ui.Text(locales.BoardSkip()).Style(theme.Text(theme.TextMD), style.TextColor(style.Palette.TextMuted))
		return
	}
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
		if len(line.Picked) > 0 {
			ui.Row().Style(style.MaxWidth(style.Fill), style.Gap(theme.Space2), style.Wrap(true)).Children(func() {
				for _, label := range line.Picked {
					viewAskPickedChip(label)
				}
			})
		}
		if line.Custom != "" {
			ui.Row().Style(
				style.Width(style.Fill),
				style.Gap(theme.Space2),
				style.Align(style.Start),
				style.Padding(theme.Space2, theme.Space3),
				style.Radius(theme.RadiusMD),
				style.Background(theme.SelectedBg),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Accent.Alpha(0.55)),
			).Children(func() {
				theme.StaticIcon("corner-down-right", 14, style.Palette.Accent).Style(style.Margin(theme.SpaceHalf, 0, 0, 0))
				ui.Text(line.Custom).Style(theme.Text(theme.TextMD), style.Grow(1), style.MinWidth(0))
			})
		}
	})
}

func viewAskPickedChip(label string) {
	ui.Row().Style(
		style.MaxWidth(style.Fill),
		style.Gap(theme.Space2),
		style.Align(style.Start),
		style.Padding(theme.Space1, theme.Space2),
		style.Radius(theme.RadiusSM),
		style.Background(theme.SelectedBg),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Accent.Alpha(0.55)),
	).Children(func() {
		ui.Row().Style(
			style.Width(14),
			style.Height(14),
			style.Radius(theme.RadiusXS),
			style.NoShrink(true),
			style.Margin(theme.SpaceHalf, 0, 0, 0),
			style.Justify(style.Center),
			style.Align(style.Center),
			style.Background(style.Palette.Accent),
		).Children(func() {
			theme.StaticIcon("check", 12, style.Palette.AccentText)
		})
		ui.Text(label).Style(theme.Text(theme.TextMD), style.FontWeight(500), style.MinWidth(0))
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
