package extensions

import (
	"context"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"net/http"
	"path/filepath"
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
			if item, ok := findExtensionItem(st.Extensions, selPath); ok {
				eui.DetailRev.Get()
				target := filepath.Dir(item.Path)
				if eui.Detail != nil && eui.Detail.ConfigFile != "" {
					target = filepath.Dir(eui.Detail.ConfigFile)
				}
				ui.Row().Style(style.Gap(theme.Space2), style.Align(style.Center), style.NoShrink(true)).Children(func() {
					if act.OpenPath != nil {
						kit.SecondaryButton(locales.ExtOpenLocation()).Key("ext-open-loc:" + item.Path).OnClick(func() {
							act.OpenPath(target)
						})
					}
					en := ui.NewSignal(item.Enabled)
					ui.Switch(en, "").
						Key("ext-detail-en:" + item.Path).
						Label(extDisplayTitle(item)).
						Disabled(item.Core).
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
	ui.Box().Style(style.Width(style.Fill), style.Padding(theme.Space4, theme.Space7, 0, theme.Space7), style.NoShrink(true)).Children(func() {
		shared.RailSearchField(eui.Query, locales.ExtSearch(), "ext-search")
	})
	noMatch := func() bool {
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
		ui.ScrollView().Key("ext-list-scroll").TrackScroll(eui.listScroll).Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.Space4, theme.Space7, theme.Space7, theme.Space7), style.Gap(theme.Space4)).Children(func() {
				ui.Dynamic(func() {
					q := strings.ToLower(strings.TrimSpace(eui.Query.Get()))
					piggy := filterExtensions(st.Extensions.Piggy, q)
					pi := filterExtensions(st.Extensions.Pi, q)
					if q == "" || len(piggy) > 0 {
						extListGroup(ts, st, hub, act, locales.ExtGroupPiggy(), st.Extensions.PiggyDir, piggy, locales.ExtEmptyPiggy())
					}
					if q == "" || len(pi) > 0 {
						extListGroup(ts, st, hub, act, locales.ExtGroupPi(), st.Extensions.PiDir, pi, locales.ExtEmptyPi())
					}
				})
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

func extListGroup(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, title, dir string, list []gateway.ExtensionItem, empty string) {
	var trailing func()
	if dir != "" {
		trailing = func() {
			ui.Text(dir).Tooltip(dir).Style(
				style.Font(ts.MonoFont),
				theme.Text(theme.TextSM),
				style.TextColor(style.Palette.TextMuted),
				style.MaxLines(1),
				style.MinWidth(0),
			)
		}
	}
	rows := make([]func(), 0, len(list))
	for _, ext := range list {
		e := ext
		rows = append(rows, func() {
			viewExtListRow(ts, st, hub, e)
		})
	}
	shared.GroupWithEmpty(title, trailing, rows, func() {
		var openAct *kit.EmptyAction
		if dir != "" && act.OpenPath != nil {
			target := dir
			openAct = &kit.EmptyAction{
				Label:   locales.EmptyOpenFolder(),
				OnClick: func() { act.OpenPath(target) },
			}
		}
		kit.EmptyState(kit.EmptyStateSpec{
			Size:    kit.EmptyRow,
			Kind:    kit.EmptyFirstUse,
			Title:   empty,
			Primary: openAct,
		})
	})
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

func extStateChips(ts *theme.ThemeState, e gateway.ExtensionItem, errMsg string) {
	if e.Core {
		shared.Chip(locales.ExtCoreBadge(), style.Palette.TextMuted, style.Palette.SurfaceHover, false, ts).Tooltip(locales.ExtCoreHint())
	}
	if e.Experimental {
		shared.Chip(locales.ExtExperimentalBadge(), style.Palette.Warning, theme.WarningSubtle, false, ts)
	}
	if extTuiDisabled(e) {
		shared.Chip(locales.ExtTuiDisabled(), style.Palette.TextMuted, style.Palette.SurfaceHover, false, ts).Tooltip(locales.ExtPiDisabledHint())
	}
	if len(e.Diagnostics) > 0 {
		shared.Chip(locales.ExtDiagCount(len(e.Diagnostics)), style.Palette.Warning, theme.WarningSubtle, false, ts).Tooltip(locales.ExtDiagIgnored(extDiagSummary(e.Diagnostics)))
	}
	if errMsg != "" {
		shared.Chip(locales.ExtStatusError(), style.Palette.Danger, theme.DangerSubtle, false, ts)
	}
}

func extCapabilityLabel(e gateway.ExtensionItem) string {
	switch {
	case len(e.Commands) > 0:
		return locales.ExtCmdCount(len(e.Commands))
	case len(e.Tools) > 0:
		return locales.ExtToolCount(len(e.Tools))
	case e.Configurable:
		return locales.ExtTabConfig()
	}
	return ""
}

func viewExtListRow(ts *theme.ThemeState, st *State, hub *session.Hub, e gateway.ExtensionItem) {
	eui := st.ExtensionsUI
	expanded := func() bool { return eui.Expanded.Get() == e.Path }
	subtitle := extSubtitle(e)
	subErr := false
	if e.Error != "" {
		subtitle = session.FirstLine(e.Error)
		subErr = true
	}
	capLabel := extCapabilityLabel(e)

	ui.Column().Key("ext:" + e.Path).Style(style.Width(style.Fill)).Children(func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Padding(theme.Space3, theme.Space4),
			style.Gap(theme.Space3),
			style.Align(style.Center),
			style.Hover(style.Background(theme.HoverBg)),
		).Children(func() {
			head := ui.Row().Key("ext-head:"+e.Path).Label(extDisplayTitle(e)).Role(ui.RoleListItem).Focusable().Style(
				style.Grow(1),
				style.MinWidth(0),
				style.Gap(theme.Space3),
				style.Align(style.Center),
				style.Cursor(style.CursorPointer),
			).OnClick(func() {
				openExtensionDetail(st, hub, e)
			})
			head.Children(func() {
				shared.IconBox(extIconName(e))
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(theme.Space1)).Children(func() {
					ui.Row().Style(style.Gap(theme.Space2), style.Align(style.Center), style.Wrap(true)).Children(func() {
						kit.CutTip(ui.Text(extDisplayTitle(e)).Style(theme.Text(theme.TextLG), style.FontWeight(500), style.MaxLines(1)))
						extStateChips(ts, e, e.Error)
						if capLabel != "" {
							extCapabilityTrigger(st, hub, e, capLabel, expanded)
						}
					})
					subAttrs := []style.Attr{theme.Text(theme.TextSM), style.MaxLines(1), style.TextColor(style.Palette.TextMuted)}
					if subErr {
						subAttrs = append(subAttrs, style.TextColor(style.Palette.Danger))
					}
					kit.CutTip(ui.Text(subtitle).Style(subAttrs...))
				})
			})
			en := ui.NewSignal(e.Enabled)
			ui.Switch(en, "").
				Key("ext-en:" + e.Path).
				Label(extDisplayTitle(e)).
				Disabled(e.Core).
				OnChange(func() {
					toggleExtensionEnabled(st, hub, e.Path, en.Peek())
				})
		})
		ui.Show(expanded, func() {
			ui.Dynamic(func() {
				eui.DrawerRev.Get()
				viewExtDrawer(ts, st, hub, e, eui.drawers[e.Path])
			})
		})
	})
}

func extCapabilityTrigger(st *State, hub *session.Hub, e gateway.ExtensionItem, label string, expanded func() bool) {
	dot := style.Palette.TextMuted.Alpha(0.6)
	if e.Enabled {
		dot = style.Palette.Success
	}
	btn := ui.ButtonBase().Key("ext-cap:"+e.Path).Label(label).Style(
		style.Padding(theme.SpaceHalf, theme.Space2),
		style.Radius(theme.RadiusSM),
		style.Background(style.Transparent),
		style.Hover(style.Background(theme.HoverBg)),
		style.Pressed(style.Background(theme.SelectedBg)),
		style.NoShrink(true),
		style.Cursor(style.CursorPointer),
	).OnClick(func() {
		toggleExtensionDrawer(st, hub, e.Path)
	})
	btn.Children(func() {
		ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(6), style.Height(6), style.Radius(theme.RadiusFull), style.Background(dot), style.NoShrink(true))
			ui.Text(label).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
			shared.ExpandChevron(btn, expanded, theme.IconMD).Style(theme.TextIcon(theme.TextSM))
		})
	})
}

func viewExtDrawer(ts *theme.ThemeState, st *State, hub *session.Hub, e gateway.ExtensionItem, d *extDrawerState) {
	ui.Column().Key("ext-drawer:"+e.Path).Style(
		style.Margin(0, theme.Space4, theme.Space3, theme.Space10+theme.Space4),
		style.Padding(theme.Space2, theme.Space3),
		style.Gap(theme.Space2),
		style.Radius(theme.RadiusMD),
		style.Background(style.Palette.Background),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSubtle),
		shared.ExpandPanelMotion(),
	).Children(func() {
		muted := []style.Attr{theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted)}
		switch {
		case d == nil || d.Loading:
			kit.Skeleton(kit.SkeletonCompactCard)
		case d.Err != "":
			kit.EmptyState(kit.EmptyStateSpec{
				Size:  kit.EmptyRow,
				Kind:  kit.EmptyFailed,
				Title: locales.EmptyDrawerFailedTitle(),
				Primary: &kit.EmptyAction{
					Label: locales.CommonRetry(),
					Retry: true,
					OnClick: func() {
						delete(st.ExtensionsUI.drawers, e.Path)
						toggleExtensionDrawer(st, hub, e.Path)
						toggleExtensionDrawer(st, hub, e.Path)
					},
				},
			})
		default:
			detail := d.Detail
			hasCmds, hasTools := len(detail.Commands) > 0, len(detail.Tools) > 0
			if hasCmds {
				extCapabilityList(ts, e.Path, "cmd", locales.ExtCmdCount(len(detail.Commands)), hasTools, "/", detail.Commands)
			}
			if hasTools {
				extCapabilityList(ts, e.Path, "tool", locales.ExtToolCount(len(detail.Tools)), hasCmds, "", detail.Tools)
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
	})
}

func extCapabilityList(ts *theme.ThemeState, extPath, kind, heading string, showHeading bool, prefix string, list []gateway.ExtensionCapability) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space2)).Children(func() {
		if showHeading {
			ui.Text(heading).Style(theme.Text(theme.TextSM), style.FontWeight(500), style.TextColor(style.Palette.TextMuted))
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

func viewDiagnosticsGroup(list []gateway.DiagnosticItem) {
	rows := make([]func(), 0, len(list))
	for _, d := range list {
		item := d
		title := item.Name
		if title == "" {
			title = item.Path
		}
		rows = append(rows, func() {
			shared.Row("diag:"+item.Kind+":"+item.Path, title, item.Message, func() {
				col := style.Palette.Danger
				if item.Kind == "collision" {
					col = style.Palette.Warning
				}
				ui.Text(item.Kind).Style(theme.Text(theme.TextSM), style.TextColor(col), style.FontWeight(500))
			})
		})
	}
	if len(rows) > 0 {
		shared.Group(locales.DiagnosticsTitle(), nil, rows, "")
	}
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
