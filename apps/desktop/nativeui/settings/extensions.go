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
			if item, mode, ok := findExtensionItem(st.Extensions, selPath); ok {
				viewExtensionDetail(ts, st, hub, act, item, mode)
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
			if item, mode, ok := findExtensionItem(st.Extensions, selPath); ok {
				ui.Row().Style(style.Gap(8), style.Align(style.Center), style.NoShrink(true)).Children(func() {
					if act.OpenPath != nil {
						theme.SecondaryButton(locales.ExtOpenLocation()).Key("ext-open-loc:" + item.Path).OnClick(func() {
							act.OpenPath(filepath.Dir(item.Path))
						})
					}
					if mode != "inherited" {
						en := ui.NewSignal(item.Enabled)
						ui.Switch(en, "").
							Key("ext-detail-en:" + item.Path).
							Label(extDisplayTitle(item)).
							Disabled(mode != "builtin" && !item.PiEnabled).
							OnChange(func() {
								toggleExtensionEnabled(st, hub, item.Path, en.Peek())
							})
					}
				})
				return
			}
		}
		ui.Row().Style(style.Gap(6), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			if act.OpenPath != nil && st.Extensions.Dir != "" {
				theme.SecondaryButton(locales.ExtOpenDir()).Key("ext-open-dir").OnClick(func() {
					act.OpenPath(st.Extensions.Dir)
				})
			}
			theme.PrimaryButton(locales.ExtNew()).Key("ext-new-btn").OnClick(func() {
				eui.CreateName.Set("")
				eui.CreateError.Set("")
				eui.CreateOpen.Set(true)
			})
		})
	})
}

func viewExtensionsList(ts *theme.ThemeState, st *State, hub *session.Hub) {
	eui := st.ExtensionsUI
	ui.ScrollView().Key("ext-list-scroll").Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Padding(18, 28, 28, 28), style.Gap(18)).Children(func() {
			railSearchField(eui.Query, locales.ExtSearch(), "ext-search")
			ui.Dynamic(func() {
				q := strings.ToLower(strings.TrimSpace(eui.Query.Get()))
				local := filterExtensions(st.Extensions.Extensions, q)
				inherited := filterExtensions(st.Extensions.Inherited, q)
				builtin := filterExtensions(st.Extensions.Builtin, q)

				if q != "" && len(local) == 0 && len(inherited) == 0 && len(builtin) == 0 {
					ui.Text(locales.ExtEmptyMatch()).Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted), style.Padding(8, 2))
					return
				}

				if q == "" || len(local) > 0 {
					extListGroup(ts, st, hub, locales.ExtLocal(), local, "local", locales.ExtEmptyLocal())
				}
				if len(inherited) > 0 {
					extListGroup(ts, st, hub, locales.ExtInherited(), inherited, "inherited", "")
				}
				if len(builtin) > 0 {
					extListGroup(ts, st, hub, locales.ExtBuiltin(), builtin, "builtin", "")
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

func extListGroup(ts *theme.ThemeState, st *State, hub *session.Hub, title string, list []gateway.ExtensionItem, mode, empty string) {
	var trailing func()
	if mode == "inherited" {
		trailing = func() {
			theme.SecondaryButton(locales.ExtManageGlobal()).Key("ext-go-global").OnClick(func() {
				st.SelectScope(hub, "")
			})
		}
	}
	rows := make([]func(), 0, len(list))
	for _, ext := range list {
		e := ext
		rows = append(rows, func() {
			viewExtListRow(ts, st, hub, e, mode)
		})
	}
	group(title, trailing, rows, empty)
}

func viewExtListRow(ts *theme.ThemeState, st *State, hub *session.Hub, e gateway.ExtensionItem, mode string) {
	dotCol := style.Palette.TextMuted.Alpha(0.45)
	switch {
	case e.Error != "":
		dotCol = theme.DangerSolid
	case mode != "builtin" && !e.PiEnabled:
		dotCol = theme.WarningSolid
	case e.Enabled:
		dotCol = style.Palette.Success
	}
	subtitle := e.Description
	subErr := false
	if e.Error != "" {
		subtitle = e.Error
		subErr = true
	} else if subtitle == "" {
		subtitle = e.Path
	}

	ui.Row().Key("ext:"+e.Path).Style(
		style.Width(style.Fill),
		style.Padding(12, 16),
		style.Gap(12),
		style.Align(style.Center),
		style.Hover(style.Background(theme.HoverBg)),
	).Children(func() {
		btn := ui.ButtonBase().Key("ext-open:"+e.Path).Label(extDisplayTitle(e)).Style(
			style.Grow(1),
			style.MinWidth(0),
			style.Cursor(style.CursorPointer),
		).OnClick(func() {
			openExtensionDetail(st, hub, e, false)
		})
		btn.Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Gap(10), style.Align(style.Center)).Children(func() {
				ui.Box().Style(style.Width(7), style.Height(7), style.Radius(4), style.Background(dotCol), style.NoShrink(true))
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(3)).Children(func() {
					ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Wrap(true)).Children(func() {
						ui.Text(extDisplayTitle(e)).Style(style.FontSize(13.5), style.FontWeight(500), style.MaxLines(1))
						if e.Configurable {
							extChip(locales.ExtConfigurable(), style.Palette.Accent, style.Palette.Accent.Alpha(0.12), false, ts)
						}
						for _, tool := range e.Tools {
							extChip("tool: "+tool, theme.Cyan, theme.CyanSubtle, true, ts)
						}
						for _, cmd := range e.Commands {
							extChip("/"+cmd, theme.Cyan, theme.CyanSubtle, true, ts)
						}
					})
					subAttrs := []style.Attr{style.FontSize(12), style.MaxLines(1)}
					if subErr {
						subAttrs = append(subAttrs, style.Font(ts.MonoFont), style.TextColor(theme.DangerSolid))
					} else {
						subAttrs = append(subAttrs, style.TextColor(style.Palette.TextMuted))
					}
					ui.Text(subtitle).Style(subAttrs...)
				})
			})
		})

		ui.Row().Style(style.Gap(10), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			if mode == "inherited" {
				badge := locales.CommonDisabled()
				col := style.Palette.TextMuted
				if e.Enabled {
					badge = locales.CommonEnabled()
					col = style.Palette.Success
				}
				ui.Text(badge).Style(style.FontSize(12), style.TextColor(col))
			} else {
				if mode != "builtin" && !e.PiEnabled {
					ui.Text(locales.ExtPiDisabledBadge()).Style(style.FontSize(12), style.TextColor(theme.WarningSolid))
				}
				en := ui.NewSignal(e.Enabled)
				ui.Switch(en, "").
					Key("ext-en:" + e.Path).
					Label(extDisplayTitle(e)).
					Disabled(mode != "builtin" && !e.PiEnabled).
					OnChange(func() {
						toggleExtensionEnabled(st, hub, e.Path, en.Peek())
					})
			}
			theme.StaticIcon("chevron-right", 14, style.Palette.TextMuted)
		})
	})
}

func viewExtensionCreateDialog(ts *theme.ThemeState, st *State, hub *session.Hub) {
	eui := st.ExtensionsUI
	ui.DialogBase(eui.CreateOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(style.Background(style.RGBA(0, 0, 0, 0.45)))
		panel.Style(
			style.Width(420),
			style.MaxWidth(style.Percent(90)),
			style.Padding(20),
			style.Radius(12),
			style.Background(style.Palette.Background),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Gap(14),
		).Label(locales.ExtNewTitle())
		ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
			ui.Text(locales.ExtNewTitle()).Style(style.FontSize(15), style.FontWeight(600))
			ui.Text(locales.ExtNewHint()).Style(style.FontSize(12.5), style.TextColor(style.Palette.TextMuted))
			ui.TextInput(eui.CreateName).
				Placeholder(locales.ExtNewNamePlaceholder()).
				OnSubmit(func() {
					submitCreateExtension(st, hub)
				}).
				Key("ext-create-name").
				Style(style.Width(style.Fill), style.Font(ts.MonoFont), style.FontSize(13))
			ui.Show(func() bool { return eui.CreateError.Get() != "" }, func() {
				ui.Text(eui.CreateError).Style(style.FontSize(12), style.TextColor(theme.DangerSolid))
			})
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.End), style.Gap(8)).Children(func() {
				theme.SecondaryButton(locales.CommonCancel()).Key("ext-create-cancel").OnClick(func() {
					eui.CreateOpen.Set(false)
				})
				theme.PrimaryButton(locales.ExtCreate()).Key("ext-create-submit").Disabled(eui.Creating.Get).OnClick(func() {
					submitCreateExtension(st, hub)
				})
			})
		})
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
