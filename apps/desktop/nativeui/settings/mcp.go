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

func viewMcp(c *ui.Context, pal theme.Palette, st *State, hub *session.Hub) {
	t := c.Theme()
	scope := st.Scope(hub)
	ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, "MCP 服务器").FontSize(14).FontWeight(600)
		ui.Spacer(c)
		if ui.Button(c, "探测全部连接").Key("mcp-probe-all").Padding(4, 10).Clicked() {
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				defer cancel()
				var resp gateway.McpProbePayload
				if err := hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/mcp/probe", map[string]string{"scope": scope}, &resp); err == nil && resp.Probes != nil {
					hub.RunUI(func() {
						st.McpProbes = resp.Probes
					})
				}
			}()
		}
	})

	all := append(append([]gateway.McpServerItem(nil), st.Mcp.Servers...), st.Mcp.Inherited...)
	if len(all) == 0 {
		ui.Text(c, "当前作用域没有配置 MCP 服务器").FontSize(13).TextColor(t.TextMuted)
		return
	}
	for _, srv := range all {
		s := srv
		probe := st.McpProbes[s.Name]
		ui.Row(c).Key("mcp:" + s.Name).FillWidth().Padding(10, 14).Gap(10).Radius(8).
			Background(pal.SurfaceCard).Border(1, t.Border).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, s.Name).FontSize(13.5).FontWeight(600)
				meta := s.Transport + " · " + s.Exposure
				if probe.Status != "" {
					meta += fmt.Sprintf(" · %s (%d 工具)", probe.Status, len(probe.Tools))
				}
				ui.Text(c, meta).FontSize(12).TextColor(t.TextMuted)
			})
			exp := s.Exposure
			c.Key("mcp-exp:" + s.Name)
			if ui.Select(c, &exp, []string{"codemode", "deferred", "direct", "hidden"}).Changed() {
				name, nextExp := s.Name, exp
				go func() {
					ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
					defer cancel()
					_ = hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/mcp/server", map[string]any{
						"scope":    scope,
						"name":     name,
						"exposure": nextExp,
					}, nil)
					hub.RunUI(func() {
						st.LoadTab(hub, 3)
					})
				}()
			}
			en := s.Enabled
			c.Key("mcp-en:" + s.Name)
			if ui.Switch(c, &en).Changed() {
				name, nextEn := s.Name, en
				go func() {
					ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
					defer cancel()
					_ = hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/mcp/server", map[string]any{
						"scope":   scope,
						"name":    name,
						"enabled": nextEn,
					}, nil)
					hub.RunUI(func() {
						st.LoadTab(hub, 3)
					})
				}()
			}
		})
	}
}
