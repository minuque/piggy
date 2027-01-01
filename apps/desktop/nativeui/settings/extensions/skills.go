package extensions

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"path/filepath"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func skillResource(item gateway.SkillItem) resourceRow {
	return resourceRow{
		Name:        item.Name,
		Description: item.Description,
		FilePath:    item.FilePath,
		Enabled:     item.Enabled,
		Manual:      item.DisableModelInvocation,
	}
}

func skillResources(view gateway.SkillScopePayload) ([]resourceRow, []resourceRow) {
	own := make([]resourceRow, 0, len(view.Skills))
	for _, item := range view.Skills {
		own = append(own, skillResource(item))
	}
	inherited := make([]resourceRow, 0, len(view.Inherited))
	for _, item := range view.Inherited {
		inherited = append(inherited, skillResource(item))
	}
	return resourceRows(own, inherited, view.Diagnostics)
}

func findSkill(view gateway.SkillScopePayload, path string) (resourceRow, bool) {
	own, inherited := skillResources(view)
	return findResource(own, inherited, path)
}

var skillKind = resourceKind{prefix: "sk", icon: "zap", patch: "/api/v1/platform/skill-settings/enabled"}

func skillDrillOpen(st *State) bool {
	sui := st.SkillsUI
	if sui == nil {
		return false
	}
	st.DataRev.Get()
	sel := sui.SelectedPath.Get()
	if sel == "" {
		return false
	}
	_, ok := findSkill(st.Skills, sel)
	return ok
}

func viewSkills(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	sui := st.SkillsUI
	ui.Show(func() bool { return skillDrillOpen(st) }, func() {
		shared.DrillPage("skill-detail-page", 1, true, func() {
			ui.DynamicOn(sui.SelectedPath.Get, func(path string) {
				if path == "" || hub.Client == nil {
					return
				}
				detail := loadSkillFile(st, hub, path)
				asset := loadSkillAsset(st, hub, path)
				ui.Dynamic(func() {
					st.DataRev.Get()
					if row, ok := findSkill(st.Skills, path); ok {
						viewSkillDetail(ts, st, act, row, detail, asset)
					}
				})
			})
		})
	}, func() {
		shared.DrillPage("skill-list-page", -1, sui.listEnter, func() {
			viewSkillsList(ts, st, hub, act)
		})
	})
}

func viewSkillsList(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	ui.Dynamic(func() {
		st.DataRev.Get()
		kind := skillKind
		kind.empty = locales.SkillsEmpty()
		own, inherited := skillResources(st.Skills)
		viewResourceList(ts, st, hub, resourceList{
			kind:    kind,
			query:   st.SkillsUI.Query,
			own:     own,
			inherit: inherited,
			open:    st.SkillsUI.openDetail,
		}, locales.SkillsSearch(), func() {
			openDirButton(act, kit.SecondaryButton(""), "skill-open-dir", firstRoot(st.Skills.Roots), s.Palette.Text)
		})
	})
}

func firstRoot(roots []string) string {
	if len(roots) == 0 {
		return ""
	}
	return roots[0]
}

func viewSkillsTopActions(st *State, hub *session.Hub) {
	ui.Dynamic(func() {
		st.DataRev.Get()
		row, ok := findSkill(st.Skills, st.SkillsUI.SelectedPath.Get())
		if ok && row.Own && row.Status != resourceBroken {
			resourceSwitch(st, hub, skillKind, row, "skill-detail-en:"+row.FilePath)
		}
	})
}

func skillLocation(path string) string {
	if filepath.Base(path) == "SKILL.md" {
		return filepath.Dir(path)
	}
	return path
}

func viewSkillDetail(ts *theme.ThemeState, st *State, act Actions, item resourceRow, detail *ui.Async[gateway.SkillFilePayload], asset *ui.Async[skillAsset]) {
	sui := st.SkillsUI
	ui.Column().Key("skill-detail:"+item.FilePath).Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		shared.PanePadding(),
		s.Gap(theme.Space3),
	).Children(func() {
		viewDetailMeta(ts, "skill-open-loc", item.Description, skillLocation(item.FilePath), filepath.Dir(item.FilePath), act.OpenPath)
		viewDetailLoad("skill", kit.SkeletonCode, func() {
			ui.Dynamic(func() {
				doc := detail.Get()
				selected := sui.SelectedFile.Get()
				sui.MdSource.Get()
				var tabs func()
				if len(doc.Files) > 0 {
					tabs = func() { skillFileTabs(sui, item.FilePath, doc.Files, selected) }
				}
				if selected == "" {
					shared.ViewDocReader(ts, act, &sui.ed, "skill-main:"+item.FilePath, skillMainFileLabel(item.FilePath), doc.Raw, sui.MdSource, false, "", false, false, tabs)
					return
				}
				shown := asset.Get()
				loading := shown.file != selected
				if loading {
					shown = skillAsset{}
				}
				shared.ViewDocReader(ts, act, &sui.ed, "skill-asset:"+item.FilePath+":"+selected, selected, shown.content.Content, sui.MdSource, loading, shown.err, shown.content.Binary, shown.content.TooLarge, tabs)
			})
		})
	})
}

func skillFileTabs(sui *SkillsUIState, path string, files []string, selected string) {
	choices := append([]string{""}, files...)
	labels := make([]string, len(choices))
	labels[0] = skillMainFileLabel(path)
	for i, file := range files {
		labels[i+1] = filepath.Base(file)
	}
	index := ui.NewSignal(max(slices.Index(choices, selected), 0))
	tabs := ui.Segmented(index, labels...)
	tabs.Key("sk-files:" + path).Style(s.NoShrink(true)).OnChange(func() {
		sui.selectFile(choices[index.Peek()])
	})
	if at := index.Peek(); at > 0 {
		tabs.Choice(at).ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
	}
}
