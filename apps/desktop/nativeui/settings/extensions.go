package settings

import (
	"context"
	"net/http"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewExtensions(st *State, hub *session.Hub) {
	ui.Dynamic(func() {
		st.DataRev.Get()
		scope := st.Scope(hub)
		extGroup := func(title string, list []gateway.ExtensionItem, mode string) {
			if len(list) == 0 {
				return
			}
			var trailing func()
			if mode == "inherited" {
				trailing = func() {
					ui.Button(locales.ExtManageGlobal()).Key("ext-go-global").OnClick(func() {
						st.SelectScope(hub, "")
					})
				}
			}
			rows := make([]func(), 0, len(list))
			for _, ext := range list {
				e := ext
				rows = append(rows, func() {
					row("ext:"+e.Path, e.Name, e.Path, func() {
						if mode == "builtin" {
							ui.Text(locales.ExtBuiltinBadge()).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
							return
						}
						if mode == "inherited" {
							ui.Text(locales.ExtInheritedBadge()).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
							return
						}
						if !e.PiEnabled {
							ui.Text(locales.ExtPiDisabledBadge()).Style(style.FontSize(12), style.TextColor(theme.WarningSolid))
						}
						en := ui.NewSignal(e.Enabled)
						ui.Switch(en, "").
							Key("ext-en:" + e.Path).
							Label(e.Name).
							Disabled(!e.PiEnabled).
							OnChange(func() {
								patchScoped(st, hub, tabExtensions, "/api/v1/platform/extensions/enabled", map[string]any{"scope": scope, "path": e.Path, "enabled": en.Peek()})
							})
					})
				})
			}
			group(title, trailing, rows, "")
		}
		extGroup(locales.ExtBuiltin(), st.Extensions.Builtin, "builtin")
		extGroup(locales.ExtLocal(), st.Extensions.Extensions, "local")
		extGroup(locales.ExtInherited(), st.Extensions.Inherited, "inherited")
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
				ui.Button(locales.ExtManageGlobal()).Key("sk-go-global").OnClick(func() {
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
				ui.Button(locales.ExtManageGlobal()).Key("pr-go-global").OnClick(func() {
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
