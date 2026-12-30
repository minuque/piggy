package app

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	projectTabGeneral = iota
	projectTabRuntime
	projectTabInstructions
)

func viewProjects(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	empty := func() bool {
		st.DataRev.Get()
		st.PrefsRev.Get()
		return strings.TrimSpace(st.ScopeCwd.Get()) == "" && len(shared.ProjectsList(hub, act)) == 0
	}
	ui.Show(empty, func() {
		viewProjectsEmpty(act)
	}, func() {
		scope := func() string { return strings.TrimSpace(st.ScopeCwd.Get()) }
		animate := false
		ui.Show(func() bool { return scope() != "" }, func() {
			animate = true
			shared.DrillPage("project-detail-page", 1, true, func() {
				ui.DynamicOn(scope, func(cwd string) {
					if cwd != "" {
						viewProjectDetail(ts, st, hub, act, cwd)
					}
				})
			})
		}, func() {
			shared.DrillPage("project-list-page", -1, animate, func() { viewProjectList(st, hub, act) })
		})
	})
}

func viewProjectsEmpty(act Actions) {
	var addAct *kit.EmptyAction
	if act.PickDirectory != nil {
		addAct = &kit.EmptyAction{
			Label:   locales.SidebarAddProject(),
			Key:     "projects-empty-add",
			OnClick: act.PickDirectory,
		}
	}
	kit.EmptyState(kit.EmptyStateSpec{
		Key:         "projects-empty",
		Size:        kit.EmptyPage,
		Kind:        kit.EmptyFirstUse,
		Figure:      hairline.Lockers,
		Title:       locales.ProjectsEmpty(),
		Description: locales.EmptyProjectsDesc(),
		Primary:     addAct,
	})
}

func viewProjectList(st *State, hub *session.Hub, act Actions) {
	shared.ScrollPane("settings-scroll:projects", func() {
		kit.SearchField(st.ProjectQuery, locales.SidebarSearchProjects(), "projects-search").Style(s.Width(s.Fill), s.NoShrink(true))
		ui.Dynamic(func() {
			st.DataRev.Get()
			st.PrefsRev.Get()
			query := strings.ToLower(strings.TrimSpace(st.ProjectQuery.Get()))
			var rows []func()
			for _, p := range shared.ProjectsList(hub, act) {
				if strings.Contains(strings.ToLower(p.Name), query) || strings.Contains(strings.ToLower(p.Cwd), query) {
					rows = append(rows, func() { viewProjectListRow(st, hub, act, p) })
				}
			}
			list := ui.Column().Key("row-projects").Style(s.Width(s.Fill), s.Radius(theme.RadiusLG))
			shared.Revealable(list, "row-projects")
			list.Children(func() {
				shared.GroupWithEmpty(locales.ProjectsCount(len(rows)), nil, rows, func() {
					kit.EmptyState(kit.EmptyStateSpec{
						Size:  kit.EmptyRow,
						Kind:  kit.EmptyNoResults,
						Title: locales.EmptyProjectNoMatchQuery(strings.TrimSpace(st.ProjectQuery.Peek())),
					})
				})
			})
		})
	})
}

func viewProjectListRow(st *State, hub *session.Hub, act Actions, p session.ProjectItem) {
	isPinned := session.IsPinnedProject(st.PrefsSig.Peek(), p.Cwd)
	hovered := ui.NewSignal(false)
	row := ui.Row().Style(
		s.Width(s.Fill), s.Padding(0, theme.Space4, 0, 0), s.Gap(theme.Space2), s.Align(s.Center),
		s.Hover(s.Background(theme.HoverBg)),
	).OnHover(hovered.Set)
	row.Children(func() {
		pick := ui.ButtonBase().Key("proj-list:"+p.Cwd).Label(p.Name).Style(
			s.Grow(1), s.MinWidth(0), s.Padding(theme.Space3, 0, theme.Space3, theme.Space4),
			s.Gap(theme.Space3), s.Align(s.Center), s.Cursor(s.CursorPointer),
		).OnClick(func() {
			st.SelectScope(hub, p.Cwd)
		})
		pick.Children(func() {
			theme.ProjectIcon(shared.ProjectIconSpec(st.Host, p.Cwd), false, theme.IconMD).Style(theme.TextIcon(theme.TextLG))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
				kit.CutTip(ui.Text(p.Name).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightMedium), s.MaxLines(1)))
				kit.MiddleText(p.Cwd, kit.PathTail(p.Cwd), func() s.Attr { return theme.TextNow(theme.TextSM) }, s.TextColor(s.Palette.TextMuted))
			})
			ui.Text(locales.ProjectSessions(hub.ProjectSessionCount(p.Cwd))).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		})
		ui.Show(func() bool { return isPinned || hovered.Get() }, func() {
			shared.ProjectPinButton("proj-list-pin:"+p.Cwd, p.Name, isPinned, func() {
				shared.TogglePinnedProject(st.Host, hub, act, p.Cwd)
			})
		})
		if act.DeleteProject != nil {
			ui.Show(hovered.Get, func() {
				delBtn := kit.SquareButton(locales.ProjectDeleteFor(p.Name), theme.ControlMD).Key("proj-list-delete:" + p.Cwd).Style(s.Hover(s.Background(theme.DangerSolid))).OnClick(func() {
					st.RequestDeleteProject(p.Cwd)
				})
				delBtn.Children(func() {
					theme.DangerGlyphFor(delBtn, "trash", theme.IconLG)
				})
			})
		}
		theme.StaticIcon("chevron-right", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextSM))
	})
}

func viewProjectDetail(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, cwd string) {
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space5, theme.Space7, 0, theme.Space7), s.Gap(theme.Space3), s.NoShrink(true)).Children(func() {
			viewProjectHeader(st, hub, act, cwd)
			ui.Dynamic(func() {
				st.DataRev.Get()
				runtime := locales.SettingsTabCore()
				if n := projectOverrideCount(st.projectPi.Data); n > 0 && st.projectPi.scope == cwd {
					runtime += " " + strconv.Itoa(n)
				}
				ui.Tabs(st.ProjectTab, locales.ProjectTabGeneral(), runtime, locales.ProjectInstructions()).Key("proj-tabs").Label(locales.ProjectSettings())
			})
		})
		ui.DynamicOn(st.ProjectTab.Get, func(tab int) {
			if tab == projectTabInstructions {
				ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), shared.PanePadding(), s.Gap(theme.Space3)).Children(func() {
					ui.Dynamic(func() {
						st.DataRev.Get()
						viewProjectInstructions(ts, st, hub, cwd)
					})
				})
				return
			}
			shared.ScrollPane("settings-scroll:project-"+strconv.Itoa(tab), func() {
				ui.Dynamic(func() {
					st.DataRev.Get()
					st.PrefsRev.Get()
					if tab == projectTabRuntime {
						viewProjectRuntime(ts, st, hub, cwd)
						return
					}
					viewProjectGeneral(st, hub, act, cwd)
				})
			})
		})
	})
}

func viewProjectHeader(st *State, hub *session.Hub, act Actions, cwd string) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center)).Children(func() {
		ui.Dynamic(func() {
			st.PrefsRev.Get()
			ui.Box().Style(
				s.Width(theme.ControlXL+theme.Space3), s.Height(theme.ControlXL+theme.Space3), s.Radius(theme.RadiusMD),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Justify(s.Center), s.Align(s.Center), s.NoShrink(true),
			).Children(func() {
				theme.ProjectIcon(shared.ProjectIconSpec(st.Host, cwd), false, theme.IconLG)
			})
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
			kit.CutTip(ui.Text(session.ProjectName(cwd)).Style(theme.Text(theme.TextXL), s.FontWeight(theme.WeightSemibold), s.MaxLines(1)))
			full := cwd + " · " + locales.ProjectSessions(hub.ProjectSessionCount(cwd))
			kit.MiddleText(full, kit.PathTail(cwd), func() s.Attr { return theme.TextNow(theme.TextSM) }, s.TextColor(s.Palette.TextMuted))
		})
		if act.OpenPath != nil {
			shared.IconLabelButton("folder-open", locales.ProjectOpenDirectory()).Key("proj-open-cwd").OnClick(func() { act.OpenPath(cwd) })
		}
		if act.CopyText != nil {
			shared.IconLabelButton("copy", locales.CommonCopyPath()).Key("proj-copy-cwd").OnClick(func() {
				act.CopyText(cwd)
				st.Toast("settings-copy", "success", locales.PathCopied(), "")
			})
		}
	})
}

func viewProjectGeneral(st *State, hub *session.Hub, act Actions, cwd string) {
	shared.Group(locales.ProjectAppearance(), nil, []func(){
		func() { viewProjectIconRow(st, hub, act, cwd) },
		func() {
			shared.Row("row-proj-pin", locales.ProjectPin(), locales.ProjectPinDesc(), func() {
				switchControl("proj-pin-switch", locales.ProjectPin(), session.IsPinnedProject(st.PrefsSig.Peek(), cwd), func(bool) {
					shared.TogglePinnedProject(st.Host, hub, act, cwd)
				})
			})
		},
	}, "")
	if act.DeleteProject == nil {
		return
	}
	shared.Group(locales.ProjectDangerZone(), nil, []func(){
		func() {
			shared.Row("row-proj-delete", locales.ProjectDelete(), locales.ProjectDeleteDesc(hub.ProjectSessionCount(cwd)), func() {
				kit.DangerButton(locales.ProjectDelete()).Key("proj-detail-delete").OnClick(func() {
					st.RequestDeleteProject(cwd)
				})
			})
		},
	}, "")
}

func ViewProjectDeleteConfirm(st *State, hub *session.Hub, act Actions) {
	ui.DynamicOn(st.PendingDeleteProject.Get, func(cwd string) {
		count := 0
		if hub != nil && cwd != "" {
			count = hub.ProjectSessionCount(cwd)
		}
		body, action := locales.ProjectDeleteConfirmEmpty(cwd), locales.ProjectDelete()
		if count > 0 {
			body, action = locales.ProjectDeleteConfirmSessions(count, cwd), locales.ProjectDeleteConfirmAction(count)
		}
		kit.DangerConfirm(
			st.DeleteConfirmOpen,
			locales.ProjectDeleteConfirmTitle(session.ProjectName(cwd)),
			body,
			locales.CommonCancel(), nil,
			action,
			func() {
				if cwd != "" && act.DeleteProject != nil {
					act.DeleteProject(cwd)
				}
			},
		)
	})
}

func projectEntries() []shared.SettingEntry {
	return []shared.SettingEntry{{RowKey: "row-projects", Title: locales.SettingsTabProjects, Keywords: []string{"project", "workspace", "项目", "目录"}}}
}
