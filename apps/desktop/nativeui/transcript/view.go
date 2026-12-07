package transcript

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/loading"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func View(ts *theme.ThemeState, st *State, hub *session.Hub, bottomInset func() float32) {
	c := ui.Current()
	ui.Effect(func() {
		syncMarkdownTheme(c, ts, st)
	})
	var stopTick func()
	var tick func()
	tick = func() {
		if !st.TurnActive.Peek() {
			stopTick = nil
			return
		}
		st.ClockSig.Set(time.Now().UnixMilli())
		stopTick = c.After(time.Second, tick)
	}
	syncTick := func(active bool) {
		if stopTick != nil {
			stopTick()
			stopTick = nil
		}
		if active {
			st.ClockSig.Set(time.Now().UnixMilli())
			stopTick = c.After(time.Second, tick)
		}
	}
	ui.Watch(st.TurnActive.Get, func(active, _ bool) {
		syncTick(active)
	})
	syncTick(st.TurnActive.Peek())
	ui.OnCleanup(func() {
		if stopTick != nil {
			stopTick()
			stopTick = nil
		}
	})

	ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Selectable().Children(func() {
		ui.Show(st.HistoryFailed, func() {
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center), style.Padding(16, 24)).Children(func() {
				ui.Row().Style(
					style.MaxWidth(func() style.Length { return style.Px(ts.ChatWidth.Get()) }),
					style.Width(style.Fill),
					style.Padding(10, 14),
					style.Radius(8),
					style.Background(theme.DangerSubtle),
					style.BorderWidth(1),
					style.BorderColor(theme.BorderSubtle),
					style.Align(style.Center),
					style.Gap(10),
				).Children(func() {
					ui.Text(func() string {
						if errText := st.HistoryError.Get(); errText != "" {
							return "加载会话历史失败：" + errText
						}
						return "加载会话历史失败"
					}).Style(style.FontSize(12.5), style.TextColor(theme.DangerSolid), style.Grow(1))
					ui.Button("重试").Key("retry-history").Style(style.Padding(3, 10)).OnClick(func() {
						hub.LoadSessionHistory(hub.ActiveSessionID, true)
					})
				})
			})
		})

		ui.DynamicOn(st.SessionEpoch.Get, func(_ uint64) {
			list := ui.List(st.RowsSig, func(sl *RowSlot) string { return sl.ID }, func(sl *RowSlot, _ ui.ListRow) {
				viewTimelineSlot(ts, st, hub, sl)
			}).
				Overscan(6).
				FollowEnd().
				FollowAnimation(ui.Smooth).
				Style(
					style.Width(style.Fill),
					style.Height(style.Fill),
					style.Padding(func() style.Edges { return style.Pad(16, 24, 16+bottomInset(), 24) }),
					style.Gap(14),
					style.Justify(style.End),
				)
			list.Key("transcript-list")
			ui.Effect(func() {
				list.ScrollbarInsets(style.Pad(0, 0, bottomInset(), 0))
			})
			st.listEl = list

			ui.Show(func() bool { return len(st.RowsSig.Get()) == 0 }, func() {
				ui.Box().Style(
					style.Position(style.Absolute),
					style.Width(style.Fill),
					style.Height(style.Fill),
					style.Justify(style.Center),
					style.Align(style.Center),
					style.Padding(func() style.Edges { return style.Pad(0, 24, bottomInset(), 24) }),
				).PassThrough(true).Children(func() {
					ui.Text(func() string {
						if st.LoadingSig.Get() {
							return "正在加载会话记录…"
						}
						if st.ActiveID.Get() != "" {
							return "会话已就绪，输入内容并按 Enter 发送"
						}
						return "选择一个会话，或点击「+ 新会话」开始对话"
					}).Style(style.TextColor(style.Palette.TextMuted))
				})
			})

			ui.Show(func() bool { return len(st.RowsSig.Get()) > 0 && !list.AtEnd() }, func() {
				theme.IconButton("arrow-down", "回到底部", style.Palette.Text).Key("scroll-to-end").
					Style(
						style.Position(style.Absolute),
						style.Right(20),
						style.Bottom(func() style.Length { return style.Px(14 + bottomInset()) }),
						style.Padding(7),
						style.Radius(999),
						style.BorderWidth(1),
						style.BorderColor(style.Palette.Border),
						style.Background(theme.SurfaceCard),
						style.Shadow(style.BoxShadow{X: 0, Y: 2, Blur: 10, Spread: 0, Color: style.RGBA(0, 0, 0, 0.18)}),
					).
					OnClick(func() {
						list.ScrollToEnd()
					})
			})
		})
	})
}

func activeTurnStartAt(rows []session.TimelineRow) int64 {
	for i := len(rows) - 1; i >= 0; i-- {
		if rows[i].TurnStartAt > 0 {
			return rows[i].TurnStartAt
		}
		if rows[i].Role == "user" && rows[i].Timestamp > 0 {
			return rows[i].Timestamp
		}
	}
	return 0
}

func formatElapsedSec(ms int64) string {
	sec := ms / 1000
	if sec < 60 {
		return fmt.Sprintf("%ds", sec)
	}
	minPart := sec / 60
	rem := sec % 60
	if rem == 0 {
		return fmt.Sprintf("%dm", minPart)
	}
	return fmt.Sprintf("%dm%ds", minPart, rem)
}

func viewTurnStatusSlot(ts *theme.ThemeState, st *State, slot *RowSlot) {
	ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
		ui.Row().Style(
			style.MaxWidth(func() style.Length { return style.Px(ts.ChatWidth.Get()) }),
			style.Width(style.Fill),
			style.Gap(6),
			style.Align(style.Center),
		).Children(func() {
			loading.Ring(loading.Options{Size: 13, Color: theme.Cyan})
			ui.Text(func() string {
				label := st.ActivityLabel.Get()
				if startMs := slot.TurnStartAt.Get(); startMs > 0 {
					elapsed := max(int64(0), st.ClockSig.Get()-startMs)
					return fmt.Sprintf("%s %s", label, formatElapsedSec(elapsed))
				}
				return label
			}).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
		})
	})
}

func viewTimelineSlot(ts *theme.ThemeState, st *State, hub *session.Hub, slot *RowSlot) {
	c := ui.Current()
	switch slot.Role {
	case "turn-tail":
		viewTurnStatusSlot(ts, st, slot)

	case "user":
		row := slot.Row.Peek()
		text := row.Text
		if text == "" && len(row.Images) == 0 {
			text = "[附件消息]"
		}
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Row().Style(
				style.MaxWidth(func() style.Length { return style.Px(ts.ChatWidth.Get()) }),
				style.Width(style.Fill),
			).Children(func() {
				ui.Spacer()
				bubble := ui.Column().Style(
					style.MaxWidth(620),
					style.Padding(10, 14),
					style.Gap(6),
					style.Radius(12),
					style.Background(theme.UserBubbleBg),
					style.BorderWidth(1),
					style.BorderColor(theme.BorderSubtle),
				)
				bubble.ContextMenu(func(m *ui.Menu) {
					if text != "" {
						m.Item("复制消息").OnClick(func() {
							mygo.Clipboard.WriteText(text)
							c.Toast("已复制")
						})
					}
				})
				bubble.Children(func() {
					if len(row.Images) > 0 {
						ui.Row().Style(style.Gap(6)).Children(func() {
							for idx, img := range row.Images {
								if src := st.DecodeInlineImage(fmt.Sprintf("%s:img:%d", row.ID, idx), img.Data, img.MimeType); src != nil {
									imgSrc := src
									ui.Image(func() ui.ImageSource { return imgSrc }).Style(style.Width(72), style.Height(72), style.Radius(6))
								}
							}
						})
					}
					if text != "" {
						ui.Text(text).Selectable().Style(style.FontSize(ts.UISize))
					}
				})
			})
		})

	case "tools":
		viewToolGroupSlot(ts, st, hub, slot)

	case "ask":
		viewAskRecordRow(ts, slot.Row.Peek())

	case "assistant":
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
			ui.Column().Style(
				style.MaxWidth(func() style.Length { return style.Px(ts.ChatWidth.Get()) }),
				style.Width(style.Fill),
				style.Gap(6),
			).Children(func() {
				ui.Show(func() bool { return slot.Text.Get() != "" }, func() {
					if slot.InitStreaming {
						markdown.Stream(slot.Text, slot.Done, &st.MDOpts).Key(slot.ID + ":md")
					} else {
						markdown.View(slot.Text, &st.MDOpts).Key(slot.ID + ":md")
					}
				})
				ui.Show(func() bool { return slot.IsError.Get() || slot.Aborted.Get() }, func() {
					ui.Box().Style(
						style.Padding(8, 12),
						style.Radius(8),
						style.Background(theme.DangerSubtle),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
					).Children(func() {
						ui.Text(func() string {
							if msg := slot.ErrorMessage.Get(); msg != "" {
								return msg
							}
							if slot.Aborted.Get() {
								return "已中止本轮回复"
							}
							return "模型返回错误"
						}).Style(style.FontSize(12.5), style.TextColor(theme.DangerSolid))
					})
				})
				ui.Show(slot.Streaming, func() {
					ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Padding(2, 0)).Children(func() {
						loading.Ring(loading.Options{Size: 13, Color: theme.Cyan})
						ui.Text(func() string {
							label := st.ActivityLabel.Get()
							if startMs := slot.TurnStartAt.Get(); startMs > 0 {
								elapsed := max(int64(0), st.ClockSig.Get()-startMs)
								return fmt.Sprintf("%s %s", label, formatElapsedSec(elapsed))
							}
							return label
						}).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
					})
				}, func() {
					ui.Show(func() bool { return slot.Text.Get() != "" }, func() {
						row := slot.Row.Peek()
						ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Padding(2, 0)).Children(func() {
							if rel := session.FormatRelativeTime(row.Timestamp, time.Now()); rel != "" {
								ui.Text(rel).Style(style.FontSize(11.5), style.TextColor(style.Palette.TextMuted))
							}
							ui.Toolbar(func() {
								theme.SmallIconButton("copy", "复制").Key("copy:" + slot.ID).OnClick(func() {
									mygo.Clipboard.WriteText(slot.Text.Peek())
									c.Toast("已复制")
								})
							}).Label("消息操作").Style(style.Padding(0), style.NoShrink(true))
						})
					})
				})
			})
		})

	case "system":
		row := slot.Row.Peek()
		if row.Text != "" {
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
				ui.Text(row.Text).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Padding(2, 10))
			})
		}

	case "task":
		row := slot.Row.Peek()
		if row.Item != nil && row.Item.Task != nil {
			task := row.Item.Task
			label := task.Label
			if label == "" {
				label = task.Command
			}
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center)).Children(func() {
				ui.Row().Style(
					style.MaxWidth(func() style.Length { return style.Px(ts.ChatWidth.Get()) }),
					style.Width(style.Fill),
					style.Padding(6, 10),
					style.Radius(6),
					style.Background(theme.StatusBarBg),
					style.BorderWidth(1),
					style.BorderColor(theme.BorderSubtle),
					style.Gap(8),
				).Children(func() {
					ui.Text("任务 "+task.Status).Style(style.FontSize(12), style.TextColor(theme.Cyan), style.FontWeight(500))
					ui.Text(label).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.MaxLines(1))
				})
			})
		}
	}
}
