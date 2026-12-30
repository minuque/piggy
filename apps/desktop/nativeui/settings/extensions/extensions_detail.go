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
	ui.Column().Key("ext-detail:"+item.Path).Style(
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Padding(theme.Space5, 0, theme.Space5, theme.Space7),
		s.Gap(theme.Space3),
	).Children(func() {
		ui.Dynamic(func() {
			eui.DetailRev.Get()
			detail := eui.Detail
			errMsg := item.Error
			if detail != nil && detail.Error != "" {
				errMsg = detail.Error
			}
			loaded := item.Loaded
			diags := item.Diagnostics
			if detail != nil {
				loaded = detail.Loaded
				if len(detail.Diagnostics) > 0 {
					diags = detail.Diagnostics
				}
			}
			subtitle := item.Path
			if detail != nil && detail.ConfigFile != "" {
				subtitle = detail.ConfigFile
			}
			viewExtDetailHeader(ts, item, loaded, errMsg, subtitle, act.OpenPath)
			if errMsg != "" {
				viewExtBanner("circle-alert", errMsg, s.Palette.Danger, theme.DangerSubtle, theme.Line(s.Palette.Danger), true, ts)
			}
			if len(diags) > 0 {
				ui.Text(locales.ExtDiagIgnored(extDiagSummary(diags))).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.Padding(0, theme.Space7, 0, 0))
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
			if len(detail.Settings) == 0 {
				viewExtOverview(ts, eui, item, detail)
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.Segmented(eui.ActiveTab, locales.ExtTabConfig(), locales.ExtTabReadme()).Key("ext-tabs:" + item.Path)
			})
			ui.DynamicOn(eui.ActiveTab.Get, func(tabIdx int) {
				if tabIdx == 0 {
					viewExtConfigTab(ts, st, hub, act, item, detail)
					return
				}
				viewExtOverview(ts, eui, item, detail)
			})
		})
	})
}

func viewExtDetailHeader(ts *theme.ThemeState, item gateway.ExtensionItem, loaded bool, errMsg string, subtitle string, openPath func(string)) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		shared.HeroIconBox(extIconName(item))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.Space1)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center), s.Wrap(true)).Children(func() {
				kit.CutTip(ui.Text(extDisplayTitle(item)).Style(theme.Text(theme.TextXL), s.FontWeight(theme.WeightSemibold), s.SingleLine(true)))
				extStateChips(ts, item, errMsg)
				if errMsg == "" {
					statusLabel, statusFg, statusBg := extStatusStyle(item.Enabled, loaded)
					kit.Tag(statusLabel, statusFg, statusBg)
				}
			})
			viewExtPathLink(ts, item.Path, subtitle, openPath)
		})
	})
}

func viewExtPathLink(ts *theme.ThemeState, extPath, subtitle string, openPath func(string)) {
	if openPath == nil || strings.TrimSpace(subtitle) == "" {
		kit.CutTip(ui.Text(subtitle).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted), s.SingleLine(true)))
		return
	}
	target := filepath.Dir(subtitle)
	btn := ui.ButtonBase().
		Group().
		Key("ext-open-loc:"+extPath).
		Label(subtitle).
		Tooltip(locales.ExtOpenLocation()).
		Style(
			s.AlignSelf(s.Start),
			s.MaxWidth(s.Percent(100)),
			s.Margin(0, 0, 0, -theme.Space2),
			s.Padding(theme.SpaceHalf, theme.Space2),
			s.Radius(theme.RadiusSM),
			s.Background(s.Transparent),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
			s.Pressed(s.Background(s.Palette.SurfacePressed)),
			ui.Animate(kit.FadeTx),
		).
		OnClick(func() {
			openPath(target)
		})
	btn.Children(func() {
		ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center), s.MinWidth(0)).Children(func() {
			kit.CutTip(ui.Text(subtitle).Style(
				s.Font(ts.MonoFont),
				theme.Text(theme.TextSM),
				s.TextColor(s.Palette.TextMuted),
				s.GroupHover(s.TextColor(s.Palette.Text)),
				s.SingleLine(true),
				s.MinWidth(0),
			))
			theme.StaticIconFor(btn, "folder-open", theme.IconSM, theme.TextDim, s.Palette.Text).
				Style(theme.TextIcon(theme.TextSM), s.NoShrink(true))
		})
	})
}

func extStatusStyle(enabled, loaded bool) (string, s.Color, s.Color) {
	if !enabled {
		return locales.ExtStatusDisabled(), s.Palette.TextMuted, s.Palette.SurfaceHover
	}
	if loaded {
		return locales.ExtStatusLoaded(), s.Palette.Success, theme.SuccessSubtle
	}
	return locales.ExtStatusUnloaded(), s.Palette.TextMuted, s.Palette.SurfaceHover
}

func viewExtBanner(icon, text string, fg, bg, border s.Color, mono bool, ts *theme.ThemeState) {
	attrs := []s.Attr{theme.Text(theme.TextSM), s.TextColor(fg), s.Grow(1), s.MinWidth(0)}
	if mono {
		attrs = append(attrs, s.Font(ts.MonoFont))
	}
	ui.Row().Style(
		s.Width(s.Fill),
		s.Margin(0, theme.Space7, 0, 0),
		s.Padding(theme.Space2, theme.Space3),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Radius(theme.RadiusMD),
		s.Background(bg),
		s.BorderWidth(1),
		s.BorderColor(border),
		s.NoShrink(true),
	).Children(func() {
		theme.StaticIcon(icon, theme.IconMD, fg).Style(theme.TextIcon(theme.TextSM))
		ui.Text(text).Style(attrs...)
	})
}

func viewExtConfigTab(ts *theme.ThemeState, st *State, hub *session.Hub, act Actions, item gateway.ExtensionItem, detail *gateway.ExtensionDetailPayload) {
	eui := st.ExtensionsUI
	ui.ScrollView().Key("ext-cfg-scroll:"+item.Path).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(0, theme.Space7, 0, 0), s.Gap(theme.Space3)).Children(func() {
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
			shared.Group(locales.ExtTabConfig(), nil, rows, "")
		})
	})
}

const extControlWidth = 240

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
		kit.Select(sel, labels).Key("ext-sel:" + f.Key).Style(s.Width(extControlWidth)).OnChange(func() {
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
				OnThinking: func(string) {},
				Placement:  ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6},
				Trigger: []s.Attr{
					s.Width(extControlWidth),
					s.Padding(theme.Space1, theme.Space3),
					s.Radius(theme.RadiusSM),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.Background(s.Palette.Background),
					s.Hover(s.Background(theme.HoverBg)),
				},
				TitleSize:   theme.TextMD,
				TitleWeight: theme.WeightRegular,
			})
			return
		}
		ui.Text(locales.ExtConfigFollowSession()).Style(theme.Text(theme.TextMD), s.TextColor(s.Palette.TextMuted))
	case "number":
		sig := eui.draftFor(f.Key, extConfigString(detail.Config, f.Key, f.Default))
		ui.Row().Style(s.Width(extControlWidth), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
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
		ui.Row().Style(s.Width(extControlWidth), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			kit.TextInput(sig).Placeholder(f.Placeholder).Key("ext-str:"+f.Key).Style(s.Grow(1), s.MinWidth(0), theme.Text(theme.TextMD))
			kit.SecondaryButton(locales.CommonSave()).Key("ext-str-save:" + f.Key).OnClick(func() {
				patchExtensionConfigValues(st, hub, item.Path, map[string]any{f.Key: sig.Peek()})
			})
		})
	}
}

func viewExtReadmeTab(ts *theme.ThemeState, eui *ExtensionsUIState, act Actions, readme string) {
	viewExtOverview(ts, eui, gateway.ExtensionItem{}, &gateway.ExtensionDetailPayload{Readme: readme})
}
