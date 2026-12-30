package main

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func emptyFirstFrames() []labFrame {
	return []labFrame{
		{title: "Page · 主区大画布", height: 320, half: true, view: func() {
			kit.EmptyState(kit.EmptyStateSpec{
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyFirstUse,
				Figure:      hairline.Router,
				Title:       locales.EmptyNoSessionTitle(),
				Description: locales.EmptyNoSessionDesc(),
				Primary:     &kit.EmptyAction{Label: locales.CreateSession(), OnClick: func() {}},
				Secondary:   &kit.EmptyAction{Label: locales.EmptyOpenFolder(), OnClick: func() {}},
			})
		}},
		{title: "Page · 工具面板", height: 320, half: true, view: func() {
			kit.EmptyState(kit.EmptyStateSpec{
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyFirstUse,
				Figure:      hairline.Terminal,
				Title:       locales.TerminalEmpty(),
				Description: locales.EmptyTerminalDesc(),
				Primary:     &kit.EmptyAction{Label: locales.TerminalNew(), OnClick: func() {}},
			})
		}},
		{title: "Page · 空目录 / 工作区", height: 320, half: true, view: func() {
			kit.EmptyState(kit.EmptyStateSpec{
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyFirstUse,
				Figure:      hairline.Riffle,
				Title:       locales.WorkspaceFilesEmptyTitle(),
				Description: locales.WorkspaceFilesEmptyDesc(),
				Primary:     &kit.EmptyAction{Label: locales.EmptyOpenFolder(), OnClick: func() {}},
			})
		}},
		{title: "Page · 内置浏览器空页", height: 320, half: true, view: func() {
			kit.EmptyState(kit.EmptyStateSpec{
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyFirstUse,
				Figure:      hairline.Laptop,
				Title:       locales.BrowserEmpty(),
				Description: locales.EmptyBrowserDesc(),
				Primary:     &kit.EmptyAction{Label: locales.BrowserNew(), OnClick: func() {}},
			})
		}},
		{title: "Card & Row · 侧栏卡片 / 分组内单行", view: func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:    kit.EmptyCard,
					Kind:    kit.EmptyFirstUse,
					Icon:    "message-square",
					Title:   locales.SidebarEmpty(),
					Primary: &kit.EmptyAction{Label: locales.CreateSession(), OnClick: func() {}},
				})
				kit.EmptyState(kit.EmptyStateSpec{
					Size:    kit.EmptyCard,
					Kind:    kit.EmptyFirstUse,
					Icon:    "wrench",
					Title:   locales.EmptyMcpToolsNotProbed(),
					Primary: &kit.EmptyAction{Label: locales.EmptyMcpProbeNow(), Retry: true, OnClick: func() {}},
				})
				kit.EmptyState(kit.EmptyStateSpec{
					Size:    kit.EmptyRow,
					Kind:    kit.EmptyFirstUse,
					Title:   locales.ProviderSamplingEmpty(),
					Primary: &kit.EmptyAction{Label: locales.ProviderAddParam(), OnClick: func() {}},
				})
			})
		}},
	}
}

func emptyFigureFrames() []labFrame {
	names := []hairline.Name{
		hairline.Branches, hairline.Drawer, hairline.Hub, hairline.Laptop, hairline.Lockers,
		hairline.Loupe, hairline.Padlock, hairline.Phosphor, hairline.Plot, hairline.Plug,
		hairline.Query, hairline.Riffle, hairline.Router, hairline.Terminal,
	}
	frames := make([]labFrame, 0, len(names))
	for _, name := range names {
		frames = append(frames, labFrame{title: string(name), height: 220, half: true, view: func() {
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				kit.Figure(kit.FigureSpec{Name: name, Width: theme.FigureMD})
			})
		}})
	}
	return frames
}

func emptyNoneFrames() []labFrame {

	return []labFrame{
		{title: "NoResults · 搜索无匹配统一控件（保留搜索词与清除搜索）", height: 280, view: func() {
			kit.NoResults(kit.NoResultsSpec{
				Title:       locales.EmptyContextSearchNoMatch("invoice q3"),
				Description: locales.EmptyContextSearchNoMatchDesc(),
				OnClear:     func() {},
				Secondary:   &kit.EmptyAction{Label: locales.EmptySearchAll(), OnClick: func() {}},
			})
		}},
		{title: "Card / Menu · 侧栏按项目筛选、下拉菜单", view: func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:    kit.EmptyCard,
					Kind:    kit.EmptyNoResults,
					Icon:    "filter",
					Title:   locales.EmptySidebarFiltered(),
					Primary: &kit.EmptyAction{Label: locales.EmptyClearFilters(), OnClick: func() {}},
				})
				kit.EmptyState(kit.EmptyStateSpec{
					Size:  kit.EmptyMenu,
					Kind:  kit.EmptyNoResults,
					Title: locales.EmptyModelNoMatchQuery("gpt-9"),
				})
			})
		}},
	}
}

func emptyDoneFrames() []labFrame {

	return []labFrame{
		{title: "Page · 无强调色无按钮 · Git 工作区干净", height: 280, view: func() {
			kit.EmptyState(kit.EmptyStateSpec{
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyAllDone,
				Figure:      hairline.Branches,
				Title:       locales.WorkspaceDiffEmpty(),
				Description: locales.EmptyGitCleanDesc(),
			})
		}},
		{title: "Card & Row · 收件箱清空 / 已归档为空（均无按钮）", view: func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:  kit.EmptyCard,
					Kind:  kit.EmptyAllDone,
					Icon:  "archive",
					Title: locales.SidebarAllSettled(),
				})
				kit.EmptyState(kit.EmptyStateSpec{
					Size:  kit.EmptyRow,
					Kind:  kit.EmptyAllDone,
					Title: locales.SidebarNoSettled(),
				})
			})
		}},
	}
}

func viewSkeletonToggle(showSkeleton *ui.Signal[bool]) {
	ui.Row().Children(func() {
		kit.SecondaryButton("切换骨架屏 / 失败态").OnClick(func() { showSkeleton.Set(!showSkeleton.Peek()) })
	})
}

func emptyFailedFrames(retrying, showSkeleton *ui.Signal[bool]) []labFrame {

	return []labFrame{
		{title: "Page · 骨架屏 → 加载失败原地切换（旋转重试 + 折叠详情）", height: 340, view: func() {
			c := ui.Current()
			ui.Show(showSkeleton, func() {
				kit.Skeleton(kit.SkeletonChat)
			}, func() {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFailed,
					Figure:      hairline.Query,
					Title:       locales.EmptyHistoryFailedTitle(),
					Description: locales.EmptyHistoryFailedDesc(),
					Detail:      "dial tcp 127.0.0.1:4242: connectex: No connection could be made",
					DetailLabel: locales.EmptyDetails(),
					Primary: &kit.EmptyAction{
						Label: locales.CommonRetry(),
						Retry: true,
						Busy:  retrying.Get,
						OnClick: func() {
							retrying.Set(true)
							c.After(1200*time.Millisecond, func() {
								retrying.Set(false)
							})
						},
					},
				})
			})
		}},
		{title: "Card · 离线网关 / 单卡片 Diff 失败", view: func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:  kit.EmptyCard,
					Kind:  kit.EmptyFailed,
					Icon:  "wifi-off",
					Title: locales.EmptySidebarOffline(),
					Primary: &kit.EmptyAction{
						Label:   locales.EmptyReconnect(),
						Retry:   true,
						Busy:    retrying.Get,
						OnClick: func() {},
					},
				})
				kit.EmptyState(kit.EmptyStateSpec{
					Size:  kit.EmptyCard,
					Kind:  kit.EmptyFailed,
					Icon:  "circle-alert",
					Title: locales.EmptyGitFileFailedTitle(),
					Primary: &kit.EmptyAction{
						Label:   locales.CommonRetry(),
						Retry:   true,
						OnClick: func() {},
					},
				})
			})
		}},
	}
}

func emptyAccessFrames(authSent *ui.Signal[bool]) []labFrame {
	return []labFrame{
		{title: "Page · MCP 服务待 OAuth 授权", height: 330, half: true, view: func() {
			ui.Dynamic(func() {
				sent := authSent.Get()
				label := locales.McpAuthorize()
				desc := locales.EmptyMcpAuthDesc()
				if sent {
					label = "✓ 已发起授权"
					desc = "请在打开的浏览器页面完成授权，完成后会自动拉取工具列表。"
				}
				kit.EmptyState(kit.EmptyStateSpec{
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyNoAccess,
					Figure:      hairline.Padlock,
					Title:       locales.EmptyMcpAuthTitle("linear-mcp"),
					Description: desc,
					Primary: &kit.EmptyAction{
						Label: label,
						OnClick: func() {
							authSent.Set(!authSent.Peek())
						},
					},
					Secondary: &kit.EmptyAction{
						Label:   locales.EmptyMcpViewConfig(),
						OnClick: func() {},
					},
				})
			})
		}},
		{title: "Page · 系统文件无读取权限", height: 330, half: true, view: func() {
			kit.EmptyState(kit.EmptyStateSpec{
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyNoAccess,
				Figure:      hairline.Padlock,
				Title:       locales.EmptyFileNoAccessTitle(".env.production"),
				Description: locales.EmptyFileNoAccessDesc(),
				Primary:     &kit.EmptyAction{Label: locales.ExtOpenLocation(), OnClick: func() {}},
				Secondary:   &kit.EmptyAction{Label: locales.CommonClose(), OnClick: func() {}},
			})
		}},
	}
}

func skeletonFrames() []labFrame {

	return []labFrame{
		{title: "SkeletonList · 列表骨架", height: 340, half: true, view: func() {
			kit.Skeleton(kit.SkeletonList)
		}},
		{title: "SkeletonDiffCards · Diff 卡片骨架", height: 340, half: true, view: func() {
			kit.Skeleton(kit.SkeletonDiffCards)
		}},
		{title: "SkeletonChat · 对话骨架", height: 340, view: func() {
			kit.Skeleton(kit.SkeletonChat)
		}},
		{title: "SkeletonCode · 代码骨架", height: 260, view: func() {
			kit.Skeleton(kit.SkeletonCode)
		}},
		{title: "SkeletonSettings · 设置页骨架", height: 390, view: func() {
			kit.Skeleton(kit.SkeletonSettings)
		}},
		{title: "SkeletonPills · 标签胶囊骨架", half: true, view: func() {
			kit.Skeleton(kit.SkeletonPills)
		}},
		{title: "SkeletonCompactCard · 紧凑卡片骨架", half: true, view: func() {
			kit.Skeleton(kit.SkeletonCompactCard)
		}},
		{title: "SkeletonUsage · 用量看板骨架", height: 660, view: func() {
			kit.Skeleton(kit.SkeletonUsage)
		}},
	}
}
