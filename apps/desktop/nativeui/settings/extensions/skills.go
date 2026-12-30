package extensions

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"path/filepath"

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
			openDirButton(act, "skill-open-dir", firstRoot(st.Skills.Roots))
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
			if len(detail.Files) > 0 {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center), s.Wrap(true)).Children(func() {
					skillFileChip(ts, st, hub, item, skillMainFileLabel(item.FilePath), "", selected == "")
					for _, raw := range detail.Files {
						file := raw
						skillFileChip(ts, st, hub, item, filepath.Base(file), file, selected == file)
					}
				})
			}
			if selected == "" {
				shared.ViewDocReader(ts, act, &sui.ed, "skill-main:"+item.FilePath, skillMainFileLabel(item.FilePath), detail.Raw, sui.MdSource, false, "", false, false)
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
			shared.ViewDocReader(ts, act, &sui.ed, "skill-asset:"+item.FilePath+":"+selected, selected, content, sui.MdSource, loading, errText, binary, tooLarge)
		})
	})
}

func skillFileChip(ts *theme.ThemeState, st *State, hub *session.Hub, item resourceRow, label, file string, selected bool) {
	bg := theme.SurfaceCard
	border := s.Palette.Border
	if selected {
		bg = theme.SelectedBg
		border = theme.Line(theme.AccentInk)
	}
	btn := ui.ButtonBase().Key("sk-file:"+item.FilePath+":"+file).Label(label).Style(
		s.Padding(theme.Space1, theme.Space2),
		s.Radius(theme.RadiusSM),
		s.BorderWidth(1),
		s.BorderColor(border),
		s.Background(bg),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
	).OnClick(func() {
		selectSkillFile(st, hub, item.FilePath, file)
	})
	btn.Children(func() {
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			theme.FileIcon(label, false, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
			ui.Text(label).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.Text))
		})
	})
}
