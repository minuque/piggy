package mcp

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewMcpConfigTab(ts *theme.ThemeState, st *State, hub *session.Hub, srv gateway.McpServerItem, status mcpStatusInfo) {
	mui := st.UI
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Segmented(mui.ConfigMode, locales.McpModeForm(), locales.McpModeJson()).Key("mcp-cfg-mode:" + srv.Name)
		})
		ui.DynamicOn(mui.ConfigMode.Get, func(mode int) {
			if mode == 1 {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Padding(theme.Space3, theme.Space4),
					s.Gap(theme.Space2),
					s.Radius(theme.RadiusLG),
					s.Background(theme.SurfaceCard),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
				).Children(func() {
					kit.TextArea(mui.DraftJSON).Key("mcp-cfg-json:"+srv.Name).Style(s.Width(s.Fill), s.MinHeight(180), s.Font(ts.MonoFont), theme.Text(theme.TextMD))
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(theme.Space2)).Children(func() {
						kit.PrimaryButton(locales.CommonSave()).Key("mcp-cfg-json-save:" + srv.Name).Disabled(mui.Saving.Get).OnClick(func() {
							entries, err := parseMcpJsonEntries(mui.DraftJSON.Peek(), srv.Name)
							if err != nil {
								st.Toast("settings-mcp", "error", locales.McpJsonInvalid(err.Error()), "")
								return
							}
							prev := ""
							if len(entries) == 1 {
								prev = srv.Name
							}
							saveMcpEntries(st, hub, entries, prev, true)
						})
					})
				})
				return
			}
			viewMcpFormCard(ts, mui, "edit:"+srv.Name, func() {
				name := strings.TrimSpace(mui.DraftName.Peek())
				if name == "" {
					st.Toast("settings-mcp", "error", locales.ProviderRequiredFields(), "")
					return
				}
				cfg := buildMcpFormConfig(mui, srv.Config)
				saveMcpEntries(st, hub, []parsedMcpEntry{{Name: name, Config: cfg}}, srv.Name, true)
			}, nil)
		})
		delLabel, delDesc := locales.McpDelete(), locales.McpDeleteDesc()
		if srv.Override {
			delLabel, delDesc = locales.McpRemoveOverride(), locales.McpRemoveOverrideDesc()
		}
		ui.Column().Style(
			s.Width(s.Fill),
			s.Margin(theme.Space2, 0, 0, 0),
			s.Radius(theme.RadiusLG),
			s.BorderWidth(1),
			s.BorderColor(theme.Line(s.Palette.Danger)),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4, theme.Space1, theme.Space4), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				theme.StaticIcon("triangle-alert", theme.IconMD, s.Palette.Danger).Style(theme.TextIcon(theme.TextMD))
				ui.Text(locales.McpDangerTitle()).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium))
			})
			if srv.Transport == "http" && status.Kind == "connected" {
				shared.Row("mcp-logout-row:"+srv.Name, locales.McpLogout(), locales.McpLogoutDesc(), func() {
					kit.SecondaryButton(locales.McpLogout()).Key("mcp-logout:" + srv.Name).OnClick(func() {
						logoutMcpServer(st, hub, srv.Name)
					})
				})
				ui.Box().Style(s.Width(s.Fill), s.Padding(0, theme.Space4)).Children(func() { ui.Divider() })
			}
			shared.Row("mcp-del-row:"+srv.Name, delLabel, delDesc, func() {
				kit.DangerButton(delLabel).Key("mcp-del:" + srv.Name).OnClick(func() {
					mui.DeleteTarget.Set(srv.Name)
					mui.DeleteConfirm.Set(true)
				})
			})
		})
	})
}

func viewMcpCreate(ts *theme.ThemeState, st *State, hub *session.Hub) {
	mui := st.UI
	cancelFn := func() {
		mui.Creating.Set(false)
		syncMcpSelection(st)
	}
	ui.Column().Key("mcp-create-view").Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			ui.Text(locales.McpAddTitle()).Style(theme.Text(theme.TextXL), s.FontWeight(theme.WeightSemibold), s.Grow(1))
			ui.Segmented(mui.CreateMode, locales.McpModeJson(), locales.McpModeForm()).Key("mcp-create-mode")
		})
		ui.DynamicOn(mui.CreateMode.Get, func(mode int) {
			if mode == 1 {
				viewMcpFormCard(ts, mui, "create", func() {
					name := strings.TrimSpace(mui.DraftName.Peek())
					if name == "" {
						st.Toast("settings-mcp", "error", locales.ProviderRequiredFields(), "")
						return
					}
					cfg := buildMcpFormConfig(mui, nil)
					saveMcpEntries(st, hub, []parsedMcpEntry{{Name: name, Config: cfg}}, "", false)
				}, cancelFn)
				return
			}
			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(theme.Space3, theme.Space4),
				s.Gap(theme.Space2),
				s.Radius(theme.RadiusLG),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Text(locales.McpJsonHint()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
				kit.TextArea(mui.CreateJSON).Key("mcp-create-json").Style(s.Width(s.Fill), s.MinHeight(190), s.Font(ts.MonoFont), theme.Text(theme.TextMD))
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(theme.Space2)).Children(func() {
					kit.SecondaryButton(locales.CommonCancel()).Key("mcp-create-cancel").OnClick(cancelFn)
					kit.PrimaryButton(locales.CommonSave()).Key("mcp-create-save").Disabled(mui.Saving.Get).OnClick(func() {
						entries, err := parseMcpJsonEntries(mui.CreateJSON.Peek(), "")
						if err != nil {
							st.Toast("settings-mcp", "error", locales.McpJsonInvalid(err.Error()), "")
							return
						}
						saveMcpEntries(st, hub, entries, "", false)
					})
				})
			})
		})
	})
}

func viewMcpFormCard(ts *theme.ThemeState, mui *UIState, keyPrefix string, onSave, onCancel func()) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(theme.Space3, theme.Space4),
		s.Gap(theme.Space3),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
			shared.LabeledInput(locales.McpServerName(), mui.DraftName, "linear", keyPrefix+":name", false, false)
			ui.Column().Style(s.Width(140), s.Gap(theme.Space1), s.NoShrink(true)).Children(func() {
				ui.Text(locales.McpTransport()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
				kit.Select(mui.DraftTransport, []string{"http", "stdio"}).Key(keyPrefix + ":transport").Label(locales.McpTransport()).Style(s.Width(s.Fill))
			})
		})
		ui.DynamicOn(mui.DraftTransport.Get, func(tr string) {
			if tr == "stdio" {
				shared.LabeledInput(locales.McpCommand(), mui.DraftCommand, "npx", keyPrefix+":cmd", false, false)
				ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
					ui.Text(locales.McpArgs()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
					kit.TextArea(mui.DraftArgs).Placeholder("-y\n@modelcontextprotocol/server-github").Key(keyPrefix+":args").Style(s.Width(s.Fill), s.MinHeight(64), s.Font(ts.MonoFont), theme.Text(theme.TextSM))
				})
				ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
					ui.Text(locales.McpEnv()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
					kit.TextArea(mui.DraftEnv).Placeholder("API_TOKEN=xxx").Key(keyPrefix+":env").Style(s.Width(s.Fill), s.MinHeight(64), s.Font(ts.MonoFont), theme.Text(theme.TextSM))
				})
				return
			}
			shared.LabeledInput(locales.McpUrl(), mui.DraftURL, "https://mcp.example.com/mcp", keyPrefix+":url", false, false)
			ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space1)).Children(func() {
				ui.Text(locales.McpHeaders()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
				kit.TextArea(mui.DraftHeaders).Placeholder("Authorization: Bearer xxx").Key(keyPrefix+":headers").Style(s.Width(s.Fill), s.MinHeight(64), s.Font(ts.MonoFont), theme.Text(theme.TextSM))
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(theme.Space2)).Children(func() {
			if onCancel != nil {
				kit.SecondaryButton(locales.CommonCancel()).Key(keyPrefix + ":cancel").OnClick(onCancel)
			}
			kit.PrimaryButton(locales.CommonSave()).Key(keyPrefix + ":save").Disabled(mui.Saving.Get).OnClick(onSave)
		})
	})
}

func viewMcpInherited(st *State, hub *session.Hub, srv gateway.McpServerItem) {
	status := resolveMcpStatus(srv, st.Probes[srv.Name])
	scope := st.Host.Scope(hub)
	ui.Column().Key("mcp-inherited:"+srv.Name).Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center)).Children(func() {
			ui.Box().Style(
				s.Width(theme.ControlXL), s.Height(theme.ControlXL), s.Radius(theme.RadiusMD), s.Background(theme.SurfaceCard),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Justify(s.Center), s.Align(s.Center), s.NoShrink(true),
			).Children(func() {
				theme.StaticIcon("plug", theme.IconXL, s.Palette.TextMuted)
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
				kit.CutTip(ui.Text(srv.Name).Style(theme.Text(theme.TextXL), s.FontWeight(theme.WeightSemibold), s.MaxLines(1)))
				ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
					ui.Text(locales.McpGroupInherited()).Style(
						theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.Background(s.Palette.SurfaceHover), s.Padding(theme.SpaceHalf, theme.Space2), s.Radius(theme.RadiusFull),
					)
					ui.Text(status.Label).Style(
						theme.Text(theme.TextSM), s.FontWeight(theme.WeightMedium), s.TextColor(status.BadgeFg), s.Background(status.BadgeBg), s.Padding(theme.SpaceHalf, theme.Space2), s.Radius(theme.RadiusFull),
					)
				})
			})
		})
		ui.Column().Style(
			s.Width(s.Fill), s.Padding(theme.Space4), s.Gap(theme.Space3), s.Radius(theme.RadiusLG),
			s.Background(theme.SurfaceCard), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				theme.StaticIcon("info", theme.IconMD, s.Palette.TextMuted).Style(theme.TextIcon(theme.TextMD))
				ui.Text(locales.McpInheritedInfo()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.Text), s.Grow(1))
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Justify(s.End)).Children(func() {
				kit.SecondaryButton(locales.McpEditGlobal()).Key("mcp-edit-global:" + srv.Name).OnClick(func() {
					st.UI.SelectedName.Set(srv.Name)
					st.UI.SelectedKind.Set("own")
					st.SelectScope(hub, "")
				})
				kit.PrimaryButton(locales.McpCreateOverride()).Key("mcp-create-override:" + srv.Name).OnClick(func() {
					st.UI.SelectedName.Set(srv.Name)
					st.UI.SelectedKind.Set("own")
					patchMcp(st, hub, scope, map[string]any{
						"name":           srv.Name,
						"enabled":        srv.Enabled,
						"exposure":       srv.Exposure,
						"createOverride": true,
					}, locales.McpOverrideCreated(srv.Name))
				})
			})
		})
	})
}

func viewMcpInvalid(ts *theme.ThemeState, st *State, act Actions, inv gateway.McpInvalidEntry) {
	ui.Column().Key("mcp-invalid:"+inv.Name).Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			ui.Text(inv.Name).Style(theme.Text(theme.TextXL), s.FontWeight(theme.WeightSemibold))
			ui.Text(locales.McpInvalidBadge()).Style(
				theme.Text(theme.TextSM), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.Danger), s.Background(theme.DangerSubtle), s.Padding(theme.SpaceHalf, theme.Space2), s.Radius(theme.RadiusFull),
			)
		})
		ui.Column().Style(
			s.Width(s.Fill), s.Padding(theme.Space4), s.Gap(theme.Space2), s.Radius(theme.RadiusLG),
			s.Background(theme.DangerSubtle), s.BorderWidth(1), s.BorderColor(theme.Line(s.Palette.Danger)),
		).Children(func() {
			ui.Text(inv.Message).Style(s.Font(ts.MonoFont), theme.Text(theme.TextMD), s.TextColor(s.Palette.Danger))
			ui.Text(locales.McpInvalidHint()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted))
			if st.Scope.File != "" && act.OpenPath != nil {
				filePath := st.Scope.File
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					kit.SecondaryButton(locales.CommonOpenFile()).Key("mcp-invalid-open-file").OnClick(func() {
						act.OpenPath(filePath)
					})
				})
			}
		})
	})
}

func ViewDeleteConfirm(st *State, hub *session.Hub) {
	mui := st.UI
	kit.DangerConfirm(
		mui.DeleteConfirm,
		func() string { return locales.McpDeleteTitle(mui.DeleteTarget.Get()) },
		func() string { return locales.McpDeleteBody(mui.DeleteTarget.Get(), st.Scope.File) },
		locales.CommonCancel(), nil,
		locales.CommonDelete(),
		func() {
			deleteMcpServer(st, hub, mui.DeleteTarget.Peek())
		},
	)
}
