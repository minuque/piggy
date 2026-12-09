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

func viewMcp(st *State, hub *session.Hub) {
	ui.Dynamic(func() {
		st.DataRev.Get()
		scope := st.Scope(hub)
		probeAll := func() {
			ui.Button(locales.McpProbeAll()).Key("mcp-probe-all").OnClick(func() {
				go func() {
					ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
					defer cancel()
					var resp gateway.McpProbePayload
					err := hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/mcp/probe", map[string]string{"scope": scope}, &resp)
					hub.RunUI(func() {
						if err != nil {
							st.Toast("settings-mcp-probe", "error", err.Error(), "")
							return
						}
						if resp.Probes != nil {
							st.McpProbes = resp.Probes
							st.bumpData()
						}
					})
				}()
			})
		}

		all := append(append([]gateway.McpServerItem(nil), st.Mcp.Servers...), st.Mcp.Inherited...)
		rows := make([]func(), 0, len(all))
		for _, srv := range all {
			s := srv
			probe := st.McpProbes[s.Name]
			meta := s.Transport + " · " + s.Exposure
			if probe.Status != "" {
				meta += " · " + locales.McpProbeResult(probe.Status, len(probe.Tools))
			}
			rows = append(rows, func() {
				row("mcp:"+s.Name, s.Name, meta, func() {
					exp := ui.NewSignal(s.Exposure)
					ui.Select(exp, []string{"codemode", "deferred", "direct", "hidden"}).
						Key("mcp-exp:" + s.Name).Style(style.Width(140)).OnChange(func() {
						patchMcp(st, hub, scope, map[string]any{"name": s.Name, "exposure": exp.Peek()})
					})
					en := ui.NewSignal(s.Enabled)
					ui.Switch(en, "").Key("mcp-en:" + s.Name).Label(s.Name).OnChange(func() {
						patchMcp(st, hub, scope, map[string]any{"name": s.Name, "enabled": en.Peek()})
					})
				})
			})
		}
		group(locales.McpServers(), probeAll, rows, locales.McpEmpty())
	})
}

func patchMcp(st *State, hub *session.Hub, scope string, body map[string]any) {
	body["scope"] = scope
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/mcp/server", body, nil)
		hub.RunUI(func() {
			if err != nil {
				st.Toast("settings-mcp", "error", err.Error(), "")
			} else {
				st.Toast("settings-mcp", "success", locales.SettingsSaved(), "")
			}
			st.LoadTab(hub, 4)
		})
	}()
}
