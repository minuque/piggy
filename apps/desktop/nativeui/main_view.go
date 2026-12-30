package nativeui

import (
	"strconv"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/board"
	"github.com/minuque/piggy/apps/desktop/nativeui/browserpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/composer"
	"github.com/minuque/piggy/apps/desktop/nativeui/contextview"
	"github.com/minuque/piggy/apps/desktop/nativeui/dailynotes"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/header"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/notices"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/terminalpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/nativeui/transcript"
	"github.com/minuque/piggy/apps/desktop/nativeui/workspace"
)

func (w *Workbench) viewMainWithWorkspace(slotAnim *ui.Animated) {
	slotW := slotAnim.Get
	actions := w.workspaceActions()
	daily := dailynotes.Frame{
		LeftPad: func(b ui.TitleBar) float32 {
			return max(float32(8), w.headerInset(b, slotW()))
		},
		Window:     w.window,
		ViewSwitch: w.viewSwitch,
		Enter:      w.viewEnter,
	}
	ui.Column().Style(
		style.Grow(1),
		style.Height(style.Fill),
		style.MinWidth(0),
		style.MinHeight(0),
		style.Gap(framePad),
	).Children(func() {
		card := ui.Column().Key("main-card").Style(
			style.Grow(1),
			style.Width(style.Fill),
			style.MinWidth(0),
			style.MinHeight(0),
			style.Overflow(style.Clip),
		)
		theme.GlassPane(card, theme.RadiusXL, theme.GlassMaterial(w.themeState))
		card.Children(func() {
			ui.Show(w.daily.Open, func() {
				dailynotes.Header(w.themeState, w.daily, daily)
			}, func() {
				w.viewHeader(slotW)
			})
			ui.Show(w.attentionShown, func() {
				board.ViewAttention(w.themeState, w.board.Attention, w.hub, func(id string) {
					w.hub.SelectSession(id)
					w.showChat()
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
					w.viewDockedBody(actions, slotAnim)
				})
			})
			ui.Show(w.connectionNoticeCovered, w.viewCoveredConnectionNotice)
		})
		if w.browser != nil {
			browserpanel.ViewStaged(w.browser)
		}
	})
}

func (w *Workbench) connectionNoticeCovered() bool {
	return w.connError.Get() != "" && (w.daily.Open.Get() || w.dockFull())
}

func (w *Workbench) viewCoveredConnectionNotice() {
	ui.Box().Style(
		style.Width(style.Fill),
		style.NoShrink(true),
		style.BorderColor(theme.BorderSubtle),
		style.BorderWidth(1, 0, 0, 0),
	).Children(func() {
		kit.TrayNoticeList(notices.Connection(w.connError, w.hub))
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

func (w *Workbench) workspaceActions() workspace.Actions {
	return workspace.Actions{
		CiteFile: func(relPath string, dir bool) {
			w.citeInto(kit.CiteDest{}, func(c *composer.State, hub *session.Hub) { c.AppendReference(hub, relPath, dir) })
		},
		CiteCommit: func(commit gateway.GitCommit) {
			w.citeInto(kit.CiteDest{}, func(c *composer.State, hub *session.Hub) {
				c.AppendCommitReference(hub, commit.Hash, commit.Subject)
			})
		},
		Drags:    w.cites,
		CiteCode: w.citeCode,
		Side:     w.sideCite(),
		CopyText: func(text string) {
			mygo.Clipboard.WriteText(text)
		},
		OpenExternal:  w.openExternal,
		OpenPath:      w.openPath,
		RevealPath:    w.revealPath,
		PickDirectory: w.pickAndAddWorkspace,
		Enter:         w.viewEnter,
	}
}

func (w *Workbench) previewDialogActions() workspace.PreviewActions {
	return workspace.PreviewActions{
		OpenInFilePanel: func(relPath string, line, endLine int, sourceMode bool) {
			w.closeOtherPanels(dockFiles)
			w.workspace.OpenFileWithMode(w.hub, relPath, line, endLine, sourceMode)
		},
		OpenInGitPanel: func(relPath string) {
			w.closeOtherPanels(dockGit)
			w.workspace.FocusAndExpandGitFile(w.hub, relPath)
		},
		OpenDirInPanel: w.openDir,
		OpenInBrowser: func(rawURL string) {
			if w.browser != nil {
				w.closeOtherPanels(dockBrowser)
				w.browser.OpenURL(w.activeSessionID.Peek(), rawURL)
			}
		},
		CanAttach: func(target *session.Hub) bool {
			if target == nil || target.ActiveSessionID == "" {
				return false
			}
			if w.side != nil && target == w.side.hub {
				return true
			}
			a := w.composer.AnswerSig.Get()
			return a.Key == "" || a.AllowAttachments
		},
		CiteFile: func(relPath string, dir bool) {
			w.citeInto(kit.CiteDest{}, func(c *composer.State, hub *session.Hub) { c.AppendReference(hub, relPath, dir) })
		},
		CiteCode: w.citeCode,
		Side:     w.sideCite(),
		CopyText: func(text string) {
			mygo.Clipboard.WriteText(text)
		},
		OpenExternal: w.openExternal,
		OpenPath:     w.openPath,
		RevealPath:   w.revealPath,
		Notify:       w.notifyToast,
	}
}

func (w *Workbench) openDir(p string) {
	if w.workspace != nil && w.workspace.OpenDir(w.hub, p) {
		w.closeOtherPanels(dockFiles)
		return
	}
	if w.openPath != nil {
		w.openPath(p)
		return
	}
	if w.revealPath != nil {
		w.revealPath(p)
	}
}

func (w *Workbench) notifyToast(kind, title string) {
	if w.uiCtx != nil {
		w.uiCtx.AddToast(ui.Toast{Title: title, Type: kind})
		return
	}
	if w.hub != nil {
		w.hub.Notify(kind, title)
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
		button := func(v dockView, sw header.Switch) {
			sw.Active = func() bool { return w.currentDock() == v }
			sw.OnClick = func() { w.toggleDock(v) }
			w.switchButton(sw)
		}
		ui.Show(func() bool {
			w.sidebar.SessionsRev.Get()
			return w.hub.CanSideChat(w.activeSessionID.Get())
		}, func() {
			button(dockSideChat, header.Switch{Key: "view-sidechat", Binding: "piggy.sidechat.toggle", Icon: "messages-square", Label: locales.SideChat, Badge: w.viewSideChatDot})
		})
		if w.workspace != nil {
			ui.Show(func() bool { return w.header.CwdPath.Get() != "" }, func() {
				button(dockFiles, header.Switch{Key: "view-files", Binding: "piggy.view.files", Icon: "folder", Label: locales.WorkspaceFiles})
				ui.Show(w.workspace.GitAvailable, func() {
					button(dockGit, header.Switch{
						Key: "view-git", Binding: "piggy.view.git", Icon: "git-compare", Label: locales.WorkspaceGit,
						Extra: func() { ui.Show(roomy, w.viewGitTotals) },
					})
				})
			})
		}
		if w.terminal != nil {
			button(dockTerminal, header.Switch{Key: "view-terminal", Binding: "piggy.terminal.toggle", Icon: "terminal", Label: locales.TerminalToggle, Badge: w.viewTerminalDot})
		}
		if w.browser != nil {
			button(dockBrowser, header.Switch{Key: "view-browser", Binding: "piggy.browser.toggle", Icon: "globe", Label: locales.BrowserToggle, Badge: w.viewBrowserDot})
		}
		button(dockBoard, header.Switch{Key: "view-board", Binding: "piggy.board.toggle", Icon: "palette", Label: locales.BoardTitle, Badge: w.viewBoardDot})
	})
}

func (w *Workbench) switchButton(sw header.Switch) {
	header.SwitchButton(w.themeState, w.hub, sw)
}

func (w *Workbench) viewGitTotals() {
	totals := ui.NewMemo(func() gateway.GitDiffTotals { return w.workspace.GitDiff.Get().Totals() })
	count := func(sign string, value func(gateway.GitDiffTotals) int, col style.Color) {
		shown := kit.CountTween(func() int { return value(totals.Get()) })
		ui.Show(func() bool { return value(totals.Get()) > 0 }, func() {
			ui.Text(func() string { return sign + strconv.Itoa(shown()) }).Style(
				style.Font(w.themeState.MonoFont),
				theme.Text(theme.TextXS),
				style.TextColor(col),
				style.FontFeatures("tnum"),
				style.NoWrap(true),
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
	return kit.ViewSwitchMotion()
}

func (w *Workbench) viewTerminal() {
	ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(func() {
		terminalpanel.View(
			w.themeState,
			w.terminal,
			func() string { return w.activeSessionID.Peek() },
			w.panelCwd,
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
		filesOver := w.takeDroppedFiles(w.chatArea, w.composer, w.hub)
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
				if c := ui.Current(); c == nil || !w.composer.Input.Focused() && (c.FocusTakesText() || c.FocusInOverlay() || c.PopoverMenuOpen()) {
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
				if isHome.Peek() && w.currentDock() == dockNone && !w.composer.DisabledSig.Peek() && w.composer.Input.Valid() && !w.composer.Input.Focused() {
					focusHomeComposer()
				}
			})

			homeRestOffset := func() float32 {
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
			homeProgress := ui.AnimateTo(func() float32 {
				if isHome.Get() {
					return 1
				}
				return 0
			}, ui.Animation{Duration: theme.MotionSlow, Ease: kit.ChatEase})
			homeOffset := func() float32 { return homeProgress.Get() * homeRestOffset() }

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
				style.Bottom(func() style.Length { return style.Px(homeOffset()) }),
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
						RenderContextRing: func() { contextview.Ring(w.themeState, w.contextView, w.hub) },
						PreviewImages: func(items []composer.PreviewImage, index int, origin ui.Rect) {
							w.previewComposerImages(w.hub, items, index, origin)
						},
						OpenProviders: func() { w.settings.OpenPage(w.hub) },
						QuotaWarning:  w.usage.LowQuotaWarning,
						OpenGit: func() {
							w.openDock(dockGit)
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
			w.viewDropTarget(w.composer, w.hub, kit.CiteDest{}, filesOver)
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
