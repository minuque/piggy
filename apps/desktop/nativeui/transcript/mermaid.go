package transcript

import (
	"context"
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
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

const (
	mermaidRenderTimeout  = 1500 * time.Millisecond
	mermaidCacheMaxSize   = 64
	mermaidMaxFitWidth    = 1000
	mermaidDefaultMaxW    = 740.0
	mermaidDefaultFontPx  = 13.5
	mermaidDefaultPadPx   = 12.0
	mermaidColorMixPrefix = "color-mix(in srgb,var(--_a) "
	mermaidColorMixSuffix = "%,var(--_bg))"
)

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
		muted:      "#6B7280",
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
	ok  bool
}

func (s *State) renderMermaid(code string) (*ui.SVG, bool) {
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return nil, false
	}
	key := trimmed + "\x00" + s.mdUIFont + "\x00" + s.mdCodeFont
	if entry, found := s.mermaidCache[key]; found {
		return entry.svg, entry.ok
	}
	svgDoc, err := renderMermaidSVG(trimmed, s.mdUIFont, s.mdCodeFont)
	entry := mermaidEntry{svg: svgDoc, ok: err == nil && svgDoc != nil}
	if len(s.mermaidCache) >= mermaidCacheMaxSize {
		clear(s.mermaidCache)
	}
	s.mermaidCache[key] = entry
	return entry.svg, entry.ok
}

func renderMermaidSVG(source, uiFont, codeFont string) (*ui.SVG, error) {
	ctx, cancel := context.WithTimeout(context.Background(), mermaidRenderTimeout)
	defer cancel()
	opts := pele.Options{
		FontSize:   pele.Ptr(mermaidDefaultFontPx),
		MaxWidth:   pele.Ptr(mermaidDefaultMaxW),
		Padding:    pele.Ptr(mermaidDefaultPadPx),
		Responsive: pele.Ptr(false),
	}
	if uiFont != "" {
		opts.FontFamily = pele.Ptr(uiFont)
	}
	if codeFont != "" {
		opts.FontFamilyMono = pele.Ptr(codeFont)
	}
	res, err := pele.Render(ctx, source, opts)
	if err != nil {
		return nil, err
	}
	adapted := adaptMermaidSVG(res.SVG)
	return ui.ParseSVG([]byte(adapted))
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
		svgDoc, ok := s.renderMermaid(b.Code())
		if !ok {
			markdown.DefaultCodeBlock(b)
			return
		}
		viewMermaidCard(b, svgDoc, showSource)
	})
}

func viewMermaidCard(b *markdown.CodeBlockView, svgDoc *ui.SVG, showSource *ui.Signal[bool]) {
	box := ui.Column().Style(
		style.Width(style.Fill),
		style.Background(theme.SurfaceCard),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSubtle),
		style.Radius(8),
		style.Overflow(style.Clip),
	).Role(ui.RoleGroup).Label("Mermaid 图表")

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
			ui.Text("mermaid").Style(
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
					return "查看图表"
				}
				return "查看源码"
			}).Focusable().OnClick(func() {
				showSource.Update(func(v bool) bool { return !v })
			}).Children(func() {
				ui.Text(func() string {
					if showSource.Get() {
						return "图表"
					}
					return "源码"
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
				).Label("Mermaid 图表")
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
		img.Style(is).Label("Mermaid 图表")
	})
}
