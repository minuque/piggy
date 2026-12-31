package extensions

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type extOverviewState struct {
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

func viewExtOverview(ts *theme.ThemeState, eui *ExtensionsUIState, item gateway.ExtensionItem, detail *gateway.ExtensionDetailPayload, failed bool) {
	if eui.OverviewUI == nil {
		eui.OverviewUI = newExtOverviewState()
	}
	ov := eui.OverviewUI
	spec := detail.Overview
	body := readmeBody(item, detail.Readme)
	var arch *gateway.ExtensionOverviewArchitecture
	if spec != nil {
		body = cleanReadmeForOverview(item, detail.Readme)
		if spec.Architecture != nil && strings.TrimSpace(spec.Architecture.Mermaid) != "" {
			arch = spec.Architecture
		}
	}
	hasDocs := strings.TrimSpace(body) != "" || arch != nil

	page := ui.Column().Key("ext-overview:"+item.Path).Style(s.Width(s.Fill), s.Gap(theme.Space5), s.NoShrink(true))
	if !hasDocs {
		page.Style(s.Grow(1))
	}
	page.Children(func() {
		if spec != nil && hasExtDemo(spec.Interactive) {
			viewExtSection(locales.ExtOverviewTryIt(), func() {
				viewExtOverviewInteractive(ov, item.Path, spec.Interactive)
			})
		}
		viewExtCapabilities(ts, detail)
		if !hasDocs {
			if !failed && spec == nil && len(detail.Tools) == 0 && len(detail.Commands) == 0 {
				kit.EmptyState(kit.EmptyStateSpec{
					Key:         "ext-no-readme",
					Size:        kit.EmptyPage,
					Kind:        kit.EmptyFirstUse,
					Figure:      hairline.Riffle,
					Title:       locales.ExtNoReadme(),
					Description: locales.EmptyExtReadmeDesc(),
				})
			}
			return
		}
		viewExtSection(locales.ExtTabReadme(), func() {
			if strings.TrimSpace(body) != "" {
				viewExtMarkdownWithDetails(item.Path, body, eui, eui.readmeOptions(ts, ui.Current().Theme()))
			}
			if arch != nil {
				open := ov.collapsibleSignal("architecture")
				trigger := ui.ButtonBase().Key("ext-arch:"+item.Path).Label(locales.ExtOverviewArchitecture()).Style(
					s.Width(s.Fill),
					s.Padding(theme.Space2, 0),
					s.Gap(theme.Space2),
					s.Align(s.Center),
					s.Justify(s.Start),
					s.Background(s.Transparent),
					s.Cursor(s.CursorPointer),
				).OnClick(func() { open.Set(!open.Peek()) })
				trigger.Children(func() {
					shared.ExpandChevron(trigger, open.Get, theme.IconMD)
					ui.Text(locales.ExtOverviewArchitecture()).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium))
				})
				ui.Show(open.Get, func() {
					ui.Column().Style(s.Width(s.Fill), shared.ExpandPanelMotion()).Children(func() {
						viewExtOverviewArch(ts, ov, item.Path, arch)
					})
				})
			}
		})
	})
}

func hasExtDemo(inter *gateway.ExtensionOverviewInteractive) bool {
	return inter != nil && (len(inter.Nodes) > 0 || len(inter.Steps) > 0 || inter.Sandbox != nil)
}

func viewExtSection(title string, content func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.NoShrink(true)).Children(func() {
		ui.Text(title).Style(theme.Text(theme.TextMD), s.FontWeight(theme.WeightMedium), s.TextColor(s.Palette.TextMuted))
		content()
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
