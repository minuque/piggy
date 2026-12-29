package transcript

import (
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (s *State) codeFont() string {
	if s.mdCodeFont != "" {
		return s.mdCodeFont
	}
	return theme.DefaultCodeFont
}

func (s *State) viewCodeBlock(b *markdown.CodeBlockView) {
	b.TabSize = 2
	if kit.IsMermaidLanguage(b.Language) {
		s.viewMermaidCodeBlock(b)
		return
	}
	theme.RenderMarkdownCodeBlock(b, s.codeFont, s.mdUISize)
}

func (s *State) renderMermaid(lang, code string) (*ui.SVG, error) {
	return s.mermaidCache.Render(lang, code, s.mdUIFont, 0)
}

func (s *State) viewMermaidCodeBlock(b *markdown.CodeBlockView) {
	showSource := ui.NewSignal(false)
	ui.Dynamic(func() {
		if b.Open() {
			theme.RenderMarkdownCodeBlock(b, s.codeFont, s.mdUISize)
			return
		}
		_ = s.mdFontRev.Get()
		svgDoc, err := s.renderMermaid(b.Language, b.Code())
		if err != nil || svgDoc == nil {
			if err != nil {
				viewMermaidErrorBlock(b, err)
				return
			}
			theme.RenderMarkdownCodeBlock(b, s.codeFont, s.mdUISize)
			return
		}
		s.viewMermaidCard(b, svgDoc, showSource)
	})
}

func viewMermaidErrorBlock(b *markdown.CodeBlockView, err error) {
	langLabel := b.Language
	if langLabel == "" {
		langLabel = "mermaid"
	}
	badge, detail := kit.FormatMermaidError(err)
	ui.Column().Style(
		style.Width(style.Fill),
		style.Background(theme.SubtleBg),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSubtle),
		style.Radius(theme.RadiusMD),
		style.Overflow(style.Clip),
	).Role(ui.RoleGroup).Label(locales.MermaidSource()).Children(func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Padding(theme.Space1, theme.Space2, theme.Space1, theme.Space3),
			style.Gap(theme.Space2),
		).Children(func() {
			ui.Text(langLabel).Style(
				theme.Text(theme.TextSM),
				style.TextColor(style.Palette.TextMuted),
			).Unselectable()
			ui.Text(badge).Style(
				theme.Text(theme.TextSM),
				style.TextColor(style.Palette.Danger),
			).Unselectable().Tooltip(detail)
			ui.Spacer()
			b.CopyButton()
		})
		b.Body()
	})
}

func mermaidPillButton(key, icon string, label func() string, onClick func()) ui.Element {
	b := ui.Button("").
		Key(key).
		Label(label).
		Tooltip(label).
		Style(
			style.Padding(theme.Space1),
			style.Radius(theme.RadiusFull),
			style.Background(style.Transparent),
			style.BorderWidth(0),
			style.Cursor(style.CursorPointer),
			style.Hover(style.Background(theme.HoverBg)),
			style.Pressed(style.Background(style.Palette.SurfacePressed)),
		).
		OnClick(onClick)
	return b.Children(func() {
		theme.StaticIconFor(b, icon, theme.IconMD, style.Palette.TextMuted, style.Palette.Text)
	})
}

func (s *State) viewMermaidCard(b *markdown.CodeBlockView, svgDoc *ui.SVG, showSource *ui.Signal[bool]) {
	var box ui.Element
	openPreview := func() {
		s.OpenLightboxFrom([]LightboxImage{{
			Source:  svgDoc,
			Title:   locales.DiagramPreviewLabel(),
			Diagram: true,
		}}, 0, box.Bounds())
	}
	box = ui.Column().Group().Style(
		style.Width(style.Fill),
		style.Margin(theme.Space4, 0),
		style.Padding(theme.Space8, 0, 0, 0),
	).Role(ui.RoleGroup).Label(locales.MermaidDiagram())

	box.Children(func() {
		ui.Row().Style(
			style.Position(style.Absolute),
			style.Top(theme.SpaceHalf),
			style.Right(theme.Space1),
			style.Align(style.Center),
			style.Gap(theme.SpaceHalf),
			style.Padding(theme.SpaceHalf),
			style.Radius(theme.RadiusFull),
			style.Background(style.Palette.Background),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Opacity(func() float32 {
				if showSource.Get() {
					return 1
				}
				return 0
			}),
			style.GroupHover(style.Opacity(1)),
			style.GroupFocusWithin(style.Opacity(1)),
			style.FocusWithin(style.Opacity(1)),
			ui.Animate(kit.FadeTx),
		).Children(func() {
			mermaidPillButton("mermaid-toggle", "code", func() string {
				if showSource.Get() {
					return locales.MermaidShowDiagram()
				}
				return locales.MermaidShowSource()
			}, func() {
				showSource.Update(func(v bool) bool { return !v })
			})
			if s.OnEditMermaid != nil {
				theme.SmallIconButton("palette", locales.BoardEditMermaid()).
					Key("mermaid-edit").
					Style(style.Radius(theme.RadiusFull)).
					OnClick(func() {
						s.OnEditMermaid(kit.NormalizeMermaidSource(b.Language, strings.TrimSpace(b.Code())))
					})
			}
			theme.SmallCopyIconButton(func() {
				mygo.Clipboard.WriteText(b.Code())
			}).Key("mermaid-copy").Style(style.Radius(theme.RadiusFull))
			mermaidPillButton("mermaid-fullscreen", "maximize-2", locales.MermaidFullscreen, openPreview)
		})

		ui.Show(showSource, func() {
			ui.Box().Style(
				style.Width(style.Fill),
				style.Background(theme.SubtleBg),
				style.BorderWidth(1),
				style.BorderColor(theme.BorderSubtle),
				style.Radius(theme.RadiusMD),
				style.Overflow(style.Clip),
			).Role(ui.RoleGroup).Label(locales.MermaidSource()).Children(func() {
				b.Body()
			})
		}, func() {
			viewMermaidDiagram(svgDoc, openPreview)
		})
	})
}

func viewMermaidDiagram(svgDoc *ui.SVG, onOpen func()) {
	w, h := svgDoc.Size()
	ui.Row().Style(
		style.Width(style.Fill),
		style.Justify(style.Center),
	).Children(func() {
		btn := ui.ButtonBase().
			Label(locales.MermaidFullscreen()).
			Style(
				style.MaxWidth(style.Percent(100)),
				style.Cursor(style.CursorZoomIn),
				style.Radius(theme.RadiusXS),
			).
			OnClick(onOpen)
		btn.Children(func() {
			img := ui.Image(svgDoc).Fit(ui.Contain)
			is := style.Of(style.MaxWidth(style.Percent(100)))
			if w > 0 && h > 0 {
				is = style.Of(is, style.Width(w), style.Height(style.Auto), style.AspectRatio(w/h))
			}
			img.Style(is).Label(locales.MermaidDiagram())
		})
	})
}
