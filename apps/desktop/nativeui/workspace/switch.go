package workspace

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type SwitchTab struct {
	Key     string
	Icon    string
	Label   func() string
	Active  func() bool
	OnClick func()
	Extra   func()
}

func ViewSwitch(ts *theme.ThemeState, st *State, hub *session.Hub, extraTabs []SwitchTab) {
	ui.Row().Key("view-switch").Style(
		style.Padding(2),
		style.Gap(2),
		style.Radius(9),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Align(style.Center),
		style.NoShrink(true),
	).Children(func() {
		if st != nil {
			ui.Show(func() bool { return st.Cwd.Get() != "" }, func() {
				viewSwitchButton("view-chat", "message-square", locales.WorkspaceChat, func() bool { return !st.Open.Get() }, st.Close, nil)
				viewSwitchButton("view-files", "folder", locales.WorkspaceFiles, func() bool {
					return st.Open.Get() && st.ActiveTab.Get() == TabFiles
				}, func() { st.ShowTab(hub, TabFiles) }, nil)
				viewSwitchButton("view-git", "git-compare", locales.WorkspaceGit, func() bool {
					return st.Open.Get() && st.ActiveTab.Get() == TabGit
				}, func() { st.ShowTab(hub, TabGit) }, func() { viewGitTotals(ts, st) })
			})
		}
		for _, tab := range extraTabs {
			viewSwitchButton(tab.Key, tab.Icon, tab.Label, tab.Active, tab.OnClick, tab.Extra)
		}
	})
}

func viewSwitchButton(key, icon string, labelFn func() string, activeFn func() bool, onClick func(), extra func()) {
	btn := ui.ButtonBase().Key(key).Label(labelFn).Tooltip(labelFn).Style(
		style.MinWidth(30),
		style.Height(26),
		style.Padding(0, 7),
		style.Radius(7),
		style.Gap(5),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Cursor(style.CursorPointer),
		style.NoShrink(true),
		style.Background(func() style.Color {
			if activeFn() {
				return theme.SelectedBg
			}
			return style.Transparent
		}),
		style.Hover(style.Background(theme.HoverBg)),
	).OnClick(onClick)
	btn.Children(func() {
		theme.GlyphForFunc(btn, func() string { return icon }, 16, func() style.Color {
			if activeFn() {
				return style.Palette.Accent
			}
			return style.Palette.TextMuted
		})
		if extra != nil {
			extra()
		}
	})
}

func viewGitTotals(ts *theme.ThemeState, st *State) {
	ui.Dynamic(func() {
		diff := st.GitDiff.Get()
		if diff == nil || len(diff.Files) == 0 {
			return
		}
		added, deleted := 0, 0
		for _, f := range diff.Files {
			if f.Added != nil {
				added += *f.Added
			}
			if f.Deleted != nil {
				deleted += *f.Deleted
			}
		}
		count := func(text string, col style.Color) {
			ui.Text(text).Style(
				style.Font(ts.MonoFont),
				style.FontSize(11.5),
				style.TextColor(col),
			)
		}
		if added == 0 && deleted == 0 {
			count(strconv.Itoa(len(diff.Files)), style.Palette.TextMuted)
			return
		}
		if added > 0 {
			count("+"+strconv.Itoa(added), style.Palette.Success)
		}
		if deleted > 0 {
			count("-"+strconv.Itoa(deleted), theme.DangerSolid)
		}
	})
}
