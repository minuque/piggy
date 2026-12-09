package settings

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewMcpDetail(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, srv gateway.McpServerItem) {
	mui := st.McpUI
	scope := st.Scope(hub)
	probe := st.McpProbes[srv.Name]
	status := resolveMcpStatus(srv, probe)

	ui.Row().Key("mhead:" + srv.Name).Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Box().Style(
			s.Width(36),
			s.Height(36),
			s.Radius(8),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.NoShrink(true),
		).Children(func() {
			theme.StaticIcon("plug", 18, s.Palette.Text)
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Text(srv.Name).Style(s.FontSize(16), s.FontWeight(600), s.MaxLines(1))
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				if srv.Transport != "" {
					ui.Text(srv.Transport).Style(
						s.FontSize(11.5),
						s.TextColor(s.Palette.TextMuted),
						s.Background(s.Palette.SurfaceHover),
						s.Padding(2, 7),
						s.Radius(999),
					)
				}
				if srv.Override {
					ui.Text(locales.McpOverrideBadge()).Style(
						s.FontSize(11.5),
						s.FontWeight(500),
						s.TextColor(s.Palette.Accent),
						s.Background(s.Palette.Accent.Alpha(0.12)),
						s.Padding(2, 7),
						s.Radius(999),
					)
				}
				ui.Text(status.Label).Style(
					s.FontSize(11.5),
					s.FontWeight(500),
					s.TextColor(status.BadgeFg),
					s.Background(status.BadgeBg),
					s.Padding(2, 8),
					s.Radius(999),
				)
			})
		})
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			ui.Button(func() string {
				if mui.Probing.Get() {
					return locales.McpProbing()
				}
				return locales.McpReprobe()
			}).Key("mcp-reprobe:" + srv.Name).Disabled(mui.Probing.Get).OnClick(func() {
				probeMcpScope(st, hub)
			})
			if srv.Transport == "http" && status.Kind == "connected" {
				ui.Button(locales.McpLogout()).Key("mcp-logout:" + srv.Name).OnClick(func() {
					logoutMcpServer(st, hub, srv.Name)
				})
			}
			en := ui.NewSignal(srv.Enabled)
			ui.Switch(en, "").Key("mcp-en:" + srv.Name).Label(srv.Name).OnChange(func() {
				patchMcp(st, hub, scope, map[string]any{"name": srv.Name, "enabled": en.Peek()}, "")
			})
		})
	})

	ui.Dynamic(func() {
		mui.LoginRev.Get()
		loginActive := mui.Login.Phase != "idle" && mui.Login.ServerName == srv.Name
		if loginActive {
			viewMcpLoginPanel(ts, st, hub, act, mui.Login)
		} else if status.Kind == "needs-auth" {
			ui.Row().Key("mcp-auth-banner:" + srv.Name).Style(
				s.Width(s.Fill),
				s.Padding(12, 14),
				s.Gap(10),
				s.Align(s.Center),
				s.Radius(10),
				s.Background(theme.WarningSolid.Alpha(0.10)),
				s.BorderWidth(1),
				s.BorderColor(theme.WarningSolid.Alpha(0.35)),
			).Children(func() {
				theme.StaticIcon("key-round", 16, theme.WarningSolid)
				ui.Text(locales.McpAuthPrompt()).Style(s.FontSize(12.5), s.TextColor(s.Palette.Text), s.Grow(1))
				ui.PrimaryButton(locales.McpAuthorize()).Key("mcp-auth-btn:" + srv.Name).OnClick(func() {
					startMcpLogin(st, hub, act, srv.Name)
				})
			})
		}
	})

	if status.Kind == "failed" {
		errMsg := probe.Error
		if errMsg == "" {
			errMsg = locales.McpStatusFailed()
		}
		ui.Row().Key("mcp-err-banner:" + srv.Name).Style(
			s.Width(s.Fill),
			s.Padding(12, 14),
			s.Gap(10),
			s.Align(s.Center),
			s.Radius(10),
			s.Background(theme.DangerSubtle),
			s.BorderWidth(1),
			s.BorderColor(theme.DangerSolid.Alpha(0.35)),
		).Children(func() {
			theme.StaticIcon("circle-alert", 16, theme.DangerSolid)
			ui.Text(errMsg).Style(s.Font(ts.MonoFont), s.FontSize(12), s.TextColor(theme.DangerSolid), s.Grow(1))
			ui.Button(locales.CommonRetry()).Key("mcp-retry:" + srv.Name).Disabled(mui.Probing.Get).OnClick(func() {
				probeMcpScope(st, hub)
			})
		})
	}

	ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Segmented(mui.SubTab, locales.McpTabTools(), locales.McpTabConfig()).Key("mcp-subtab:" + srv.Name)
		ui.Spacer()
		delLabel := locales.McpDelete()
		if srv.Override {
			delLabel = locales.McpRemoveOverride()
		}
		ui.Button(delLabel).Key("mcp-del:" + srv.Name).Style(
			s.TextColor(theme.DangerSolid),
			s.BorderColor(theme.DangerSolid.Alpha(0.45)),
		).OnClick(func() {
			mui.DeleteTarget.Set(srv.Name)
			mui.DeleteConfirm.Set(true)
		})
	})

	ui.DynamicOn(mui.SubTab.Get, func(tab int) {
		if tab == 1 {
			viewMcpConfigTab(ts, st, hub, srv)
			return
		}
		viewMcpToolsTab(ts, st, hub, srv, probe, status)
	})
}

func viewMcpLoginPanel(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, login McpLoginState) {
	statusText := login.StatusText
	if statusText == "" {
		statusText = locales.ProviderWaitingAuth()
	}
	statusCol := theme.Cyan
	statusIcon := "circle-dashed"
	if login.Phase == "error" {
		statusText = login.Error
		if statusText == "" {
			statusText = locales.ProviderLoginInterrupted()
		}
		statusCol = theme.DangerSolid
		statusIcon = "circle-alert"
	}
	ui.Column().Key("mcp-login-panel").Style(
		s.Width(s.Fill),
		s.Padding(12, 14),
		s.Gap(10),
		s.Radius(10),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			theme.StaticIcon(statusIcon, 15, statusCol)
			ui.Text(statusText).Style(s.FontSize(13), s.FontWeight(500), s.TextColor(statusCol), s.Grow(1))
			ui.Button(locales.CommonCancel()).Key("mcp-login-cancel").OnClick(func() {
				resetMcpLogin(st, hub)
			})
		})
		if login.Instructions != "" {
			ui.Text(login.Instructions).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		}
		if login.AuthURL != "" && act.OpenExternal != nil {
			u := login.AuthURL
			btn := ui.ButtonBase().Key("mcp-login-open-url").Label(locales.ProviderOpenAuthPage()).Style(
				s.Padding(5, 10),
				s.Radius(6),
				s.Gap(6),
				s.Align(s.Center),
				s.Background(theme.CyanSubtle),
				s.Cursor(s.CursorPointer),
			).OnClick(func() {
				act.OpenExternal(u)
			})
			btn.Children(func() {
				ui.Text(locales.ProviderOpenAuthPage()).Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(theme.Cyan))
				theme.StaticIcon("external-link", 13, theme.Cyan)
			})
		}
		if login.DeviceCode != "" {
			code := login.DeviceCode
			verifyURI := login.VerificationURI
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Padding(6, 10), s.Radius(8), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(theme.BorderSubtle)).Children(func() {
				ui.Text(code).Style(s.Font(ts.MonoFont), s.FontSize(13.5), s.FontWeight(600), s.NoShrink(true))
				if act.CopyText != nil {
					theme.SmallCopyIconButton(func() {
						act.CopyText(code)
					}).Key("mcp-login-copy-code")
				}
				if verifyURI != "" && act.OpenExternal != nil {
					uriBtn := ui.ButtonBase().Key("mcp-login-verify-uri").Label(verifyURI).Style(
						s.Grow(1), s.MinWidth(0), s.Padding(2, 4), s.Cursor(s.CursorPointer),
					).OnClick(func() {
						act.OpenExternal(verifyURI)
					})
					uriBtn.Children(func() {
						ui.Text(verifyURI).Style(s.FontSize(12), s.TextColor(theme.Cyan), s.SingleLine(true))
					})
				}
			})
		}
	})
}

func viewMcpToolsTab(ts *theme.ThemeState, st *State, hub *session.Hub, srv gateway.McpServerItem, probe gateway.McpProbeItem, status mcpStatusInfo) {
	mui := st.McpUI
	scope := st.Scope(hub)
	type expOpt struct {
		Value string
		Title string
		Desc  string
	}
	opts := []expOpt{
		{"codemode", locales.McpExposureCodemode(), locales.McpExposureCodemodeDesc()},
		{"deferred", locales.McpExposureDeferred(), locales.McpExposureDeferredDesc()},
		{"direct", locales.McpExposureDirect(), locales.McpExposureDirectDesc()},
		{"hidden", locales.McpExposureHidden(), locales.McpExposureHiddenDesc()},
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text(locales.McpExposureTitle()).Style(s.FontSize(13), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
		for rowIdx := 0; rowIdx < len(opts); rowIdx += 2 {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				for col := 0; col < 2 && rowIdx+col < len(opts); col++ {
					o := opts[rowIdx+col]
					selected := srv.Exposure == o.Value
					card := ui.ButtonBase().Key("mcp-exp-opt:" + srv.Name + ":" + o.Value).Label(o.Title).Style(
						s.Grow(1),
						s.MinWidth(0),
						s.Padding(10, 12),
						s.Radius(8),
						s.BorderWidth(1),
						s.Cursor(s.CursorPointer),
						s.Background(func() s.Color {
							if selected {
								return theme.SelectedBg
							}
							return theme.SurfaceCard
						}),
						s.BorderColor(func() s.Color {
							if selected {
								return s.Palette.Accent
							}
							return s.Palette.Border
						}),
						s.Hover(s.Background(theme.HoverBg)),
					).OnClick(func() {
						if !selected {
							patchMcp(st, hub, scope, map[string]any{"name": srv.Name, "exposure": o.Value}, "")
						}
					})
					card.Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
								ui.Text(o.Title).Style(s.FontSize(13), s.FontWeight(600), s.TextColor(s.Palette.Text), s.Grow(1))
								if selected {
									theme.StaticIcon("check", 13.5, s.Palette.Accent)
								}
							})
							ui.Text(o.Desc).Style(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
						})
					})
				}
			})
		}
	})

	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(locales.McpToolsTitle()).Style(s.FontSize(13), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
			if len(probe.Tools) > 0 {
				ui.Text(fmt.Sprintf("%d", len(probe.Tools))).Style(
					s.FontSize(11.5),
					s.TextColor(s.Palette.TextMuted),
					s.Background(s.Palette.SurfaceHover),
					s.Padding(1, 7),
					s.Radius(999),
				)
			}
			ui.Spacer()
			if len(probe.Tools) > 0 {
				ui.TextInput(mui.ToolSearch).
					Placeholder(locales.McpToolsSearch()).
					Key("mcp-tools-search:" + srv.Name).
					Label(locales.McpToolsSearch()).
					Style(s.Width(180), s.FontSize(12))
			}
		})

		ui.Column().Style(
			s.Width(s.Fill),
			s.Radius(10),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Overflow(s.Clip),
		).Children(func() {
			if len(probe.Tools) == 0 {
				emptyText := locales.McpToolsEmpty()
				if status.Kind == "needs-auth" {
					emptyText = locales.McpToolsNeedAuth()
				}
				ui.Text(emptyText).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.Padding(16))
				return
			}
			ui.Dynamic(func() {
				q := strings.ToLower(strings.TrimSpace(mui.ToolSearch.Get()))
				matched := make([]gateway.McpToolItem, 0, len(probe.Tools))
				for _, t := range probe.Tools {
					if q == "" || strings.Contains(strings.ToLower(t.Name), q) || strings.Contains(strings.ToLower(t.Description), q) {
						matched = append(matched, t)
					}
				}
				if len(matched) == 0 {
					ui.Text(locales.McpNoMatch(strings.TrimSpace(mui.ToolSearch.Get()))).Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.Padding(16))
					return
				}
				selectLabels := []string{
					locales.McpToolFollowServer(),
					locales.McpExposureCodemode(),
					locales.McpExposureDeferred(),
					locales.McpExposureDirect(),
					locales.McpExposureHidden(),
				}
				labelToVal := map[string]any{
					selectLabels[0]: nil,
					selectLabels[1]: "codemode",
					selectLabels[2]: "deferred",
					selectLabels[3]: "direct",
					selectLabels[4]: "hidden",
				}
				valToLabel := map[string]string{
					"":         selectLabels[0],
					"codemode": selectLabels[1],
					"deferred": selectLabels[2],
					"direct":   selectLabels[3],
					"hidden":   selectLabels[4],
				}
				for i, tool := range matched {
					t := tool
					if i > 0 {
						ui.Box().Style(s.Width(s.Fill), s.Padding(0, 14)).Children(func() { ui.Divider() })
					}
					ui.Row().Key("mcp-tool:" + srv.Name + ":" + t.Name).Style(s.Width(s.Fill), s.Padding(10, 14), s.Gap(12), s.Align(s.Center)).Children(func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
							ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
								ui.Text(t.Name).Style(s.Font(ts.MonoFont), s.FontSize(12.5), s.FontWeight(500), s.SingleLine(true))
								if t.Annotations != nil && t.Annotations.ReadOnlyHint != nil && *t.Annotations.ReadOnlyHint {
									ui.Text(locales.McpToolReadOnly()).Style(
										s.FontSize(10.5),
										s.TextColor(theme.Cyan),
										s.Background(theme.CyanSubtle),
										s.Padding(1, 6),
										s.Radius(4),
										s.NoShrink(true),
									)
								}
								if t.Annotations != nil && t.Annotations.DestructiveHint != nil && *t.Annotations.DestructiveHint {
									ui.Text(locales.McpToolDestructive()).Style(
										s.FontSize(10.5),
										s.TextColor(theme.DangerSolid),
										s.Background(theme.DangerSubtle),
										s.Padding(1, 6),
										s.Radius(4),
										s.NoShrink(true),
									)
								}
							})
							if t.Description != "" {
								ui.Text(t.Description).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
							}
						})
						curExp := toolExposureOf(srv, t.Name)
						curLabel := valToLabel[curExp]
						if curLabel == "" {
							curLabel = selectLabels[0]
						}
						sel := ui.NewSignal(curLabel)
						ui.Select(sel, selectLabels).Key("mcp-tool-exp:" + srv.Name + ":" + t.Name).Label(t.Name).Style(s.Width(132), s.NoShrink(true)).OnChange(func() {
							patchMcp(st, hub, scope, map[string]any{
								"name":         srv.Name,
								"toolExposure": map[string]any{t.Name: labelToVal[sel.Peek()]},
							}, "")
						})
					})
				}
			})
		})
	})
}
