package settings

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type mcpStatusInfo struct {
	Kind    string
	Label   string
	DotCol  s.Color
	BadgeBg s.Color
	BadgeFg s.Color
}

func resolveMcpStatus(srv gateway.McpServerItem, probe gateway.McpProbeItem) mcpStatusInfo {
	if !srv.Enabled || probe.Status == "disabled" {
		return mcpStatusInfo{
			Kind:    "disabled",
			Label:   locales.McpStatusDisabled(),
			DotCol:  s.Palette.TextMuted.Alpha(0.55),
			BadgeBg: s.Palette.SurfaceHover,
			BadgeFg: s.Palette.TextMuted,
		}
	}
	switch probe.Status {
	case "connected", "ok":
		return mcpStatusInfo{
			Kind:    "connected",
			Label:   locales.McpStatusConnected(len(probe.Tools)),
			DotCol:  s.Palette.Success,
			BadgeBg: theme.SuccessSubtle,
			BadgeFg: s.Palette.Success,
		}
	case "needs-auth":
		return mcpStatusInfo{
			Kind:    "needs-auth",
			Label:   locales.McpStatusNeedsAuth(),
			DotCol:  theme.WarningSolid,
			BadgeBg: theme.WarningSolid.Alpha(0.12),
			BadgeFg: theme.WarningSolid,
		}
	case "failed", "error":
		return mcpStatusInfo{
			Kind:    "failed",
			Label:   locales.McpStatusFailed(),
			DotCol:  theme.DangerSolid,
			BadgeBg: theme.DangerSubtle,
			BadgeFg: theme.DangerSolid,
		}
	default:
		return mcpStatusInfo{
			Kind:    "not-probed",
			Label:   locales.McpStatusNotProbed(),
			DotCol:  s.Palette.TextMuted.Alpha(0.55),
			BadgeBg: s.Palette.SurfaceHover,
			BadgeFg: s.Palette.TextMuted,
		}
	}
}

func viewMcp(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	mui := st.McpUI
	ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Gap(14), s.Align(s.Stretch)).Children(func() {
		viewMcpRail(st, hub, act)
		ui.ScrollView().Key("mcp-inspector-scroll").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(2, 4, 24, 2), s.Gap(16)).Children(func() {
				ui.Dynamic(func() {
					st.DataRev.Get()
					if mui.Creating.Get() {
						viewMcpCreate(ts, st, hub)
						return
					}
					selName := mui.SelectedName.Get()
					selKind := mui.SelectedKind.Get()
					switch selKind {
					case "own":
						if srv := findMcpServer(st.Mcp.Servers, selName); srv != nil {
							if mui.DraftSourceName != srv.Name {
								loadMcpDraft(mui, *srv)
							}
							viewMcpDetail(ts, st, hub, act, *srv)
							return
						}
					case "inherited":
						if srv := findMcpServer(st.Mcp.Inherited, selName); srv != nil {
							viewMcpInherited(st, hub, *srv)
							return
						}
					case "invalid":
						if inv := findMcpInvalid(st.Mcp.Invalid, selName); inv != nil {
							viewMcpInvalid(ts, st, act, *inv)
							return
						}
					}
					if len(st.Mcp.Servers) > 0 {
						srv := st.Mcp.Servers[0]
						if mui.DraftSourceName != srv.Name {
							loadMcpDraft(mui, srv)
						}
						viewMcpDetail(ts, st, hub, act, srv)
						return
					}
					if len(st.Mcp.Inherited) > 0 {
						viewMcpInherited(st, hub, st.Mcp.Inherited[0])
						return
					}
					if len(st.Mcp.Invalid) > 0 {
						viewMcpInvalid(ts, st, act, st.Mcp.Invalid[0])
						return
					}
					viewMcpEmptyState(st, hub)
				})
			})
		})
	})
}

func viewMcpRail(st *State, hub *session.Hub, act Actions) {
	mui := st.McpUI
	ui.Column().Key("mcp-rail").Style(
		s.Width(220),
		s.Height(s.Fill),
		s.Radius(10),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
		s.NoShrink(true),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(8, 10), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Text(locales.McpServers()).Style(s.FontSize(12.5), s.FontWeight(600), s.TextColor(s.Palette.Text), s.Grow(1), s.SingleLine(true))
			ui.Dynamic(func() {
				st.DataRev.Get()
				if st.Mcp.File != "" && act.OpenPath != nil {
					filePath := st.Mcp.File
					openBtn := ui.ButtonBase().Key("mcp-open-file").Label(locales.CommonOpenFile()).Tooltip(filePath).Style(
						s.Width(24),
						s.Height(24),
						s.Radius(6),
						s.Justify(s.Center),
						s.Align(s.Center),
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(theme.HoverBg)),
					).OnClick(func() {
						act.OpenPath(filePath)
					})
					openBtn.Children(func() {
						theme.StaticIcon("file-code", 13.5, s.Palette.TextMuted)
					})
				}
			})
		})
		ui.Divider()
		ui.Row().Style(s.Width(s.Fill), s.Padding(7, 10), s.Gap(6), s.Align(s.Center)).Children(func() {
			theme.StaticIcon("search", 13.5, s.Palette.TextMuted)
			ui.TextInput(mui.Search).
				Placeholder(locales.McpSearch()).
				Key("mcp-search").
				Label(locales.McpSearch()).
				Style(
					s.Grow(1),
					s.MinWidth(0),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
					s.Background(s.Transparent),
					s.Padding(2, 0),
					s.FontSize(12.5),
				)
			ui.Show(func() bool { return strings.TrimSpace(mui.Search.Get()) != "" }, func() {
				clearBtn := ui.ButtonBase().Key("mcp-search-clear").Label(locales.CommonClearSearch()).Style(
					s.Width(20),
					s.Height(20),
					s.Radius(10),
					s.Justify(s.Center),
					s.Align(s.Center),
					s.Hover(s.Background(theme.HoverBg)),
				).OnClick(func() {
					mui.Search.Set("")
				})
				clearBtn.Children(func() {
					theme.StaticIcon("x", 12, s.Palette.TextMuted)
				})
			})
		})
		ui.Divider()
		ui.ScrollView().Key("mcp-rail-scroll").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(6), s.Gap(2)).Children(func() {
				ui.Dynamic(func() {
					st.DataRev.Get()
					q := strings.ToLower(strings.TrimSpace(mui.Search.Get()))
					own := filterMcpServers(st.Mcp.Servers, q)
					inherited := filterMcpServers(st.Mcp.Inherited, q)
					invalid := filterMcpInvalid(st.Mcp.Invalid, q)
					totalRaw := len(st.Mcp.Servers) + len(st.Mcp.Inherited) + len(st.Mcp.Invalid)
					totalFiltered := len(own) + len(inherited) + len(invalid)
					if totalRaw > 0 && totalFiltered == 0 {
						ui.Text(locales.McpNoMatch(strings.TrimSpace(mui.Search.Get()))).Style(
							s.FontSize(12),
							s.TextColor(s.Palette.TextMuted),
							s.Padding(10, 8),
						)
						return
					}
					groupIdx := 0
					if len(own) > 0 {
						mcpRailHeader(locales.McpGroupOwn(), groupIdx > 0)
						groupIdx++
						for _, item := range own {
							viewMcpRailRow(st, hub, item, "own")
						}
					}
					if len(inherited) > 0 {
						mcpRailHeader(locales.McpGroupInherited(), groupIdx > 0)
						groupIdx++
						for _, item := range inherited {
							viewMcpRailRow(st, hub, item, "inherited")
						}
					}
					if len(invalid) > 0 {
						mcpRailHeader(locales.McpGroupInvalid(), groupIdx > 0)
						for _, item := range invalid {
							viewMcpInvalidRailRow(st, hub, item)
						}
					}
				})
			})
		})
		ui.Divider()
		ui.Row().Style(s.Width(s.Fill), s.Padding(6), s.Gap(6), s.Align(s.Center)).Children(func() {
			addBtn := ui.ButtonBase().Key("mcp-add").Label(locales.McpAdd()).Style(
				s.Grow(1),
				s.Padding(6, 8),
				s.Radius(6),
				s.Gap(5),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(theme.HoverBg)),
				s.Background(func() s.Color {
					if mui.Creating.Get() {
						return theme.SelectedBg
					}
					return s.Transparent
				}),
			).OnClick(func() {
				resetMcpLogin(st, hub)
				clearMcpCreateDraft(mui)
				mui.CreateMode.Set(0)
				mui.Creating.Set(true)
			})
			addBtn.Children(func() {
				theme.StaticIcon("plus", 13, s.Palette.Text)
				ui.Text(locales.McpAdd()).Style(s.FontSize(12.5), s.FontWeight(500), s.TextColor(s.Palette.Text))
			})
			probeBtn := ui.ButtonBase().Key("mcp-probe-all").Label(locales.McpProbeAll()).Disabled(mui.Probing.Get).Style(
				s.Padding(6, 8),
				s.Radius(6),
				s.Gap(5),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(theme.HoverBg)),
				s.NoShrink(true),
			).OnClick(func() {
				probeMcpScope(st, hub)
			})
			probeBtn.Children(func() {
				theme.StaticIcon("rotate-cw", 12.5, s.Palette.TextMuted)
				ui.Text(func() string {
					if mui.Probing.Get() {
						return locales.McpProbing()
					}
					return locales.McpProbe()
				}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		})
	})
}

func mcpRailHeader(title string, spaced bool) {
	topPad := float32(4)
	if spaced {
		topPad = 10
	}
	ui.Text(title).Style(
		s.FontSize(11.5),
		s.FontWeight(600),
		s.TextColor(s.Palette.TextMuted),
		s.Padding(topPad, 8, 4, 8),
	)
}

func viewMcpRailRow(st *State, hub *session.Hub, srv gateway.McpServerItem, kind string) {
	mui := st.McpUI
	status := resolveMcpStatus(srv, st.McpProbes[srv.Name])
	isActive := func() bool {
		return !mui.Creating.Get() && mui.SelectedKind.Get() == kind && mui.SelectedName.Get() == srv.Name
	}
	btn := ui.ButtonBase().Key("mrail:" + kind + ":" + srv.Name).Label(srv.Name).Style(
		s.Width(s.Fill),
		s.Padding(7, 8),
		s.Radius(6),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
		s.Background(func() s.Color {
			if isActive() {
				return theme.SelectedBg
			}
			return s.Transparent
		}),
	).OnClick(func() {
		resetMcpLogin(st, hub)
		mui.Creating.Set(false)
		mui.ToolSearch.Set("")
		mui.SelectedName.Set(srv.Name)
		mui.SelectedKind.Set(kind)
		if kind == "own" {
			loadMcpDraft(mui, srv)
		}
	})
	btn.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(7), s.Align(s.Center)).Children(func() {
			ui.Box().Style(
				s.Width(7),
				s.Height(7),
				s.Radius(4),
				s.Background(status.DotCol),
				s.NoShrink(true),
			)
			ui.Text(srv.Name).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.FontSize(13),
				s.SingleLine(true),
				s.FontWeight(func() s.Weight {
					if isActive() {
						return s.Medium
					}
					return s.Regular
				}),
				s.TextColor(func() s.Color {
					if isActive() {
						return s.Palette.Text
					}
					return s.Palette.TextMuted
				}),
			)
			if srv.Override {
				ui.Text(locales.McpOverrideBadge()).Style(
					s.FontSize(10.5),
					s.TextColor(s.Palette.Accent),
					s.Background(s.Palette.Accent.Alpha(0.12)),
					s.Padding(1, 5),
					s.Radius(4),
					s.NoShrink(true),
				)
			} else if srv.Transport != "" {
				ui.Text(srv.Transport).Style(
					s.FontSize(10.5),
					s.TextColor(s.Palette.TextMuted),
					s.Background(s.Palette.SurfaceHover),
					s.Padding(1, 5),
					s.Radius(4),
					s.NoShrink(true),
				)
			}
		})
	})
}

func viewMcpInvalidRailRow(st *State, hub *session.Hub, inv gateway.McpInvalidEntry) {
	mui := st.McpUI
	isActive := func() bool {
		return !mui.Creating.Get() && mui.SelectedKind.Get() == "invalid" && mui.SelectedName.Get() == inv.Name
	}
	btn := ui.ButtonBase().Key("mrail:invalid:" + inv.Name).Label(inv.Name).Style(
		s.Width(s.Fill),
		s.Padding(7, 8),
		s.Radius(6),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
		s.Background(func() s.Color {
			if isActive() {
				return theme.SelectedBg
			}
			return s.Transparent
		}),
	).OnClick(func() {
		resetMcpLogin(st, hub)
		mui.Creating.Set(false)
		mui.SelectedName.Set(inv.Name)
		mui.SelectedKind.Set("invalid")
	})
	btn.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(7), s.Align(s.Center)).Children(func() {
			theme.StaticIcon("triangle-alert", 12, theme.DangerSolid)
			ui.Text(inv.Name).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.FontSize(13),
				s.SingleLine(true),
				s.TextColor(theme.DangerSolid),
			)
			ui.Text(locales.McpInvalidBadge()).Style(
				s.FontSize(10.5),
				s.TextColor(theme.DangerSolid),
				s.Background(theme.DangerSubtle),
				s.Padding(1, 5),
				s.Radius(4),
				s.NoShrink(true),
			)
		})
	})
}

func viewMcpEmptyState(st *State, hub *session.Hub) {
	mui := st.McpUI
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(28, 24),
		s.Gap(12),
		s.Radius(10),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Align(s.Center),
	).Children(func() {
		theme.StaticIcon("plug", 24, s.Palette.TextMuted)
		ui.Text(locales.McpEmpty()).Style(s.FontSize(13.5), s.TextColor(s.Palette.TextMuted))
		ui.PrimaryButton("+ "+locales.McpAdd()).Key("mcp-empty-add").OnClick(func() {
			resetMcpLogin(st, hub)
			clearMcpCreateDraft(mui)
			mui.CreateMode.Set(0)
			mui.Creating.Set(true)
		})
	})
}

func filterMcpServers(list []gateway.McpServerItem, q string) []gateway.McpServerItem {
	if q == "" {
		return list
	}
	out := make([]gateway.McpServerItem, 0, len(list))
	for _, it := range list {
		if strings.Contains(strings.ToLower(it.Name), q) || strings.Contains(strings.ToLower(it.Transport), q) {
			out = append(out, it)
		}
	}
	return out
}

func filterMcpInvalid(list []gateway.McpInvalidEntry, q string) []gateway.McpInvalidEntry {
	if q == "" {
		return list
	}
	out := make([]gateway.McpInvalidEntry, 0, len(list))
	for _, it := range list {
		if strings.Contains(strings.ToLower(it.Name), q) || strings.Contains(strings.ToLower(it.Message), q) {
			out = append(out, it)
		}
	}
	return out
}
