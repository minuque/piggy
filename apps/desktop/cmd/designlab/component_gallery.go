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
	confirmOpen   *ui.Signal[bool]
	confirmResult *ui.Signal[string]
	toastSeq      *ui.Signal[int]
	noticeLog     *ui.Signal[string]
}

func openComponentsGallery() {
	st := &componentGalleryState{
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
		confirmOpen:   ui.NewSignal(false),
		confirmResult: ui.NewSignal("未触发"),
		toastSeq:      ui.NewSignal(0),
		noticeLog:     ui.NewSignal(""),
	}
	openGallery("components", "基础组件", []string{"按钮与操作", "徽标与状态", "通知与弹层"}, func(tab int) {
		switch tab {
		case 0:
			viewComponentButtons(st)
		case 1:
			viewComponentBadges(st)
		default:
			viewComponentNotices(st)
		}
	})
}

func componentSection(title string, body func()) {
	ui.Column().Key("comp:"+title).Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
		ui.Text(title).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightSemibold))
		body()
	})
}

func labeledItem(label string, body func()) {
	ui.Column().Style(s.Gap(theme.Space1), s.Align(s.Center)).Children(func() {
		body()
		ui.Text(label).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.TextMuted), s.Font("monospace"))
	})
}

func viewComponentButtons(st *componentGalleryState) {
	c := ui.Current()
	triggerBusy := func(sig *ui.Signal[bool]) {
		sig.Set(true)
		c.After(1200*time.Millisecond, func() {
			sig.Set(false)
		})
	}

	componentSection("常规按钮（默认与禁用态）", func() {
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
	})

	componentSection("小号按钮", func() {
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
	})

	componentSection("重试按钮（点击播放 1.2s 旋转动画）", func() {
		ui.Row().Style(s.Gap(theme.Space3), s.Wrap(true), s.Align(s.Center)).Children(func() {
			kit.RetryButton("重试连接", st.retrying.Get, func() {
				triggerBusy(st.retrying)
			})
			kit.GhostRetryButton("重新拉取", st.ghostRetrying.Get, func() {
				triggerBusy(st.ghostRetrying)
			})
		})
	})

	componentSection("定宽方形按钮（kit.SquareButton）", func() {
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
	})

	componentSection("图标按钮（theme.*IconButton / CloseButton）", func() {
		ui.Row().Style(s.Gap(theme.Space5), s.Wrap(true), s.Align(s.End)).Children(func() {
			labeledItem("IconButton", func() {
				theme.IconButton("settings", "设置")
			})
			labeledItem("SmallIconButton", func() {
				theme.SmallIconButton("search", "搜索")
			})
			labeledItem("IconButton(tint)", func() {
				theme.IconButton("star", "强调", s.Palette.Accent)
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
	})
}

func viewComponentBadges(st *componentGalleryState) {
	componentSection("徽标（kit.Tag）", func() {
		ui.Row().Style(s.Gap(theme.Space3), s.Wrap(true), s.Align(s.Center)).Children(func() {
			kit.Tag("中性", s.Palette.TextMuted, s.Palette.SurfaceHover)
			kit.Tag("强调", s.Palette.Accent, theme.SelectedBg)
			kit.Tag("青色", theme.Cyan, theme.CyanSubtle)
			kit.Tag("成功", s.Palette.Success, theme.SuccessSubtle)
			kit.Tag("警告", s.Palette.Warning, theme.WarningSubtle)
			kit.Tag("危险", s.Palette.Danger, theme.DangerSubtle)
		})
	})

	componentSection("Diff 芯片（kit.DiffChip / kit.DiffPair）", func() {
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
	})

	componentSection("状态图标（kit.StateIcon）", func() {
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
	})

	componentSection("动态数字（kit.NumberText / kit.LiveNumberText）", func() {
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
	})
}

func viewComponentNotices(st *componentGalleryState) {
	c := ui.Current()
	kit.ToastViewport(st.ts, nil, nil)

	pushToast := func(kind, title, desc string) {
		seq := st.toastSeq.Peek() + 1
		st.toastSeq.Set(seq)
		c.AddToast(ui.Toast{
			ID:          fmt.Sprintf("lab-toast-%s-%d", kind, seq),
			Type:        kind,
			Title:       title,
			Description: desc,
			Timeout:     kit.ToastTimeout(3*time.Second, title, desc),
		})
	}

	componentSection("浮板通知条（kit.TrayNoticeRow）", func() {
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
	})

	componentSection("列表弹层（PopoverSearch + PopoverList + PopoverRow）", func() {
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
	})

	componentSection("确认弹框与 Toast 通知", func() {
		ui.Row().Style(s.Gap(theme.Space3), s.Wrap(true), s.Align(s.Center)).Children(func() {
			kit.PrimaryButton("打开 kit.Confirm").OnClick(func() {
				st.confirmOpen.Set(true)
			})
			ui.Text(func() string {
				return "弹框结果：" + st.confirmResult.Get()
			}).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
		})
		ui.Row().Style(s.Gap(theme.Space3), s.Wrap(true), s.Align(s.Center)).Children(func() {
			kit.SecondaryButton("Info Toast").OnClick(func() {
				pushToast("info", "提示信息", "已切换到设计规范预览模式。")
			})
			kit.SecondaryButton("Success Toast").OnClick(func() {
				pushToast("success", "已保存", "配置变更已写入本地。")
			})
			kit.SecondaryButton("Warning Toast").OnClick(func() {
				pushToast("warning", "注意", "当前会话仍有未提交的修改。")
			})
			kit.DangerButton("Error Toast").OnClick(func() {
				pushToast("error", "请求失败", "dial tcp 127.0.0.1:4242: connection refused")
			})
		})
		kit.Confirm(
			st.confirmOpen,
			"确认执行示例操作？",
			"这是 kit.Confirm 的真实弹框演示，点击按钮后会在下方更新结果。",
			"取消",
			"确认执行",
			func() {
				st.confirmResult.Set("已确认")
				pushToast("success", "操作已确认", "来自 kit.Confirm 的回调。")
			},
		)
	})
}
