package nativeui

import (
	"strconv"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/board"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/browserpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/composer"
	"github.com/minuque/piggy/apps/desktop/nativeui/contextview"
	"github.com/minuque/piggy/apps/desktop/nativeui/dailynotes"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/header"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/notices"
	"github.com/minuque/piggy/apps/desktop/nativeui/terminalpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/nativeui/transcript"
	"github.com/minuque/piggy/apps/desktop/nativeui/workspace"
)

func (w *Workbench) viewMainWithWorkspace(slotW func() float32) {
	actions := w.workspaceActions(slotW)
	daily := dailynotes.Frame{
		LeftPad:    actions.HeaderLeftPad,
		Window:     w.window,
		ViewSwitch: w.viewSwitch,
		Enter:      w.viewEnter,
	}
	browserOpen := func() bool { return w.browser != nil && w.browser.Open.Get() }
	ui.Column().Style(
		style.Grow(1),
		style.Height(style.Fill),
		style.MinWidth(0),
		style.MinHeight(0),
		style.Gap(framePad),
	).Children(func() {
		ui.Column().Key("main-card").Style(
			style.Grow(1),
			style.Width(style.Fill),
			style.MinWidth(0),
			style.MinHeight(0),
			style.Background(style.Palette.Background),
			style.Radius(theme.RadiusXL),
			theme.GlassPane(theme.GlassMaterial(w.themeState)),
			style.Overflow(style.Clip),
		).Children(func() {
			ui.Show(w.daily.Open, func() {
				dailynotes.Header(w.themeState, w.daily, daily)
			}, func() {
				ui.Show(func() bool {
					return !w.boardPanel.Open.Get() && !browserOpen() && !w.terminalOpen() && w.workspace.Open.Get()
				}, func() {
					workspace.Header(w.themeState, w.workspace, w.hub, actions)
				}, func() {
					w.viewHeader(slotW)
				})
			})
			ui.Show(w.attentionShown, func() {
				board.ViewAttention(w.themeState, w.board.Attention, w.hub, func(id string) {
					w.hub.SelectSession(id)
					w.activatePanelView(panelChat)
				})
			})
			ui.Column().Style(
				style.Grow(1),
				style.Width(style.Fill),
				style.MinHeight(0),
				style.Overflow(style.Clip),
			).Children(func() {
				ui.Show(w.daily.Open, func() {
					dailynotes.Body(w.themeState, w.daily, daily)
				}, func() {
					ui.Show(w.boardPanel.Open, func() {
						ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), w.viewEnter()).Children(func() {
							boardpanel.View(w.boardPanel)
						})
					}, func() {
						ui.Show(browserOpen, func() {
							ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), w.viewEnter()).Children(func() {
								browserpanel.View(w.themeState, w.browser, func() string { return w.activeSessionID.Peek() })
							})
						}, func() {
							ui.Show(w.terminalOpen, func() {
								w.viewTerminal()
							}, func() {
								ui.Show(w.workspace.Open, func() {
									workspace.Body(w.themeState, w.workspace, w.hub, actions)
								}, func() {
									w.viewMain()
								})
							})
						})
					})
				})
			})
		})
		if w.browser != nil {
			browserpanel.ViewStaged(w.browser)
		}
	})
}

func (w *Workbench) attentionShown() bool {
	return !w.daily.Open.Get() && w.hub.IsDispatcher(w.activeSessionID.Get()) && w.board.Attention.Shown()
}

func (w *Workbench) toastInset() float32 {
	if w.onboarding.Active.Get() || !w.attentionShown() {
		return 0
	}
	return board.AttentionBarHeight
}

func (w *Workbench) viewHeader(slotW func() float32) {
	header.View(w.themeState, w.header, w.hub, header.Actions{
		LeftPad: func(bar ui.TitleBar) float32 {
			return max(float32(12), w.headerInset(bar, slotW()))
		},
		HasSession:  func() bool { return w.activeSessionID.Get() != "" || w.header.CwdPath.Get() != "" },
		IconsRev:    func() { w.sidebar.IconsRev.Get() },
		Metrics:     w.metricsText,
		ShowMetrics: w.showMetrics,
		Window:      w.window,
		ViewSwitch:  w.viewSwitch,
	})
}

func (w *Workbench) headerInset(bar ui.TitleBar, slotW float32) float32 {
	return w.toggleLeft(bar) + w.sidebar.ToggleWidth.Get() + 8 - (framePad + slotW + theme.PaneBorder)
}

func (w *Workbench) workspaceActions(slotW func() float32) workspace.Actions {
	return workspace.Actions{
		Window: w.window,
		HeaderLeftPad: func(b ui.TitleBar) float32 {
			return max(float32(8), w.headerInset(b, slotW()))
		},
		CiteFile: func(relPath string) {
			w.workspace.Close()
			w.composer.AppendReference(w.hub, relPath)
		},
		CopyText: func(text string) {
			mygo.Clipboard.WriteText(text)
		},
		OpenExternal:  w.openExternal,
		OpenPath:      w.openPath,
		PickDirectory: w.pickAndAddWorkspace,
		ViewSwitch:    w.viewSwitch,
		Enter:         w.viewEnter,
	}
}

func (w *Workbench) viewSwitch() {
	ui.Row().Key("view-switch").Style(
		style.Padding(theme.SpaceHalf),
		style.Gap(theme.SpaceHalf),
		style.Radius(theme.RadiusMD),
		style.Background(theme.RaisedTrack),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Align(style.Center),
		style.NoShrink(true),
	).Children(func() {
		size := ui.Current().Size()
		roomy := func() bool {
			side := float32(0)
			if w.sidebar.Open.Get() {
				side = w.sidebar.Width.Get()
			}
			return size.Get().Width-side >= header.FoldWidth
		}
		browserOpen := func() bool { return w.browser != nil && w.browser.Open.Get() }
		overlayOpen := func() bool { return w.daily.Open.Get() || w.boardPanel.Open.Get() || browserOpen() || w.terminalOpen() }
		closeBrowser := func() {
			w.daily.Close()
			w.boardPanel.Close()
			w.closeBrowserPanel()
			w.closeTerminalPanel()
		}
		w.switchButton(header.Switch{
			Key: "view-chat", Binding: "piggy.view.chat", Icon: "message-square", Label: locales.WorkspaceChat,
			Active: func() bool {
				return !overlayOpen() && (w.workspace == nil || !w.workspace.Open.Get())
			},
			OnClick: func() {
				closeBrowser()
				if w.workspace != nil {
					w.workspace.Close()
				}
			},
		})
		if w.workspace != nil {
			ui.Show(func() bool { return w.header.CwdPath.Get() != "" }, func() {
				w.switchButton(header.Switch{
					Key: "view-files", Binding: "piggy.view.files", Icon: "folder", Label: locales.WorkspaceFiles,
					Active: func() bool {
						return !overlayOpen() && w.workspace.Open.Get() && w.workspace.ActiveTab.Get() == workspace.TabFiles
					},
					OnClick: func() {
						closeBrowser()
						w.workspace.ShowTab(w.hub, workspace.TabFiles)
					},
				})
				ui.Show(w.workspace.GitRepo.Get, func() {
					w.switchButton(header.Switch{
						Key: "view-git", Binding: "piggy.view.git", Icon: "git-compare", Label: locales.WorkspaceGit,
						Active: func() bool {
							return !overlayOpen() && w.workspace.Open.Get() && w.workspace.ActiveTab.Get() == workspace.TabGit
						},
						OnClick: func() {
							closeBrowser()
							w.workspace.ShowTab(w.hub, workspace.TabGit)
						},
						Extra: func() { ui.Show(roomy, w.viewGitTotals) },
					})
				})
			})
		}
		if w.terminal != nil {
			w.switchButton(header.Switch{
				Key: "view-terminal", Binding: "piggy.terminal.toggle", Icon: "terminal", Label: locales.TerminalToggle,
				Active: w.terminal.Open.Get, OnClick: w.toggleTerminal, Badge: w.viewTerminalDot,
			})
		}
		if w.browser != nil {
			w.switchButton(header.Switch{
				Key: "view-browser", Binding: "piggy.browser.toggle", Icon: "globe", Label: locales.BrowserToggle,
				Active: browserOpen, OnClick: w.toggleBrowser, Badge: w.viewBrowserDot,
			})
		}
		w.switchButton(header.Switch{
			Key: "view-board", Binding: "piggy.board.toggle", Icon: "palette", Label: locales.BoardTitle,
			Active: w.boardPanel.Open.Get, OnClick: w.boardPanel.Toggle, Badge: w.viewBoardDot,
		})
	})
}

func (w *Workbench) switchButton(sw header.Switch) {
	header.SwitchButton(w.themeState, w.hub, sw)
}

func (w *Workbench) viewGitTotals() {
	totals := ui.NewMemo(func() gateway.GitDiffTotals { return w.workspace.GitDiff.Get().Totals() })
	count := func(sign string, value func(gateway.GitDiffTotals) int, col style.Color) {
		ui.Show(func() bool { return value(totals.Get()) > 0 }, func() {
			kit.NumberText(kit.NumberPushed, func() string { return sign + strconv.Itoa(value(totals.Get())) },
				style.Font(w.themeState.MonoFont),
				theme.Text(theme.TextXS),
				style.TextColor(col),
				kit.NumberPushed.EaseWidth(),
			)
		})
	}
	count("", func(t gateway.GitDiffTotals) int {
		if t.Added > 0 || t.Deleted > 0 {
			return 0
		}
		return t.Files
	}, style.Palette.TextMuted)
	count("+", func(t gateway.GitDiffTotals) int { return t.Added }, style.Palette.Success)
	count("-", func(t gateway.GitDiffTotals) int { return t.Deleted }, style.Palette.Danger)
}

func (w *Workbench) viewTerminalDot() {
	ui.Dynamic(func() {
		if w.terminal.RunningCount(w.activeSessionID.Get()) == 0 {
			return
		}
		header.SwitchDot()
	})
}

func (w *Workbench) viewBrowserDot() {
	ui.Dynamic(func() {
		if w.browser.TabCount(w.activeSessionID.Get()) == 0 {
			return
		}
		header.SwitchDot()
	})
}

func (w *Workbench) viewEnter() style.Attr {
	w.shownPanel = w.currentPanelView()
	return kit.ViewSwitchMotion()
}

func (w *Workbench) viewTerminal() {
	ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), w.viewEnter()).Children(func() {
		terminalpanel.View(
			w.themeState,
			w.terminal,
			func() string { return w.activeSessionID.Peek() },
			func() string {
				if cwd := w.header.CwdPath.Peek(); cwd != "" {
					return cwd
				}
				if w.hub != nil {
					return w.hub.DefaultCwd
				}
				return ""
			},
		)
	})
}

func (w *Workbench) viewMain() {
	ui.Column().Style(
		style.Width(style.Fill),
		style.Grow(1),
		style.MinHeight(0),
		w.viewEnter(),
	).Children(func() {
		w.chatArea = ui.Box().Style(style.Grow(1), style.Width(style.Fill), style.MinHeight(0), style.Cursor(func() style.CursorShape {
			if w.composer.Queue.Dragging.Get() {
				return style.CursorGrabbing
			}
			return 0
		})).Focusable().TabStop(false).
			OnKey(func(ev ui.KeyEvent) bool { return w.handleChatKey(ev) }).
			ObserveInput(func(ev ui.InputEvent) { w.handleChatInput(ev) })
		w.chatArea.Children(func() {
			chatSize := w.chatArea.Size()
			dockHeightSig := ui.NewSignal(float32(0))
			var pickFolder func()
			if w.pickDirectory != nil {
				pickFolder = w.pickAndAddWorkspace
			}
			isHome := ui.NewMemo(func() bool {
				if w.transcript.LoadingSig.Get() || w.transcript.HistoryFailed.Get() {
					return false
				}
				if p := w.transcript.ActivePaneSig.Get(); p != nil && len(p.RowsSig.Get()) > 0 {
					return false
				}
				if w.board.HasActive() || len(w.board.Banner.Get().Items) > 0 || w.board.Subagents.Shown() || len(w.composer.Queue.Items.Get()) > 0 {
					return false
				}
				for _, src := range w.dockNoticeSources() {
					if _, ok := src(); ok {
						return false
					}
				}
				return true
			})
			syncHomeMode := func(home bool) {
				if w.composer.HomeMode.Peek() != home {
					w.composer.HomeMode.Set(home)
					if home || w.composer.Empty() {
						w.composer.UpdateMultiline(w.themeState, w.hub)
					}
				}
				if !home && w.homeProjectPopOpen.Peek() {
					w.homeProjectPopOpen.Set(false)
				}
			}
			ui.Watch(isHome.Get, func(home, _ bool) {
				syncHomeMode(home)
			})
			focusHomeComposer := func() {
				if !isHome.Peek() || w.composer.DisabledSig.Peek() {
					return
				}
				if w.onboarding.Active.Peek() || w.settings.Open.Peek() || w.homeProjectPopOpen.Peek() {
					return
				}
				if w.sidebar.Palette.Open.Peek() || w.sidebar.ScopeMenuOpen.Peek() {
					return
				}
				w.composer.FocusEnd()
			}
			ui.Watch(func() bool {
				return isHome.Get() && !w.composer.DisabledSig.Get()
			}, func(ready, _ bool) {
				if ready {
					focusHomeComposer()
				}
			})
			ui.AfterFrame(func() {
				if isHome.Peek() && !w.composer.DisabledSig.Peek() && w.composer.Input.Valid() && !w.composer.Input.Focused() {
					c := ui.Current()
					if c != nil && !c.FocusTakesText() && !c.FocusInOverlay() && !c.PopoverMenuOpen() {
						focusHomeComposer()
					}
				}
			})

			homeRestOffset := func() float32 {
				if !isHome.Get() {
					return 0
				}
				ch := chatSize.Get().Height
				dh := dockHeightSig.Get()
				if ch <= 0 || dh <= 0 {
					return 0
				}
				compH := max(float32(0), dh-dockFade)
				avail := ch - compH
				if avail <= 140 {
					return 0
				}
				return max(float32(0), min(avail*0.46, avail-110))
			}
			type homeDockMetrics struct {
				home bool
				ch   float32
				dh   float32
			}
			homeOffsetAnim := ui.NewAnimated(0, ui.Animation{NonMotion: true})
			homeInitialized := false
			prevHome := false
			homeMotion := ui.Animation{Duration: theme.MotionSlow, Ease: kit.ChatEase}
			ui.Watch(func() homeDockMetrics {
				return homeDockMetrics{
					home: isHome.Get(),
					ch:   chatSize.Get().Height,
					dh:   dockHeightSig.Get(),
				}
			}, func(cur, _ homeDockMetrics) {
				target := homeRestOffset()
				if !homeInitialized {
					homeOffsetAnim.Jump(target)
					if cur.ch > 0 && cur.dh > 0 {
						homeInitialized = true
						prevHome = cur.home
					}
					return
				}
				if cur.home == prevHome && target == homeOffsetAnim.Target() {
					return
				}
				if cur.home != prevHome || !homeOffsetAnim.Settled() {
					prevHome = cur.home
					homeOffsetAnim.Animate(target, homeMotion)
					return
				}
				homeOffsetAnim.Jump(target)
			})

			var lastGreetingBottom float32
			greetingBottom := func() float32 {
				if isHome.Get() {
					dh := dockHeightSig.Get()
					compH := max(float32(0), dh-dockFade)
					lastGreetingBottom = homeRestOffset() + compH + theme.Space6
				}
				return lastGreetingBottom
			}

			transcript.View(w.themeState, w.transcript, w.hub, dockHeightSig.Get, pickFolder)

			ui.Show(isHome.Get, func() {
				w.viewHomeGreeting(greetingBottom)
			})

			dock := ui.Column().Key("dock").Style(
				style.Position(style.Absolute),
				style.Left(theme.ScrollTrack),
				style.Right(theme.ScrollTrack),
				style.Bottom(func() style.Length { return style.Px(homeOffsetAnim.Get()) }),
			)
			dock.Children(func() {
				ui.Box().Style(
					style.Width(style.Fill),
					style.Height(dockFade),
					style.Justify(style.Center),
					style.Align(style.Center),
					ui.GradientFill(ui.LinearGradient{
						Angle: 180,
						From:  style.Palette.Background.Alpha(0),
						To:    style.Palette.Background,
					}),
				).PassThrough(true).Children(func() {
					transcript.ScrollToEndButton(w.themeState, w.transcript, w.hub)
				})
				ui.Column().Style(style.Width(style.Fill), style.Background(style.Palette.Background)).Children(func() {
					hasNotices := func() bool {
						for _, src := range w.dockNoticeSources() {
							if _, ok := src(); ok {
								return true
							}
						}
						return false
					}
					hasExtBanner := func() bool { return len(w.board.Banner.Get().Items) > 0 }
					hasSubagents := func() bool { return w.board.Subagents.Shown() && !w.board.HasActive() }
					hasQueue := func() bool { return len(w.composer.Queue.Items.Get()) > 0 }
					hasBoard := w.board.HasActive
					hasGenui := w.board.GenuiHintShown
					hasTray := func() bool {
						return hasNotices() || hasExtBanner() || hasSubagents() || hasQueue() || hasGenui() || hasBoard()
					}
					traySection := func(shown, hasPrev func() bool, body func()) {
						ui.Show(shown, func() {
							ui.Show(hasPrev, func() {
								ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
							})
							body()
						})
					}
					composer.View(w.themeState, w.composer, w.hub, composer.Actions{
						HasPickFiles:      w.pickFiles != nil,
						PickFiles:         w.pickAndStageFiles,
						SessionDragged:    w.sidebar.SessionDragged,
						RenderContextRing: func() { contextview.Ring(w.themeState, w.contextView, w.hub) },
						PreviewImages:     w.previewImages,
						OpenProviders:     func() { w.settings.OpenPage(w.hub) },
						QuotaWarning:      w.usage.LowQuotaWarning,
						OpenFiles: func() {
							if w.workspace != nil {
								w.workspace.ShowTab(w.hub, workspace.TabFiles)
							}
						},
						OpenGit: func() {
							if w.workspace != nil {
								w.workspace.ShowTab(w.hub, workspace.TabGit)
							}
						},
						HasTray: hasTray,
						TrayMaxHeight: func() float32 {
							return chatSize.Get().Height * 0.5
						},
						Tray: func() {
							w.viewDockNotices()
							traySection(hasExtBanner, hasNotices, func() {
								board.ViewExtensionStatus(w.themeState, w.board, w.hub)
							})
							traySection(hasSubagents, func() bool {
								return hasNotices() || hasExtBanner()
							}, func() {
								board.ViewSubagents(w.themeState, w.board.Subagents, w.hub)
							})
							traySection(hasQueue, func() bool {
								return hasNotices() || hasExtBanner() || hasSubagents()
							}, func() {
								composer.ViewQueueTray(w.themeState, w.composer, w.hub, hasBoard)
							})
							traySection(hasGenui, func() bool {
								return hasNotices() || hasExtBanner() || hasSubagents() || hasQueue()
							}, func() {
								board.ViewGenuiHint(w.board, func(callID string) { w.transcript.RevealGenui(callID) })
							})
							traySection(hasBoard, func() bool {
								return hasNotices() || hasExtBanner() || hasSubagents() || hasQueue()
							}, func() {
								board.View(w.themeState, w.board, w.hub)
							})
						},
					})
					contextview.PreviewDialog(w.themeState, w.contextView, w.hub)
				})
			})
			dockSize := dock.Size()
			ui.Watch(func() float32 { return dockSize.Get().Height }, func(h, _ float32) {
				if h > 0 {
					dockHeightSig.Set(h)
				}
			})
		})
	})
}

func (w *Workbench) viewDockNotices() {
	kit.TrayNoticeList(w.dockNoticeSources()...)
}

func (w *Workbench) dockNoticeSources() []kit.NoticeSource {
	sources := []kit.NoticeSource{notices.Connection(w.connError, w.hub)}
	return append(sources, board.NoticeSources(w.board, w.hub)...)
}
