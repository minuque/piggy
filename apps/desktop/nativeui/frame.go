package nativeui

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/onboarding"
	"github.com/minuque/piggy/apps/desktop/nativeui/sessiontree"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings"
	"github.com/minuque/piggy/apps/desktop/nativeui/sidebar"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const WindowVibrancy = mygo.VibrancyGlass

const (
	dockFade    = 40
	framePad    = 6
	panelBorder = 1
	toggleInset = 6
)

func (w *Workbench) View() {
	c := ui.Current()
	w.uiCtx = c
	ui.Effect(func() {
		w.themeState.Apply(c)
	})
	kit.ToastViewport(w.themeState)
	w.syncInitialUpdateToasts()
	w.startTelemetry(c)

	ui.Show(w.onboarding.Active, func() {
		onboarding.View(w.onboarding, w.onboardingActions())
	}, func() {
		ui.Current().SetMenuPresentation(ui.PopoverMenus)
		w.handleGlobalShortcuts()
		w.viewFrame()
		sidebar.ViewCommandPalette(w.themeState, w.sidebar, w.hub, w.sidebarActions())
		settings.View(w.themeState, w.settings, w.hub, w.settingsActions())
		sessiontree.View(w.themeState, w.sessionTree, w.hub)
		w.viewChangelog()
	})
	w.viewNotices()

	w.viewSplash()
	w.viewGatewayOutdated()
	w.viewCloseConfirm()
}

func (w *Workbench) viewFrame() {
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
	if w.terminal != nil && w.browser != nil {
		ui.Watch(w.terminal.Open.Get, func(open, _ bool) {
			if open {
				w.browser.Open.Set(false)
			}
		})
		ui.Watch(w.browser.Open.Get, func(open, _ bool) {
			if open {
				w.terminal.Open.Set(false)
			}
		})
	}

	slotAnim := ui.AnimateTo(func() float32 {
		if sb.Open.Get() {
			return sb.Width.Get() + framePad
		}
		return 0
	}, ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut})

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
			style.Position(style.Absolute),
			style.Left(func() style.Length { return style.Px(w.toggleLeft(bar.Get())) }),
			style.Top(framePad+panelBorder),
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
	return framePad + panelBorder + bar.Left + toggleInset
}
