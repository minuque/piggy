package contextview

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
		{"memory", locales.ContextSegMemory(), theme.ContextMemory, []contextPart{
			{"memory", locales.ContextSegMemory(), g.Memory},
		}},
		{"skills", locales.ContextSegSkills(), theme.ContextSkills, []contextPart{
			{"skills", locales.ContextSegSkills(), g.Skills},
		}},
		{"tools", locales.ContextSegTools(), theme.ContextTools, []contextPart{
			{"tools", locales.ContextSegTools(), g.Tools},
		}},
		{"mcp", locales.ContextGroupMcp(), theme.ContextMcp, []contextPart{
			{"mcpTools", locales.ContextSegMcpTools(), g.McpTools},
		}},
		{"messages", locales.ContextGroupMessages(), theme.ContextMessages, []contextPart{
			{"conversation", locales.ContextSegConversation(), g.Conversation},
			{"toolResults", locales.ContextSegToolResults(), g.ToolResults},
			{"summary", locales.ContextSegSummary(), g.Summary},
		}},
	}
}

func contextGroupMeta(u *gateway.ContextUsageEstimate, key string) string {
	if u == nil {
		return ""
	}
	c := u.Counts
	switch key {
	case "memory":
		if c != nil && c.Memory > 0 {
			return locales.ContextCountFiles(c.Memory)
		}
	case "skills":
		if c != nil && c.Skills > 0 {
			return locales.ContextCountItems(c.Skills)
		}
	case "tools":
		if c != nil && c.Tools > 0 {
			return locales.ContextCountTools(c.Tools)
		}
	case "mcp":
		if c != nil {
			switch {
			case c.McpActive > 0 && c.McpOnDemand > 0:
				return locales.ContextMcpLoadedAndOnDemand(c.McpActive, c.McpOnDemand)
			case c.McpOnDemand > 0:
				return locales.ContextMcpOnDemand(c.McpOnDemand)
			case c.McpActive > 0:
				return locales.ContextMcpLoaded(c.McpActive)
			}
			return ""
		}
		if u.McpToolCount > 0 {
			return locales.ContextCountTools(u.McpToolCount)
		}
	case "messages":
		if c != nil && c.Messages > 0 {
			return locales.ContextCountMessages(c.Messages)
		}
	}
	return ""
}

func contextDelta(u *gateway.ContextUsageEstimate, key string) contextGroup {
	var delta gateway.ContextUsageSegments
	if u != nil && u.Previous != nil {
		delta = u.Previous.Delta
	}
	g, _ := contextGroupByKey(&gateway.ContextUsageEstimate{Segments: &delta}, key)
	return g
}

func contextDeltaColors(n int) (s.Color, s.Color) {
	if n < 0 {
		return s.Palette.Success, theme.SuccessSubtle
	}
	return theme.WarningSolid, theme.WarningSolid.Alpha(0.14)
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

func contextCacheWriteRatio(r *gateway.ContextResponse) string {
	if r == nil {
		return formatCacheWriteRatio(0, 0)
	}
	return formatCacheWriteRatio(r.CacheWrite, r.Input+r.CacheRead+r.CacheWrite)
}

func contextSessionCacheWriteRatio(u *gateway.ContextUsageEstimate) string {
	if u == nil {
		return formatCacheWriteRatio(0, 0)
	}
	if t := u.Tokens; t != nil {
		if total := t.Input + t.CacheRead + t.CacheWrite; total > 0 {
			return formatCacheWriteRatio(t.CacheWrite, total)
		}
	}
	if u.LastResponse != nil {
		return contextCacheWriteRatio(u.LastResponse)
	}
	return formatCacheWriteRatio(0, 0)
}

func contextTTFT(r *gateway.ContextResponse) string {
	if r == nil || r.TtftMs == nil {
		return "—"
	}
	return fmt.Sprintf("%.1fs", float64(*r.TtftMs)/1000)
}

func contextTPS(r *gateway.ContextResponse) string {
	if r == nil || r.TtftMs == nil || r.DurationMs == nil || *r.DurationMs <= *r.TtftMs || r.Output <= 0 {
		return "—"
	}
	return fmt.Sprintf("%.0f", float64(r.Output)/(float64(*r.DurationMs-*r.TtftMs)/1000))
}

func contextSessionTPS(u *gateway.ContextUsageEstimate) string {
	if u == nil {
		return "—"
	}
	if st := u.SessionStats; st != nil && st.Tps != nil && *st.Tps > 0 {
		return fmt.Sprint(*st.Tps)
	}
	return contextTPS(u.LastResponse)
}

func contextSessionTPSLabel(u *gateway.ContextUsageEstimate) string {
	v := contextSessionTPS(u)
	if v == "—" {
		return v
	}
	return v + " tok/s"
}

func contextTurnsSteps(u *gateway.ContextUsageEstimate) string {
	if u == nil || u.SessionStats == nil {
		return ""
	}
	st := u.SessionStats
	if st.Turns == 0 && st.Steps == 0 {
		return ""
	}
	return locales.ContextTurnsSteps(st.Turns, st.Steps)
}

func contextSessionTotalTokens(t gateway.ContextUsageTokens) int {
	if t.Total > 0 {
		return t.Total
	}
	return t.Input + t.Output + t.CacheRead + t.CacheWrite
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

func tokensTip(n func() int) func() string {
	return func() string {
		if v := n(); v >= 1000 {
			return locales.ContextTokensExact(v)
		}
		return ""
	}
}

func formatCacheWriteRatio(write, total int) string {
	if total <= 0 || write <= 0 {
		return "0.00%"
	}
	return fmt.Sprintf("%.2f%%", float64(write)/float64(total)*100)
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
	barR := ui.Rect{X: r.X, Y: r.Y + 2, W: r.W, H: max(2, r.H-4)}
	pieces := contextBarPieces(u)
	for i, rect := range contextBarRects(barR, pieces) {
		col := pieces[i].color
		if focus != "" && pieces[i].key != focus {
			col = col.Alpha(0.3)
		}
		p.Fill(rect, col, 2)
	}
	if u != nil && u.AutoCompact && u.ReserveTokens > 0 && u.Window > 0 {
		line := contextLine(u)
		if line > 0 && line < u.Window {
			tx := r.X + r.W*float32(line)/float32(u.Window) - 1
			p.Fill(ui.Rect{X: tx, Y: r.Y, W: 2, H: r.H}, theme.WarningSolid, 1)
		}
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
