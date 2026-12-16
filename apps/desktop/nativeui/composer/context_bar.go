package composer

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	ctxBarH   = float32(8)
	ctxBarGap = float32(2)
	ctxWarnAt = 0.85
)

type contextPart struct {
	key    string
	label  string
	tokens int
}

type contextGroup struct {
	key   string
	label string
	color s.Color
	parts []contextPart
}

func (g contextGroup) tokens() int {
	n := 0
	for _, p := range g.parts {
		n += p.tokens
	}
	return n
}

func contextGroups(u *gateway.ContextUsageEstimate) []contextGroup {
	g := gateway.ContextUsageSegments{}
	if u != nil && u.Segments != nil {
		g = *u.Segments
	}
	return []contextGroup{
		{"systemPrompt", locales.ContextSegSystemPrompt(), theme.ContextPrompt, []contextPart{
			{"systemPrompt", locales.ContextSegSystemPrompt(), g.SystemPrompt},
		}},
		{"tools", locales.ContextSegTools(), theme.ContextTools, []contextPart{
			{"tools", locales.ContextSegTools(), g.Tools},
		}},
		{"memory", locales.ContextSegMemory(), theme.ContextMemory, []contextPart{
			{"memory", locales.ContextSegMemory(), g.Memory},
		}},
		{"mcp", locales.ContextGroupMcp(), theme.ContextMcp, []contextPart{
			{"mcpTools", locales.ContextSegMcpTools(), g.McpTools},
		}},
		{"skills", locales.ContextSegSkills(), theme.ContextSkills, []contextPart{
			{"skills", locales.ContextSegSkills(), g.Skills},
		}},
		{"messages", locales.ContextGroupMessages(), theme.ContextMessages, []contextPart{
			{"conversation", locales.ContextSegConversation(), g.Conversation},
			{"toolResults", locales.ContextSegToolResults(), g.ToolResults},
			{"summary", locales.ContextSegSummary(), g.Summary},
		}},
	}
}

func contextDelta(u *gateway.ContextUsageEstimate, key string) contextGroup {
	var delta gateway.ContextUsageSegments
	if u != nil && u.Previous != nil {
		delta = u.Previous.Delta
	}
	g, _ := contextGroupByKey(&gateway.ContextUsageEstimate{Segments: &delta}, key)
	return g
}

func contextSigned(n int) string {
	if n < 0 {
		return "↓" + formatTokens(-n)
	}
	return "↑" + formatTokens(n)
}

func contextGroupByKey(u *gateway.ContextUsageEstimate, key string) (contextGroup, bool) {
	for _, g := range contextGroups(u) {
		if g.key == key {
			return g, true
		}
	}
	return contextGroup{}, false
}

func contextLine(u *gateway.ContextUsageEstimate) int {
	return max(0, u.Window-u.ReserveTokens)
}

func contextFree(u *gateway.ContextUsageEstimate) int {
	return max(0, u.Window-u.Used-u.ReserveTokens)
}

func contextFreed(u *gateway.ContextUsageEstimate) int {
	if p := u.Previous; p != nil && slices.Contains(p.Reasons, "compaction") {
		d := p.Delta
		return max(0, -(d.SystemPrompt + d.Memory + d.Skills + d.Tools + d.McpTools + d.ToolResults + d.Summary + d.Conversation))
	}
	if c := u.LastCompaction; c != nil {
		return max(0, c.TokensBefore-u.Used)
	}
	return 0
}

func contextReserved(u *gateway.ContextUsageEstimate) int {
	return min(u.ReserveTokens, max(0, u.Window-u.Used))
}

func contextCacheHit(r *gateway.ContextResponse) string {
	return formatShare(r.CacheRead, r.Input+r.CacheRead+r.CacheWrite)
}

func contextTTFT(r *gateway.ContextResponse) string {
	if r.TtftMs == nil {
		return "—"
	}
	return fmt.Sprintf("%.1fs", float64(*r.TtftMs)/1000)
}

func contextTPS(r *gateway.ContextResponse) string {
	if r.TtftMs == nil || r.DurationMs == nil || *r.DurationMs <= *r.TtftMs || r.Output <= 0 {
		return "—"
	}
	return fmt.Sprintf("%.0f", float64(r.Output)/(float64(*r.DurationMs-*r.TtftMs)/1000))
}

func contextLevelColor(u *gateway.ContextUsageEstimate) s.Color {
	line := float64(contextLine(u))
	used := float64(u.Used)
	switch {
	case u.AutoCompact && used > line:
		return theme.DangerSolid
	case u.AutoCompact && used >= line*ctxWarnAt, !u.AutoCompact && used >= float64(u.Window)*0.9:
		return theme.WarningSolid
	}
	return theme.ContextMessages
}

func formatTokens(n int) string {
	trim := func(v string) string { return strings.TrimSuffix(v, ".0") }
	switch {
	case n < 1000:
		return fmt.Sprint(max(0, n))
	case n < 1_000_000:
		return trim(fmt.Sprintf("%.1f", float64(n)/1000)) + "k"
	}
	return trim(fmt.Sprintf("%.1f", float64(n)/1_000_000)) + "M"
}

func formatShare(n, total int) string {
	if total <= 0 || n <= 0 {
		return "0%"
	}
	p := float64(n) / float64(total) * 100
	if p < 1 {
		return "<1%"
	}
	return fmt.Sprintf("%.0f%%", p)
}

type barPiece struct {
	key    string
	color  s.Color
	tokens int
}

func contextBarPieces(u *gateway.ContextUsageEstimate) []barPiece {
	if u == nil || u.Window <= 0 {
		return nil
	}
	var out []barPiece
	add := func(key string, color s.Color, tokens int) {
		if tokens > 0 {
			out = append(out, barPiece{key, color, tokens})
		}
	}
	for _, g := range contextGroups(u) {
		add(g.key, g.color, g.tokens())
	}
	add("", theme.ContextFree, contextFree(u))
	add("", theme.ContextReserved, contextReserved(u))
	return out
}

func contextBarRects(r ui.Rect, pieces []barPiece) []ui.Rect {
	if len(pieces) == 0 {
		return nil
	}
	avail := r.W - ctxBarGap*float32(len(pieces)-1)
	total := 0
	for _, p := range pieces {
		total += p.tokens
	}
	widths := make([]float32, len(pieces))
	sum, big := float32(0), 0
	for i, p := range pieces {
		widths[i] = max(2, avail*float32(p.tokens)/float32(total))
		sum += widths[i]
		if widths[i] > widths[big] {
			big = i
		}
	}
	widths[big] -= sum - avail
	rects := make([]ui.Rect, len(pieces))
	x := r.X
	for i, w := range widths {
		rects[i] = ui.Rect{X: x, Y: r.Y, W: w, H: r.H}
		x += w + ctxBarGap
	}
	return rects
}

func drawContextBar(p *ui.Painter, r ui.Rect, u *gateway.ContextUsageEstimate, focus string) {
	pieces := contextBarPieces(u)
	for i, rect := range contextBarRects(r, pieces) {
		col := pieces[i].color
		if focus != "" && pieces[i].key != focus {
			col = col.Alpha(0.3)
		}
		p.Fill(rect, col, 2)
	}
}

func contextBarKey(u *gateway.ContextUsageEstimate, w, x float32) string {
	pieces := contextBarPieces(u)
	for i, rect := range contextBarRects(ui.Rect{W: w, H: ctxBarH}, pieces) {
		if x >= rect.X-ctxBarGap/2 && x < rect.X+rect.W+ctxBarGap/2 {
			return pieces[i].key
		}
	}
	return ""
}

func ringPath(cx, cy, r float32) *ui.Path {
	const k = 0.5522847498
	var p ui.Path
	p.MoveTo(cx, cy-r)
	p.CubeTo(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy)
	p.CubeTo(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r)
	p.CubeTo(cx-r*k, cy+r, cx-r, cy+r*k, cx-r, cy)
	p.CubeTo(cx-r, cy-r*k, cx-r*k, cy-r, cx, cy-r)
	return &p
}

func drawContextRing(p *ui.Painter, r ui.Rect, u *gateway.ContextUsageEstimate) {
	if u == nil || u.Window <= 0 {
		return
	}
	const width = float32(2.4)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	rad := min(r.W, r.H)/2 - width/2
	p.StrokePath(ringPath(cx, cy, rad), width, theme.ContextFree)
	if frac := min(float32(1), float32(u.Used)/float32(u.Window)); frac > 0 {
		p.StrokePath(ringPath(cx, cy, rad).Trim(0, frac), width, contextLevelColor(u))
	}
}
