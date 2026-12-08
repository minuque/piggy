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
)

func viewExtensions(st *State, hub *session.Hub) {
	ui.Dynamic(func() {
		st.DataRev.Get()
		scope := st.Scope(hub)
		extGroup := func(title string, list []gateway.ExtensionItem, readonly bool) {
			if len(list) == 0 {
				return
			}
			rows := make([]func(), 0, len(list))
			for _, ext := range list {
				e := ext
				rows = append(rows, func() {
					row("ext:"+e.Path, e.Name, e.Path, func() {
						if readonly {
							ui.Text(locales.ExtBuiltinBadge()).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
							return
						}
						en := ui.NewSignal(e.Enabled)
						ui.Switch(en, "").Key("ext-en:" + e.Path).Label(e.Name).OnChange(func() {
							patchScoped(st, hub, 5, "/api/v1/platform/extensions/enabled", map[string]any{"scope": scope, "path": e.Path, "enabled": en.Peek()})
						})
					})
				})
			}
			group(title, nil, rows, "")
		}
		extGroup(locales.ExtBuiltin(), st.Extensions.Builtin, true)
		extGroup(locales.ExtLocal(), st.Extensions.Extensions, false)
		extGroup(locales.ExtInherited(), st.Extensions.Inherited, false)
	})
}

func viewSkillsAndPrompts(st *State, hub *session.Hub) {
	ui.Dynamic(func() {
		st.DataRev.Get()
		scope := st.Scope(hub)
		group(locales.SkillCommands(), nil, []func(){
			func() {
				row("row-skill-cmds", locales.SkillSlashCommands(), locales.SkillSlashCommandsDesc(), func() {
					en := ui.NewSignal(st.Skills.EnableSkillCommands)
					ui.Switch(en, "").Key("skill-cmds").Label(locales.SkillSlashCommands()).OnChange(func() {
						patchScoped(st, hub, 6, "/api/v1/platform/skill-settings/config", map[string]any{"scope": scope, "enableSkillCommands": en.Peek()})
					})
				})
			},
		}, "")

		skills := make([]func(), 0, len(st.Skills.Skills))
		for _, sk := range st.Skills.Skills {
			s := sk
			skills = append(skills, func() {
				row("sk:"+s.FilePath, s.Name, s.Description, func() {
					en := ui.NewSignal(s.Enabled)
					ui.Switch(en, "").Key("sk-en:" + s.FilePath).Label(s.Name).OnChange(func() {
						patchScoped(st, hub, 6, "/api/v1/platform/skill-settings/enabled", map[string]any{"scope": scope, "filePath": s.FilePath, "enabled": en.Peek()})
					})
				})
			})
		}
		group(locales.SkillsCount(len(st.Skills.Skills)), nil, skills, locales.SkillsEmpty())

		prompts := make([]func(), 0, len(st.Prompts.Prompts))
		for _, pr := range st.Prompts.Prompts {
			p := pr
			prompts = append(prompts, func() {
				row("pr:"+p.FilePath, "/"+p.Name, p.Description, func() {
					en := ui.NewSignal(p.Enabled)
					ui.Switch(en, "").Key("pr-en:" + p.FilePath).Label(p.Name).OnChange(func() {
						patchScoped(st, hub, 6, "/api/v1/platform/prompt-settings/enabled", map[string]any{"scope": scope, "filePath": p.FilePath, "enabled": en.Peek()})
					})
				})
			})
		}
		group(locales.PromptsCount(len(st.Prompts.Prompts)), nil, prompts, locales.PromptsEmpty())
	})
}

func patchScoped(st *State, hub *session.Hub, tab int, path string, body map[string]any) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = hub.Client.DoJSON(ctx, http.MethodPatch, path, body, nil)
		hub.RunUI(func() {
			st.LoadTab(hub, tab)
		})
	}()
}
