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
				style.Padding(12, 14),
				style.Gap(10),
				style.Radius(10),
				style.Background(theme.SurfaceCard),
				style.BorderWidth(1),
				style.BorderColor(theme.BorderSubtle),
			).Children(func() {
				numbered := len(row.AskLines) > 1
				ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Center)).Children(func() {
					title, tint := locales.BoardAnswered(), style.Palette.Accent
					if row.AskDeclined {
						title, tint = locales.BoardDeclined(), style.Palette.TextMuted
					}
					theme.StaticIcon("message-circle-question", 16, tint)
					ui.Text(title).Style(style.FontSize(13), style.FontWeight(600), style.Grow(1))
					if numbered && !row.AskDeclined {
						answered := 0
						for _, line := range row.AskLines {
							if line.Answered() {
								answered++
							}
						}
						ui.Row().Style(style.Gap(5), style.Align(style.Center), style.NoShrink(true)).Children(func() {
							theme.StaticIcon("circle-check", 14, style.Palette.Accent)
							ui.Textf("%d / %d", answered, len(row.AskLines)).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted))
						})
					}
				})
				ui.Column().Style(style.Width(style.Fill)).Children(func() {
					for idx, line := range row.AskLines {
						viewAskRecordLine(st, hub, fmt.Sprintf("ask:%s:%d", slot.ID, idx), idx, numbered, line)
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

func viewAskRecordLine(st *State, hub *session.Hub, key string, idx int, numbered bool, line session.AskRecordLine) {
	body := func() {
		ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Gap(8), style.Align(style.Start)).Children(func() {
			if numbered {
				ui.Textf("%d.", idx+1).Style(
					style.MinWidth(askIndexWidth),
					style.FontSize(11.5),
					style.FontWeight(500),
					style.TextColor(style.Palette.TextMuted),
					style.NoShrink(true),
					style.Margin(1, 0, 0, 0),
				)
			}
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(8)).Children(func() {
				ui.Text(line.Question).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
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
	rowStyle := style.Of(style.Width(style.Fill), style.Gap(8), style.Align(style.Start), style.Padding(top, 0, 8, 0))
	if idx > 0 {
		rowStyle = style.Of(rowStyle, style.BorderWidth(1, 0, 0, 0), style.BorderColor(theme.BorderSubtle))
	}
	if len(line.Others) == 0 {
		ui.Row().Style(rowStyle).Children(body)
		return
	}
	open := ui.NewSignal(isExpanded(hub, key))
	cp := ui.CollapsibleBase(open)
	tr := cp.Trigger.
		Key(key).
		Label(strings.Join(strings.Fields(line.Question+" "+strings.Join(line.Picked, " ")+" "+line.Custom), " ")).
		Style(rowStyle, style.Cursor(style.CursorPointer)).
		OnChange(func() {
			st.HoldPlace()
			setExpanded(hub, key, open.Peek())
		})
	tr.Children(func() {
		body()
		viewDisclosureChevron(tr, open, 14)
	})
	indent := float32(0)
	if numbered {
		indent = askIndexWidth + 8
	}
	cp.Panel(func(panel ui.Element) {
		panel.Style(style.Width(style.Fill), style.Padding(0, 0, 8, indent), collapsePanelMotion())
		ui.Text(locales.BoardOtherOptions(strings.Join(line.Others, " · "))).Style(
			style.FontSize(12),
			style.TextColor(style.Palette.TextMuted),
		)
	})
}

func viewAskRecordAnswer(line session.AskRecordLine) {
	if !line.Answered() {
		if len(line.Files) > 0 || len(line.Images) > 0 {
			return
		}
		ui.Text(locales.BoardSkip()).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
		return
	}
	ui.Column().Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
		if len(line.Picked) > 0 {
			ui.Row().Style(style.MaxWidth(style.Fill), style.Gap(6), style.Wrap(true)).Children(func() {
				for _, label := range line.Picked {
					viewAskPickedChip(label)
				}
			})
		}
		if line.Custom != "" {
			ui.Row().Style(
				style.Width(style.Fill),
				style.Gap(8),
				style.Align(style.Start),
				style.Padding(7, 11),
				style.Radius(9),
				style.Background(theme.SelectedBg),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Accent.Alpha(0.55)),
			).Children(func() {
				theme.StaticIcon("corner-down-right", 14, style.Palette.Accent).Style(style.Margin(2, 0, 0, 0))
				ui.Text(line.Custom).Style(style.FontSize(13), style.Grow(1), style.MinWidth(0))
			})
		}
	})
}

func viewAskPickedChip(label string) {
	ui.Row().Style(
		style.MaxWidth(style.Fill),
		style.Gap(6),
		style.Align(style.Start),
		style.Padding(3, 9),
		style.Radius(7),
		style.Background(theme.SelectedBg),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Accent.Alpha(0.55)),
	).Children(func() {
		ui.Row().Style(
			style.Width(14),
			style.Height(14),
			style.Radius(4),
			style.NoShrink(true),
			style.Margin(2, 0, 0, 0),
			style.Justify(style.Center),
			style.Align(style.Center),
			style.Background(style.Palette.Accent),
		).Children(func() {
			theme.StaticIcon("check", 12, style.Palette.AccentText)
		})
		ui.Text(label).Style(style.FontSize(13), style.FontWeight(500), style.MinWidth(0))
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
