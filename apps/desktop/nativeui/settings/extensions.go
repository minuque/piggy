package settings

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewExtensions(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	eui := st.ExtensionsUI
	ui.Dynamic(func() {
		st.DataRev.Get()
		selPath := eui.SelectedPath.Get()
		if selPath != "" {
			if item, ok := findExtensionItem(st.Extensions, selPath); ok {
				viewExtensionDetail(ts, st, hub, act, item)
				return
			}
		}
		viewExtensionsList(ts, st, hub)
	})
}

func viewExtensionsTopActions(st *State, hub *session.Hub, act Actions) {
	eui := st.ExtensionsUI
	ui.Dynamic(func() {
		st.DataRev.Get()
		selPath := eui.SelectedPath.Get()
		if selPath != "" {
			if item, ok := findExtensionItem(st.Extensions, selPath); ok {
				eui.DetailRev.Get()
				target := filepath.Dir(item.Path)
				if eui.Detail != nil && eui.Detail.ConfigFile != "" {
					target = filepath.Dir(eui.Detail.ConfigFile)
				}
				ui.Row().Style(style.Gap(8), style.Align(style.Center), style.NoShrink(true)).Children(func() {
					if act.OpenPath != nil {
						theme.SecondaryButton(locales.ExtOpenLocation()).Key("ext-open-loc:" + item.Path).OnClick(func() {
							act.OpenPath(target)
						})
					}
					en := ui.NewSignal(item.Enabled)
					ui.Switch(en, "").
						Key("ext-detail-en:" + item.Path).
						Label(extDisplayTitle(item)).
						OnChange(func() {
							toggleExtensionEnabled(st, hub, item.Path, en.Peek())
						})
				})
				return
			}
		}
		if act.OpenPath != nil && st.Extensions.PiggyDir != "" {
			dir := st.Extensions.PiggyDir
			theme.SecondaryButton(locales.ExtOpenDir()).Key("ext-open-dir").OnClick(func() {
				act.OpenPath(dir)
			})
		}
	})
}

func viewExtensionsList(ts *theme.ThemeState, st *State, hub *session.Hub) {
	eui := st.ExtensionsUI
	ui.ScrollView().Key("ext-list-scroll").Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Padding(18, 28, 28, 28), style.Gap(18)).Children(func() {
			railSearchField(eui.Query, locales.ExtSearch(), "ext-search")
			ui.Dynamic(func() {
				q := strings.ToLower(strings.TrimSpace(eui.Query.Get()))
				piggy := filterExtensions(st.Extensions.Piggy, q)
				pi := filterExtensions(st.Extensions.Pi, q)

				if q != "" && len(piggy) == 0 && len(pi) == 0 {
					ui.Text(locales.ExtEmptyMatch()).Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted), style.Padding(8, 2))
					return
				}
				if q == "" || len(piggy) > 0 {
					extListGroup(ts, st, hub, locales.ExtGroupPiggy(), st.Extensions.PiggyDir, piggy, locales.ExtEmptyPiggy())
				}
				if q == "" || len(pi) > 0 {
					extListGroup(ts, st, hub, locales.ExtGroupPi(), st.Extensions.PiDir, pi, locales.ExtEmptyPi())
				}
			})
		})
	})
}

func filterExtensions(list []gateway.ExtensionItem, q string) []gateway.ExtensionItem {
	if q == "" {
		return list
	}
	out := make([]gateway.ExtensionItem, 0, len(list))
	for _, item := range list {
		if extMatchesQuery(item, q) {
			out = append(out, item)
		}
	}
	return out
}

func extMatchesQuery(item gateway.ExtensionItem, q string) bool {
	if strings.Contains(strings.ToLower(item.Name), q) ||
		strings.Contains(strings.ToLower(item.DisplayName), q) ||
		strings.Contains(strings.ToLower(item.Description), q) ||
		strings.Contains(strings.ToLower(item.Path), q) {
		return true
	}
	for _, t := range item.Tools {
		if strings.Contains(strings.ToLower(t), q) {
			return true
		}
	}
	for _, c := range item.Commands {
		if strings.Contains(strings.ToLower(c), q) {
			return true
		}
	}
	return false
}

func extListGroup(ts *theme.ThemeState, st *State, hub *session.Hub, title, dir string, list []gateway.ExtensionItem, empty string) {
	var trailing func()
	if dir != "" {
		trailing = func() {
			ui.Text(dir).Tooltip(dir).Style(
				style.Font(ts.MonoFont),
				style.FontSize(11.5),
				style.TextColor(style.Palette.TextMuted),
				style.MaxLines(1),
				style.MinWidth(0),
			)
		}
	}
	rows := make([]func(), 0, len(list))
	for _, ext := range list {
		e := ext
		rows = append(rows, func() {
			viewExtListRow(ts, st, hub, e)
		})
	}
	group(title, trailing, rows, empty)
}

func extIconName(e gateway.ExtensionItem) string {
	if e.Origin == "builtin" {
		return "puzzle"
	}
	return "code"
}

func extIconBox(icon string, size, iconSize, radius float32) {
	ui.Box().Style(
		style.Width(size),
		style.Height(size),
		style.Radius(radius),
		style.Background(style.Palette.Background),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSubtle),
		style.Justify(style.Center),
		style.Align(style.Center),
		style.NoShrink(true),
	).Children(func() {
		theme.StaticIcon(icon, iconSize, style.Palette.TextMuted)
	})
}

func extStateChips(ts *theme.ThemeState, e gateway.ExtensionItem, errMsg string) {
	if e.Origin == "builtin" {
		extChip(locales.ExtBuiltinBadge(), style.Palette.TextMuted, style.Palette.SurfaceHover, false, ts)
	}
	if extTuiDisabled(e) {
		extChip(locales.ExtTuiDisabled(), style.Palette.TextMuted, style.Palette.SurfaceHover, false, ts).Tooltip(locales.ExtPiDisabledHint())
	}
	if len(e.Diagnostics) > 0 {
		extChip(locales.ExtDiagCount(len(e.Diagnostics)), theme.WarningSolid, theme.WarningSolid.Alpha(0.12), false, ts).Tooltip(locales.ExtDiagIgnored(extDiagSummary(e.Diagnostics)))
	}
	if errMsg != "" {
		extChip(locales.ExtStatusError(), theme.DangerSolid, theme.DangerSubtle, false, ts)
	}
}

func extCapabilityLabel(e gateway.ExtensionItem) string {
	switch {
	case len(e.Commands) > 0:
		return locales.ExtCmdCount(len(e.Commands))
	case len(e.Tools) > 0:
		return locales.ExtToolCount(len(e.Tools))
	case e.Configurable:
		return locales.ExtTabConfig()
	}
	return ""
}

func viewExtListRow(ts *theme.ThemeState, st *State, hub *session.Hub, e gateway.ExtensionItem) {
	eui := st.ExtensionsUI
	expanded := func() bool { return eui.Expanded.Get() == e.Path }
	subtitle := e.Path
	subErr := false
	if e.Error != "" {
		subtitle = session.FirstLine(e.Error)
		subErr = true
	}
	capLabel := extCapabilityLabel(e)

	ui.Column().Key("ext:" + e.Path).Style(style.Width(style.Fill)).Children(func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Padding(12, 16),
			style.Gap(12),
			style.Align(style.Center),
			style.Hover(style.Background(theme.HoverBg)),
		).Children(func() {
			head := ui.Row().Key("ext-head:"+e.Path).Label(extDisplayTitle(e)).Role(ui.RoleListItem).Focusable().Style(
				style.Grow(1),
				style.MinWidth(0),
				style.Gap(12),
				style.Align(style.Center),
				style.Cursor(style.CursorPointer),
			).OnClick(func() {
				openExtensionDetail(st, hub, e)
			})
			head.Children(func() {
				extIconBox(extIconName(e), 30, 15, 8)
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(3)).Children(func() {
					ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Wrap(true)).Children(func() {
						ui.Text(extDisplayTitle(e)).Style(style.FontSize(13.5), style.FontWeight(500), style.MaxLines(1))
						extStateChips(ts, e, e.Error)
						if capLabel != "" {
							extCapabilityTrigger(st, hub, e, capLabel, expanded)
						}
					})
					subAttrs := []style.Attr{style.FontSize(12), style.MaxLines(1), style.Font(ts.MonoFont), style.TextColor(style.Palette.TextMuted)}
					if subErr {
						subAttrs = append(subAttrs, style.TextColor(theme.DangerSolid))
					}
					ui.Text(subtitle).Style(subAttrs...)
				})
			})
			en := ui.NewSignal(e.Enabled)
			ui.Switch(en, "").
				Key("ext-en:" + e.Path).
				Label(extDisplayTitle(e)).
				OnChange(func() {
					toggleExtensionEnabled(st, hub, e.Path, en.Peek())
				})
		})
		ui.Show(expanded, func() {
			ui.Dynamic(func() {
				eui.DrawerRev.Get()
				viewExtDrawer(ts, e, eui.drawers[e.Path])
			})
		})
	})
}

func extCapabilityTrigger(st *State, hub *session.Hub, e gateway.ExtensionItem, label string, expanded func() bool) {
	dot := style.Palette.TextMuted.Alpha(0.6)
	if e.Enabled {
		dot = style.Palette.Success
	}
	btn := ui.ButtonBase().Key("ext-cap:"+e.Path).Label(label).Style(
		style.Padding(2, 6),
		style.Radius(6),
		style.Background(style.Transparent),
		style.Hover(style.Background(theme.HoverBg)),
		style.Pressed(style.Background(theme.SelectedBg)),
		style.NoShrink(true),
		style.Cursor(style.CursorPointer),
	).OnClick(func() {
		toggleExtensionDrawer(st, hub, e.Path)
	})
	btn.Children(func() {
		ui.Row().Style(style.Gap(5), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(dot), style.NoShrink(true))
			ui.Text(label).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
			expandChevron(btn, expanded, 12)
		})
	})
}

func viewExtDrawer(ts *theme.ThemeState, e gateway.ExtensionItem, d *extDrawerState) {
	ui.Column().Key("ext-drawer:"+e.Path).Style(
		style.Margin(0, 16, 12, 58),
		style.Padding(10, 12),
		style.Gap(10),
		style.Radius(8),
		style.Background(style.Palette.Background),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSubtle),
		expandPanelMotion(),
	).Children(func() {
		muted := []style.Attr{style.FontSize(12), style.TextColor(style.Palette.TextMuted)}
		switch {
		case d == nil || d.Loading:
			ui.Text(locales.SettingsLoading()).Style(muted...)
		case d.Err != "":
			ui.Text(d.Err).Style(style.FontSize(12), style.Font(ts.MonoFont), style.TextColor(theme.DangerSolid))
		default:
			detail := d.Detail
			hasCmds, hasTools := len(detail.Commands) > 0, len(detail.Tools) > 0
			if hasCmds {
				extCapabilityList(ts, e.Path, "cmd", locales.ExtCmdCount(len(detail.Commands)), hasTools, "/", detail.Commands)
			}
			if hasTools {
				extCapabilityList(ts, e.Path, "tool", locales.ExtToolCount(len(detail.Tools)), hasCmds, "", detail.Tools)
			}
			diags := detail.Diagnostics
			if len(diags) == 0 {
				diags = e.Diagnostics
			}
			if len(diags) > 0 {
				ui.Divider()
				ui.Text(locales.ExtDiagIgnored(extDiagSummary(diags))).Style(muted...)
			}
		}
		if strings.TrimSpace(e.Description) != "" {
			ui.Text(e.Description).Style(append(muted, style.Width(style.Fill), style.MaxLines(2))...)
		}
	})
}

func extCapabilityList(ts *theme.ThemeState, extPath, kind, heading string, showHeading bool, prefix string, list []gateway.ExtensionCapability) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
		if showHeading {
			ui.Text(heading).Style(style.FontSize(11.5), style.FontWeight(500), style.TextColor(style.Palette.TextMuted))
		}
		for _, c := range list {
			ui.Row().Key("ext-"+kind+":"+extPath+":"+c.Name).Style(style.Width(style.Fill), style.Gap(10), style.Align(style.Center)).Children(func() {
				ui.Text(prefix+c.Name).Style(style.Font(ts.MonoFont), style.FontSize(12.5), style.NoShrink(true))
				ui.Text(c.Description).Tooltip(c.Description).Style(
					style.FontSize(12),
					style.TextColor(style.Palette.TextMuted),
					style.Grow(1),
					style.MinWidth(0),
					style.MaxLines(1),
				)
			})
		}
	})
}

func viewSkills(st *State, hub *session.Hub) {
	ui.Dynamic(func() {
		st.DataRev.Get()
		scope := st.Scope(hub)
		group(locales.SkillCommands(), nil, []func(){
			func() {
				row("row-skill-cmds", locales.SkillSlashCommands(), locales.SkillSlashCommandsDesc(), func() {
					en := ui.NewSignal(st.Skills.EnableSkillCommands)
					ui.Switch(en, "").Key("skill-cmds").Label(locales.SkillSlashCommands()).OnChange(func() {
						patchScoped(st, hub, tabSkills, "/api/v1/platform/skill-settings/config", map[string]any{"scope": scope, "enableSkillCommands": en.Peek()})
					})
				})
			},
		}, "")

		viewDiagnosticsGroup(st.Skills.Diagnostics)

		skills := make([]func(), 0, len(st.Skills.Skills))
		for _, sk := range st.Skills.Skills {
			s := sk
			skills = append(skills, func() {
				row("sk:"+s.FilePath, s.Name, s.Description, func() {
					en := ui.NewSignal(s.Enabled)
					ui.Switch(en, "").Key("sk-en:" + s.FilePath).Label(s.Name).OnChange(func() {
						patchScoped(st, hub, tabSkills, "/api/v1/platform/skill-settings/enabled", map[string]any{"scope": scope, "filePath": s.FilePath, "enabled": en.Peek()})
					})
				})
			})
		}
		group(locales.SkillsCount(len(st.Skills.Skills)), nil, skills, locales.SkillsEmpty())

		if len(st.Skills.Inherited) > 0 {
			inh := make([]func(), 0, len(st.Skills.Inherited))
			for _, sk := range st.Skills.Inherited {
				s := sk
				inh = append(inh, func() {
					row("sk-inh:"+s.FilePath, s.Name, s.Description, func() {
						badge := locales.CommonDisabled()
						col := style.Palette.TextMuted
						if s.Enabled {
							badge = locales.CommonEnabled()
							col = style.Palette.Success
						}
						ui.Text(badge).Style(style.FontSize(12), style.TextColor(col))
					})
				})
			}
			group(locales.SkillsInheritedCount(len(st.Skills.Inherited)), func() {
				theme.SecondaryButton(locales.ExtManageGlobal()).Key("sk-go-global").OnClick(func() {
					st.SelectScope(hub, "")
				})
			}, inh, "")
		}
	})
}

func viewPrompts(st *State, hub *session.Hub) {
	ui.Dynamic(func() {
		st.DataRev.Get()
		scope := st.Scope(hub)
		viewDiagnosticsGroup(st.Prompts.Diagnostics)

		prompts := make([]func(), 0, len(st.Prompts.Prompts))
		for _, pr := range st.Prompts.Prompts {
			p := pr
			prompts = append(prompts, func() {
				row("pr:"+p.FilePath, "/"+p.Name, p.Description, func() {
					en := ui.NewSignal(p.Enabled)
					ui.Switch(en, "").Key("pr-en:" + p.FilePath).Label(p.Name).OnChange(func() {
						patchScoped(st, hub, tabPrompts, "/api/v1/platform/prompt-settings/enabled", map[string]any{"scope": scope, "filePath": p.FilePath, "enabled": en.Peek()})
					})
				})
			})
		}
		group(locales.PromptsCount(len(st.Prompts.Prompts)), nil, prompts, locales.PromptsEmpty())

		if len(st.Prompts.Inherited) > 0 {
			inh := make([]func(), 0, len(st.Prompts.Inherited))
			for _, pr := range st.Prompts.Inherited {
				p := pr
				inh = append(inh, func() {
					row("pr-inh:"+p.FilePath, "/"+p.Name, p.Description, func() {
						badge := locales.CommonDisabled()
						col := style.Palette.TextMuted
						if p.Enabled {
							badge = locales.CommonEnabled()
							col = style.Palette.Success
						}
						ui.Text(badge).Style(style.FontSize(12), style.TextColor(col))
					})
				})
			}
			group(locales.PromptsInheritedCount(len(st.Prompts.Inherited)), func() {
				theme.SecondaryButton(locales.ExtManageGlobal()).Key("pr-go-global").OnClick(func() {
					st.SelectScope(hub, "")
				})
			}, inh, "")
		}
	})
}

func viewDiagnosticsGroup(list []gateway.DiagnosticItem) {
	rows := make([]func(), 0, len(list))
	for _, d := range list {
		item := d
		title := item.Name
		if title == "" {
			title = item.Path
		}
		rows = append(rows, func() {
			row("diag:"+item.Kind+":"+item.Path, title, item.Message, func() {
				col := theme.DangerSolid
				if item.Kind == "collision" {
					col = theme.WarningSolid
				}
				ui.Text(item.Kind).Style(style.FontSize(12), style.TextColor(col), style.FontWeight(500))
			})
		})
	}
	if len(rows) > 0 {
		group(locales.DiagnosticsTitle(), nil, rows, "")
	}
}

func patchScoped(st *State, hub *session.Hub, tab int, path string, body map[string]any) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := hub.Client.DoJSON(ctx, http.MethodPatch, path, body, nil)
		hub.RunUI(func() {
			if err != nil {
				st.Toast("settings-scoped", "error", err.Error(), "")
				st.loadTab(hub, tab, true)
				return
			}
			st.Toast("settings-scoped", "success", locales.SettingsSaved(), "")
			st.loadTab(hub, tab, true)
		})
	}()
}
