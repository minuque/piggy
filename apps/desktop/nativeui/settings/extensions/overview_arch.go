package extensions

import (
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func extZoomIconButton(key, label string, onClick func()) ui.Element {
	b := ui.Button("").
		Key(key).
		Label(label).
		Tooltip(label).
		Style(
			s.Padding(theme.Space1),
			s.Background(s.Transparent),
			s.BorderWidth(0),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.HoverBg)),
			s.Pressed(s.Background(s.Palette.SurfacePressed)),
			ui.Animate(kit.FadeTx),
		).
		OnClick(onClick)
	return b.Children(func() {
		theme.StaticIconFor(b, "maximize-2", theme.IconMD, s.Palette.TextMuted, s.Palette.Text)
	})
}

func viewExtOverviewArch(ts *theme.ThemeState, ov *extOverviewState, extPath string, arch *gateway.ExtensionOverviewArchitecture) {
	if arch == nil || strings.TrimSpace(arch.Mermaid) == "" {
		return
	}
	ui.Dynamic(func() {
		svgDoc, err := ov.MermaidCache.Render("mermaid", arch.Mermaid, ts.BodyFont(), 0)
		ui.Column().Key("ext-arch:"+extPath).Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceHalf)).Children(func() {
					if strings.TrimSpace(arch.Title) != "" {
						ui.Text(arch.Title).Style(
							theme.Text(theme.TextMD),
							s.FontWeight(theme.WeightSemibold),
							s.TextColor(s.Palette.Text),
						)
					}
					if strings.TrimSpace(arch.Caption) != "" {
						ui.Text(arch.Caption).Style(
							theme.Text(theme.TextSM),
							s.TextColor(s.Palette.TextMuted),
						)
					}
				})
				ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center), s.NoShrink(true)).Children(func() {
					toggleLabel := func() string {
						if ov.ArchShowSource.Get() {
							return locales.ExtOverviewDiagram()
						}
						return locales.ExtOverviewSource()
					}
					kit.SmallGhostButton("").Key("ext-arch-toggle:" + extPath).Label(toggleLabel).OnClick(func() {
						ov.ArchShowSource.Update(func(v bool) bool { return !v })
					}).Children(func() {
						ui.Text(toggleLabel).Style(theme.Text(theme.TextSM))
					})
					theme.SmallCopyIconButton(func() {
						mygo.Clipboard.WriteText(arch.Mermaid)
					}).Key("ext-arch-copy:" + extPath)
					if err == nil && svgDoc != nil {
						extZoomIconButton("ext-arch-zoom:"+extPath, locales.ExtOverviewZoom(), func() {
							ov.ArchZoomOpen.Set(true)
						})
					}
				})
			})

			ui.Show(ov.ArchShowSource, func() {
				ui.Box().Key("ext-arch-src:"+extPath).Style(s.Width(s.Fill), kit.ViewSwitchMotion()).Children(func() {
					viewMermaidSourceBox(ts, arch.Mermaid, "")
				})
			}, func() {
				ui.Box().Key("ext-arch-svg:"+extPath).Style(s.Width(s.Fill), kit.ViewSwitchMotion()).Children(func() {
					if err != nil || svgDoc == nil {
						badge := locales.MermaidRenderFailed()
						detail := ""
						if err != nil {
							badge, detail = kit.FormatMermaidError(err)
						}
						viewMermaidSourceBox(ts, arch.Mermaid, badge)
						if detail != "" {
							ui.Text(detail).Style(theme.Text(theme.TextXS), s.TextColor(s.Palette.Danger))
						}
						return
					}
					viewExtMermaidSurface(svgDoc, func() { ov.ArchZoomOpen.Set(true) })
				})
			})
		})

		if err == nil && svgDoc != nil {
			title := arch.Title
			if strings.TrimSpace(title) == "" {
				title = locales.MermaidDiagram()
			}
			viewExtMermaidZoomDialog(ov.ArchZoomOpen, svgDoc, title)
		}
	})
}

func viewMermaidSourceBox(ts *theme.ThemeState, code, errBadge string) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Background(theme.SubtleBg),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
		s.Radius(theme.RadiusMD),
		s.Overflow(s.Clip),
	).Role(ui.RoleGroup).Label(locales.MermaidSource()).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Padding(theme.Space1, theme.Space3),
			s.Gap(theme.Space2),
		).Children(func() {
			ui.Text("mermaid").Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted)).Unselectable()
			if errBadge != "" {
				ui.Text(errBadge).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.Danger)).Unselectable()
			}
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(360)).Children(func() {
			ui.Box().Style(s.Padding(theme.Space2, theme.Space3, theme.Space3, theme.Space3)).Children(func() {
				ui.Text(code).Style(s.Font(ts.MonoFont), theme.Text(theme.TextSM), s.TextColor(s.Palette.Text))
			})
		})
	})
}

func viewExtMermaidSurface(svgDoc *ui.SVG, onZoom func()) {
	w, h := svgDoc.Size()
	ui.Row().Style(
		s.Width(s.Fill),
		s.Justify(s.Center),
		s.Padding(theme.Space4),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
	).Children(func() {
		btn := ui.ButtonBase().Label(locales.ExtOverviewZoom()).Style(
			s.MaxWidth(s.Percent(100)),
			s.Cursor(s.CursorZoomIn),
			s.Radius(theme.RadiusXS),
		).OnClick(onZoom)
		btn.Children(func() {
			img := ui.Image(svgDoc).Fit(ui.Contain)
			is := s.Of(s.MaxWidth(s.Percent(100)))
			if w > 0 && h > 0 {
				is = s.Of(is, s.Width(w), s.Height(s.Auto), s.AspectRatio(w/h))
			}
			img.Style(is).Label(locales.MermaidDiagram())
		})
	})
}

func viewExtMermaidZoomDialog(open *ui.Signal[bool], svgDoc *ui.SVG, title string) {
	w, h := svgDoc.Size()
	kit.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(theme.Scrim), kit.DialogBackdropMotion())
		panel.Style(
			theme.DialogSurface(),
			kit.DialogPanelMotion(),
			s.Background(s.Palette.Background),
			s.Width(s.Percent(88)),
			s.MaxWidth(1120),
			s.MaxHeight(s.Percent(86)),
			s.Padding(theme.Space4),
			s.Gap(theme.Space3),
		).Label(title).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space2)).Children(func() {
				ui.Text(title).Style(
					theme.Text(theme.TextLG),
					s.FontWeight(theme.WeightSemibold),
					s.TextColor(s.Palette.Text),
					s.Grow(1),
					s.MinWidth(0),
				)
				theme.SmallCloseButton(locales.CommonClose()).OnClick(func() {
					open.Set(false)
				})
			})
			ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.Justify(s.Center),
					s.Padding(theme.Space4),
					s.Radius(theme.RadiusMD),
					s.Background(theme.SurfaceCard),
				).Children(func() {
					img := ui.Image(svgDoc).Fit(ui.Contain)
					is := s.Of(s.MaxWidth(s.Percent(100)))
					if w > 0 && h > 0 {
						is = s.Of(is, s.Width(w*1.35), s.Height(s.Auto), s.AspectRatio(w/h))
					}
					img.Style(is).Label(locales.MermaidDiagram())
				})
			})
		})
	})
}

func extMarkdownCodeBlock(eui *ExtensionsUIState, ts *theme.ThemeState) func(*markdown.CodeBlockView) {
	return func(b *markdown.CodeBlockView) {
		b.TabSize = 2
		if !kit.IsMermaidLanguage(b.Language) {
			theme.RenderMarkdownCodeBlock(b, ts.MonoFont, ts.MarkdownSize.Get())
			return
		}
		if eui.OverviewUI == nil {
			eui.OverviewUI = newExtOverviewState()
		}
		showSource := ui.NewSignal(false)
		zoomOpen := ui.NewSignal(false)
		ui.Dynamic(func() {
			if b.Open() {
				theme.RenderMarkdownCodeBlock(b, ts.MonoFont, ts.MarkdownSize.Get())
				return
			}
			svgDoc, err := eui.OverviewUI.MermaidCache.Render(b.Language, b.Code(), ts.BodyFont(), 0)
			if err != nil || svgDoc == nil {
				theme.RenderMarkdownCodeBlock(b, ts.MonoFont, ts.MarkdownSize.Get())
				return
			}
			ui.Column().Style(s.Width(s.Fill), s.Margin(theme.Space2, 0), s.Gap(theme.Space1)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.End), s.Gap(theme.Space1)).Children(func() {
					kit.SmallGhostButton("").Label(func() string {
						if showSource.Get() {
							return locales.ExtOverviewDiagram()
						}
						return locales.ExtOverviewSource()
					}).OnClick(func() {
						showSource.Update(func(v bool) bool { return !v })
					}).Children(func() {
						ui.Text(func() string {
							if showSource.Get() {
								return locales.ExtOverviewDiagram()
							}
							return locales.ExtOverviewSource()
						}).Style(theme.Text(theme.TextSM))
					})
					theme.SmallCopyIconButton(func() {
						mygo.Clipboard.WriteText(b.Code())
					})
					extZoomIconButton("", locales.ExtOverviewZoom(), func() {
						zoomOpen.Set(true)
					})
				})
				ui.Show(showSource, func() {
					ui.Box().Style(
						s.Width(s.Fill),
						s.Background(theme.SubtleBg),
						s.BorderWidth(1),
						s.BorderColor(theme.BorderSubtle),
						s.Radius(theme.RadiusMD),
						s.Overflow(s.Clip),
					).Children(func() {
						b.Body()
					})
				}, func() {
					viewExtMermaidSurface(svgDoc, func() { zoomOpen.Set(true) })
				})
			})
			viewExtMermaidZoomDialog(zoomOpen, svgDoc, locales.MermaidDiagram())
		})
	}
}
