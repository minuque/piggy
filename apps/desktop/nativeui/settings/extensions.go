package settings

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

func viewExtensions(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub) {
	t := c.Theme()
	scope := st.Scope(hub)
	extGroup := func(title string, list []gateway.ExtensionItem, readonly bool) {
		if len(list) == 0 {
			return
		}
		rows := make([]func(), 0, len(list))
		for _, ext := range list {
			e := ext
			rows = append(rows, func() {
				row(c, "ext:"+e.Path, e.Name, e.Path, func() {
					if readonly {
						ui.Text(c, "内置").FontSize(12).TextColor(t.TextMuted)
						return
					}
					en := e.Enabled
					c.Key("ext-en:" + e.Path)
					if ui.Switch(c, &en).Changed() {
						patchScoped(st, hub, 4, "/api/v1/platform/extensions/enabled", map[string]any{"scope": scope, "path": e.Path, "enabled": en})
					}
				})
			})
		}
		group(c, pal, title, nil, rows, "")
	}
	extGroup("内置扩展", st.Extensions.Builtin, true)
	extGroup("本机与工作区扩展", st.Extensions.Extensions, false)
	extGroup("继承的扩展", st.Extensions.Inherited, false)
}

func viewSkillsAndPrompts(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub) {
	scope := st.Scope(hub)
	group(c, pal, "技能命令", nil, []func(){
		func() {
			row(c, "row-skill-cmds", "启用技能斜杠命令", "允许在输入卡用 /skill:<name> 触发技能", func() {
				en := st.Skills.EnableSkillCommands
				c.Key("skill-cmds")
				if ui.Switch(c, &en).Changed() {
					patchScoped(st, hub, 5, "/api/v1/platform/skill-settings/config", map[string]any{"scope": scope, "enableSkillCommands": en})
				}
			})
		},
	}, "")

	skills := make([]func(), 0, len(st.Skills.Skills))
	for _, sk := range st.Skills.Skills {
		s := sk
		skills = append(skills, func() {
			row(c, "sk:"+s.FilePath, s.Name, s.Description, func() {
				en := s.Enabled
				c.Key("sk-en:" + s.FilePath)
				if ui.Switch(c, &en).Changed() {
					patchScoped(st, hub, 5, "/api/v1/platform/skill-settings/enabled", map[string]any{"scope": scope, "filePath": s.FilePath, "enabled": en})
				}
			})
		})
	}
	group(c, pal, fmt.Sprintf("技能 (%d)", len(st.Skills.Skills)), nil, skills, "没有可用的技能")

	prompts := make([]func(), 0, len(st.Prompts.Prompts))
	for _, pr := range st.Prompts.Prompts {
		p := pr
		prompts = append(prompts, func() {
			row(c, "pr:"+p.FilePath, "/"+p.Name, p.Description, func() {
				en := p.Enabled
				c.Key("pr-en:" + p.FilePath)
				if ui.Switch(c, &en).Changed() {
					patchScoped(st, hub, 5, "/api/v1/platform/prompt-settings/enabled", map[string]any{"scope": scope, "filePath": p.FilePath, "enabled": en})
				}
			})
		})
	}
	group(c, pal, fmt.Sprintf("提示词模板 (%d)", len(st.Prompts.Prompts)), nil, prompts, "没有可用的提示词模板")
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
