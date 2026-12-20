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
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	mermaidRenderTimeout  = 1500 * time.Millisecond
	mermaidCacheMaxSize   = 64
	mermaidMaxFitWidth    = 1000
	mermaidDefaultMaxW    = 740.0
	mermaidDefaultPadPx   = 12.0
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

type mermaidPalette struct {
	bg         string
	fg         string
	muted      string
	line       string
	surface    string
	surfaceAlt string
	border     string
	accent     string
	critical   string
}

var (
	mermaidLightPalette = mermaidPalette{
		bg:         "#FFFFFF",
		fg:         "#18181B",
		muted:      "#4B5563",
		line:       "#52525B",
		surface:    "#F6F7F9",
		surfaceAlt: "#ECEEF2",
		border:     "#D4D7DF",
		accent:     "#5E6AD2",
		critical:   "#DC2626",
	}
	mermaidDarkPalette = mermaidPalette{
		bg:         "#191A20",
		fg:         "#F3F4F6",
		muted:      "#9CA3AF",
		line:       "#9CA3AF",
		surface:    "#20222A",
		surfaceAlt: "#272A34",
		border:     "#373B49",
		accent:     "#5E6AD2",
		critical:   "#DC2626",
	}
)

type mermaidEntry struct {
	svg *ui.SVG
	err error
}

func (s *State) viewCodeBlock(b *markdown.CodeBlockView) {
	b.TabSize = 2
	if isMermaidLanguage(b.Language) {
		s.viewMermaidCodeBlock(b)
		return
	}
	markdown.DefaultCodeBlock(b)
}

func (s *State) renderMermaid(lang, code string) (*ui.SVG, error) {
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return nil, nil
	}
	normLang := strings.ToLower(strings.TrimSpace(lang))
	font := s.mdCodeFont
	if font == "" {
		font = "monospace"
	}
	size := float64(s.mdCodeSize)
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
	s = strings.ReplaceAll(s, ` style="rx:var(--_r)"`, ` rx="6"`)
	s = strings.ReplaceAll(s, ` style="rx:var(--_r);`, ` rx="6" style="`)
	openEnd := strings.IndexByte(s, '>')
	if openEnd < 0 {
		return s
	}
	css := `<style>:root{` + mermaidVarsCSS(mermaidLightPalette) + lightMix.String() + `}` +
		`@media (prefers-color-scheme:dark){:root{` + mermaidVarsCSS(mermaidDarkPalette) + darkMix.String() + `}}</style>`
	return s[:openEnd+1] + css + s[openEnd+1:]
}

func mermaidVarsCSS(p mermaidPalette) string {
	return "--pele-bg:" + p.bg + ";" +
		"--pele-fg:" + p.fg + ";" +
		"--pele-muted:" + p.muted + ";" +
		"--pele-line:" + p.line + ";" +
		"--pele-surface:" + p.surface + ";" +
		"--pele-surface-alt:" + p.surfaceAlt + ";" +
		"--pele-border:" + p.border + ";" +
		"--pele-accent:" + p.accent + ";" +
		"--pele-critical:" + p.critical + ";" +
		"--pele-radius:6px;"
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
			lightHex := mixHexSRGB(mermaidLightPalette.surfaceAlt, mermaidLightPalette.bg, ratio)
			darkHex := mixHexSRGB(mermaidDarkPalette.surfaceAlt, mermaidDarkPalette.bg, ratio)
			fmt.Fprintf(lightOut, "--pele-mix-%d:%s;", idx, lightHex)
			fmt.Fprintf(darkOut, "--pele-mix-%d:%s;", idx, darkHex)
		}
		fmt.Fprintf(&out, "var(--pele-mix-%d)", idx)
		rest = afterPrefix[end+len(mermaidColorMixSuffix):]
	}
}

func mixHexSRGB(aHex, bHex string, aWeight float64) string {
	ar, ag, ab := parseHexRGB(aHex)
	br, bg, bb := parseHexRGB(bHex)
	mix := func(a, b uint8) uint8 {
		v := math.Round(float64(a)*aWeight + float64(b)*(1-aWeight))
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return uint8(v)
	}
	return fmt.Sprintf("#%02X%02X%02X", mix(ar, br), mix(ag, bg), mix(ab, bb))
}

func parseHexRGB(hex string) (uint8, uint8, uint8) {
	h := strings.TrimPrefix(hex, "#")
	if len(h) != 6 {
		return 0, 0, 0
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return 0, 0, 0
	}
	return uint8(v >> 16), uint8((v >> 8) & 0xff), uint8(v & 0xff)
}

func (s *State) viewMermaidCodeBlock(b *markdown.CodeBlockView) {
	showSource := ui.NewSignal(false)
	ui.Dynamic(func() {
		if b.Open() {
			markdown.DefaultCodeBlock(b)
			return
		}
		_ = s.mdFontRev.Get()
		svgDoc, err := s.renderMermaid(b.Language, b.Code())
		if err != nil || svgDoc == nil {
			if err != nil {
				viewMermaidErrorBlock(b, err)
				return
			}
			markdown.DefaultCodeBlock(b)
			return
		}
		viewMermaidCard(b, svgDoc, showSource)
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
		style.Radius(8),
		style.Overflow(style.Clip),
	).Role(ui.RoleGroup).Label(locales.MermaidSource()).Children(func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Padding(5, 8, 5, 12),
			style.Gap(8),
		).Children(func() {
			ui.Text(langLabel).Style(
				style.FontSize(11.5),
				style.TextColor(style.Palette.TextMuted),
			).Unselectable()
			ui.Text(badge).Style(
				style.FontSize(11.5),
				style.TextColor(theme.DangerSolid),
			).Unselectable().Tooltip(detail)
			ui.Spacer()
			b.CopyButton()
		})
		b.Body()
	})
}

func viewMermaidCard(b *markdown.CodeBlockView, svgDoc *ui.SVG, showSource *ui.Signal[bool]) {
	langLabel := b.Language
	if langLabel == "" {
		langLabel = "mermaid"
	}
	box := ui.Column().Style(
		style.Width(style.Fill),
		style.Background(theme.SurfaceCard),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSubtle),
		style.Radius(8),
		style.Overflow(style.Clip),
	).Role(ui.RoleGroup).Label(locales.MermaidDiagram())

	box.Children(func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Padding(5, 8, 5, 12),
			style.Gap(6),
			style.BorderWidth(0, 0, 1, 0),
			style.BorderColor(theme.BorderSubtle),
			style.Background(theme.CodeSurfaceBg),
		).Children(func() {
			ui.Text(langLabel).Style(
				style.FontSize(11.5),
				style.TextColor(style.Palette.TextMuted),
			).Unselectable()
			ui.Spacer()
			ui.Row().Style(
				style.Align(style.Center),
				style.Padding(3, 7),
				style.Radius(5),
				style.Cursor(style.CursorPointer),
				style.TextColor(style.Palette.TextMuted),
				style.FontSize(11.5),
				style.Hover(style.Background(theme.HoverBg)),
			).Role(ui.RoleButton).Label(func() string {
				if showSource.Get() {
					return locales.MermaidShowDiagram()
				}
				return locales.MermaidShowSource()
			}).Focusable().OnClick(func() {
				showSource.Update(func(v bool) bool { return !v })
			}).Children(func() {
				ui.Text(func() string {
					if showSource.Get() {
						return locales.MermaidDiagramTab()
					}
					return locales.MermaidSourceTab()
				}).Unselectable()
			})
			b.CopyButton()
		})

		ui.Show(showSource, func() {
			b.Body()
		}, func() {
			viewMermaidDiagram(svgDoc)
		})
	})
}

func viewMermaidDiagram(svgDoc *ui.SVG) {
	w, h := svgDoc.Size()
	if w > mermaidMaxFitWidth {
		ui.Box().Style(
			style.Width(style.Fill),
			style.Overflow(style.ScrollX),
			style.Padding(12),
		).Children(func() {
			ui.Box().Style(
				style.NoShrink(true),
				style.Align(style.Start),
			).Children(func() {
				ui.Image(svgDoc).Fit(ui.Contain).Style(
					style.Width(w),
					style.Height(h),
				).Label(locales.MermaidDiagram())
			})
		})
		return
	}

	ui.Row().Style(
		style.Width(style.Fill),
		style.Justify(style.Center),
		style.Padding(12),
	).Children(func() {
		img := ui.Image(svgDoc).Fit(ui.Contain)
		is := style.Of(style.MaxWidth(style.Percent(100)))
		if w > 0 && h > 0 {
			is = style.Of(is, style.Height(style.Auto), style.AspectRatio(w/h))
		}
		img.Style(is).Label(locales.MermaidDiagram())
	})
}
