package extensions

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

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
	_, _, ok := findSkillItem(st.Skills, sel)
	return ok
}

func viewSkills(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	sui := st.SkillsUI
	ui.Show(func() bool { return skillDrillOpen(st) }, func() {
		shared.DrillPage("skill-detail-page", 1, true, func() {
			ui.Dynamic(func() {
				st.DataRev.Get()
				sel := sui.SelectedPath.Get()
				if item, _, ok := findSkillItem(st.Skills, sel); ok {
					viewSkillDetail(ts, st, hub, act, item)
				}
			})
		})
	}, func() {
		shared.DrillPage("skill-list-page", -1, sui.listEnter, func() {
			viewSkillsList(ts, st, hub)
		})
	})
}

func viewSkillsTopActions(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	sui := st.SkillsUI
	ui.Dynamic(func() {
		st.DataRev.Get()
		sel := sui.SelectedPath.Get()
		if sel == "" {
			return
		}
		item, own, ok := findSkillItem(st.Skills, sel)
		if !ok {
			return
		}
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			if act.OpenPath != nil {
				target := filepath.Dir(item.FilePath)
				kit.SecondaryButton(locales.ExtOpenLocation()).Key("skill-open-loc:" + item.FilePath).OnClick(func() {
					act.OpenPath(target)
				})
			}
			if own {
				en := ui.NewSignal(item.Enabled)
				ui.Switch(en, "").
					Key("skill-detail-en:" + item.FilePath).
					Label(item.Name).
					OnChange(func() {
						patchScoped(st, hub, "/api/v1/platform/skill-settings/enabled", map[string]any{
							"scope":    st.Scope(hub),
							"filePath": item.FilePath,
							"enabled":  en.Peek(),
						})
					})
			}
		})
	})
}

func viewSkillsList(ts *theme.ThemeState, st *State, hub *session.Hub) {
	ui.ScrollView().Key("skills-list-scroll").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space4, theme.Space7, theme.Space7, theme.Space7), s.Gap(theme.Space4)).Children(func() {
			scope := st.Scope(hub)
			shared.Group(locales.SkillCommands(), nil, []func(){
				func() {
					shared.Row("row-skill-cmds", locales.SkillSlashCommands(), locales.SkillSlashCommandsDesc(), func() {
						en := ui.NewSignal(st.Skills.EnableSkillCommands)
						ui.Switch(en, "").Key("skill-cmds").Label(locales.SkillSlashCommands()).OnChange(func() {
							patchScoped(st, hub, "/api/v1/platform/skill-settings/config", map[string]any{
								"scope":               scope,
								"enableSkillCommands": en.Peek(),
							})
						})
					})
				},
			}, "")

			viewDiagnosticsGroup(st.Skills.Diagnostics)

			skills := make([]func(), 0, len(st.Skills.Skills))
			for _, skill := range st.Skills.Skills {
				item := skill
				skills = append(skills, func() {
					viewSkillRow(ts, st, hub, item, true)
				})
			}
			shared.GroupWithEmpty(locales.SkillsCount(len(st.Skills.Skills)), nil, skills, func() {
				var act *kit.EmptyAction
				if len(st.Skills.Inherited) > 0 {
					act = &kit.EmptyAction{
						Label:   locales.ExtManageGlobal(),
						Key:     "sk-empty-global",
						OnClick: func() { st.SelectScope(hub, "") },
					}
				}
				kit.EmptyState(kit.EmptyStateSpec{
					Size:    kit.EmptyRow,
					Kind:    kit.EmptyFirstUse,
					Title:   locales.SkillsEmpty(),
					Primary: act,
				})
			})

			if len(st.Skills.Inherited) > 0 {
				inh := make([]func(), 0, len(st.Skills.Inherited))
				for _, skill := range st.Skills.Inherited {
					item := skill
					inh = append(inh, func() {
						viewSkillRow(ts, st, hub, item, false)
					})
				}
				shared.Group(locales.SkillsInheritedCount(len(st.Skills.Inherited)), func() {
					kit.SecondaryButton(locales.ExtManageGlobal()).Key("sk-go-global").OnClick(func() {
						st.SelectScope(hub, "")
					})
				}, inh, "")
			}
		})
	})
}

func viewSkillRow(ts *theme.ThemeState, st *State, hub *session.Hub, item gateway.SkillItem, own bool) {
	ui.Row().Key("sk:"+item.FilePath).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space3, theme.Space4),
		s.Gap(theme.Space3),
		s.Align(s.Center),
		s.Hover(s.Background(theme.HoverBg)),
	).Children(func() {
		head := ui.Row().Key("sk-head:"+item.FilePath).Label(item.Name).Role(ui.RoleListItem).Focusable().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Gap(theme.Space3),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
		).OnClick(func() {
			openSkillDetail(st, hub, item)
		})
		head.Children(func() {
			shared.IconBox("zap")
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
				ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.Wrap(true)).Children(func() {
					kit.CutTip(ui.Text(item.Name).Style(theme.Text(theme.TextLG), s.FontWeight(500), s.MaxLines(1)))
					if item.DisableModelInvocation {
						shared.Chip(locales.SkillManualOnly(), s.Palette.TextMuted, s.Palette.SurfaceHover, false, ts)
					}
				})
				if strings.TrimSpace(item.Description) != "" {
					ui.Text(item.Description).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
				}
			})
		})
		if own {
			en := ui.NewSignal(item.Enabled)
			ui.Switch(en, "").
				Key("sk-en:" + item.FilePath).
				Label(item.Name).
				OnChange(func() {
					patchScoped(st, hub, "/api/v1/platform/skill-settings/enabled", map[string]any{
						"scope":    st.Scope(hub),
						"filePath": item.FilePath,
						"enabled":  en.Peek(),
					})
				})
			return
		}
		label, col := locales.CommonDisabled(), s.Palette.TextMuted
		if item.Enabled {
			label, col = locales.CommonEnabled(), s.Palette.Success
		}
		ui.Text(label).Style(theme.Text(theme.TextSM), s.TextColor(col))
	})
}

func viewSkillDetail(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item gateway.SkillItem) {
	sui := st.SkillsUI
	_, own, _ := findSkillItem(st.Skills, item.FilePath)
	ui.Column().Key("skill-detail:"+item.FilePath).Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Padding(theme.Space4, theme.Space6, theme.Space5, theme.Space6),
		s.Gap(theme.Space3),
	).Children(func() {
		ui.Dynamic(func() {
			sui.DetailRev.Get()
			shared.ViewDocHeader(ts, "zap", item.Name, item.Description, item.FilePath, func() {
				if !own {
					shared.DocInheritedChip(ts)
				}
				if item.DisableModelInvocation {
					shared.Chip(locales.SkillManualOnly(), s.Palette.TextMuted, s.Palette.SurfaceHover, false, ts)
				}
				shared.DocStateChip(ts, item.Enabled)
			})
		})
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
					Icon:        "circle-alert",
					Title:       locales.EmptyDetailFailedTitle(),
					Description: kit.FriendlyErrorDesc(errText, locales.EmptyDetailFailedDesc()),
					Detail:      errText,
					DetailLabel: locales.EmptyDetails(),
					Primary: &kit.EmptyAction{
						Label:   locales.CommonRetry(),
						Retry:   true,
						Busy:    sui.DetailLoading.Get,
						OnClick: func() { openSkillDetail(st, hub, item) },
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
				ui.Row().Style(s.Width(s.Fill), s.Margin(0, theme.Space6, 0, 0), s.Gap(theme.Space2), s.Align(s.Center), s.Wrap(true)).Children(func() {
					skillFileChip(ts, st, hub, item, skillMainFileLabel(item), "", selected == "")
					for _, raw := range detail.Files {
						file := raw
						skillFileChip(ts, st, hub, item, filepath.Base(file), file, selected == file)
					}
				})
			}
			if selected == "" {
				shared.ViewDocReader(ts, act, &sui.ed, "skill-main:"+item.FilePath, skillMainFileLabel(item), detail.Raw, sui.MdSource, false, "", false, false)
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

func skillFileChip(ts *theme.ThemeState, st *State, hub *session.Hub, item gateway.SkillItem, label, file string, selected bool) {
	bg := theme.SurfaceCard
	border := s.Palette.Border
	if selected {
		bg = theme.SelectedBg
		border = s.Palette.Accent.Alpha(0.55)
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
		selectSkillFile(st, hub, item, file)
	})
	btn.Children(func() {
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			theme.FileIcon(label, false, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
			ui.Text(label).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.Text))
		})
	})
}
