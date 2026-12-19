package main

import (
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func openEmptyStatesGallery() {
	ts := theme.NewThemeState()
	catIdx := ui.NewSignal(0)
	themeIdx := ui.NewSignal(0)
	retrying := ui.NewSignal(false)
	showSkeleton := ui.NewSignal(false)
	authSent := ui.NewSignal(false)

	mygo.NewWindow(mygo.WindowOptions{
		Title:    "Design Lab · 空状态分类预览",
		Width:    1160,
		Height:   780,
		MinWidth: 820,
		MinHeight: 560,
		StateKey: "designlab-empty-states",
		Content: ui.View(func() {
			c := ui.Current()
			ui.Effect(func() {
				ts.ThemeOverride.Set(themeIdx.Get())
				ts.Apply(c)
			})
			ui.Column().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Background(s.Palette.Background),
			).Children(func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.Padding(12, 20),
					s.Gap(12),
					s.Align(s.Center),
					s.BorderWidth(0, 0, 1, 0),
					s.BorderColor(s.Palette.Border),
				).Children(func() {
					ui.Text("空状态全景预览 · Kubai Duotone").Style(s.FontSize(15), s.FontWeight(600))
					ui.Spacer()
					ui.Segmented(catIdx, "首次使用", "无结果", "全部完成", "失败与离线", "无权限 / 待授权").Key("gallery-cat")
					ui.Segmented(themeIdx, "跟随系统", "浅色", "深色").Key("gallery-theme")
				})

				ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(20, 24, 32, 24), s.Gap(20)).Children(func() {
						ui.DynamicOn(catIdx.Get, func(idx int) {
							switch idx {
							case 0:
								viewGalleryFirstUse()
							case 1:
								viewGalleryNoResults()
							case 2:
								viewGalleryAllDone()
							case 3:
								viewGalleryFailed(retrying, showSkeleton)
							default:
								viewGalleryNoAccess(authSent)
							}
						})
					})
				})
			})
		}),
	})
}

func galleryFrame(title string, h float32, body func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text(title).Style(s.FontSize(12.5), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
		attrs := []s.Attr{
			s.Width(s.Fill),
			s.Radius(12),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Overflow(s.Clip),
		}
		if h > 0 {
			attrs = append(attrs, s.Height(h))
		} else {
			attrs = append(attrs, s.Padding(12))
		}
		ui.Column().Style(attrs...).Children(body)
	})
}

func viewGalleryFirstUse() {
	wfChat := theme.WireframeChat
	wfFiles := theme.WireframeFiles
	wfBrowser := theme.WireframeBrowser

	ui.Row().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			galleryFrame("Page · 线框 · 未选择会话（主对话区）", 320, func() {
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
			galleryFrame("Page · 线框 · 文件阅读器未打开文件", 320, func() {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFirstUse,
					Wireframe:   &wfFiles,
					Title:       locales.WorkspaceFilesEmptyTitle(),
					Description: locales.WorkspaceFilesEmptyDesc(),
				})
			})
		})
	})

	ui.Row().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			galleryFrame("Page · 线框 · 浏览器无标签页", 300, func() {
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
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			galleryFrame("Page · 双色图标 · 无运行中终端", 300, func() {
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

	galleryFrame("Card & Row · 侧栏 / 技能 / 列表行", 0, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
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
	wfNoRes := theme.WireframeNoResults
	galleryFrame("Page · 80×60 线框 · 搜索/筛选无匹配（保留搜索词与清除按钮）", 280, func() {
		kit.EmptyState(kit.EmptyStateSpec{
			Size:        kit.EmptyPage,
			Kind:        kit.EmptyNoResults,
			Wireframe:   &wfNoRes,
			Title:       locales.EmptyContextSearchNoMatch("invoice q3"),
			Description: locales.EmptyContextSearchNoMatchDesc(),
			Primary:     &kit.EmptyAction{Label: locales.CommonClearSearch(), OnClick: func() {}},
			Secondary:   &kit.EmptyAction{Label: locales.EmptySearchAll(), OnClick: func() {}},
		})
	})
	galleryFrame("Card / Row / Menu · 侧栏筛选、工具列表与下拉菜单", 0, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			kit.EmptyState(kit.EmptyStateSpec{
				Size:    kit.EmptyCard,
				Kind:    kit.EmptyNoResults,
				Icon:    "filter",
				Title:   locales.EmptySidebarFiltered(),
				Primary: &kit.EmptyAction{Label: locales.EmptyClearFilters(), OnClick: func() {}},
			})
			kit.EmptyState(kit.EmptyStateSpec{
				Size:    kit.EmptyRow,
				Kind:    kit.EmptyNoResults,
				Title:   locales.EmptyMcpToolsNoMatch("github"),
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
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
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
	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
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
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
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
	ui.Row().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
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
