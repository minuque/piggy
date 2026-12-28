package nativeui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/browserpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/terminalpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/nativeui/workspace"
)

func (w *Workbench) viewDockHeader(actions workspace.Actions) {
	ui.Row().Key("right-dock-header").Style(
		style.Width(style.Fill),
		style.Height(theme.ControlLG),
		style.NoShrink(true),
		style.Padding(0, theme.Space2),
		style.Gap(theme.Space2),
		style.Align(style.Center),
		style.Background(func() style.Color {
			if w.shownDock() == dockBrowser {
				return theme.SubtleBg()
			}
			return style.Transparent
		}),
		style.BorderColor(style.Palette.Border),
		style.BorderWidth(0, 0, 1, 0),
	).Children(func() {
		title := func(label func() string) {
			ui.Text(label).Style(
				style.FontSize(w.themeState.UISize),
				style.FontWeight(theme.WeightSemibold),
				style.NoShrink(true),
			)
		}
		ui.DynamicOn(w.shownDock, func(v dockView) {
			switch v {
			case dockFiles, dockGit:
				workspace.Header(w.themeState, w.workspace, w.hub)
			case dockTerminal:
				terminalpanel.HeaderTabs(w.themeState, w.terminal, func() string { return w.activeSessionID.Peek() }, w.panelCwd)
				dockHeaderDivider()
			case dockBrowser:
				browserpanel.HeaderTabs(w.themeState, w.browser, func() string { return w.activeSessionID.Peek() })
				dockHeaderDivider()
			case dockBoard:
				title(locales.BoardTitle)
			case dockSideChat:
				ui.Text(w.side.title.Get).Style(
					style.FontSize(w.themeState.UISize),
					style.FontWeight(theme.WeightSemibold),
					style.SingleLine(true),
					style.MinWidth(0),
					style.Shrink(1),
				)
			}
		})
		ui.Show(func() bool { return w.shownDock() != dockBrowser && w.shownDock() != dockTerminal }, func() {
			ui.Box().Style(style.Grow(1), style.MinWidth(0))
		})
		ui.Show(func() bool { return w.shownDock() == dockSideChat }, func() {
			w.viewSideChatActions()
			dockHeaderDivider()
		})
		ui.Show(func() bool { return w.shownDock() == dockFiles && w.workspace != nil && w.workspace.Cwd.Get() != "" }, func() {
			workspace.FileHeaderActions(w.workspace, w.hub, actions)
			dockHeaderDivider()
		})
		ui.Show(func() bool { return w.shownDock() == dockGit && w.workspace != nil && w.workspace.Cwd.Get() != "" }, func() {
			workspace.GitHeaderActions(w.workspace, w.hub)
			dockHeaderDivider()
		})
		ui.Show(func() bool { return w.shownDock() == dockBoard && w.boardPanel.HasActions() }, func() {
			boardpanel.HeaderActions(w.boardPanel)
			dockHeaderDivider()
		})
		ui.Show(func() bool { return !w.dockNarrow() }, func() {
			ui.Show(w.dock.full, func() {
				dockButton("minimize-2", locales.DockRestore, func() { w.dock.full.Set(false) }).Key("dock-restore")
			}, func() {
				dockButton("maximize-2", locales.DockExpand, func() { w.dock.full.Set(true) }).Key("dock-expand")
			})
		})
		theme.SmallCloseButton(locales.DockClose()).Key("dock-close").OnClick(w.closeDock)
	})
}

func dockHeaderDivider() {
	ui.Box().Style(
		style.Width(1),
		style.Height(theme.IconMD),
		style.NoShrink(true),
		style.Background(style.Palette.Border),
	)
}

func dockButton(icon string, label func() string, onClick func()) ui.Element {
	btn := kit.SquareButton(label, theme.ControlSM).OnClick(onClick)
	btn.Children(func() {
		theme.StaticIconFor(btn, icon, theme.IconMD, style.Palette.TextMuted, style.Palette.Text)
	})
	return btn
}
