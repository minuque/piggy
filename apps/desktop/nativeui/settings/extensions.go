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
	renderGroup := func(title string, list []gateway.ExtensionItem, readonly bool) {
		if len(list) == 0 {
			return
		}
		ui.Text(c, title).FontSize(13.5).FontWeight(600)
		for _, ext := range list {
			e := ext
			ui.Row(c).Key("ext:" + e.Path).FillWidth().Padding(10, 14).Gap(10).Radius(8).
				Background(pal.SurfaceCard).Border(1, t.Border).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					ui.Text(c, e.Name).FontSize(13.5).FontWeight(500)
					ui.Text(c, e.Path).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1)
				})
				if readonly {
					ui.Text(c, "内置").FontSize(11.5).TextColor(pal.Cyan)
				} else {
					en := e.Enabled
					c.Key("ext-en:" + e.Path)
					if ui.Switch(c, &en).Changed() {
						p, nextEn := e.Path, en
						go func() {
							ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
							defer cancel()
							_ = hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/extensions/enabled", map[string]any{
								"scope":   scope,
								"path":    p,
								"enabled": nextEn,
							}, nil)
							hub.RunUI(func() {
								st.LoadTab(hub, 4)
							})
						}()
					}
				}
			})
		}
	}
	renderGroup("内置扩展", st.Extensions.Builtin, true)
	renderGroup("本机与工作区扩展", st.Extensions.Extensions, false)
	renderGroup("继承的扩展", st.Extensions.Inherited, false)
}

func viewSkillsAndPrompts(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub) {
	t := c.Theme()
	scope := st.Scope(hub)
	ui.Row(c).FillWidth().Padding(10, 14).Radius(8).Background(pal.SurfaceCard).Border(1, t.Border).
		AlignItems(ui.Center).Gap(10).Children(func() {
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, "启用技能斜杠命令").FontSize(13.5).FontWeight(500)
			ui.Text(c, "允许在输入卡用 /skill:<name> 触发技能").FontSize(12).TextColor(t.TextMuted)
		})
		en := st.Skills.EnableSkillCommands
		c.Key("skill-cmds")
		if ui.Switch(c, &en).Changed() {
			nextEn := en
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				_ = hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/skill-settings/config", map[string]any{
					"scope":               scope,
					"enableSkillCommands": nextEn,
				}, nil)
				hub.RunUI(func() {
					st.LoadTab(hub, 5)
				})
			}()
		}
	})

	ui.Text(c, fmt.Sprintf("技能 (%d)", len(st.Skills.Skills))).FontSize(13.5).FontWeight(600)
	for _, sk := range st.Skills.Skills {
		s := sk
		ui.Row(c).Key("sk:" + s.FilePath).FillWidth().Padding(8, 12).Radius(8).
			Background(pal.SurfaceCard).Border(1, t.Border).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, s.Name).FontSize(13).FontWeight(500)
				if s.Description != "" {
					ui.Text(c, s.Description).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1)
				}
			})
			en := s.Enabled
			c.Key("sk-en:" + s.FilePath)
			if ui.Switch(c, &en).Changed() {
				fp, nextEn := s.FilePath, en
				go func() {
					ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
					defer cancel()
					_ = hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/skill-settings/enabled", map[string]any{
						"scope":    scope,
						"filePath": fp,
						"enabled":  nextEn,
					}, nil)
					hub.RunUI(func() {
						st.LoadTab(hub, 5)
					})
				}()
			}
		})
	}

	ui.Text(c, fmt.Sprintf("提示词模板 (%d)", len(st.Prompts.Prompts))).FontSize(13.5).FontWeight(600)
	for _, pr := range st.Prompts.Prompts {
		p := pr
		ui.Row(c).Key("pr:" + p.FilePath).FillWidth().Padding(8, 12).Radius(8).
			Background(pal.SurfaceCard).Border(1, t.Border).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, "/"+p.Name).FontSize(13).FontWeight(500)
				if p.Description != "" {
					ui.Text(c, p.Description).FontSize(11.5).TextColor(t.TextMuted).MaxLines(1)
				}
			})
			en := p.Enabled
			c.Key("pr-en:" + p.FilePath)
			if ui.Switch(c, &en).Changed() {
				fp, nextEn := p.FilePath, en
				go func() {
					ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
					defer cancel()
					_ = hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/prompt-settings/enabled", map[string]any{
						"scope":    scope,
						"filePath": fp,
						"enabled":  nextEn,
					}, nil)
					hub.RunUI(func() {
						st.LoadTab(hub, 5)
					})
				}()
			}
		})
	}
}
