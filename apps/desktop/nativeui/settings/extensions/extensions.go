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
			ui.Dynamic(func() {
				st.DataRev.Get()
				sel := eui.SelectedPath.Get()
				if item, ok := findExtensionItem(st.Extensions, sel); ok {
					viewExtensionDetail(ts, st, hub, act, item)
				}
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
				ClearKey:    "ext-clear-search",
				OnClear:     func() { eui.Query.Set("") },
			})
		})
	}, func() {
		shared.ScrollPane("ext-list-scroll", func() {
			ui.Dynamic(func() {
				st.DataRev.Get()
				viewExtensionGroups(st, hub, act, strings.ToLower(strings.TrimSpace(eui.Query.Get())))
			})
		}).TrackScroll(eui.listScroll)
	})
}

func splitExtensions(list []gateway.ExtensionItem) (local, builtin, core []gateway.ExtensionItem) {
	for _, item := range list {
		switch {
		case item.Core:
			core = append(core, item)
		case item.Origin == "builtin":
			builtin = append(builtin, item)
		default:
			local = append(local, item)
		}
	}
	return local, builtin, core
}

func viewExtensionGroups(st *State, hub *session.Hub, act Actions, q string) {
	local, builtin, core := splitExtensions(filterExtensions(st.Extensions.Piggy, q))
	pi := filterExtensions(st.Extensions.Pi, q)
	rows := func(list []gateway.ExtensionItem) []func() {
		out := make([]func(), 0, len(list))
		for _, item := range list {
			out = append(out, func() { viewExtListRow(st, hub, item) })
		}
		return out
	}
	if q == "" || len(local) > 0 {
		dir := st.Extensions.PiggyDir
		shared.Group(locales.ExtGroupPiggy(), func() {
			openDirButton(act, kit.SmallGhostButton(""), "ext-open-dir", dir, style.Palette.TextMuted)
		}, rows(local), locales.ExtEmptyPiggy())
	}
	if len(builtin) > 0 {
		shared.Group(locales.ExtGroupBuiltin(), nil, rows(builtin), "")
	}
	if len(core) > 0 {
		alwaysOn := rows(core)
		if q == "" {
			alwaysOn = []func(){func() { viewAlwaysOnRow(st, hub, core) }}
		}
		shared.Group(locales.ExtCoreBadge(), nil, alwaysOn, "")
	}
	if q == "" || len(pi) > 0 {
		var trailing func()
		if dir := st.Extensions.PiDir; dir != "" {
			trailing = func() {
				kit.CutTip(ui.Text(dir).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted), style.MaxLines(1), style.MinWidth(0)))
			}
		}
		shared.Group(locales.ExtGroupPi(), trailing, rows(pi), locales.ExtEmptyPi())
	}
}

func viewAlwaysOnRow(st *State, hub *session.Hub, core []gateway.ExtensionItem) {
	open := st.ExtensionsUI.CoreOpen
	names := make([]string, len(core))
	for i, item := range core {
		names[i] = extDisplayTitle(item)
	}
	title := strings.Join(names, locales.ExtNameSeparator())
	toggle := func() { open.Set(!open.Peek()) }
	ui.Column().Style(style.Width(style.Fill)).Children(func() {
		listRow("ext-always-on").Children(func() {
			head := listRowHead("ext-always-on-head", title, toggle)
			head.Children(func() {
				shared.IconBox("puzzle")
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(theme.Space1)).Children(func() {
					listRowTitle(title)
					listRowSubtitle(locales.ExtAlwaysOnDesc(), style.Palette.TextMuted)
				})
				rowMeta(locales.ExtAlwaysOnCount(len(core)))
				shared.ExpandChevron(head, open.Get, theme.IconMD)
			})
		})
		ui.Show(open.Get, func() {
			ui.Column().Key("ext-always-on-list").Style(style.Width(style.Fill), shared.ExpandPanelMotion()).Children(func() {
				for _, item := range core {
					ui.Divider()
					viewExtListRow(st, hub, item)
				}
			})
		})
	})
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

func extCounts(e gateway.ExtensionItem) string {
	var parts []string
	if len(e.Commands) > 0 {
		parts = append(parts, locales.ExtCmdCount(len(e.Commands)))
	}
	if len(e.Tools) > 0 {
		parts = append(parts, locales.ExtToolCount(len(e.Tools)))
	}
	return strings.Join(parts, " · ")
}

func viewExtListRow(st *State, hub *session.Hub, e gateway.ExtensionItem) {
	title := extDisplayTitle(e)
	open := func() { openExtensionDetail(st, hub, e) }
	row := listRow(extRowKey(e))
	shared.Revealable(row, extRowKey(e))
	row.Children(func() {
		listRowHead("ext-head:"+e.Path, title, open).Children(func() {
			shared.IconBox(extIconName(e))
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(theme.Space1)).Children(func() {
				ui.Row().Style(style.Gap(theme.Space2), style.Align(style.Center), style.Wrap(true)).Children(func() {
					listRowTitle(title)
					extStateChips(e)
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
		} else if counts := extCounts(e); counts != "" {
			rowMeta(counts)
		}
		if !e.Core {
			en := ui.NewSignal(e.Enabled)
			ui.Switch(en, "").Key("ext-en:" + e.Path).Label(title).OnChange(func() {
				toggleExtensionEnabled(st, hub, e.Path, en.Peek())
			})
		}
		drillChevron("ext-go:"+e.Path, open)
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
