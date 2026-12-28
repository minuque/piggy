package kit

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
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	mermaidRenderTimeout   = 1500 * time.Millisecond
	DefaultMermaidCacheCap = 64
	mermaidDefaultMaxW     = 740.0
	mermaidDefaultPadPx    = 12.0
	mermaidFontSize        = 14.0
	mermaidRadiusPx        = "4"
	mermaidColorMixPrefix  = "color-mix(in srgb,var(--_a) "
	mermaidColorMixSuffix  = "%,var(--_bg))"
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

type MermaidEntry struct {
	SVG *ui.SVG
	Err error
}

type MermaidCache struct {
	entries map[string]MermaidEntry
	maxSize int
}

func NewMermaidCache(maxSize int) *MermaidCache {
	if maxSize <= 0 {
		maxSize = DefaultMermaidCacheCap
	}
	return &MermaidCache{
		entries: make(map[string]MermaidEntry),
		maxSize: maxSize,
	}
}

func (c *MermaidCache) Len() int {
	if c == nil {
		return 0
	}
	return len(c.entries)
}

func (c *MermaidCache) Clear() {
	if c == nil {
		return
	}
	clear(c.entries)
}

func (c *MermaidCache) Entries() map[string]MermaidEntry {
	if c == nil {
		return nil
	}
	return c.entries
}

func (c *MermaidCache) Render(lang, code, font string, size float64) (*ui.SVG, error) {
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return nil, nil
	}
	normLang := strings.ToLower(strings.TrimSpace(lang))
	if font == "" {
		font = theme.DefaultUIFont
	}
	if size <= 0 {
		size = mermaidFontSize
	}
	key := theme.SchemeKey() + "\x00" + normLang + "\x00" + trimmed + "\x00" + font + "\x00" + strconv.FormatFloat(size, 'f', -1, 64)
	if c != nil {
		if entry, found := c.entries[key]; found {
			return entry.SVG, entry.Err
		}
	}
	source := NormalizeMermaidSource(normLang, trimmed)
	svgDoc, err := RenderMermaidSourceSVG(source, font, size)
	if c != nil {
		if len(c.entries) >= c.maxSize {
			clear(c.entries)
		}
		c.entries[key] = MermaidEntry{SVG: svgDoc, Err: err}
	}
	return svgDoc, err
}

func IsMermaidLanguage(lang string) bool {
	_, ok := mermaidDialectHeaders[strings.ToLower(strings.TrimSpace(lang))]
	return ok
}

func NormalizeMermaidSource(lang, source string) string {
	if pele.Supports(source) {
		return source
	}
	normLang := strings.ToLower(strings.TrimSpace(lang))
	if header := mermaidDialectHeaders[normLang]; header != "" {
		return header + "\n" + source
	}
	return source
}

func RenderMermaidSVG(lang, code, font string) (*ui.SVG, error) {
	trimmed := strings.TrimSpace(code)
	if trimmed == "" {
		return nil, nil
	}
	if font == "" {
		font = theme.DefaultUIFont
	}
	source := NormalizeMermaidSource(lang, trimmed)
	return RenderMermaidSourceSVG(source, font, mermaidFontSize)
}

func RenderMermaidSourceSVG(source, font string, size float64) (*ui.SVG, error) {
	ctx, cancel := context.WithTimeout(context.Background(), mermaidRenderTimeout)
	defer cancel()
	if font == "" {
		font = theme.DefaultUIFont
	}
	if size <= 0 {
		size = mermaidFontSize
	}
	opts := pele.Options{
		FontFamily:     pele.Ptr(font),
		FontFamilyMono: pele.Ptr(font),
		FontSize:       pele.Ptr(size),
		Measurer:       mermaidShapeMeasurer{font: font},
		MaxWidth:       pele.Ptr(mermaidDefaultMaxW),
		Padding:        pele.Ptr(mermaidDefaultPadPx),
		Responsive:     pele.Ptr(false),
	}
	res, err := pele.Render(ctx, source, opts)
	if err != nil {
		return nil, err
	}
	adapted := AdaptMermaidSVG(res.SVG)
	return ui.ParseSVG([]byte(adapted))
}

type mermaidShapeMeasurer struct {
	font string
}

func (m mermaidShapeMeasurer) Width(text string, size float64, st pele.Style) float64 {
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

func AdaptMermaidSVG(raw string) string {
	var lightMix strings.Builder
	var darkMix strings.Builder
	mixIndex := map[string]int{}
	light, dark := theme.Mermaid(theme.ActiveScheme(false)), theme.Mermaid(theme.ActiveScheme(true))
	s := expandMermaidColorMix(raw, light, dark, mixIndex, &lightMix, &darkMix)
	s = strings.ReplaceAll(s, ` style="rx:var(--_r)"`, ` rx="`+mermaidRadiusPx+`"`)
	s = strings.ReplaceAll(s, ` style="rx:var(--_r);`, ` rx="`+mermaidRadiusPx+`" style="`)
	openEnd := strings.IndexByte(s, '>')
	if openEnd < 0 {
		return s
	}
	css := `<style>:root{` + mermaidVarsCSS(light) + lightMix.String() + `}` +
		`@media (prefers-color-scheme:dark){:root{` + mermaidVarsCSS(dark) + darkMix.String() + `}}</style>`
	return s[:openEnd+1] + css + s[openEnd+1:]
}

func FormatMermaidError(err error) (string, string) {
	var pe *pele.Error
	if errors.As(err, &pe) && pe.Line > 0 {
		return locales.MermaidSyntaxError(pe.Line), pe.Error()
	}
	return locales.MermaidRenderFailed(), err.Error()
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

func expandMermaidColorMix(s string, light, dark theme.DiagramPalette, seen map[string]int, lightOut, darkOut *strings.Builder) string {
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
			lightHex := theme.MixHexSRGB(light.SurfaceAlt, light.Bg, ratio)
			darkHex := theme.MixHexSRGB(dark.SurfaceAlt, dark.Bg, ratio)
			fmt.Fprintf(lightOut, "--pele-mix-%d:%s;", idx, lightHex)
			fmt.Fprintf(darkOut, "--pele-mix-%d:%s;", idx, darkHex)
		}
		fmt.Fprintf(&out, "var(--pele-mix-%d)", idx)
		rest = afterPrefix[end+len(mermaidColorMixSuffix):]
	}
}
