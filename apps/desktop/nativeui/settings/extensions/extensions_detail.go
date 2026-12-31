package extensions

import (
	"path/filepath"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewExtensionDetail(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item gateway.ExtensionItem) {
	eui := st.ExtensionsUI
	shared.ScrollPane("ext-detail-scroll:"+item.Path, func() {
		ui.Dynamic(func() {
			eui.DetailRev.Get()
			detail := eui.Detail
			errMsg := extError(item, detail)
			label, target := extLocation(item, detail)
			if eui.DetailError.Get() == "" && (detail == nil || len(detail.Settings) > 0) {
				label, target = "", ""
			}
			viewDetailMeta(ts, "ext-open-loc:"+item.Path, item.Description, label, target, act.OpenPath)
			if errMsg != "" {
				viewExtFailure(ts, st, hub, act, item, errMsg)
			}
			diags := item.Diagnostics
			if detail != nil && len(detail.Diagnostics) > 0 {
				diags = detail.Diagnostics
			}
			if len(diags) > 0 {
				ui.Text(locales.ExtDiagIgnored(extDiagSummary(diags))).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
			}
		})

		ui.Dynamic(func() {
			eui.DetailRev.Get()
			if eui.DetailLoading.Get() {
				kit.Skeleton(kit.SkeletonSettings)
				return
			}
			if dErr := eui.DetailError.Get(); dErr != "" {
				kit.EmptyState(kit.EmptyStateSpec{
					Key:         "ext-detail-failed",
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFailed,
					Figure:      hairline.Query,
					Title:       locales.EmptyDetailFailedTitle(),
					Description: kit.FriendlyErrorDesc(dErr, locales.EmptyDetailFailedDesc()),
					Detail:      dErr,
					DetailLabel: locales.EmptyDetails(),
					Primary: &kit.EmptyAction{
						Label:   locales.CommonRetry(),
						Key:     "ext-detail-retry",
						Retry:   true,
						Busy:    eui.DetailLoading.Get,
						OnClick: func() { openExtensionDetail(st, hub, item) },
					},
				})
				return
			}
			detail := eui.Detail
			if detail == nil {
				return
			}
			failed := extError(item, detail) != ""
			if len(detail.Settings) == 0 {
				viewExtOverview(ts, eui, item, detail, failed)
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				kit.Segmented(eui.ActiveTab, locales.ExtTabConfig(), locales.ExtTabReadme()).Key("ext-tabs:" + item.Path)
				ui.Spacer()
				label, target := extLocation(item, detail)
				viewDetailLocation(ts, "ext-open-loc:"+item.Path, label, target, act.OpenPath)
			})
			ui.DynamicOn(eui.ActiveTab.Get, func(tabIdx int) {
				if tabIdx == 0 {
					viewExtConfigTab(ts, st, hub, act, item, detail)
					viewExtCapabilities(ts, detail)
					return
				}
				viewExtOverview(ts, eui, item, detail, failed)
			})
		})
	})
}

func extError(item gateway.ExtensionItem, detail *gateway.ExtensionDetailPayload) string {
	if detail != nil && detail.Error != "" {
		return detail.Error
	}
	return item.Error
}

func extLocation(item gateway.ExtensionItem, detail *gateway.ExtensionDetailPayload) (string, string) {
	if detail != nil && detail.ConfigFile != "" {
		return detail.ConfigFile, filepath.Dir(detail.ConfigFile)
	}
	if item.Origin == "builtin" {
		return "builtin:" + item.Name, ""
	}
	return item.Path, filepath.Dir(item.Path)
}

func viewExtFailure(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item gateway.ExtensionItem, errMsg string) {
	ui.Column().Key("ext-failure:"+item.Path).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space4),
		s.Gap(theme.Space3),
		s.Radius(theme.RadiusLG),
		s.Background(theme.DangerSubtle),
		s.BorderWidth(1),
		s.BorderColor(theme.Line(s.Palette.Danger)),
		s.NoShrink(true),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			theme.StaticIcon("circle-alert", theme.IconMD, s.Palette.Danger)
			ui.Text(locales.ExtLoadFailedTitle()).Style(theme.Text(theme.TextLG), s.FontWeight(theme.WeightMedium), s.MinWidth(0))
		})
		ui.Text(errMsg).Style(s.Width(s.Fill), s.MinWidth(0), s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.Danger), s.BreakAll(true))
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Wrap(true)).Children(func() {
			kit.PrimaryButton(locales.ExtReload()).Key("ext-failure-reload").Disabled(st.ExtensionsUI.Reloading.Get).OnClick(func() {
				reloadExtensions(st, hub)
			})
			if item.Origin != "builtin" && act.OpenPath != nil {
				kit.SecondaryButton(locales.ExtOpenFile()).Key("ext-failure-open").OnClick(func() { act.OpenPath(item.Path) })
			}
			if act.CopyText != nil {
				kit.SecondaryButton(locales.ExtCopyError()).Key("ext-failure-copy").OnClick(func() { act.CopyText(errMsg) })
			}
		})
	})
}

func viewExtCapabilities(ts *theme.ThemeState, detail *gateway.ExtensionDetailPayload) {
	group := func(title, prefix string, list []gateway.ExtensionCapability) {
		if len(list) == 0 {
			return
		}
		rows := make([]func(), 0, len(list))
		for _, c := range list {
			rows = append(rows, func() {
				ui.Column().Key("ext-cap:"+prefix+c.Name).Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4), s.Gap(theme.Space1)).Children(func() {
					ui.Text(prefix+c.Name).Style(s.Font(ts.MonoFont), theme.Text(theme.TextMD), s.MaxLines(1))
					if c.Description != "" {
						kit.CutTip(ui.Text(c.Description).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.MaxLines(2)))
					}
				})
			})
		}
		shared.Group(title, nil, rows, "")
	}
	group(locales.ExtCommands(), "/", detail.Commands)
	group(locales.ExtTools(), "", detail.Tools)
}

func viewExtConfigTab(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item gateway.ExtensionItem, detail *gateway.ExtensionDetailPayload) {
	eui := st.ExtensionsUI
	ui.Column().Key("ext-cfg:"+item.Path).Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
		rows := make([]func(), 0, len(detail.Settings))
		for _, field := range detail.Settings {
			f := field
			rows = append(rows, func() {
				showReset := func() bool {
					eui.DetailRev.Get()
					return extIsOverridden(eui.Detail, f.Key)
				}
				onReset := func() {
					patchExtensionConfigValues(st, hub, item.Path, map[string]any{f.Key: nil})
				}
				shared.RowWithReset("ext-cfg:"+item.Path+":"+f.Key, f.Title, f.Description, showReset, onReset, func() {
					viewExtConfigControl(ts, st, hub, act, item, detail, f)
				})
			})
		}
		shared.Group("", nil, rows, "")
	})
}

func viewExtConfigControl(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item gateway.ExtensionItem, detail *gateway.ExtensionDetailPayload, f gateway.ExtensionSettingField) {
	eui := st.ExtensionsUI
	switch f.Type {
	case "boolean":
		en := ui.NewSignal(extConfigBool(detail.Config, f.Key, f.Default))
		ui.Switch(en, "").Key("ext-bool:" + f.Key).Label(f.Title).OnChange(func() {
			patchExtensionConfigValues(st, hub, item.Path, map[string]any{f.Key: en.Peek()})
		})
	case "select":
		cur := extConfigString(detail.Config, f.Key, f.Default)
		labels := make([]string, len(f.Options))
		curLabel := ""
		for i, opt := range f.Options {
			labels[i] = opt.Label
			if opt.Value == cur {
				curLabel = opt.Label
			}
		}
		if curLabel == "" && len(labels) > 0 {
			curLabel = labels[0]
		}
		sel := ui.NewSignal(curLabel)
		kit.Select(sel, labels).Key("ext-sel:" + f.Key).Style(s.Width(shared.ControlWidth)).OnChange(func() {
			chosen := sel.Peek()
			for _, opt := range f.Options {
				if opt.Label == chosen {
					patchExtensionConfigValues(st, hub, item.Path, map[string]any{f.Key: opt.Value})
					break
				}
			}
		})
	case "model":
		if act.ModelPicker != nil {
			open, filter := eui.modelSignals(item.Path + ":" + f.Key)
			cur := func() gateway.ModelRef {
				eui.DetailRev.Get()
				if eui.Detail == nil {
					return gateway.ModelRef{}
				}
				if ref := parseModelRefSpec(extConfigString(eui.Detail.Config, f.Key, f.Default)); ref.ID != "" {
					return ref
				}
				return hub.DefaultModel
			}
			act.ModelPicker(ModelPickerBinding{
				KeyPrefix: "ext-model-" + f.Key + "-",
				Current:   cur,
				Thinking:  func() string { return "" },
				Levels:    func() []string { return nil },
				Rev:       func() { eui.DetailRev.Get() },
				Open:      open,
				Filter:    filter,
				OnPick: func(ref gateway.ModelRef) {
					val := ""
					if ref.Provider != "" && ref.ID != "" {
						val = ref.Provider + "/" + ref.ID
					}
					patchExtensionConfigValues(st, hub, item.Path, map[string]any{f.Key: val})
				},
				OnThinking:  func(string) {},
				Placement:   ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6},
				Field:       true,
				Trigger:     []s.Attr{s.Width(shared.ControlWidth)},
				TitleSize:   theme.TextMD,
				TitleWeight: theme.WeightRegular,
			})
			return
		}
		ui.Text(locales.ExtConfigFollowSession()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted))
	case "number":
		sig := eui.draftFor(f.Key, extConfigString(detail.Config, f.Key, f.Default))
		ui.Row().Style(s.Width(shared.ControlWidth), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			kit.TextInput(sig).Placeholder(f.Placeholder).Key("ext-num:"+f.Key).Style(s.Grow(1), s.MinWidth(0), s.Font(ts.MonoFont), theme.Text(theme.TextMD))
			kit.SecondaryButton(locales.CommonSave()).Key("ext-num-save:" + f.Key).OnClick(func() {
				v, err := strconv.ParseFloat(strings.TrimSpace(sig.Peek()), 64)
				if err != nil {
					st.Toast("settings-ext-cfg", "error", err.Error(), "")
					return
				}
				patchExtensionConfigValues(st, hub, item.Path, map[string]any{f.Key: v})
			})
		})
	default:
		sig := eui.draftFor(f.Key, extConfigString(detail.Config, f.Key, f.Default))
		ui.Row().Style(s.Width(shared.ControlWidth), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			kit.TextInput(sig).Placeholder(f.Placeholder).Key("ext-str:"+f.Key).Style(s.Grow(1), s.MinWidth(0), theme.Text(theme.TextMD))
			kit.SecondaryButton(locales.CommonSave()).Key("ext-str-save:" + f.Key).OnClick(func() {
				patchExtensionConfigValues(st, hub, item.Path, map[string]any{f.Key: sig.Peek()})
			})
		})
	}
}
