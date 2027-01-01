package extensions

import (
	"context"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"net/http"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func extensionDrillOpen(st *State) bool {
	eui := st.ExtensionsUI
	if eui == nil {
		return false
	}
	st.DataRev.Get()
	sel := eui.SelectedPath.Get()
	if sel == "" {
		return false
	}
	_, ok := findExtensionItem(st.Extensions, sel)
	return ok
}

func viewExtensions(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	eui := st.ExtensionsUI
	ui.Watch(shared.Revealed, func(key, _ string) {
		if !strings.HasPrefix(key, "ext:") {
			return
		}
		eui.Query.Set("")
		if eui.SelectedPath.Peek() != "" {
			eui.backToList()
		}
	})
	ui.Show(func() bool { return extensionDrillOpen(st) }, func() {
		shared.DrillPage("ext-detail-page", 1, true, func() {
			ui.DynamicOn(eui.SelectedPath.Get, func(path string) {
				if path == "" || hub.Client == nil {
					return
				}
				load := loadExtensionDetail(st, hub, path)
				ui.Dynamic(func() {
					st.DataRev.Get()
					if item, ok := findExtensionItem(st.Extensions, path); ok {
						viewExtensionDetail(ts, st, hub, act, item, load)
					}
				})
			})
		})
	}, func() {
		shared.DrillPage("ext-list-page", -1, eui.listEnter, func() {
			viewExtensionsList(ts, st, hub, act)
		})
	})
}

func viewExtensionsTopActions(st *State, hub *session.Hub, act Actions) {
	eui := st.ExtensionsUI
	ui.Dynamic(func() {
		st.DataRev.Get()
		selPath := eui.SelectedPath.Get()
		if selPath != "" {
			if item, ok := findExtensionItem(st.Extensions, selPath); ok && !item.Core {
				ui.Row().Style(style.Gap(theme.Space2), style.Align(style.Center), style.NoShrink(true)).Children(func() {
					en := ui.NewSignal(item.Enabled)
					ui.Switch(en, "").
						Key("ext-detail-en:" + item.Path).
						Label(extDisplayTitle(item)).
						OnChange(func() {
							toggleExtensionEnabled(st, hub, item.Path, en.Peek())
						})
				})
				return
			}
		}
	})
}

func viewExtensionsList(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions) {
	eui := st.ExtensionsUI
	shared.PaneSearch(func() {
		kit.SearchField(eui.Query, locales.ExtSearch(), "ext-search").Style(style.Width(style.Fill))
	})
	noMatch := func() bool {
		st.DataRev.Get()
		q := strings.ToLower(strings.TrimSpace(eui.Query.Get()))
		return q != "" && len(filterExtensions(st.Extensions.Piggy, q)) == 0 && len(filterExtensions(st.Extensions.Pi, q)) == 0
	}
	ui.Show(noMatch, func() {
		ui.Dynamic(func() {
			kit.NoResults(kit.NoResultsSpec{
				Key:         "ext-no-match",
				Title:       locales.EmptyExtNoMatchQuery(strings.TrimSpace(eui.Query.Get())),
				Description: locales.EmptyExtNoMatchDesc(),
			})
		})
	}, func() {
		shared.ScrollPane("ext-list-scroll", func() {
			ui.Dynamic(func() {
				st.DataRev.Get()
				viewExtensionGroups(ts, st, hub, act, strings.ToLower(strings.TrimSpace(eui.Query.Get())))
			})
		}).TrackScroll(eui.listScroll)
	})
}

func splitExtensions(list []gateway.ExtensionItem) (local, builtin []gateway.ExtensionItem) {
	for _, item := range list {
		if item.Origin == "builtin" {
			builtin = append(builtin, item)
		} else {
			local = append(local, item)
		}
	}
	return local, builtin
}

func viewExtensionGroups(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, q string) {
	local, builtin := splitExtensions(filterExtensions(st.Extensions.Piggy, q))
	pi := filterExtensions(st.Extensions.Pi, q)
	rows := func(list []gateway.ExtensionItem) []func() {
		out := make([]func(), 0, len(list))
		for _, item := range list {
			out = append(out, func() { viewExtListRow(ts, st, hub, item) })
		}
		return out
	}
	if len(local) > 0 {
		dir := st.Extensions.PiggyDir
		shared.Group(locales.ExtGroupPiggy(), func() {
			openDirButton(act, kit.SmallGhostButton(""), "ext-open-dir", dir, style.Palette.TextMuted)
		}, rows(local), "")
	}
	if len(builtin) > 0 {
		shared.Group(locales.ExtGroupBuiltin(), nil, rows(builtin), "")
	}
	if q == "" || len(pi) > 0 {
		var trailing func()
		if dir := st.Extensions.PiDir; dir != "" && act.OpenPath != nil {
			trailing = func() {
				shared.PathButton("ext-pi-dir", "folder-open", dir, func() { act.OpenPath(dir) })
			}
		}
		shared.Group(locales.ExtGroupPi(), trailing, rows(pi), locales.ExtEmptyPi())
	}
}

func filterExtensions(list []gateway.ExtensionItem, q string) []gateway.ExtensionItem {
	if q == "" {
		return list
	}
	out := make([]gateway.ExtensionItem, 0, len(list))
	for _, item := range list {
		if extMatchesQuery(item, q) {
			out = append(out, item)
		}
	}
	return out
}

func extMatchesQuery(item gateway.ExtensionItem, q string) bool {
	if strings.Contains(strings.ToLower(item.Name), q) ||
		strings.Contains(strings.ToLower(item.DisplayName), q) ||
		strings.Contains(strings.ToLower(item.Description), q) ||
		strings.Contains(strings.ToLower(item.Path), q) {
		return true
	}
	for _, t := range item.Tools {
		if strings.Contains(strings.ToLower(t), q) {
			return true
		}
	}
	for _, c := range item.Commands {
		if strings.Contains(strings.ToLower(c), q) {
			return true
		}
	}
	return false
}

func extIconName(e gateway.ExtensionItem) string {
	if e.Origin == "builtin" {
		switch e.Name {
		case "file-mentions":
			return "paperclip"
		case "context-references":
			return "history"
		case "ask":
			return "message-square-plus"
		case "auto-rename":
			return "square-pen"
		case "model-tools":
			return "image"
		case "board":
			return "layers"
		case "genui":
			return "bar-chart-2"
		case "prompt-suggestion":
			return "zap"
		case "turn-summary":
			return "clipboard-list"
		case "terminal":
			return "terminal"
		case "subagent":
			return "bot"
		}
		return "puzzle"
	}
	return "code"
}

func extSourceLabel(e gateway.ExtensionItem) string {
	switch e.Origin {
	case "builtin":
		return locales.ExtSourceBuiltin()
	case "pi":
		return locales.ExtSourcePi()
	}
	return locales.ExtSourcePiggy()
}

func extSubtitle(e gateway.ExtensionItem) string {
	if text := strings.TrimSpace(e.Description); text != "" {
		return session.FirstLine(text)
	}
	return extSourceLabel(e)
}

func extStateChips(e gateway.ExtensionItem) {
	if e.Experimental {
		kit.Tag(locales.ExtExperimentalBadge(), style.Palette.Warning, theme.WarningSubtle)
	}
	if extTuiDisabled(e) {
		kit.Tag(locales.ExtTuiDisabled(), style.Palette.TextMuted, style.Palette.SurfaceHover).Tooltip(locales.ExtPiDisabledHint())
	}
	if len(e.Diagnostics) > 0 {
		kit.Tag(locales.ExtDiagCount(len(e.Diagnostics)), style.Palette.Warning, theme.WarningSubtle).Tooltip(locales.ExtDiagIgnored(extDiagSummary(e.Diagnostics)))
	}
}

func extRowKey(e gateway.ExtensionItem) string {
	if e.Origin == "builtin" {
		return "ext:" + e.Name
	}
	return "ext:" + e.Path
}

func coreLock(extPath string) {
	lock := ui.Row().Key("ext-core:"+extPath).Style(style.Gap(theme.Space1), style.Align(style.Center), style.NoShrink(true), style.TextColor(style.Palette.TextMuted)).Tooltip(locales.ExtCoreHint())
	lock.Children(func() {
		theme.StaticIcon("lock", theme.IconMD, style.Palette.TextMuted)
		ui.Text(locales.ExtCoreBadge()).Style(theme.Text(theme.TextSM))
	})
}

func viewExtListRow(ts *theme.ThemeState, st *State, hub *session.Hub, e gateway.ExtensionItem) {
	eui := st.ExtensionsUI
	expanded := func() bool { return eui.Expanded.Get() == e.Path }
	cmdExpanded := func() bool { return eui.Expanded.Get() == e.Path && eui.ExpandedKind.Get() == "cmd" }
	toolExpanded := func() bool { return eui.Expanded.Get() == e.Path && eui.ExpandedKind.Get() == "tool" }
	title := extDisplayTitle(e)
	open := func() { st.ExtensionsUI.openDetail(e.Path) }
	ui.Column().Key("ext-item:" + e.Path).Style(style.Width(style.Fill)).Children(func() {
		row := listRow(extRowKey(e))
		shared.Revealable(row, extRowKey(e))
		row.Children(func() {
			listRowHead("ext-head:"+e.Path, title, open).Children(func() {
				shared.IconBox(extIconName(e))
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(theme.Space1)).Children(func() {
					ui.Row().Style(style.Gap(theme.Space2), style.Align(style.Center), style.Wrap(true)).Children(func() {
						listRowTitle(title)
						extStateChips(e)
						if len(e.Commands) > 0 {
							extCapabilityTrigger(st, hub, e, "cmd", locales.ExtCmdCount(len(e.Commands)), cmdExpanded)
						}
						if len(e.Tools) > 0 {
							extCapabilityTrigger(st, hub, e, "tool", locales.ExtToolCount(len(e.Tools)), toolExpanded)
						}
						if e.Error != "" {
							kit.Tag(locales.ExtStatusError(), style.Palette.Danger, theme.DangerSubtle)
						}
					})
					if e.Error != "" {
						listRowSubtitle(session.FirstLine(e.Error), style.Palette.Danger)
					} else {
						listRowSubtitle(extSubtitle(e), style.Palette.TextMuted)
					}
				})
			})
			if e.Error != "" {
				kit.GhostButton(locales.ExtReload()).Key("ext-reload:" + e.Path).Disabled(st.ExtensionsUI.Reloading.Get).OnClick(func() {
					reloadExtensions(st, hub)
				})
			}
			if e.Core {
				coreLock(e.Path)
			} else {
				en := ui.NewSignal(e.Enabled)
				ui.Switch(en, "").Key("ext-en:" + e.Path).Label(title).OnChange(func() {
					toggleExtensionEnabled(st, hub, e.Path, en.Peek())
				})
			}
			drillChevron("ext-go:"+e.Path, open)
		})
		ui.Show(expanded, func() {
			ui.Column().Key("ext-drawer:"+e.Path).Style(
				style.Margin(0, theme.Space4, theme.Space3, theme.Space10+theme.Space5),
				style.Padding(theme.Space2, theme.Space3),
				style.Gap(theme.Space2),
				style.Radius(theme.RadiusMD),
				style.Background(style.Palette.Background),
				style.BorderWidth(1),
				style.BorderColor(theme.BorderSubtle),
				shared.ExpandPanelMotion(),
			).Children(func() {
				ui.Dynamic(func() {
					eui.DrawerRev.Get()
					kind := eui.ExpandedKind.Get()
					viewExtDrawerBody(ts, st, hub, e, eui.drawers[e.Path], kind)
				})
			})
		})
	})
}

func extCapabilityTrigger(st *State, hub *session.Hub, e gateway.ExtensionItem, kind, label string, expanded func() bool) {
	dot := theme.TextDim
	if e.Enabled {
		dot = style.Palette.Success
	}
	btn := ui.ButtonBase().Key("ext-cap-"+kind+":"+e.Path).Label(label).Style(
		style.Padding(theme.SpaceHalf, theme.Space2),
		style.Radius(theme.RadiusSM),
		style.Background(style.Transparent),
		style.Hover(style.Background(theme.HoverBg)),
		style.Pressed(style.Background(theme.SelectedBg)),
		style.NoShrink(true),
		style.Cursor(style.CursorPointer),
		ui.Animate(kit.FadeTx),
	).OnClick(func() {
		toggleExtensionDrawer(st, hub, e.Path, kind)
	})
	btn.Children(func() {
		ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(6), style.Height(6), style.Radius(theme.RadiusFull), style.Background(dot), style.NoShrink(true))
			ui.Text(label).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
			shared.ExpandChevron(btn, expanded, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
		})
	})
}

func extStubCapabilities(names []string) []gateway.ExtensionCapability {
	out := make([]gateway.ExtensionCapability, len(names))
	for i, name := range names {
		out[i] = gateway.ExtensionCapability{Name: name}
	}
	return out
}

func viewExtDrawerBody(ts *theme.ThemeState, st *State, hub *session.Hub, e gateway.ExtensionItem, d *extDrawerState, kind string) {
	muted := []style.Attr{theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted)}
	switch {
	case d == nil || d.Loading || d.Detail == nil:
		showCmds := (kind == "" || kind == "cmd") && len(e.Commands) > 0
		showTools := (kind == "" || kind == "tool") && len(e.Tools) > 0
		if showCmds {
			extCapabilityList(ts, e.Path, "cmd", locales.ExtCmdCount(len(e.Commands)), showTools, "/", extStubCapabilities(e.Commands))
		}
		if showTools {
			extCapabilityList(ts, e.Path, "tool", locales.ExtToolCount(len(e.Tools)), showCmds, "", extStubCapabilities(e.Tools))
		}
		if !showCmds && !showTools {
			kit.Skeleton(kit.SkeletonCompactCard)
		}
	case d.Err != "":
		kit.EmptyState(kit.EmptyStateSpec{
			Size:  kit.EmptyRow,
			Kind:  kit.EmptyFailed,
			Title: locales.EmptyDetailFailedTitle(),
			Primary: &kit.EmptyAction{
				Label: locales.CommonRetry(),
				Retry: true,
				OnClick: func() {
					delete(st.ExtensionsUI.drawers, e.Path)
					loadExtensionDrawer(st, hub, e.Path)
				},
			},
		})
	default:
		detail := d.Detail
		showCmds := (kind == "" || kind == "cmd") && len(detail.Commands) > 0
		showTools := (kind == "" || kind == "tool") && len(detail.Tools) > 0
		if showCmds {
			extCapabilityList(ts, e.Path, "cmd", locales.ExtCmdCount(len(detail.Commands)), showTools, "/", detail.Commands)
		}
		if showTools {
			extCapabilityList(ts, e.Path, "tool", locales.ExtToolCount(len(detail.Tools)), showCmds, "", detail.Tools)
		}
		diags := detail.Diagnostics
		if len(diags) == 0 {
			diags = e.Diagnostics
		}
		if len(diags) > 0 {
			ui.Divider()
			ui.Text(locales.ExtDiagIgnored(extDiagSummary(diags))).Style(muted...)
		}
	}
	if e.Error != "" && strings.TrimSpace(e.Description) != "" {
		ui.Text(e.Description).Style(append(muted, style.Width(style.Fill), style.MaxLines(2))...)
	}
}

func extCapabilityList(ts *theme.ThemeState, extPath, kind, heading string, showHeading bool, prefix string, list []gateway.ExtensionCapability) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
		if showHeading {
			ui.Text(heading).Style(theme.Text(theme.TextSM), style.FontWeight(theme.WeightMedium), style.TextColor(style.Palette.TextMuted))
		}
		for _, c := range list {
			ui.Row().Key("ext-"+kind+":"+extPath+":"+c.Name).Style(style.Width(style.Fill), style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
				ui.Text(prefix+c.Name).Style(style.Font(ts.MonoFont), theme.Text(theme.TextMD), style.NoShrink(true))
				ui.Text(c.Description).Tooltip(c.Description).Style(
					theme.Text(theme.TextSM),
					style.TextColor(style.Palette.TextMuted),
					style.Grow(1),
					style.MinWidth(0),
					style.MaxLines(1),
				)
			})
		}
	})
}

func patchScoped(st *State, hub *session.Hub, path string, body map[string]any) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := hub.Client.DoJSON(ctx, http.MethodPatch, path, body, nil)
		hub.RunUI(func() {
			if err != nil {
				st.Toast("settings-scoped", "error", err.Error(), "")
				st.ReloadTab(hub, true)
				return
			}
			st.Toast("settings-scoped", "success", locales.SettingsSaved(), "")
			st.ReloadTab(hub, true)
		})
	}()
}
