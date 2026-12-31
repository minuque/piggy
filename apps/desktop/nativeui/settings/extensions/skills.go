package extensions

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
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
			ui.Dynamic(func() {
				st.DataRev.Get()
				if row, ok := findSkill(st.Skills, sui.SelectedPath.Get()); ok {
					viewSkillDetail(ts, st, hub, act, row)
				}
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
			open:    func(path string) { openSkillDetail(st, hub, path) },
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

func viewSkillDetail(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item resourceRow) {
	sui := st.SkillsUI
	ui.Column().Key("skill-detail:"+item.FilePath).Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		shared.PanePadding(),
		s.Gap(theme.Space3),
	).Children(func() {
		viewDetailMeta(ts, "skill-open-loc", item.Description, skillLocation(item.FilePath), filepath.Dir(item.FilePath), act.OpenPath)
		ui.Dynamic(func() {
			sui.DetailRev.Get()
			if sui.DetailLoading.Get() {
				kit.Skeleton(kit.SkeletonCode)
				return
			}
			if errText := sui.DetailError.Get(); errText != "" {
				kit.EmptyState(kit.EmptyStateSpec{
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFailed,
					Figure:      hairline.Query,
					Title:       locales.EmptyDetailFailedTitle(),
					Description: kit.FriendlyErrorDesc(errText, locales.EmptyDetailFailedDesc()),
					Detail:      errText,
					DetailLabel: locales.EmptyDetails(),
					Primary: &kit.EmptyAction{
						Label:   locales.CommonRetry(),
						Retry:   true,
						Busy:    sui.DetailLoading.Get,
						OnClick: func() { openSkillDetail(st, hub, item.FilePath) },
					},
				})
				return
			}
			detail := sui.Detail
			if detail == nil {
				return
			}
			selected := sui.SelectedFile.Get()
			sui.MdSource.Get()
			var tabs func()
			if len(detail.Files) > 0 {
				tabs = func() { skillFileTabs(st, hub, item.FilePath, detail.Files, selected) }
			}
			if selected == "" {
				shared.ViewDocReader(ts, act, &sui.ed, "skill-main:"+item.FilePath, skillMainFileLabel(item.FilePath), detail.Raw, sui.MdSource, false, "", false, false, tabs)
				return
			}
			loading := sui.FileLoading.Get()
			errText := sui.FileError.Get()
			sui.FileRev.Get()
			content := ""
			binary, tooLarge := false, false
			if fc := sui.FileContent; fc != nil {
				content = fc.Content
				binary = fc.Binary
				tooLarge = fc.TooLarge
			}
			shared.ViewDocReader(ts, act, &sui.ed, "skill-asset:"+item.FilePath+":"+selected, selected, content, sui.MdSource, loading, errText, binary, tooLarge, tabs)
		})
	})
}

func skillFileTabs(st *State, hub *session.Hub, path string, files []string, selected string) {
	choices := append([]string{""}, files...)
	labels := make([]string, len(choices))
	labels[0] = skillMainFileLabel(path)
	for i, file := range files {
		labels[i+1] = filepath.Base(file)
	}
	index := ui.NewSignal(max(slices.Index(choices, selected), 0))
	tabs := kit.Segmented(index, labels...)
	tabs.Key("sk-files:" + path).Style(s.NoShrink(true)).OnChange(func() {
		selectSkillFile(st, hub, path, choices[index.Peek()])
	})
	if at := index.Peek(); at > 0 {
		tabs.Choice(at).ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
	}
}
