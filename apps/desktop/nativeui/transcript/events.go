package transcript

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func isExpanded(hub *session.Hub, key string) bool {
	if hub == nil {
		return false
	}
	return hub.ExpandedTools[key]
}

func setExpanded(hub *session.Hub, key string, val bool) {
	if hub != nil {
		hub.ExpandedTools[key] = val
	}
}

func eventIconName(kind string) string {
	switch kind {
	case "compaction":
		return "minimize"
	case "branch_summary":
		return "git-branch"
	case "compaction_failed":
		return "circle-alert"
	case "retry_recovered":
		return "rotate-ccw"
	case "aborted":
		return "square"
	case "model_change":
		return "cpu"
	case "thinking_level_change":
		return "sparkles"
	case "setting_change":
		return "sliders"
	default:
		return ""
	}
}

func viewEventRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		isDanger := row.EventLevel == "error"
		toneCol := style.Palette.TextMuted
		if isDanger {
			toneCol = theme.DangerSolid
		}
		icon := eventIconName(row.EventKind)
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Gap(6),
			).Children(func() {
				if row.EventBody == "" {
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(10), style.Padding(2, 0)).Children(func() {
						ui.Box().Style(style.Grow(1), style.Height(1), style.Background(theme.BorderSubtle))
						ui.Row().Style(style.Align(style.Center), style.Gap(6), style.NoShrink(true)).Children(func() {
							if icon != "" {
								theme.Glyph(icon, 13, toneCol)
							}
							if row.EventTitle != "" {
								ui.Text(row.EventTitle).Style(style.FontSize(12), style.FontWeight(500), style.TextColor(toneCol))
							}
							if row.EventDetail != "" {
								ui.Text(row.EventDetail).Style(style.FontSize(12), style.TextColor(toneCol))
							}
						})
						ui.Box().Style(style.Grow(1), style.Height(1), style.Background(theme.BorderSubtle))
					})
					return
				}

				key := "evt:" + slot.ID
				open := ui.NewSignal(isExpanded(hub, key))
				cp := ui.CollapsibleBase(open)
				tr := cp.Trigger.
					Key(key).
					Label(strings.TrimSpace(row.EventTitle + " " + row.EventDetail)).
					Style(
						style.Width(style.Fill),
						style.Align(style.Center),
						style.Gap(8),
						style.Padding(2, 0),
						style.Cursor(style.CursorPointer),
						style.TextColor(toneCol),
					).
					OnChange(func() {
						st.HoldPlace()
						setExpanded(hub, key, open.Peek())
					})
				if !isDanger {
					tr.Style(style.Hover(style.TextColor(style.Palette.Text)))
				}
				tr.Children(func() {
					ui.Box().Style(style.Grow(1), style.Height(1), style.Background(theme.BorderSubtle))
					ui.Row().Style(style.Align(style.Center), style.Gap(6), style.MaxWidth(style.Percent(82)), style.MinWidth(0)).Children(func() {
						if icon != "" {
							if isDanger {
								theme.GlyphFor(tr, icon, 13, toneCol)
							} else {
								theme.MutedGlyphFor(tr, icon, 13)
							}
						}
						if row.EventTitle != "" {
							ui.Text(row.EventTitle).Style(style.FontSize(12), style.FontWeight(500), style.NoShrink(true))
						}
						if row.EventDetail != "" {
							ui.Text(row.EventDetail).Style(style.FontSize(12), style.SingleLine(true), style.MinWidth(0))
						}
						viewDisclosureChevron(tr, open, 14)
					})
					ui.Box().Style(style.Grow(1), style.Height(1), style.Background(theme.BorderSubtle))
				})
				cp.Panel(func(panel ui.Element) {
					panel.Style(
						style.Width(style.Fill),
						style.Padding(10, 12),
						style.Radius(8),
						style.Background(theme.SurfaceCard),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
						collapsePanelMotion(),
					)
					if !isDanger && (row.EventKind == "compaction" || row.EventKind == "branch_summary") {
						ui.DynamicOn(st.mdFontRev.Get, func(_ uint64) {
							markdown.View(row.EventBody, &st.MDOpts).Key(slot.ID + ":evtmd")
						})
						return
					}
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Start), style.Gap(8)).Children(func() {
						bodyCol := style.Palette.TextMuted
						if isDanger {
							bodyCol = theme.DangerSolid
						}
						ui.Text(clip(row.EventBody, 4000)).Selectable().Style(
							style.FontSize(12.5),
							style.TextColor(bodyCol),
							style.Grow(1),
						)
						if isDanger {
							theme.SmallCopyIconButton(func() {
								mygo.Clipboard.WriteText(row.EventBody)
							}).Key("copyevt:" + slot.ID)
						}
					})
				})
			})
		})
	})
}

func viewAlertRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		isErr := row.EventLevel == "error"
		fg := theme.WarningSolid
		bg := theme.WarningSubtle
		if isErr {
			fg = theme.DangerSolid
			bg = theme.DangerSubtle
		}
		key := "alert:" + slot.ID
		open := ui.NewSignal(isExpanded(hub, key))

		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Gap(6),
			).Children(func() {
				cp := ui.CollapsibleBase(open)
				tr := cp.Trigger.
					Key(key).
					Label(strings.TrimSpace(row.EventTitle + " " + row.EventDetail)).
					Style(
						style.Width(style.Fill),
						style.Align(style.Center),
						style.Gap(6),
						style.Padding(6, 10),
						style.Radius(8),
						style.Background(bg),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
						style.Cursor(style.CursorPointer),
					).
					OnChange(func() {
						st.HoldPlace()
						setExpanded(hub, key, open.Peek())
					})
				tr.Children(func() {
					icon := "triangle-alert"
					if isErr {
						icon = "circle-alert"
					}
					theme.GlyphFor(tr, icon, 14, fg)
					ui.Text(row.EventTitle).Style(style.FontSize(12.5), style.FontWeight(600), style.TextColor(fg), style.NoShrink(true))
					if row.EventDetail != "" {
						ui.Text(row.EventDetail).Style(
							style.FontSize(12.5),
							style.TextColor(style.Palette.Text),
							style.SingleLine(true),
							style.Grow(1),
							style.MinWidth(0),
						)
					} else {
						ui.Spacer()
					}
					viewDisclosureChevron(tr, open, 14)
				})
				cp.Panel(func(panel ui.Element) {
					panel.Style(
						style.Width(style.Fill),
						style.Padding(10, 12),
						style.Radius(8),
						style.Background(theme.SurfaceCard),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
						collapsePanelMotion(),
					)
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Start), style.Gap(8)).Children(func() {
						ui.Text(clip(row.EventBody, 4000)).Selectable().Style(
							style.Font(ts.MonoFont),
							style.FontSize(ts.CodeSize),
							style.TextColor(style.Palette.TextMuted),
							style.Grow(1),
						)
						theme.SmallCopyIconButton(func() {
							mygo.Clipboard.WriteText(row.EventBody)
						}).Key("copyalert:" + slot.ID)
					})
				})
			})
		})
	})
}

func viewExtensionRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		key := "ext:" + slot.ID
		open := ui.NewSignal(isExpanded(hub, key))

		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Gap(6),
			).Children(func() {
				cp := ui.CollapsibleBase(open)
				tr := cp.Trigger.
					Key(key).
					Label(strings.TrimSpace(row.EventTitle + " " + row.EventDetail)).
					Style(
						style.Width(style.Fill),
						style.Align(style.Center),
						style.Gap(6),
						style.Padding(2, 0),
						style.Cursor(style.CursorPointer),
						style.TextColor(style.Palette.TextMuted),
						style.Hover(style.TextColor(style.Palette.Text)),
					).
					OnChange(func() {
						st.HoldPlace()
						setExpanded(hub, key, open.Peek())
					})
				tr.Children(func() {
					theme.MutedGlyphFor(tr, "puzzle", 14)
					ui.Text(row.EventTitle).Style(style.FontSize(12.5), style.FontWeight(500), style.NoShrink(true))
					ui.Show(func() bool { return !open.Get() && row.EventDetail != "" }, func() {
						ui.Text("· "+row.EventDetail).Style(
							style.FontSize(12.5),
							style.SingleLine(true),
							style.Grow(1),
							style.MinWidth(0),
						)
					})
					viewDisclosureChevron(tr, open, 14)
				})
				cp.Panel(func(panel ui.Element) {
					panel.Style(
						style.Width(style.Fill),
						style.Padding(10, 12),
						style.Radius(8),
						style.Background(theme.SurfaceCard),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
						collapsePanelMotion(),
					)
					ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
						if row.EventBody != "" {
							ui.DynamicOn(st.mdFontRev.Get, func(_ uint64) {
								markdown.View(row.EventBody, &st.MDOpts).Key(slot.ID + ":extmd")
							})
						}
						if len(row.Images) > 0 {
							viewImageThumbnails(st, row.ID+":extimg", row.Images, row.EventTitle, 0, 110, ui.Contain, false)
						}
					})
				})
			})
		})
	})
}

func viewAskRecordRow(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	ui.Dynamic(func() {
		row := slot.Row.Get()
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(ts.ChatWidthLength),
				style.Width(style.Fill),
				style.Padding(10, 14),
				style.Gap(6),
				style.Radius(10),
				style.Background(theme.SurfaceCard),
				style.BorderWidth(1),
				style.BorderColor(theme.BorderSubtle),
			).Children(func() {
				ui.Text("已回答").Style(style.FontSize(11), style.TextColor(style.Palette.Accent), style.FontWeight(600))
				for idx, item := range row.AskLines {
					line := item
					if len(line.Others) == 0 {
						ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Center)).Children(func() {
							ui.Text(line.Question).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.Grow(1))
							ui.Text(line.Chosen).Style(style.FontSize(12.5), style.FontWeight(600), style.TextColor(style.Palette.Text))
						})
						continue
					}
					key := fmt.Sprintf("ask:%s:%d", slot.ID, idx)
					open := ui.NewSignal(isExpanded(hub, key))
					cp := ui.CollapsibleBase(open)
					tr := cp.Trigger.
						Key(key).
						Label(strings.TrimSpace(line.Question + " " + line.Chosen)).
						Style(
							style.Width(style.Fill),
							style.Gap(8),
							style.Align(style.Center),
							style.Cursor(style.CursorPointer),
						).
						OnChange(func() {
							st.HoldPlace()
							setExpanded(hub, key, open.Peek())
						})
					tr.Children(func() {
						ui.Text(line.Question).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted), style.Grow(1))
						ui.Text(line.Chosen).Style(style.FontSize(12.5), style.FontWeight(600), style.TextColor(style.Palette.Text), style.NoShrink(true))
						viewDisclosureChevron(tr, open, 14)
					})
					cp.Panel(func(panel ui.Element) {
						panel.Style(style.Width(style.Fill), style.Padding(2, 0, 2, 8), collapsePanelMotion())
						ui.Text("其他选项：" + strings.Join(line.Others, " · ")).Style(
							style.FontSize(12),
							style.TextColor(style.Palette.TextMuted),
						)
					})
				}
			})
		})
	})
}
