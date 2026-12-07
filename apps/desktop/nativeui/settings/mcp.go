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
	scope := st.Scope(hub)
	probeAll := func() {
		if ui.Button(c, "探测全部连接").Key("mcp-probe-all").Clicked() {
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
	}

	all := append(append([]gateway.McpServerItem(nil), st.Mcp.Servers...), st.Mcp.Inherited...)
	rows := make([]func(), 0, len(all))
	for _, srv := range all {
		s := srv
		probe := st.McpProbes[s.Name]
		meta := s.Transport + " · " + s.Exposure
		if probe.Status != "" {
			meta += fmt.Sprintf(" · %s (%d 工具)", probe.Status, len(probe.Tools))
		}
		rows = append(rows, func() {
			row(c, "mcp:"+s.Name, s.Name, meta, func() {
				exp := s.Exposure
				c.Key("mcp-exp:" + s.Name)
				if ui.Select(c, &exp, []string{"codemode", "deferred", "direct", "hidden"}).Width(140).Changed() {
					patchMcp(st, hub, scope, map[string]any{"name": s.Name, "exposure": exp})
				}
				en := s.Enabled
				c.Key("mcp-en:" + s.Name)
				if ui.Switch(c, &en).Changed() {
					patchMcp(st, hub, scope, map[string]any{"name": s.Name, "enabled": en})
				}
			})
		})
	}
	group(c, pal, "MCP 服务器", probeAll, rows, "当前作用域没有配置 MCP 服务器")
}

func patchMcp(st *State, hub *session.Hub, scope string, body map[string]any) {
	body["scope"] = scope
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/mcp/server", body, nil)
		hub.RunUI(func() {
			st.LoadTab(hub, 3)
		})
	}()
}
