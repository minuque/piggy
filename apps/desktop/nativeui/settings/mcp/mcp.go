package mcp

import (
	"fmt"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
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
			DotCol:  theme.TextDim,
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
			DotCol:  s.Palette.Warning,
			BadgeBg: theme.WarningSubtle,
			BadgeFg: s.Palette.Warning,
		}
	case "failed", "error":
		return mcpStatusInfo{
			Kind:    "failed",
			Label:   locales.McpStatusFailed(),
			DotCol:  s.Palette.Danger,
			BadgeBg: theme.DangerSubtle,
			BadgeFg: s.Palette.Danger,
		}
	default:
		return mcpStatusInfo{
			Kind:    "not-probed",
			Label:   locales.McpStatusNotProbed(),
			DotCol:  theme.TextDim,
			BadgeBg: s.Palette.SurfaceHover,
			BadgeFg: s.Palette.TextMuted,
		}
	}
}

func viewMcp(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	mui := st.UI
	empty := func() bool {
		st.DataRev.Get()
		return !mui.Creating.Get() && len(st.Scope.Servers) == 0 && len(st.Scope.Inherited) == 0 && len(st.Scope.Invalid) == 0
	}
	ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Stretch)).Children(func() {
		ui.Show(func() bool { return !empty() }, func() {
			viewMcpRail(st, hub, act)
		})
		ui.Show(empty, func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
				ui.Dynamic(func() {
					st.DataRev.Get()
					viewMcpEmptyState(st, hub, act)
				})
			})
		}, func() {
			ui.ScrollView().Key("mcp-inspector-scroll").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), shared.SplitPanePadding(), s.Gap(theme.Space4)).Children(func() {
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
							if srv := findMcpServer(st.Scope.Servers, selName); srv != nil {
								if mui.DraftSourceName != srv.Name {
									loadMcpDraft(mui, *srv)
								}
								viewMcpDetail(ts, st, hub, act, *srv)
								return
							}
						case "inherited":
							if srv := findMcpServer(st.Scope.Inherited, selName); srv != nil {
								viewMcpInherited(ts, st, hub, act, *srv)
								return
							}
						case "invalid":
							if inv := findMcpInvalid(st.Scope.Invalid, selName); inv != nil {
								viewMcpInvalid(ts, st, act, *inv)
								return
							}
						}
						if len(st.Scope.Servers) > 0 {
							srv := st.Scope.Servers[0]
							if mui.DraftSourceName != srv.Name {
								loadMcpDraft(mui, srv)
							}
							viewMcpDetail(ts, st, hub, act, srv)
							return
						}
						if len(st.Scope.Inherited) > 0 {
							viewMcpInherited(ts, st, hub, act, st.Scope.Inherited[0])
							return
						}
						if len(st.Scope.Invalid) > 0 {
							viewMcpInvalid(ts, st, act, st.Scope.Invalid[0])
						}
					})
				})
			})
		})
	})
}

func viewMcpRail(st *State, hub *session.Hub, act Actions) {
	mui := st.UI
	shared.RailColumn("mcp-rail", locales.McpServers()).Children(func() {
		kit.SearchField(mui.Search, locales.McpSearch(), "mcp-search").Style(s.Width(s.Fill))
		ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space1, 0, 0, theme.Space2), s.Gap(theme.Space1), s.Align(s.Center)).Children(func() {
			ui.Dynamic(func() {
				st.DataRev.Get()
				ui.Text(locales.McpGroupOwn()).Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightSemibold), s.TextColor(s.Palette.TextMuted))
				ui.Text(fmt.Sprintf("%d", len(st.Scope.Servers))).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
			})
			ui.Spacer()
			probeBtn := ui.ButtonBase().Key("mcp-probe-all").Label(locales.McpProbeAll()).Tooltip(locales.McpProbeAll()).Disabled(mui.Probing.Get).Style(
				s.Height(theme.ControlSM),
				s.Padding(0, theme.Space2),
				s.Radius(theme.RadiusSM),
				s.Gap(theme.Space1),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.NoShrink(true),
				s.Hover(s.Background(theme.HoverBg)),
			).OnClick(func() {
				probeMcpScope(st, hub, true)
			})
			probeBtn.Children(func() {
				theme.StaticIconFor(probeBtn, "rotate-cw", theme.IconMD, s.Palette.TextMuted, s.Palette.Text).Style(theme.TextIcon(theme.TextSM))
				ui.Text(func() string {
					if mui.Probing.Get() {
						return locales.McpProbing()
					}
					return locales.McpProbeAll()
				}).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
			})
			ui.Dynamic(func() {
				st.DataRev.Get()
				if st.Scope.File == "" || act.OpenPath == nil {
					return
				}
				filePath := st.Scope.File
				openBtn := kit.SquareButton(locales.CommonOpenFile(), theme.ControlSM).Key("mcp-open-file").Tooltip(filePath).OnClick(func() {
					act.OpenPath(filePath)
				})
				openBtn.Children(func() {
					theme.StaticIconFor(openBtn, "file-code", theme.IconMD, s.Palette.TextMuted, s.Palette.Text)
				})
			})
		})
		ui.Show(func() bool {
			st.DataRev.Get()
			q := strings.ToLower(strings.TrimSpace(mui.Search.Get()))
			totalRaw := len(st.Scope.Servers) + len(st.Scope.Inherited) + len(st.Scope.Invalid)
			return totalRaw > 0 && len(filterMcpServers(st.Scope.Servers, q))+len(filterMcpServers(st.Scope.Inherited, q))+len(filterMcpInvalid(st.Scope.Invalid, q)) == 0
		}, func() {
			ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
				ui.Dynamic(func() {
					kit.EmptyState(kit.EmptyStateSpec{
						Key:   "mcp-rail-no-match",
						Size:  kit.EmptyRow,
						Kind:  kit.EmptyNoResults,
						Title: locales.McpNoMatch(strings.TrimSpace(mui.Search.Get())),
					})
				})
			})
		}, func() {
			ui.ScrollView().Key("mcp-rail-scroll").Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(0, 0, theme.Space2, 0), s.Gap(theme.SpaceHalf)).Children(func() {
					ui.Dynamic(func() {
						st.DataRev.Get()
						q := strings.ToLower(strings.TrimSpace(mui.Search.Get()))
						own := filterMcpServers(st.Scope.Servers, q)
						inherited := filterMcpServers(st.Scope.Inherited, q)
						invalid := filterMcpInvalid(st.Scope.Invalid, q)
						for _, item := range own {
							viewMcpRailRow(st, hub, item, "own")
						}
						if len(inherited) > 0 {
							mcpRailHeader(locales.McpGroupInherited(), len(inherited))
							for _, item := range inherited {
								viewMcpRailRow(st, hub, item, "inherited")
							}
						}
						if len(invalid) > 0 {
							mcpRailHeader(locales.McpGroupInvalid(), len(invalid))
							for _, item := range invalid {
								viewMcpInvalidRailRow(st, hub, item)
							}
						}
					})
				})
			})
		})
		shared.RailFooter(func() {
			addBtn := ui.ButtonBase().Key("mcp-add").Label(locales.McpAdd()).Style(
				s.Grow(1),
				s.Height(theme.ControlLG),
				s.Radius(theme.RadiusSM),
				s.Gap(theme.Space1),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Cursor(s.CursorPointer),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Hover(s.Background(theme.HoverBg)),
				s.Background(func() s.Color {
					if mui.Creating.Get() {
						return theme.SelectedBg
					}
					return theme.SurfaceCard
				}),
			).OnClick(func() {
				resetMcpLogin(st, hub)
				clearMcpCreateDraft(mui)
				mui.CreateMode.Set(0)
				mui.Creating.Set(true)
			})
			addBtn.Children(func() {
				theme.StaticIcon("plus", theme.IconMD, theme.AccentInk).Style(theme.TextIcon(theme.TextMD))
				ui.Text(locales.McpAdd()).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.Text))
			})
		})
	})
}

func mcpNeedsProbe(st *State) bool {
	for _, list := range [][]gateway.McpServerItem{st.Scope.Servers, st.Scope.Inherited} {
		for _, srv := range list {
			if srv.Enabled && resolveMcpStatus(srv, st.Probes[srv.Name]).Kind == "not-probed" {
				return true
			}
		}
	}
	return false
}

func mcpRailHeader(title string, count int) {
	ui.Row().Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space2, theme.Space1, theme.Space2), s.Gap(theme.Space1), s.Align(s.Center)).Children(func() {
		ui.Text(title).Style(theme.Text(theme.TextSM), s.FontWeight(theme.WeightSemibold), s.TextColor(s.Palette.TextMuted))
		ui.Text(fmt.Sprintf("%d", count)).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
	})
}

func viewMcpRailRow(st *State, hub *session.Hub, srv gateway.McpServerItem, kind string) {
	mui := st.UI
	scope := st.Host.Scope(hub)
	status := resolveMcpStatus(srv, st.Probes[srv.Name])
	hovered := ui.NewSignal(false)
	isActive := func() bool {
		return !mui.Creating.Get() && mui.SelectedKind.Get() == kind && mui.SelectedName.Get() == srv.Name
	}
	ui.Row().Key("mrail:"+kind+":"+srv.Name).OnHover(hovered.Set).Style(
		s.Width(s.Fill),
		s.Padding(0, theme.Space2, 0, 0),
		s.Radius(theme.RadiusSM),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Background(func() s.Color {
			switch {
			case isActive():
				return theme.SelectedBg
			case hovered.Get():
				return theme.HoverBg
			}
			return s.Transparent
		}),
	).Children(func() {
		btn := ui.ButtonBase().Key("mrail-sel:"+kind+":"+srv.Name).Label(srv.Name).Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Padding(theme.Space2, 0, theme.Space2, theme.Space2),
			s.Gap(theme.Space2),
			s.Align(s.Center),
			s.Justify(s.Start),
			s.Cursor(s.CursorPointer),
		).OnClick(func() {
			resetMcpLogin(st, hub)
			mui.Creating.Set(false)
			mui.ToolSearch.Set("")
			mui.ToolFilter.Set(0)
			mui.SelectedName.Set(srv.Name)
			mui.SelectedKind.Set(kind)
			if kind == "own" {
				loadMcpDraft(mui, srv)
			}
		})
		btn.Children(func() {
			ui.Box().Style(
				s.Width(7),
				s.Height(7),
				s.Radius(theme.RadiusXS),
				s.Background(func() s.Color {
					if status.Kind == "not-probed" && mui.Probing.Get() {
						return theme.Cyan
					}
					return status.DotCol
				}),
				s.NoShrink(true),
			)
			kit.CutTip(ui.Text(srv.Name).Style(
				s.MinWidth(0),
				theme.Text(theme.TextMD),
				s.SingleLine(true),
				s.FontWeight(func() s.Weight {
					if isActive() {
						return theme.WeightMedium
					}
					return theme.WeightRegular
				}),
				s.TextColor(func() s.Color {
					if isActive() {
						return s.Palette.Text
					}
					return s.Palette.TextMuted
				}),
			))
			if srv.Override {
				kit.Tag(locales.McpOverrideBadge(), theme.AccentInk, theme.AccentSubtle)
			} else if srv.Transport != "" {
				kit.Tag(srv.Transport, s.Palette.TextMuted, s.Palette.SurfaceHover)
			}
		})
		if kind == "inherited" && status.Kind == "failed" {
			ui.Text(locales.McpRailFailed()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		}
		if kind == "own" {
			en := ui.NewSignal(srv.Enabled)
			ui.Switch(en, "").Key("mcp-en:" + srv.Name).Label(srv.Name).OnChange(func() {
				patchMcp(st, hub, scope, map[string]any{"name": srv.Name, "enabled": en.Peek()}, "")
			})
		}
	})
}

func viewMcpInvalidRailRow(st *State, hub *session.Hub, inv gateway.McpInvalidEntry) {
	mui := st.UI
	isActive := func() bool {
		return !mui.Creating.Get() && mui.SelectedKind.Get() == "invalid" && mui.SelectedName.Get() == inv.Name
	}
	btn := ui.ButtonBase().Key("mrail:invalid:"+inv.Name).Label(inv.Name).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space2),
		s.Radius(theme.RadiusSM),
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
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			theme.StaticIcon("triangle-alert", theme.IconMD, s.Palette.Danger).Style(theme.TextIcon(theme.TextMD))
			kit.CutTip(ui.Text(inv.Name).Style(
				s.Grow(1),
				s.MinWidth(0),
				theme.Text(theme.TextMD),
				s.SingleLine(true),
				s.TextColor(s.Palette.Danger),
			))
			ui.Text(locales.McpInvalidBadge()).Style(
				theme.Text(theme.TextXS),
				s.TextColor(s.Palette.Danger),
				s.Background(theme.DangerSubtle),
				s.Padding(theme.SpaceHalf, theme.Space1),
				s.Radius(theme.RadiusXS),
				s.NoShrink(true),
			)
		})
	})
}

func viewMcpEmptyState(st *State, hub *session.Hub, act Actions) {
	mui := st.UI
	var secondary *kit.EmptyAction
	if st.Scope.File != "" && act.OpenPath != nil {
		filePath := st.Scope.File
		secondary = &kit.EmptyAction{
			Label:   locales.CommonOpenFile(),
			Key:     "mcp-open-file",
			OnClick: func() { act.OpenPath(filePath) },
		}
	}
	kit.EmptyState(kit.EmptyStateSpec{
		Key:         "mcp-empty",
		Size:        kit.EmptyPage,
		Kind:        kit.EmptyFirstUse,
		Figure:      hairline.Hub,
		Title:       locales.EmptyMcpTitle(),
		Description: locales.EmptyMcpDesc(),
		Primary: &kit.EmptyAction{
			Label: locales.McpAdd(),
			Key:   "mcp-empty-add",
			OnClick: func() {
				resetMcpLogin(st, hub)
				clearMcpCreateDraft(mui)
				mui.CreateMode.Set(0)
				mui.Creating.Set(true)
			},
		},
		Secondary: secondary,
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
