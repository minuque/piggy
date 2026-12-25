package mcp

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewMcpDetail(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, srv gateway.McpServerItem) {
	mui := st.UI
	probe := st.Probes[srv.Name]
	status := resolveMcpStatus(srv, probe)

	ui.Row().Key("mhead:"+srv.Name).Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center)).Children(func() {
		ui.Box().Style(
			s.Width(theme.ControlXL),
			s.Height(theme.ControlXL),
			s.Radius(theme.RadiusMD),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.NoShrink(true),
		).Children(func() {
			theme.StaticIcon("plug", theme.IconXL, s.Palette.Text)
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
				kit.CutTip(ui.Text(srv.Name).Style(theme.Text(theme.TextXL), s.FontWeight(600), s.SingleLine(true), s.MinWidth(0)))
				if srv.Transport != "" {
					mcpTag(srv.Transport, s.Palette.TextMuted, s.Palette.SurfaceHover)
				}
				if srv.Override {
					mcpTag(locales.McpOverrideBadge(), s.Palette.Accent, s.Palette.Accent.Alpha(0.12))
				}
				ui.Dynamic(func() {
					label, fg, bg, dot := status.Label, status.BadgeFg, status.BadgeBg, status.DotCol
					if status.Kind == "not-probed" && mui.Probing.Get() {
						label, fg, bg, dot = locales.McpProbing(), theme.Cyan, theme.CyanSubtle, theme.Cyan
					}
					ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center), s.Padding(theme.SpaceHalf, theme.Space2), s.Radius(theme.RadiusFull), s.Background(bg), s.NoShrink(true)).Children(func() {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(theme.RadiusFull), s.Background(dot))
						ui.Text(label).Style(theme.Text(theme.TextSM), s.FontWeight(500), s.TextColor(fg))
					})
				})
				reprobe := ui.ButtonBase().Key("mcp-reprobe:"+srv.Name).Label(locales.McpReprobe()).Tooltip(locales.McpReprobe()).Disabled(mui.Probing.Get).Style(
					s.Width(theme.ControlSM),
					s.Height(theme.ControlSM),
					s.Radius(theme.RadiusSM),
					s.Justify(s.Center),
					s.Align(s.Center),
					s.Cursor(s.CursorPointer),
					s.NoShrink(true),
					s.Hover(s.Background(theme.HoverBg)),
				).OnClick(func() {
					probeMcpScope(st, hub, true)
				})
				reprobe.Children(func() {
					theme.StaticIconFor(reprobe, "rotate-cw", theme.IconMD, s.Palette.TextMuted, s.Palette.Text)
				})
			})
			if ep := mcpEndpointOf(srv); ep != "" {
				kit.MiddleText(ep, kit.PathTail(ep), func() s.Attr { return s.Of(s.Font(ts.MonoFont()), theme.TextNow(theme.TextSM)) }, s.TextColor(s.Palette.TextMuted))
			}
		})
	})

	ui.Dynamic(func() {
		mui.LoginRev.Get()
		loginActive := mui.Login.Phase != "idle" && mui.Login.ServerName == srv.Name
		if loginActive {
			viewMcpLoginPanel(ts, st, hub, act, mui.Login)
		}
	})

	ui.Row().Style(s.Width(s.Fill), s.BorderWidth(0, 0, 1, 0), s.BorderColor(theme.BorderSubtle)).Children(func() {
		ui.Tabs(mui.SubTab, locales.McpTabTools(), locales.McpTabConfig()).Key("mcp-subtab:" + srv.Name)
	})

	ui.DynamicOn(mui.SubTab.Get, func(tab int) {
		if tab == 1 {
			viewMcpConfigTab(ts, st, hub, srv, status)
			return
		}
		viewMcpToolsTab(ts, st, hub, act, srv, probe, status)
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
		statusCol = s.Palette.Danger
		statusIcon = "circle-alert"
	}
	ui.Column().Key("mcp-login-panel").Style(
		s.Width(s.Fill),
		s.Padding(theme.Space3, theme.Space4),
		s.Gap(theme.Space2),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			theme.StaticIcon(statusIcon, theme.IconMD, statusCol).Style(theme.TextIcon(theme.TextMD))
			ui.Text(statusText).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(statusCol), s.Grow(1))
			kit.SecondaryButton(locales.CommonCancel()).Key("mcp-login-cancel").OnClick(func() {
				resetMcpLogin(st, hub)
			})
		})
		if login.Instructions != "" {
			ui.Text(login.Instructions).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
		}
		if login.AuthURL != "" && act.OpenExternal != nil {
			u := login.AuthURL
			btn := ui.ButtonBase().Key("mcp-login-open-url").Label(locales.ProviderOpenAuthPage()).Style(
				s.Padding(theme.Space1, theme.Space3),
				s.Radius(theme.RadiusSM),
				s.Gap(theme.Space2),
				s.Align(s.Center),
				s.Background(theme.CyanSubtle),
				s.Cursor(s.CursorPointer),
			).OnClick(func() {
				act.OpenExternal(u)
			})
			btn.Children(func() {
				ui.Text(locales.ProviderOpenAuthPage()).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(theme.Cyan))
				theme.StaticIcon("external-link", theme.IconMD, theme.Cyan).Style(theme.TextIcon(theme.TextMD))
			})
		}
		if login.DeviceCode != "" {
			code := login.DeviceCode
			verifyURI := login.VerificationURI
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center), s.Padding(theme.Space2, theme.Space3), s.Radius(theme.RadiusMD), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(theme.BorderSubtle)).Children(func() {
				ui.Text(code).Style(s.Font(ts.MonoFont), theme.Text(theme.TextLG), s.FontWeight(600), s.NoShrink(true))
				if act.CopyText != nil {
					theme.SmallCopyIconButton(func() {
						act.CopyText(code)
					}).Key("mcp-login-copy-code")
				}
				if verifyURI != "" && act.OpenExternal != nil {
					uriBtn := ui.ButtonBase().Key("mcp-login-verify-uri").Label(verifyURI).Style(
						s.Grow(1), s.MinWidth(0), s.Padding(theme.SpaceHalf, theme.Space1), s.Cursor(s.CursorPointer),
					).OnClick(func() {
						act.OpenExternal(verifyURI)
					})
					uriBtn.Children(func() {
						kit.MiddleText(verifyURI, kit.PathTail(verifyURI), func() s.Attr { return theme.TextNow(theme.TextSM) }, s.TextColor(theme.Cyan))
					})
				}
			})
		}
	})
}

func viewMcpToolsTab(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, srv gateway.McpServerItem, probe gateway.McpProbeItem, status mcpStatusInfo) {
	mui := st.UI
	scope := st.Host.Scope(hub)
	type expOpt struct {
		Value string
		Icon  string
		Title string
		Desc  string
	}
	opts := []expOpt{
		{"codemode", "code", locales.McpExposureCodemode(), locales.McpExposureCodemodeDesc()},
		{"deferred", "search", locales.McpExposureDeferred(), locales.McpExposureDeferredDesc()},
		{"direct", "zap", locales.McpExposureDirect(), locales.McpExposureDirectDesc()},
		{"hidden", "eye-off", locales.McpExposureHidden(), locales.McpExposureHiddenDesc()},
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
		ui.Text(locales.McpExposureTitle()).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
		exposure := ui.NewSignal(srv.Exposure)
		ui.RadioGroup(func() {
			for _, o := range opts {
				on := func() bool { return exposure.Get() == o.Value }
				card := ui.RadioBase(exposure, o.Value).Key("mcp-exp-opt:"+srv.Name+":"+o.Value).Label(o.Title).Style(
					s.Width(0),
					s.Grow(1),
					s.Padding(theme.Space2, theme.Space3),
					s.Radius(theme.RadiusMD),
					s.Align(s.Start),
					s.Cursor(s.CursorPointer),
					s.Background(theme.SurfaceCard),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.Hover(s.Background(theme.HoverBg)),
					s.Checked(s.Background(theme.SelectedBg), s.BorderColor(s.Palette.Accent.Alpha(0.55))),
				)
				card.OnChange(func() {
					patchMcp(st, hub, scope, map[string]any{"name": srv.Name, "exposure": exposure.Peek()}, "")
				})
				card.Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
							theme.StaticIcon(o.Icon, theme.IconMD, func() s.Color {
								if on() {
									return s.Palette.Accent
								}
								return s.Palette.TextMuted
							}()).Style(theme.TextIcon(theme.TextMD))
							kit.CutTip(ui.Text(o.Title).Style(s.Grow(1), s.MinWidth(0), theme.Text(theme.TextMD), s.FontWeight(500), s.SingleLine(true), s.TextColor(func() s.Color {
								if on() {
									return s.Palette.Text
								}
								return s.Palette.TextMuted
							})))
							ui.Show(on, func() {
								theme.StaticIcon("circle-check", theme.IconMD, s.Palette.Accent).Style(theme.TextIcon(theme.TextMD))
							})
						})
						ui.Text(o.Desc).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
					})
				})
			}
		}).Label(locales.McpExposureTitle()).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Stretch))
	})

	overridden := 0
	for _, t := range probe.Tools {
		if toolExposureOf(srv, t.Name) != "" {
			overridden++
		}
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			ui.Text(locales.McpToolsTitle()).Style(theme.Text(theme.TextMD), s.FontWeight(500), s.TextColor(s.Palette.TextMuted))
			if len(probe.Tools) > 0 {
				mcpTag(fmt.Sprintf("%d", len(probe.Tools)), s.Palette.TextMuted, s.Palette.SurfaceHover)
				ui.Segmented(mui.ToolFilter, locales.McpToolsFilterAll(), locales.McpToolsFilterOverridden(fmt.Sprint(overridden))).
					Key("mcp-tools-filter:" + srv.Name).
					Label(locales.McpToolsTitle()).
					Style(theme.Text(theme.TextSM))
			}
			ui.Spacer()
			if len(probe.Tools) > 0 {
				ui.SearchField(mui.ToolSearch).
					Placeholder(locales.McpToolsSearch()).
					Key("mcp-tools-search:"+srv.Name).
					Label(locales.McpToolsSearch()).
					Style(s.Width(200), s.MinHeight(theme.ControlMD), s.Padding(theme.Space1, theme.Space6, theme.Space1, theme.Space7), s.Radius(theme.RadiusSM), s.Background(theme.SurfaceCard), theme.Text(theme.TextSM))
			}
		})

		ui.Column().Style(
			s.Width(s.Fill),
			s.Radius(theme.RadiusLG),
			s.Background(theme.SurfaceCard),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Overflow(s.Clip),
			s.Opacity(func() float32 {
				if status.Kind == "disabled" {
					return 0.6
				}
				return 1
			}()),
		).Children(func() {
			if len(probe.Tools) == 0 {
				ui.Dynamic(func() {
					switch {
					case status.Kind == "needs-auth":
						wf := theme.WireframeLocked
						kit.EmptyState(kit.EmptyStateSpec{
							Key:         "mcp-auth-empty:" + srv.Name,
							Size:        kit.EmptyPage,
							Kind:        kit.EmptyNoAccess,
							Wireframe:   &wf,
							CompactPage: true,
							Title:       locales.EmptyMcpAuthTitle(srv.Name),
							Description: locales.EmptyMcpAuthDesc(),
							Primary: &kit.EmptyAction{
								Label: locales.McpAuthorize(),
								Key:   "mcp-auth-btn:" + srv.Name,
								OnClick: func() {
									startMcpLogin(st, hub, act, srv.Name)
								},
							},
							Secondary: &kit.EmptyAction{
								Label:   locales.EmptyMcpViewConfig(),
								Key:     "mcp-auth-config:" + srv.Name,
								OnClick: func() { mui.SubTab.Set(1) },
							},
						})
					case status.Kind == "failed":
						kit.EmptyState(kit.EmptyStateSpec{
							Key:         "mcp-failed-empty:" + srv.Name,
							Size:        kit.EmptyPage,
							Kind:        kit.EmptyFailed,
							Icon:        "circle-alert",
							CompactPage: true,
							Title:       locales.EmptyMcpProbeFailed(),
							Description: kit.FriendlyErrorDesc(probe.Error, locales.McpStatusFailed()),
							Detail:      probe.Error,
							DetailLabel: locales.EmptyDetails(),
							Primary: &kit.EmptyAction{
								Label: locales.CommonRetry(),
								Key:   "mcp-retry:" + srv.Name,
								Retry: true,
								Busy:  mui.Probing.Get,
								OnClick: func() {
									probeMcpScope(st, hub, true)
								},
							},
						})
					case status.Kind == "not-probed" && mui.Probing.Get():
						kit.Skeleton(kit.SkeletonCompactCard)
					default:
						title := locales.EmptyMcpToolsNotProbed()
						btnLabel := locales.EmptyMcpProbeNow()
						if status.Kind == "connected" {
							title = locales.EmptyMcpToolsZero()
							btnLabel = locales.McpReprobe()
						}
						ui.Box().Style(s.Width(s.Fill), s.Padding(theme.Space2)).Children(func() {
							kit.EmptyState(kit.EmptyStateSpec{
								Size:  kit.EmptyCard,
								Kind:  kit.EmptyFirstUse,
								Icon:  "wrench",
								Title: title,
								Primary: &kit.EmptyAction{
									Label: btnLabel,
									Key:   "mcp-probe-empty:" + srv.Name,
									Retry: true,
									Busy:  mui.Probing.Get,
									OnClick: func() {
										probeMcpScope(st, hub, true)
									},
								},
							})
						})
					}
				})
				return
			}
			ui.Dynamic(func() {
				q := strings.ToLower(strings.TrimSpace(mui.ToolSearch.Get()))
				onlyOverridden := mui.ToolFilter.Get() == 1
				matched := make([]gateway.McpToolItem, 0, len(probe.Tools))
				for _, t := range probe.Tools {
					if onlyOverridden && toolExposureOf(srv, t.Name) == "" {
						continue
					}
					if q == "" || strings.Contains(strings.ToLower(t.Name), q) || strings.Contains(strings.ToLower(t.Description), q) {
						matched = append(matched, t)
					}
				}
				if len(matched) == 0 {
					rawQ := strings.TrimSpace(mui.ToolSearch.Get())
					if rawQ != "" {
						kit.NoResults(kit.NoResultsSpec{
							Key:      "mcp-tools-no-match:" + srv.Name,
							Title:    locales.EmptyMcpToolsNoMatch(rawQ),
							ClearKey: "mcp-tools-clear:" + srv.Name,
							OnClear:  func() { mui.ToolSearch.Set("") },
						})
						return
					}
					kit.EmptyState(kit.EmptyStateSpec{
						Size:         kit.EmptyRow,
						Kind:         kit.EmptyNoResults,
						Title:        locales.EmptyMcpToolsNoOverridden(),
						LiveAnnounce: true,
						Primary: &kit.EmptyAction{
							Label: locales.EmptyViewAll(),
							Key:   "mcp-tools-clear:" + srv.Name,
							OnClick: func() {
								mui.ToolSearch.Set("")
								mui.ToolFilter.Set(0)
							},
						},
					})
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
				ui.List(matched, func(t gateway.McpToolItem) string { return srv.Name + ":" + t.Name }, func(t gateway.McpToolItem, r ui.ListRow) {
					ui.Show(func() bool { return r.Index() > 0 }, func() { ui.Divider() })
					ui.Row().Key("mcp-tool:"+srv.Name+":"+t.Name).Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space4), s.Gap(theme.Space3), s.Align(s.Center)).Children(func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
							ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.MinWidth(0)).Children(func() {
								ui.Row().Style(s.MinWidth(0)).Children(func() {
									if prefix, action, ok := strings.Cut(t.Name, "__"); ok {
										kit.CutTip(ui.Text(prefix+"__").Style(s.Font(ts.MonoFont), theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoShrink(true)))
										kit.CutTip(ui.Text(action).Style(s.Font(ts.MonoFont), theme.Text(theme.TextMD), s.FontWeight(500), s.SingleLine(true), s.MinWidth(0)))
									} else {
										kit.CutTip(ui.Text(t.Name).Style(s.Font(ts.MonoFont), theme.Text(theme.TextMD), s.FontWeight(500), s.SingleLine(true), s.MinWidth(0)))
									}
								})
								if t.Annotations != nil && t.Annotations.ReadOnlyHint != nil && *t.Annotations.ReadOnlyHint {
									mcpTag(locales.McpToolReadOnly(), theme.Cyan, theme.CyanSubtle)
								}
								if t.Annotations != nil && t.Annotations.DestructiveHint != nil && *t.Annotations.DestructiveHint {
									mcpTag(locales.McpToolDestructive(), s.Palette.Danger, theme.DangerSubtle)
								}
							})
							if t.Description != "" {
								ui.Text(t.Description).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true)).Tooltip(t.Description)
							}
						})
						curExp := toolExposureOf(srv, t.Name)
						curLabel := valToLabel[curExp]
						if curLabel == "" {
							curLabel = selectLabels[0]
						}
						sel := ui.NewSignal(curLabel)
						selStyle := []s.Attr{s.Width(124), s.NoShrink(true)}
						if curExp != "" {
							selStyle = append(selStyle, s.TextColor(s.Palette.Accent))
						}
						ui.Select(sel, selectLabels).Key("mcp-tool-exp:" + srv.Name + ":" + t.Name).Label(t.Name).Style(selStyle...).OnChange(func() {
							patchMcp(st, hub, scope, map[string]any{
								"name":         srv.Name,
								"toolExposure": map[string]any{t.Name: labelToVal[sel.Peek()]},
							}, "")
						})
					})
				}).
					EstimatedRowHeight(mcpToolRowHeight).
					MadeWhileShown(func(gateway.McpToolItem) bool { return true }).
					Label(locales.McpToolsTitle()).
					Style(s.Width(s.Fill), s.Padding(0))
			})
		})
	})
}

const mcpToolRowHeight = 56

func mcpEndpointOf(srv gateway.McpServerItem) string {
	if u := stringField(srv.Config, "url"); u != "" {
		return u
	}
	cmd := stringField(srv.Config, "command")
	if cmd == "" {
		return ""
	}
	if args := joinStringSlice(srv.Config["args"]); args != "" {
		return cmd + " " + strings.ReplaceAll(args, "\n", " ")
	}
	return cmd
}
