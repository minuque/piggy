package contextview

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type usageMotion struct {
	from, to    *gateway.ContextUsageEstimate
	start, goal float32
	at          *ui.Animated
}

func followUsage(usage *ui.Signal[*gateway.ContextUsageEstimate], repaint func()) *usageMotion {
	m := &usageMotion{to: usage.Peek(), at: ui.NewAnimated(0, ui.Smooth)}
	ui.Watch(usage.Get, func(next, _ *gateway.ContextUsageEstimate) {
		m.from, m.to = m.shown(), next
		m.start, m.goal = m.at.Peek(), m.goal+1
		m.at.Set(m.goal)
		repaint()
	})
	ui.Watch(m.at.Get, func(_, _ float32) { repaint() })
	return m
}

func (m *usageMotion) shown() *gateway.ContextUsageEstimate {
	if m.from == nil || m.to == nil || m.at.Peek() == m.goal {
		return m.to
	}
	return mixUsage(m.from, m.to, (m.at.Peek()-m.start)/(m.goal-m.start))
}

func mixUsage(from, to *gateway.ContextUsageEstimate, t float32) *gateway.ContextUsageEstimate {
	mix := func(a, b int) int {
		return max(0, int(math.Round(float64(a)+float64(b-a)*float64(t))))
	}
	var a, b gateway.ContextUsageSegments
	if from.Segments != nil {
		a = *from.Segments
	}
	if to.Segments != nil {
		b = *to.Segments
	}
	out := *to
	out.Used = mix(from.Used, to.Used)
	out.Window = mix(from.Window, to.Window)
	out.ReserveTokens = mix(from.ReserveTokens, to.ReserveTokens)
	out.Segments = &gateway.ContextUsageSegments{
		SystemPrompt: mix(a.SystemPrompt, b.SystemPrompt),
		Memory:       mix(a.Memory, b.Memory),
		Skills:       mix(a.Skills, b.Skills),
		Tools:        mix(a.Tools, b.Tools),
		McpTools:     mix(a.McpTools, b.McpTools),
		ToolResults:  mix(a.ToolResults, b.ToolResults),
		Summary:      mix(a.Summary, b.Summary),
		Conversation: mix(a.Conversation, b.Conversation),
	}
	return &out
}
