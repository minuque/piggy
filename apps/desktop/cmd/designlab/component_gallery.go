package main

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type componentGalleryState struct {
	ts            *theme.ThemeState
	retrying      *ui.Signal[bool]
	ghostRetrying *ui.Signal[bool]
	added         *ui.Signal[int]
	removed       *ui.Signal[int]
	liveCount     *ui.Signal[int]
	unitGB        *ui.Signal[bool]
	liveShimmer   *ui.Signal[bool]
	popoverQuery  *ui.Signal[string]
	popoverPick   *ui.Signal[int]
	noticeLog     *ui.Signal[string]
}

func newComponentGalleryState() *componentGalleryState {
	return &componentGalleryState{
		ts:            theme.NewThemeState(),
		retrying:      ui.NewSignal(false),
		ghostRetrying: ui.NewSignal(false),
		added:         ui.NewSignal(42),
		removed:       ui.NewSignal(18),
		liveCount:     ui.NewSignal(1280),
		unitGB:        ui.NewSignal(false),
		liveShimmer:   ui.NewSignal(false),
		popoverQuery:  ui.NewSignal(""),
		popoverPick:   ui.NewSignal(0),
		noticeLog:     ui.NewSignal(""),
	}
}

func labeledItem(label string, body func()) {
	ui.Column().Style(s.Gap(theme.Space1), s.Align(s.Center)).Children(func() {
		body()
		ui.Text(label).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Font("monospace"))
	})
}

func (st *componentGalleryState) partButtons() {
	ui.Row().Style(s.Gap(theme.Space3), s.Wrap(true), s.Align(s.Center)).Children(func() {
		kit.PrimaryButton("主操作")
		kit.SecondaryButton("次操作")
		kit.DangerButton("危险操作")
		kit.GhostButton("幽灵按钮")
	})
	ui.Row().Style(s.Gap(theme.Space3), s.Wrap(true), s.Align(s.Center)).Children(func() {
		kit.PrimaryButton("主操作（禁用）").Disabled(true)
		kit.SecondaryButton("次操作（禁用）").Disabled(true)
		kit.DangerButton("危险操作（禁用）").Disabled(true)
		kit.GhostButton("幽灵按钮（禁用）").Disabled(true)
	})
}

func (st *componentGalleryState) partSmallButtons() {
	ui.Row().Style(s.Gap(theme.Space3), s.Wrap(true), s.Align(s.Center)).Children(func() {
		kit.SmallButton(kit.ButtonPrimary, "主操作")
		kit.SmallButton(kit.ButtonSecondary, "次操作")
		kit.SmallButton(kit.ButtonDanger, "危险操作")
		kit.SmallGhostButton("幽灵按钮")
	})
	ui.Row().Style(s.Gap(theme.Space3), s.Wrap(true), s.Align(s.Center)).Children(func() {
		kit.SmallButton(kit.ButtonPrimary, "主操作（禁用）").Disabled(true)
		kit.SmallButton(kit.ButtonSecondary, "次操作（禁用）").Disabled(true)
		kit.SmallButton(kit.ButtonDanger, "危险操作（禁用）").Disabled(true)
		kit.SmallGhostButton("幽灵按钮（禁用）").Disabled(true)
	})
}

func (st *componentGalleryState) partRetry() {
	c := ui.Current()
	triggerBusy := func(sig *ui.Signal[bool]) {
		sig.Set(true)
		c.After(1200*time.Millisecond, func() {
			sig.Set(false)
		})
	}
	ui.Row().Style(s.Gap(theme.Space3), s.Wrap(true), s.Align(s.Center)).Children(func() {
		kit.RetryButton("重试连接", st.retrying.Get, func() {
			triggerBusy(st.retrying)
		})
		kit.GhostRetryButton("重新拉取", st.ghostRetrying.Get, func() {
			triggerBusy(st.ghostRetrying)
		})
	})
}

func (st *componentGalleryState) partSquare() {
	ui.Row().Style(s.Gap(theme.Space5), s.Wrap(true), s.Align(s.End)).Children(func() {
		for _, item := range []struct {
			label string
			side  float32
			icon  string
			size  float32
		}{
			{"ControlSM", theme.ControlSM, "plus", theme.IconMD},
			{"ControlMD", theme.ControlMD, "search", theme.IconLG},
			{"ControlLG", theme.ControlLG, "settings", theme.IconXL},
		} {
			labeledItem(item.label, func() {
				b := kit.SquareButton(item.label, item.side)
				b.Children(func() {
					theme.MutedGlyphFor(b, item.icon, item.size)
				})
			})
		}
	})
}

func (st *componentGalleryState) partIconButtons() {
	ui.Row().Style(s.Gap(theme.Space5), s.Wrap(true), s.Align(s.End)).Children(func() {
		labeledItem("IconButton", func() {
			theme.IconButton("settings", "设置")
		})
		labeledItem("SmallIconButton", func() {
			theme.SmallIconButton("search", "搜索")
		})
		labeledItem("IconButton(tint)", func() {
			theme.IconButton("star", "强调", theme.AccentInk)
		})
		labeledItem("CopyIconButton", func() {
			theme.CopyIconButton(func() {})
		})
		labeledItem("SmallCopyIconButton", func() {
			theme.SmallCopyIconButton(func() {})
		})
		labeledItem("CloseButton", func() {
			theme.CloseButton("关闭")
		})
		labeledItem("SmallCloseButton", func() {
			theme.SmallCloseButton("关闭")
		})
	})
}

func (st *componentGalleryState) partTags() {
	ui.Row().Style(s.Gap(theme.Space3), s.Wrap(true), s.Align(s.Center)).Children(func() {
		kit.Tag("中性", s.Palette.TextMuted, s.Palette.SurfaceHover)
		kit.Tag("强调", theme.AccentInk, theme.SelectedBg)
		kit.Tag("青色", theme.Cyan, theme.CyanSubtle)
		kit.Tag("成功", s.Palette.Success, theme.SuccessSubtle)
		kit.Tag("警告", s.Palette.Warning, theme.WarningSubtle)
		kit.Tag("危险", s.Palette.Danger, theme.DangerSubtle)
	})
}

func (st *componentGalleryState) partDiff() {
	ui.Row().Style(s.Gap(theme.Space4), s.Wrap(true), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			kit.DiffChip(st.ts, "+42", s.Palette.Success, theme.SuccessSubtle)
			kit.DiffChip(st.ts, "-18", s.Palette.Danger, theme.DangerSubtle)
		})
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			kit.DiffPair(st.ts, st.added.Get, st.removed.Get)
			kit.SmallButton(kit.ButtonSecondary, "+13 / +7").OnClick(func() {
				st.added.Set(st.added.Peek() + 13)
				st.removed.Set(st.removed.Peek() + 7)
			})
			kit.SmallButton(kit.ButtonSecondary, "-10 / -5").OnClick(func() {
				st.added.Set(max(0, st.added.Peek()-10))
				st.removed.Set(max(0, st.removed.Peek()-5))
			})
			kit.SmallGhostButton("归零").OnClick(func() {
				st.added.Set(0)
				st.removed.Set(0)
			})
		})
	})
}

func (st *componentGalleryState) partStates() {
	ui.Row().Style(s.Gap(theme.Space4), s.Wrap(true), s.Align(s.Center)).Children(func() {
		for _, item := range []struct {
			state string
			label string
		}{
			{"running", "运行中"},
			{"waiting", "待输入"},
			{"unread", "已完成"},
			{"error", "出错"},
			{"draft", "草稿"},
		} {
			icon, col := kit.StateIcon(item.state)
			ui.Row().Key("state:"+item.state).Style(
				s.Padding(theme.Space2, theme.Space3),
				s.Gap(theme.Space2),
				s.Align(s.Center),
				s.Radius(theme.RadiusLG),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(theme.BorderSubtle),
			).Children(func() {
				theme.StaticIcon(icon, theme.IconLG, col)
				ui.Column().Style(s.Gap(theme.SpaceHalf)).Children(func() {
					ui.Text(item.label).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium))
					ui.Text(item.state).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Font("monospace"))
				})
			})
		}
	})
}

func (st *componentGalleryState) partImageWait() {
	ui.Row().Style(s.Gap(theme.Space4), s.Align(s.Center)).Children(func() {
		for _, spec := range []struct {
			w, h  float32
			label string
		}{
			{120, 90, ""},
			{180, 180, "1024 × 1024"},
		} {
			w, h, lbl := spec.w, spec.h, spec.label
			ui.Box().Style(
				s.Width(w),
				s.Height(h),
				s.Radius(theme.RadiusMD),
				s.Background(s.Palette.Surface),
				s.Overflow(s.Clip),
				s.NoShrink(true),
			).Children(func() {
				kit.ImageWaitCanvas()
				if lbl != "" {
					ui.Box().Style(
						s.Position(s.Absolute),
						s.Right(theme.Space2),
						s.Top(theme.Space2),
						s.Padding(theme.SpaceHalf, theme.Space2),
						s.Radius(theme.RadiusFull),
						s.Background(s.Palette.Surface.Alpha(0.88)),
					).Children(func() {
						ui.Text(lbl).Style(s.Font("monospace"), theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoWrap(true))
					})
				}
			})
		}
	})
}

func (st *componentGalleryState) partNumbers() {
	countText := func() string {
		v := st.liveCount.Get()
		if st.unitGB.Get() {
			return fmt.Sprintf("%.2f GB", float64(v)/1024)
		}
		return fmt.Sprintf("%d MB", v)
	}
	ui.Row().Style(s.Gap(theme.Space6), s.Wrap(true), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Gap(theme.Space1)).Children(func() {
			ui.Text("NumberText（NumberQuick）").Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
			kit.NumberText(kit.NumberQuick, countText, theme.Text(theme.TextDisplay), s.FontWeight(theme.WeightSemibold))
		})
		ui.Column().Style(s.Gap(theme.Space1)).Children(func() {
			ui.Text("NumberText（NumberPushed）").Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
			kit.NumberText(kit.NumberPushed, countText, theme.Text(theme.TextDisplay), s.FontWeight(theme.WeightSemibold))
		})
		ui.Column().Style(s.Gap(theme.Space1)).Children(func() {
			ui.Text("LiveNumberText（微光）").Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted))
			kit.LiveNumberText(kit.NumberQuick, countText, st.liveShimmer.Get, theme.Text(theme.TextDisplay), s.FontWeight(theme.WeightSemibold))
		})
	})
	ui.Row().Style(s.Gap(theme.Space2), s.Wrap(true), s.Align(s.Center)).Children(func() {
		kit.SmallButton(kit.ButtonSecondary, "-128").OnClick(func() {
			st.liveCount.Set(max(0, st.liveCount.Peek()-128))
		})
		kit.SmallButton(kit.ButtonSecondary, "-1").OnClick(func() {
			st.liveCount.Set(max(0, st.liveCount.Peek()-1))
		})
		kit.SmallButton(kit.ButtonSecondary, "+1").OnClick(func() {
			st.liveCount.Set(st.liveCount.Peek() + 1)
		})
		kit.SmallButton(kit.ButtonSecondary, "+128").OnClick(func() {
			st.liveCount.Set(st.liveCount.Peek() + 128)
		})
		kit.SmallButton(kit.ButtonSecondary, "切换单位 MB / GB").OnClick(func() {
			st.unitGB.Set(!st.unitGB.Peek())
		})
		kit.SmallGhostButton("切换微光").OnClick(func() {
			st.liveShimmer.Set(!st.liveShimmer.Peek())
		})
	})
}

func (st *componentGalleryState) partNotices() {
	notices := []kit.DockNotice{
		{
			Tone:        kit.NoticeInfo,
			Icon:        "info",
			Title:       "后台任务",
			Message:     "正在同步工作区索引，完成后自动刷新。",
			ActionLabel: "查看",
			ActionKey:   "lab-notice-info",
			OnAction:    func() { st.noticeLog.Set("点击了 Info 通知操作") },
		},
		{
			Tone:        kit.NoticeWarning,
			Icon:        "triangle-alert",
			Title:       "上下文接近上限",
			Message:     "已使用 88%，建议压缩历史消息以保留推理空间。",
			ActionLabel: "立即压缩",
			ActionKey:   "lab-notice-warn",
			OnAction:    func() { st.noticeLog.Set("点击了 Warning 通知操作") },
		},
		{
			Tone:        kit.NoticeDanger,
			Icon:        "circle-alert",
			Title:       "网关已断开",
			Message:     "dial tcp 127.0.0.1:4242: connection refused",
			ActionLabel: "重连",
			ActionKey:   "lab-notice-danger",
			OnAction:    func() { st.noticeLog.Set("点击了 Danger 通知操作") },
		},
		{
			Tone:    kit.NoticeInfo,
			Icon:    "info",
			Message: "无标题纯消息通知条，不含右侧操作按钮。",
		},
		{
			Tone:        kit.NoticeDanger,
			Icon:        "circle-alert",
			Message:     "无标题但带右侧操作按钮的危险通知条。",
			ActionLabel: "忽略",
			ActionKey:   "lab-notice-danger-plain",
			OnAction:    func() { st.noticeLog.Set("点击了无标题 Danger 忽略") },
		},
	}
	ui.Column().Style(
		s.Width(s.Fill),
		s.Radius(theme.RadiusXL),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
		for i, n := range notices {
			if i > 0 {
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(theme.BorderSubtle))
			}
			kit.TrayNoticeRow(n)
		}
	})
	ui.Show(func() bool { return st.noticeLog.Get() != "" }, func() {
		ui.Text(st.noticeLog.Get).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
	})
}

func (st *componentGalleryState) partPopover() {
	items := []struct {
		icon string
		name string
		hint string
	}{
		{"plus", "新建会话", "Ctrl+N"},
		{"search", "全局搜索", "Ctrl+K"},
		{"folder-open", "打开工作区", "Ctrl+O"},
		{"git-compare", "查看变更 Diff", "Ctrl+D"},
		{"terminal", "切换终端面板", "Ctrl+`"},
		{"globe", "打开内置浏览器", "Ctrl+B"},
		{"settings", "偏好设置", "Ctrl+,"},
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space5), s.Wrap(true), s.Align(s.Start)).Children(func() {
		ui.Column().Style(
			s.Width(320),
			theme.PopoverSurface(),
			s.Overflow(s.Clip),
		).Children(func() {
			kit.PopoverSearch(st.popoverQuery, "搜索命令...", "搜索命令", "lab-popover-search")
			kit.PopoverList(220, func() {
				q := strings.ToLower(strings.TrimSpace(st.popoverQuery.Get()))
				matched := 0
				for i, item := range items {
					if q != "" && !strings.Contains(strings.ToLower(item.name), q) {
						continue
					}
					matched++
					idx := i
					selected := func() bool { return st.popoverPick.Get() == idx }
					row := ui.ButtonBase().Key("poprow:"+item.name).Label(item.name).Style(
						kit.PopoverRow(),
						s.Padding(theme.Space2, theme.Space3),
						s.Cursor(s.CursorPointer),
						s.Background(func() s.Color {
							if selected() {
								return theme.SelectedBg
							}
							return s.Transparent
						}),
						s.Hover(s.Background(theme.HoverBg)),
					).OnClick(func() {
						st.popoverPick.Set(idx)
					})
					row.Children(func() {
						theme.MutedGlyphFor(row, item.icon, theme.IconMD)
						ui.Text(item.name).Style(theme.Text(theme.TextMD), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						ui.Text(item.hint).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Font("monospace"))
					})
				}
				if matched == 0 {
					kit.EmptyState(kit.EmptyStateSpec{
						Size:  kit.EmptyMenu,
						Kind:  kit.EmptyNoResults,
						Title: fmt.Sprintf("没有匹配「%s」的命令", st.popoverQuery.Get()),
					})
				}
			})
		})
		ui.Column().Style(s.Gap(theme.Space2), s.MaxWidth(320)).Children(func() {
			ui.Text("嵌套圆角关系").Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium))
			ui.Text("外框 RadiusPopover (12px) − 内边距 PopoverInset (4px) = 行圆角 RadiusPopoverRow (8px)。").Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
			ui.Text(func() string {
				idx := st.popoverPick.Get()
				if idx >= 0 && idx < len(items) {
					return "当前选中：" + items[idx].name
				}
				return ""
			}).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
		})
	})
}
