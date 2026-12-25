package transcript

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	pele "github.com/Broderick-Westrope/pele-go"
	_ "github.com/Broderick-Westrope/pele-go/all"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	mermaidRenderTimeout  = 1500 * time.Millisecond
	mermaidCacheMaxSize   = 64
	mermaidDefaultMaxW    = 740.0
	mermaidDefaultPadPx   = 12.0
	mermaidFontSize       = 14.0
	mermaidRadiusPx       = "4"
	mermaidColorMixPrefix = "color-mix(in srgb,var(--_a) "
	mermaidColorMixSuffix = "%,var(--_bg))"
)

var mermaidDialectHeaders = map[string]string{
	"mermaid":            "",
	"mmd":                "",
	"flowchart":          "flowchart TD",
	"flowchart-v2":       "flowchart TD",
	"flowchart-elk":      "flowchart-elk TD",
	"graph":              "graph TD",
	"sequencediagram":    "sequenceDiagram",
	"sequence":           "sequenceDiagram",
	"statediagram":       "stateDiagram-v2",
	"statediagram-v2":    "stateDiagram-v2",
	"classdiagram":       "classDiagram",
	"classdiagram-v2":    "classDiagram",
	"erdiagram":          "erDiagram",
	"gantt":              "gantt",
	"pie":                "pie",
	"mindmap":            "mindmap",
	"gitgraph":           "gitGraph",
	"timeline":           "timeline",
	"journey":            "journey",
	"quadrantchart":      "quadrantChart",
	"requirementdiagram": "requirementDiagram",
	"requirement":        "requirementDiagram",
	"sankey":             "sankey-beta",
	"sankey-beta":        "sankey-beta",
	"xychart":            "xychart-beta",
	"xychart-beta":       "xychart-beta",
	"block-beta":         "block-beta",
	"packet-beta":        "packet-beta",
	"kanban":             "kanban",
	"architecture":       "architecture-beta",
	"architecture-beta":  "architecture-beta",
	"c4context":          "C4Context",
	"c4container":        "C4Container",
	"c4component":        "C4Component",
	"c4dynamic":          "C4Dynamic",
	"c4deployment":       "C4Deployment",
	"radar":              "radar-beta",
	"radar-beta":         "radar-beta",
	"treemap":            "treemap-beta",
	"treemap-beta":       "treemap-beta",
	"treeview":           "treeView-beta",
	"treeview-beta":      "treeView-beta",
	"venn":               "venn-beta",
	"venn-beta":          "venn-beta",
	"wardley":            "wardley-beta",
	"wardley-beta":       "wardley-beta",
	"ishikawa":           "ishikawa-beta",
	"ishikawa-beta":      "ishikawa-beta",
	"railroad":           "railroad-beta",
	"railroad-beta":      "railroad-beta",
	"cynefin":            "cynefin-beta",
	"cynefin-beta":       "cynefin-beta",
	"usecase":            "usecase-beta",
	"usecase-beta":       "usecase-beta",
	"swimlane":           "swimlane-beta",
	"swimlane-beta":      "swimlane-beta",
	"agentflow":          "agentflow-beta",
	"agentflow-beta":     "agentflow-beta",
	"eventmodeling":      "eventmodeling",
}

func isMermaidLanguage(lang string) bool {
	_, ok := mermaidDialectHeaders[strings.ToLower(strings.TrimSpace(lang))]
	return ok
}

type mermaidEntry struct {
	svg *ui.SVG
	err error
}

func (s *State) codeFont() string {
	if s.mdCodeFont != "" {
		return s.mdCodeFont
	}
	return theme.DefaultCodeFont
}

func (s *State) viewCodeBlock(b *markdown.CodeBlockView) {
	b.TabSize = 2
	if isMermaidLanguage(b.Language) {
		s.viewMermaidCodeBlock(b)
		return
	}
	theme.RenderMarkdownCodeBlock(b, s.codeFont, s.mdUISize)
}

func (s *State) renderMermaid(lang, code string) (*ui.SVG, error) {
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return nil, nil
	}
	normLang := strings.ToLower(strings.TrimSpace(lang))
	font := s.mdUIFont
	if font == "" {
		font = theme.DefaultUIFont
	}
	size := mermaidFontSize
	key := normLang + "\x00" + trimmed + "\x00" + font + "\x00" + strconv.FormatFloat(size, 'f', -1, 64)
	if entry, found := s.mermaidCache[key]; found {
		return entry.svg, entry.err
	}
	source := normalizeMermaidSource(normLang, trimmed)
	svgDoc, err := renderMermaidSVG(source, font, size)
	entry := mermaidEntry{svg: svgDoc, err: err}
	if len(s.mermaidCache) >= mermaidCacheMaxSize {
		clear(s.mermaidCache)
	}
	s.mermaidCache[key] = entry
	return entry.svg, entry.err
}

func normalizeMermaidSource(normLang, source string) string {
	if pele.Supports(source) {
		return source
	}
	if header := mermaidDialectHeaders[normLang]; header != "" {
		return header + "\n" + source
	}
	return source
}

func renderMermaidSVG(source, font string, size float64) (*ui.SVG, error) {
	ctx, cancel := context.WithTimeout(context.Background(), mermaidRenderTimeout)
	defer cancel()
	opts := pele.Options{
		FontFamily:     pele.Ptr(font),
		FontFamilyMono: pele.Ptr(font),
		FontSize:       pele.Ptr(size),
		Measurer:       shapeMeasurer{font: font},
		MaxWidth:       pele.Ptr(mermaidDefaultMaxW),
		Padding:        pele.Ptr(mermaidDefaultPadPx),
		Responsive:     pele.Ptr(false),
	}
	res, err := pele.Render(ctx, source, opts)
	if err != nil {
		return nil, err
	}
	adapted := adaptMermaidSVG(res.SVG)
	return ui.ParseSVG([]byte(adapted))
}

type shapeMeasurer struct {
	font string
}

func (m shapeMeasurer) Width(text string, size float64, st pele.Style) float64 {
	if st&(pele.Sub|pele.Sup) != 0 {
		size /= 1.2
	}
	weight := 400
	if st&pele.Bold != 0 {
		weight = 700
	}
	attrs := style.Of(
		style.Font(m.font),
		style.FontSize(float32(size)),
		style.FontWeight(weight),
		style.Italic(st&pele.Italic != 0),
	)
	return float64(ui.ShapeText(text, attrs, 0).Width)
}

func adaptMermaidSVG(raw string) string {
	var lightMix strings.Builder
	var darkMix strings.Builder
	mixIndex := map[string]int{}
	s := expandMermaidColorMix(raw, mixIndex, &lightMix, &darkMix)
	s = strings.ReplaceAll(s, ` style="rx:var(--_r)"`, ` rx="`+mermaidRadiusPx+`"`)
	s = strings.ReplaceAll(s, ` style="rx:var(--_r);`, ` rx="`+mermaidRadiusPx+`" style="`)
	openEnd := strings.IndexByte(s, '>')
	if openEnd < 0 {
		return s
	}
	css := `<style>:root{` + mermaidVarsCSS(theme.MermaidLight) + lightMix.String() + `}` +
		`@media (prefers-color-scheme:dark){:root{` + mermaidVarsCSS(theme.MermaidDark) + darkMix.String() + `}}</style>`
	return s[:openEnd+1] + css + s[openEnd+1:]
}

func mermaidVarsCSS(p theme.DiagramPalette) string {
	return "--pele-bg:" + p.Bg + ";" +
		"--pele-fg:" + p.Fg + ";" +
		"--pele-muted:" + p.Muted + ";" +
		"--pele-line:" + p.Line + ";" +
		"--pele-surface:" + p.Surface + ";" +
		"--pele-surface-alt:" + p.SurfaceAlt + ";" +
		"--pele-border:" + p.Border + ";" +
		"--pele-accent:" + p.Accent + ";" +
		"--pele-critical:" + p.Critical + ";" +
		"--pele-radius:" + mermaidRadiusPx + "px;"
}

func expandMermaidColorMix(s string, seen map[string]int, lightOut, darkOut *strings.Builder) string {
	if !strings.Contains(s, mermaidColorMixPrefix) {
		return s
	}
	var out strings.Builder
	out.Grow(len(s))
	rest := s
	for {
		start := strings.Index(rest, mermaidColorMixPrefix)
		if start < 0 {
			out.WriteString(rest)
			return out.String()
		}
		out.WriteString(rest[:start])
		afterPrefix := rest[start+len(mermaidColorMixPrefix):]
		end := strings.Index(afterPrefix, mermaidColorMixSuffix)
		if end < 0 {
			out.WriteString(rest[start:])
			return out.String()
		}
		pctText := strings.TrimSpace(afterPrefix[:end])
		pct, err := strconv.ParseFloat(pctText, 64)
		if err != nil {
			out.WriteString(rest[start : start+len(mermaidColorMixPrefix)+end+len(mermaidColorMixSuffix)])
			rest = afterPrefix[end+len(mermaidColorMixSuffix):]
			continue
		}
		idx, exists := seen[pctText]
		if !exists {
			idx = len(seen)
			seen[pctText] = idx
			ratio := math.Max(0, math.Min(1, pct/100))
			lightHex := theme.MixHexSRGB(theme.MermaidLight.SurfaceAlt, theme.MermaidLight.Bg, ratio)
			darkHex := theme.MixHexSRGB(theme.MermaidDark.SurfaceAlt, theme.MermaidDark.Bg, ratio)
			fmt.Fprintf(lightOut, "--pele-mix-%d:%s;", idx, lightHex)
			fmt.Fprintf(darkOut, "--pele-mix-%d:%s;", idx, darkHex)
		}
		fmt.Fprintf(&out, "var(--pele-mix-%d)", idx)
		rest = afterPrefix[end+len(mermaidColorMixSuffix):]
	}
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

func formatMermaidError(err error) (string, string) {
	var pe *pele.Error
	if errors.As(err, &pe) && pe.Line > 0 {
		return locales.MermaidSyntaxError(pe.Line), pe.Error()
	}
	return locales.MermaidRenderFailed(), err.Error()
}

func viewMermaidErrorBlock(b *markdown.CodeBlockView, err error) {
	langLabel := b.Language
	if langLabel == "" {
		langLabel = "mermaid"
	}
	badge, detail := formatMermaidError(err)
	ui.Column().Style(
		style.Width(style.Fill),
		style.Background(theme.CodeSurfaceBg),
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
	openPreview := func() {
		s.OpenLightbox([]LightboxImage{{
			Source:  svgDoc,
			Title:   locales.DiagramPreviewLabel(),
			Diagram: true,
		}}, 0)
	}
	box := ui.Column().Group().Style(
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
				theme.SmallIconButton("shapes", locales.BoardEditMermaid()).
					Key("mermaid-edit").
					Style(style.Radius(theme.RadiusFull)).
					OnClick(func() {
						s.OnEditMermaid(normalizeMermaidSource(strings.ToLower(strings.TrimSpace(b.Language)), strings.TrimSpace(b.Code())))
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
				style.Background(theme.CodeSurfaceBg),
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
