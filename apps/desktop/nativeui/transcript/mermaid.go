package transcript

import (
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

func (s *State) viewMermaidCard(b *markdown.CodeBlockView, svgDoc *ui.SVG, showSource *ui.Signal[bool]) {
	kit.ViewDiagram(kit.Diagram{
		Key:        "mermaid",
		Label:      locales.MermaidDiagram(),
		SVG:        svgDoc,
		Source:     b.Code,
		ShowSource: showSource,
		ViewSource: func() {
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
		},
		Open: func(origin ui.Rect) { s.openDiagram(svgDoc, locales.DiagramPreviewLabel(), origin) },
	}).Style(style.Margin(theme.Space4, 0))
}

func (s *State) openDiagram(svgDoc *ui.SVG, title string, origin ui.Rect) {
	s.OpenLightboxFrom([]LightboxImage{{Source: svgDoc, Title: title, Diagram: true}}, 0, origin)
}
