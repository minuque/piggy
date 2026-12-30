package extensions

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type extOverviewState struct {
	Mode             *ui.Signal[int]
	ActiveStep       *ui.Signal[int]
	SelectedNode     *ui.Signal[string]
	ArchShowSource   *ui.Signal[bool]
	ArchZoomOpen     *ui.Signal[bool]
	SandboxSelected  *ui.Signal[string]
	SandboxCustom    *ui.Signal[string]
	SandboxSubmitted *ui.Signal[bool]
	SandboxActionID  *ui.Signal[string]
	CollapsibleOpen  map[string]*ui.Signal[bool]
	MermaidCache     *kit.MermaidCache
}

func newExtOverviewState() *extOverviewState {
	return &extOverviewState{
		Mode:             ui.NewSignal(0),
		ActiveStep:       ui.NewSignal(0),
		SelectedNode:     ui.NewSignal(""),
		ArchShowSource:   ui.NewSignal(false),
		ArchZoomOpen:     ui.NewSignal(false),
		SandboxSelected:  ui.NewSignal(""),
		SandboxCustom:    ui.NewSignal(""),
		SandboxSubmitted: ui.NewSignal(false),
		SandboxActionID:  ui.NewSignal(""),
		CollapsibleOpen:  make(map[string]*ui.Signal[bool]),
		MermaidCache:     kit.NewMermaidCache(kit.DefaultMermaidCacheCap),
	}
}

func (ov *extOverviewState) reset() {
	ov.Mode.Set(0)
	ov.ActiveStep.Set(0)
	ov.SelectedNode.Set("")
	ov.ArchShowSource.Set(false)
	ov.ArchZoomOpen.Set(false)
	ov.SandboxSelected.Set("")
	ov.SandboxCustom.Set("")
	ov.SandboxSubmitted.Set(false)
	ov.SandboxActionID.Set("")
	clear(ov.CollapsibleOpen)
}

func (ov *extOverviewState) collapsibleSignal(key string) *ui.Signal[bool] {
	sig, ok := ov.CollapsibleOpen[key]
	if !ok {
		sig = ui.NewSignal(false)
		ov.CollapsibleOpen[key] = sig
	}
	return sig
}

func overviewToneColors(tone string) (fg, bg, border s.Color) {
	switch strings.ToLower(strings.TrimSpace(tone)) {
	case "accent":
		return theme.AccentInk, theme.SelectedBg, theme.Line(theme.AccentInk)
	case "cyan":
		return theme.Cyan, theme.CyanSubtle, theme.Line(theme.Cyan)
	case "success":
		return s.Palette.Success, theme.SuccessSubtle, theme.Line(s.Palette.Success)
	case "warning":
		return s.Palette.Warning, theme.WarningSubtle, theme.Line(s.Palette.Warning)
	case "danger":
		return s.Palette.Danger, theme.DangerSubtle, theme.Line(s.Palette.Danger)
	default:
		return s.Palette.TextMuted, s.Palette.SurfaceHover, s.Palette.Border
	}
}

func viewExtOverview(ts *theme.ThemeState, eui *ExtensionsUIState, item gateway.ExtensionItem, detail *gateway.ExtensionDetailPayload) {
	if eui.OverviewUI == nil {
		eui.OverviewUI = newExtOverviewState()
	}
	ov := eui.OverviewUI
	spec := detail.Overview
	if spec == nil {
		body := readmeBody(item, detail.Readme)
		if strings.TrimSpace(body) == "" {
			kit.EmptyState(kit.EmptyStateSpec{
				Key:         "ext-no-readme",
				Size:        kit.EmptyPage,
				Kind:        kit.EmptyFirstUse,
				Figure:      hairline.Riffle,
				Title:       locales.ExtNoReadme(),
				Description: locales.EmptyExtReadmeDesc(),
			})
			return
		}
		opts := eui.readmeOptions(ts, ui.Current().Theme())
		ui.ScrollView().Key("ext-readme-scroll:"+item.Path).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, theme.Space7, theme.Space5, 0)).Children(func() {
				viewExtMarkdownWithDetails(item.Path, body, eui, opts)
			})
		})
		return
	}

	hasInteractive := spec.Interactive != nil && (len(spec.Interactive.Nodes) > 0 || len(spec.Interactive.Steps) > 0 || spec.Interactive.Sandbox != nil)
	hasArch := spec.Architecture != nil && strings.TrimSpace(spec.Architecture.Mermaid) != ""
	cleanedReadme := cleanReadmeForOverview(item, detail.Readme)
	opts := eui.readmeOptions(ts, ui.Current().Theme())

	ui.ScrollView().Key("ext-overview-scroll:"+item.Path).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(0, theme.Space7, theme.Space6, 0), s.Gap(theme.Space4)).Children(func() {
			if strings.TrimSpace(spec.Summary) != "" || (hasInteractive && hasArch) {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center), s.Wrap(true)).Children(func() {
					if strings.TrimSpace(spec.Summary) != "" {
						ui.Text(spec.Summary).Style(
							theme.Text(theme.TextMD),
							s.TextColor(s.Palette.TextMuted),
							s.Grow(1),
							s.MinWidth(220),
						)
					} else {
						ui.Spacer()
					}
					if hasInteractive && hasArch {
						seg := ui.Segmented(ov.Mode, locales.ExtOverviewInteractive(), locales.ExtOverviewArchitecture())
						seg.Key("ext-overview-mode:"+item.Path).
							Label(locales.ExtTabReadme()).
							Style(s.Height(theme.ControlSM), s.Padding(theme.SpaceHalf), s.Radius(theme.RadiusSM), theme.Text(theme.TextSM))
						for i := range 2 {
							seg.Choice(i).Style(s.Padding(0, theme.Space2), s.Radius(theme.RadiusXS))
						}
					}
				})
			}

			switch {
			case hasInteractive && hasArch:
				ui.DynamicOn(ov.Mode.Get, func(mode int) {
					ui.Box().Key("ext-ov-mode:"+item.Path+":"+strconv.Itoa(mode)).Style(s.Width(s.Fill), kit.ViewSwitchMotion()).Children(func() {
						if mode == 1 {
							viewExtOverviewArch(ts, ov, item.Path, spec.Architecture)
							return
						}
						viewExtOverviewInteractive(ov, item.Path, spec.Interactive)
					})
				})
			case hasInteractive:
				viewExtOverviewInteractive(ov, item.Path, spec.Interactive)
			case hasArch:
				viewExtOverviewArch(ts, ov, item.Path, spec.Architecture)
			}

			if len(spec.Highlights) > 0 {
				viewExtOverviewHighlights(spec.Highlights)
			}

			if strings.TrimSpace(cleanedReadme) != "" {
				ui.Divider()
				ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
					viewExtMarkdownWithDetails(item.Path, cleanedReadme, eui, opts)
				})
			}
		})
	})
}

func viewExtOverviewInteractive(ov *extOverviewState, extPath string, inter *gateway.ExtensionOverviewInteractive) {
	if inter == nil {
		return
	}
	if strings.EqualFold(inter.Kind, "flow") && len(inter.Nodes) > 0 {
		viewExtOverviewFlow(ov, extPath, inter)
		return
	}
	viewExtOverviewWalkthrough(ov, extPath, inter)
}

func viewExtOverviewHighlights(items []gateway.ExtensionOverviewHighlight) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Wrap(true)).Children(func() {
		for i, h := range items {
			fg, bg, _ := overviewToneColors("accent")
			ui.Column().Key("ext-hl:"+h.Title+":"+strconv.Itoa(i)).Style(
				s.Grow(1),
				s.Basis(180),
				s.MinWidth(180),
				s.Padding(theme.Space3, theme.Space4),
				s.Gap(theme.Space1),
				s.Radius(theme.RadiusLG),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(theme.BorderSubtle),
			).Children(func() {
				if strings.TrimSpace(h.Kicker) != "" {
					ui.Row().Style(s.Align(s.Center)).Children(func() {
						kit.Tag(h.Kicker, fg, bg)
					})
				}
				ui.Text(h.Title).Style(
					theme.Text(theme.TextMD),
					s.FontWeight(theme.WeightSemibold),
					s.TextColor(s.Palette.Text),
				)
				ui.Text(h.Description).Style(
					theme.Text(theme.TextSM),
					s.TextColor(s.Palette.TextMuted),
				)
			})
		}
	})
}

func viewOverviewStepPills(ov *extOverviewState, extPath string, steps []gateway.ExtensionOverviewStep, trailing func(), onSelect func(idx int)) {
	if len(steps) == 0 && trailing == nil {
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center), s.Wrap(true)).Children(func() {
		for i, step := range steps {
			idx := i
			st := step
			active := func() bool { return ov.ActiveStep.Get() == idx }
			ui.ButtonBase().Key("ext-step:"+extPath+":"+st.ID).Label(st.Label).Style(
				s.Padding(theme.Space1, theme.Space3),
				s.Radius(theme.RadiusFull),
				s.BorderWidth(1),
				s.Background(func() s.Color {
					if active() {
						return theme.SelectedBg
					}
					return s.Palette.Background
				}),
				s.BorderColor(func() s.Color {
					if active() {
						return theme.Line(theme.AccentInk)
					}
					return s.Palette.Border
				}),
				s.Hover(s.Background(theme.HoverBg)),
				s.Pressed(s.Background(s.Palette.SurfacePressed)),
				s.Cursor(s.CursorPointer),
				ui.Animate(kit.FadeTx),
			).OnClick(func() {
				ov.ActiveStep.Set(idx)
				if onSelect != nil {
					onSelect(idx)
				}
			}).Children(func() {
				ui.Text(st.Label).Style(
					theme.Text(theme.TextSM),
					s.FontWeight(func() s.Weight {
						if active() {
							return theme.WeightSemibold
						}
						return theme.WeightMedium
					}),
					s.TextColor(func() s.Color {
						if active() {
							return theme.AccentInk
						}
						return s.Palette.TextMuted
					}),
				)
			})
		}
		if trailing != nil {
			ui.Spacer()
			trailing()
		}
	})
}
