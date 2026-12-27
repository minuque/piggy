package nativeui

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/changelog"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/onboarding"
	"github.com/minuque/piggy/apps/desktop/nativeui/sessiontree"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings"
	"github.com/minuque/piggy/apps/desktop/nativeui/sidebar"
	"github.com/minuque/piggy/apps/desktop/nativeui/splash"
	"github.com/minuque/piggy/apps/desktop/nativeui/telemetry"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/nativeui/usage"
)

const WindowVibrancy = mygo.VibrancyGlass

const (
	dockFade    = 40
	framePad    = theme.Space2
	toggleInset = theme.Space1
)

func (w *Workbench) View() {
	c := ui.Current()
	w.uiCtx = c
	if w.win == nil {
		w.uiTasks.attach(c.Post)
	}
	ui.Effect(func() {
		w.themeState.Apply(c)
	})
	slotAnim := ui.AnimateTo(func() float32 {
		if w.sidebar.Open.Get() {
			return w.sidebar.Width.Get() + framePad
		}
		return 0
	}, ui.Animation{Duration: theme.MotionBase, Ease: ui.EaseOut})
	mainLead := func() float32 {
		if w.onboarding.Active.Get() {
			return 0
		}
		return slotAnim.Get()
	}
	kit.ToastViewport(w.themeState, w.notices.ToastPosition(), w.toastInset, mainLead)
	w.syncInitialUpdateToasts()
	telemetry.Start(c, w.showMetrics, w.metricsText, w.processUsage)

	ui.Show(w.onboarding.Active, func() {
		onboarding.View(w.onboarding, w.onboardingActions())
	}, func() {
		ui.Current().SetMenuPresentation(ui.PopoverMenus)
		w.handleGlobalShortcuts()
		w.viewFrame(slotAnim)
		sidebar.ViewCommandPalette(w.themeState, w.sidebar, w.hub, w.sidebarActions())
		settings.View(w.themeState, w.settings, w.hub, w.settingsActions())
		usage.View(w.themeState, w.usage, w.hub, func(id string) {
			w.hub.SelectSession(id)
			w.activatePanelView(panelChat)
		})
		sessiontree.View(w.themeState, w.sessionTree, w.hub)
		changelog.View(w.themeState, w.changelog, func() string { return w.updateInfo.Peek().Version })
	})
	w.notices.View(w.themeState, w.toastInset, mainLead)

	splash.View(w.splash, w.hub, *w.window, w.runUI)
	w.viewGatewayOutdated()
	w.viewCloseConfirm()
	w.stopConfirm.view(w.hub)
}

func (w *Workbench) viewFrame(slotAnim *ui.Animated) {
	c := ui.Current()
	sb := w.sidebar
	bar := c.TitleBar()
	theme.ClearRootForMaterial()
	ui.Watch(w.sessionChildrenKey, func(_, _ string) {
		sb.Rebuild(w.hub)
	})
	ui.Watch(w.currentSessionChild, func(_, _ string) {
		sb.SyncSelection(w.hub)
	})
	if w.terminal != nil {
		ui.Watch(w.terminal.Rev.Get, func(_, _ uint64) { w.syncBackgroundWork() })
	}
	if w.terminal != nil && w.browser != nil {
		ui.Watch(w.terminal.Open.Get, func(open, _ bool) {
			if open {
				w.browser.Open.Set(false)
				w.boardPanel.Close()
			}
		})
		ui.Watch(w.browser.Open.Get, func(open, _ bool) {
			if open {
				w.terminal.Open.Set(false)
				w.boardPanel.Close()
			}
		})
	}

	ui.Watch(w.daily.Open.Get, func(open, _ bool) {
		if open {
			w.closeBrowserPanel()
			w.closeTerminalPanel()
			w.boardPanel.Close()
			w.workspace.Close()
		}
		sb.SyncSelection(w.hub)
	})
	ui.Watch(w.workspace.Open.Get, func(open, _ bool) {
		if open {
			w.boardPanel.Close()
		}
	})
	ui.Watch(w.boardPanel.Open.Get, func(open, _ bool) {
		if open {
			w.daily.Close()
			w.closeBrowserPanel()
			w.closeTerminalPanel()
		}
	})
	ui.Effect(func() {
		theme.SchemeKey()
		if w.terminal != nil {
			w.terminal.SyncTheme()
		}
	})
	ui.Effect(func() {
		dark := c.Theme().Dark
		w.boardPanel.SetAppearance(dark, theme.DiagramBackground(theme.ActiveScheme(dark)))
	})
	ui.Watch(func() bool {
		return w.workspace.Open.Get() || w.terminalOpen() || w.browser != nil && w.browser.Open.Get()
	}, func(open, _ bool) {
		if open {
			w.daily.Close()
		}
	})

	slotW := slotAnim.Get

	frame := ui.Box().Key("app-frame").Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(theme.GroundColor(theme.GlassShowing(w.themeState))),
	)

	frame.Children(func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Align(style.Stretch),
			style.Padding(framePad),
		).Children(func() {
			ui.Show(func() bool { return slotW() > 0.5 }, func() {
				ui.Box().Key("sidebar-slot").Style(
					style.Width(func() style.Length { return style.Px(slotW()) }),
					style.NoShrink(true),
					style.Height(style.Fill),
					style.Overflow(style.Clip),
				).Children(func() {
					ui.Box().Style(
						style.Width(func() style.Length { return style.Px(sb.Width.Get()) }),
						style.Height(style.Fill),
					).Children(func() {
						sidebar.View(w.themeState, sb, w.hub, w.sidebarActions())
					})
				})
			})
			w.viewMainWithWorkspace(slotW)
		})

		ui.Show(sb.Open, func() {
			var dragging bool
			var lastX float32
			ui.Box().Key("sidebar-resize").Label(locales.SidebarResize()).Style(
				style.Position(style.Absolute),
				style.Left(func() style.Length { return style.Px(framePad + sb.Width.Get()) }),
				style.Top(0),
				style.Bottom(0),
				style.Width(framePad),
				style.ZIndex(25),
				style.Cursor(style.CursorResizeEW),
			).OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Clicks == 2 {
						sb.ResetWidth()
						return
					}
					dragging = true
					lastX = ev.Window.X
				case ui.PointerMove:
					if dragging {
						dx := ev.Window.X - lastX
						lastX = ev.Window.X
						sb.ResizeBy(dx)
						target := float32(0)
						if sb.Open.Peek() {
							target = sb.Width.Peek() + framePad
						}
						slotAnim.Jump(target)
					}
				case ui.PointerRelease, ui.PointerCancel:
					if dragging {
						dragging = false
						if sb.Resizing() {
							sb.EndResize()
						}
					}
				}
			})
		})

		toggle := ui.Toolbar(func() {
			label := func() string {
				if sb.Open.Get() {
					return locales.SidebarCollapse()
				}
				return locales.SidebarExpand()
			}
			btn := theme.IconButtonLabel("sidebar", label).Key("toggle-sidebar").OnClick(func() {
				sb.Open.Set(!sb.Open.Peek())
			})
			theme.ShortcutTooltip(w.themeState, btn, label, kit.KeybindingHint(w.hub.KeyFor, "piggy.sidebar.toggle"))
		}).Key("sidebar-toggle").Label(locales.SidebarLabel()).Style(
			style.Padding(0),
			style.Position(style.Absolute),
			style.Left(func() style.Length { return style.Px(w.toggleLeft(bar.Get())) }),
			style.Top(framePad+theme.PaneBorder),
			style.Height(func() style.Length { return style.Px(max(bar.Get().Height, float32(42))) }),
			style.ZIndex(30),
		)
		toggleSize := toggle.Size()
		ui.Watch(func() float32 { return toggleSize.Get().Width }, func(val, _ float32) {
			sb.ToggleWidth.Set(val)
		})
	})
}

func (w *Workbench) toggleLeft(bar ui.TitleBar) float32 {
	return framePad + theme.PaneBorder + bar.Left + toggleInset
}

func (w *Workbench) viewCloseConfirm() {
	kit.DangerChoice(
		w.closeConfirmOpen,
		locales.QuitTitle(),
		locales.QuitRunningMessage(),
		locales.CommonCancel(), nil,
		kit.ConfirmAction{Variant: kit.ButtonDanger, Label: locales.QuitInterrupt(), Run: w.interruptClose},
		kit.ConfirmAction{Variant: kit.ButtonPrimary, Label: locales.QuitBackground(), Run: w.forceClose},
	)
}

func (w *Workbench) viewGatewayOutdated() {
	ui.Watch(w.outdatedOpen.Get, func(open, _ bool) {
		if !open && w.gatewayOutdated {
			w.outdatedOpen.Set(true)
		}
	})
	kit.DangerChoice(
		w.outdatedOpen,
		locales.GatewayOutdatedTitle(),
		locales.GatewayOutdatedMessage(),
		locales.GatewayOutdatedQuit(), w.forceClose,
		kit.ConfirmAction{Variant: kit.ButtonDanger, Label: locales.GatewayOutdatedInterrupt(), Run: func() { go w.stopGateway() }},
	)
}

func (w *Workbench) SetGatewayOutdated(waiting bool) {
	w.runUI(func() {
		w.gatewayOutdated = waiting
		w.outdatedOpen.Set(waiting)
	})
}
