package main

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func openEmptyStatesGallery() {
	retrying := ui.NewSignal(false)
	showSkeleton := ui.NewSignal(false)
	authSent := ui.NewSignal(false)
	openGallery("empty-states", "空状态", []string{"首次使用", "无结果", "全部完成", "失败与离线", "无权限 / 待授权", "骨架屏"}, func(tab int) {
		switch tab {
		case 0:
			viewGalleryFirstUse()
		case 1:
			viewGalleryNoResults()
		case 2:
			viewGalleryAllDone()
		case 3:
			viewGalleryFailed(retrying, showSkeleton)
		case 4:
			viewGalleryNoAccess(authSent)
		default:
			viewGallerySkeletons()
		}
	})
}

func galleryFrame(title string, h float32, body func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
		ui.Text(title).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightSemibold), s.TextColor(s.Palette.TextMuted))
		attrs := []s.Attr{
			s.Width(s.Fill),
			s.Radius(theme.RadiusXL),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Overflow(s.Clip),
		}
		if h > 0 {
			attrs = append(attrs, s.Height(h))
		} else {
			attrs = append(attrs, s.Padding(theme.Space3))
		}
		ui.Column().Style(attrs...).Children(body)
	})
}

func viewGalleryFirstUse() {
	wfChat := theme.WireframeChat
	wfFiles := theme.WireframeFiles
	wfBrowser := theme.WireframeBrowser

	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			galleryFrame("Page · 线框 · 主区大画布", 320, func() {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFirstUse,
					Wireframe:   &wfChat,
					Title:       locales.EmptyNoSessionTitle(),
					Description: locales.EmptyNoSessionDesc(),
					Primary:     &kit.EmptyAction{Label: locales.CreateSession(), OnClick: func() {}},
					Secondary:   &kit.EmptyAction{Label: locales.EmptyOpenFolder(), OnClick: func() {}},
				})
			})
		})
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			galleryFrame("Page · 双色图标 · 工具面板", 320, func() {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFirstUse,
					Icon:        "terminal",
					Title:       locales.TerminalEmpty(),
					Description: locales.EmptyTerminalDesc(),
					Primary:     &kit.EmptyAction{Label: locales.TerminalNew(), OnClick: func() {}},
				})
			})
		})
	})

	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			galleryFrame("Page · 线框 · 空目录 / 工作区", 320, func() {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFirstUse,
					Wireframe:   &wfFiles,
					Title:       locales.WorkspaceFilesEmptyTitle(),
					Description: locales.WorkspaceFilesEmptyDesc(),
					Primary:     &kit.EmptyAction{Label: locales.EmptyOpenFolder(), OnClick: func() {}},
				})
			})
		})
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			galleryFrame("Page · 线框 · 内置浏览器空页", 320, func() {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFirstUse,
					Wireframe:   &wfBrowser,
					Title:       locales.BrowserEmpty(),
					Description: locales.EmptyBrowserDesc(),
					Primary:     &kit.EmptyAction{Label: locales.BrowserNew(), OnClick: func() {}},
				})
			})
		})
	})

	galleryFrame("Card & Row · 侧栏卡片 / 分组内单行", 0, func() {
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
	})
}

func viewGalleryNoResults() {
	galleryFrame("NoResults · 搜索无匹配统一控件（保留搜索词与清除搜索）", 280, func() {
		kit.NoResults(kit.NoResultsSpec{
			Title:       locales.EmptyContextSearchNoMatch("invoice q3"),
			Description: locales.EmptyContextSearchNoMatchDesc(),
			OnClear:     func() {},
			Secondary:   &kit.EmptyAction{Label: locales.EmptySearchAll(), OnClick: func() {}},
		})
	})
	galleryFrame("Card / Menu · 侧栏按项目筛选、下拉菜单", 0, func() {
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
	})
}

func viewGalleryAllDone() {
	galleryFrame("Page · 无强调色无按钮 · Git 工作区干净", 280, func() {
		kit.EmptyState(kit.EmptyStateSpec{
			Size:        kit.EmptyPage,
			Kind:        kit.EmptyAllDone,
			Icon:        "git-compare",
			Title:       locales.WorkspaceDiffEmpty(),
			Description: locales.EmptyGitCleanDesc(),
		})
	})
	galleryFrame("Card & Row · 收件箱清空 / 已归档为空（均无按钮）", 0, func() {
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
	})
}

func viewGalleryFailed(retrying, showSkeleton *ui.Signal[bool]) {
	c := ui.Current()
	ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
		kit.SecondaryButton("切换骨架屏 / 失败态").OnClick(func() {
			showSkeleton.Set(!showSkeleton.Peek())
		})
	})
	galleryFrame("Page · 骨架屏 → 加载失败原地切换（旋转重试 + 折叠详情）", 340, func() {
		ui.Show(showSkeleton, func() {
			kit.Skeleton(kit.SkeletonChat)
		}, func() {
			kit.EmptyState(kit.EmptyStateSpec{
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyFailed,
				Icon:        "circle-alert",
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
	})
	galleryFrame("Card · 离线网关 / 单卡片 Diff 失败", 0, func() {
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
	})
}

func viewGalleryNoAccess(authSent *ui.Signal[bool]) {
	wfLock := theme.WireframeLocked
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			galleryFrame("Page · 带锁线框 · MCP 服务待 OAuth 授权", 330, func() {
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
						Wireframe:   &wfLock,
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
			})
		})
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			galleryFrame("Page · 带锁线框 · 系统文件无读取权限", 330, func() {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyNoAccess,
					Wireframe:   &wfLock,
					Title:       locales.EmptyFileNoAccessTitle(".env.production"),
					Description: locales.EmptyFileNoAccessDesc(),
					Primary:     &kit.EmptyAction{Label: locales.ExtOpenLocation(), OnClick: func() {}},
					Secondary:   &kit.EmptyAction{Label: locales.CommonClose(), OnClick: func() {}},
				})
			})
		})
	})
}

func viewGallerySkeletons() {
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			galleryFrame("SkeletonList · 列表骨架", 340, func() {
				kit.Skeleton(kit.SkeletonList)
			})
		})
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			galleryFrame("SkeletonDiffCards · Diff 卡片骨架", 340, func() {
				kit.Skeleton(kit.SkeletonDiffCards)
			})
		})
	})
	galleryFrame("SkeletonChat · 对话骨架", 340, func() {
		kit.Skeleton(kit.SkeletonChat)
	})
	galleryFrame("SkeletonCode · 代码骨架", 260, func() {
		kit.Skeleton(kit.SkeletonCode)
	})
	galleryFrame("SkeletonSettings · 设置页骨架", 390, func() {
		kit.Skeleton(kit.SkeletonSettings)
	})
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space4)).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			galleryFrame("SkeletonPills · 标签胶囊骨架", 0, func() {
				kit.Skeleton(kit.SkeletonPills)
			})
		})
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			galleryFrame("SkeletonCompactCard · 紧凑卡片骨架", 0, func() {
				kit.Skeleton(kit.SkeletonCompactCard)
			})
		})
	})
	galleryFrame("SkeletonUsage · 用量看板骨架", 660, func() {
		kit.Skeleton(kit.SkeletonUsage)
	})
}
