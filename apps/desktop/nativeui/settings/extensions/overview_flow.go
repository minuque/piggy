package extensions

import (
	"math"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	flowNodeHeight float32 = theme.Space10 + theme.Space7
	flowColGap     float32 = theme.Space10
	flowRowGap     float32 = theme.Space6
	flowCanvasPad  float32 = theme.Space4
	flowArrowSize  float32 = 6
)

func viewExtOverviewFlow(ov *extOverviewState, extPath string, inter *gateway.ExtensionOverviewInteractive) {
	ui.Column().Key("ext-flow:"+extPath).Style(s.Width(s.Fill), s.Gap(theme.Space3)).Children(func() {
		viewOverviewStepPills(ov, extPath, inter.Steps, func() {
			ui.Text(locales.ExtOverviewClickNode()).Style(
				theme.Text(theme.TextXS),
				s.TextColor(s.Palette.TextMuted),
			)
		}, func(int) {
			ov.SelectedNode.Set("")
		})

		ui.Dynamic(func() {
			stepIdx := ov.ActiveStep.Get()
			selID := ov.SelectedNode.Get()
			var activeStep *gateway.ExtensionOverviewStep
			if len(inter.Steps) > 0 {
				if stepIdx < 0 || stepIdx >= len(inter.Steps) {
					stepIdx = 0
				}
				activeStep = &inter.Steps[stepIdx]
			}
			viewFlowCanvas(ov, extPath, inter.Nodes, inter.Edges, activeStep, selID)
			viewFlowDetailCard(ov, inter.Nodes, activeStep, selID)
		})
	})
}

func flowGridBounds(nodes []gateway.ExtensionOverviewNode) (cols, rows int) {
	for _, n := range nodes {
		if n.Col+1 > cols {
			cols = n.Col + 1
		}
		if n.Row+1 > rows {
			rows = n.Row + 1
		}
	}
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}
	return cols, rows
}

func flowNodeActive(id string, step *gateway.ExtensionOverviewStep, selID string, nodesByID map[string]gateway.ExtensionOverviewNode, edges []gateway.ExtensionOverviewEdge) (focused bool, dimmed bool) {
	if selID != "" {
		if id == selID {
			return true, false
		}
		for _, e := range edges {
			if (e.From == selID && e.To == id) || (e.To == selID && e.From == id) {
				return false, false
			}
		}
		return false, true
	}
	if step == nil || len(step.ActiveNodes) == 0 {
		return false, false
	}
	if slices.Contains(step.ActiveNodes, id) {
		return true, false
	}
	return false, true
}

func flowEdgeActive(idx int, e gateway.ExtensionOverviewEdge, step *gateway.ExtensionOverviewStep, selID string) bool {
	if selID != "" {
		return e.From == selID || e.To == selID
	}
	if step == nil {
		return true
	}
	if len(step.ActiveEdges) > 0 {
		return slices.Contains(step.ActiveEdges, idx)
	}
	if len(step.ActiveNodes) == 0 {
		return true
	}
	return slices.Contains(step.ActiveNodes, e.From) && slices.Contains(step.ActiveNodes, e.To)
}

func viewFlowCanvas(ov *extOverviewState, extPath string, nodes []gateway.ExtensionOverviewNode, edges []gateway.ExtensionOverviewEdge, step *gateway.ExtensionOverviewStep, selID string) {
	cols, rows := flowGridBounds(nodes)
	nodesByID := make(map[string]gateway.ExtensionOverviewNode, len(nodes))
	grid := make(map[[2]int]gateway.ExtensionOverviewNode, len(nodes))
	for _, n := range nodes {
		nodesByID[n.ID] = n
		grid[[2]int{n.Col, n.Row}] = n
	}
	canvasH := float32(rows)*flowNodeHeight + float32(rows-1)*flowRowGap + flowCanvasPad*2

	ui.Box().Style(
		s.Width(s.Fill),
		s.Height(canvasH),
		s.Padding(theme.Space4),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
		s.Overflow(s.Clip),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		innerX := r.X + flowCanvasPad
		innerY := r.Y + flowCanvasPad
		innerW := r.W - flowCanvasPad*2
		if innerW <= 0 {
			return
		}
		nodeW := (innerW - float32(cols-1)*flowColGap) / float32(cols)
		if nodeW <= 0 {
			return
		}
		rectOf := func(n gateway.ExtensionOverviewNode) ui.Rect {
			return ui.Rect{
				X: innerX + float32(n.Col)*(nodeW+flowColGap),
				Y: innerY + float32(n.Row)*(flowNodeHeight+flowRowGap),
				W: nodeW,
				H: flowNodeHeight,
			}
		}
		drawFlowEdges(p, edges, nodesByID, rectOf, step, selID)
	}).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(theme.Space10)).Children(func() {
			for col := range cols {
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(theme.Space6)).Children(func() {
					for row := range rows {
						node, ok := grid[[2]int{col, row}]
						if !ok {
							ui.Box().Style(s.Width(s.Fill), s.Height(flowNodeHeight))
							continue
						}
						focused, dimmed := flowNodeActive(node.ID, step, selID, nodesByID, edges)
						viewFlowNode(ov, extPath, node, focused, selID == node.ID, dimmed)
					}
				})
			}
		})
	})
}

func viewFlowNode(ov *extOverviewState, extPath string, n gateway.ExtensionOverviewNode, focused, selected, dimmed bool) {
	fg, bg, toneBorder := overviewToneColors(n.Tone)
	if strings.TrimSpace(n.Tone) == "" {
		fg, bg, toneBorder = overviewToneColors("accent")
	}
	borderCol := s.Palette.Border
	cardBg := s.Palette.Background
	opacity := float32(1)
	if dimmed {
		opacity = 0.45
	}
	if focused {
		borderCol = toneBorder
	}
	if selected {
		borderCol = fg
		cardBg = bg
	}
	ui.ButtonBase().Key("ext-node:"+extPath+":"+n.ID).Label(n.Title).Style(
		s.Width(s.Fill),
		s.Height(flowNodeHeight),
		s.Padding(theme.Space2, theme.Space3),
		s.Radius(theme.RadiusMD),
		s.Background(cardBg),
		s.BorderWidth(1),
		s.BorderColor(borderCol),
		s.Opacity(opacity),
		s.Hover(s.Background(theme.HoverBg)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
		s.Cursor(s.CursorPointer),
		s.Justify(s.Center),
		s.Align(s.Center),
		ui.Animate(kit.FadeTx),
	).OnClick(func() {
		if ov.SelectedNode.Peek() == n.ID {
			ov.SelectedNode.Set("")
		} else {
			ov.SelectedNode.Set(n.ID)
		}
	}).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(theme.SpaceHalf)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space1), s.Align(s.Center)).Children(func() {
				ui.Text(n.Title).Style(
					theme.Text(theme.TextSM),
					s.FontWeight(theme.WeightSemibold),
					s.TextColor(theme.TextStrong),
					s.MaxLines(1),
					s.Grow(1),
					s.MinWidth(0),
				)
				if strings.TrimSpace(n.Badge) != "" {
					kit.Tag(n.Badge, fg, bg)
				}
			})
			if strings.TrimSpace(n.Subtitle) != "" {
				ui.Text(n.Subtitle).Style(
					theme.Text(theme.TextXS),
					s.TextColor(s.Palette.TextMuted),
					s.MaxLines(1),
				)
			}
		})
	})
}

func drawFlowEdges(p *ui.Painter, edges []gateway.ExtensionOverviewEdge, nodesByID map[string]gateway.ExtensionOverviewNode, rectOf func(gateway.ExtensionOverviewNode) ui.Rect, step *gateway.ExtensionOverviewStep, selID string) {
	th := p.Theme()
	mutedLine := th.Resolve(s.Palette.Border)
	mutedText := th.Resolve(s.Palette.TextMuted)
	pillBg := th.Resolve(s.Palette.Background)
	pillBorder := th.Resolve(theme.BorderSubtle)
	labelAttrs := s.Of(theme.TextNow(theme.TextXS), s.FontWeight(theme.WeightMedium))

	hasReverse := func(from, to string) bool {
		for _, other := range edges {
			if other.From == to && other.To == from {
				return true
			}
		}
		return false
	}

	for i, e := range edges {
		src, ok1 := nodesByID[e.From]
		dst, ok2 := nodesByID[e.To]
		if !ok1 || !ok2 {
			continue
		}
		sr, dr := rectOf(src), rectOf(dst)
		offset := float32(0)
		if hasReverse(e.From, e.To) {
			if e.From < e.To {
				offset = -12
			} else {
				offset = 12
			}
		}
		x0, y0, c1x, c1y, c2x, c2y, x1, y1 := flowEdgeBezier(sr, dr, src.Col, src.Row, dst.Col, dst.Row, offset)
		active := flowEdgeActive(i, e, step, selID)

		stroke := mutedLine.Alpha(0.55)
		width := float32(1.25)
		if active {
			tone := e.Tone
			if strings.TrimSpace(tone) == "" {
				tone = "accent"
			}
			fg, _, _ := overviewToneColors(tone)
			stroke = th.Resolve(fg)
			width = 2
		}

		path := new(ui.Path).MoveTo(x0, y0).CubeTo(c1x, c1y, c2x, c2y, x1, y1).Cap(ui.RoundCap)
		if e.Dashed {
			path = path.Dash(0, 5, 4)
		}
		p.StrokePath(path, width, stroke)
		drawFlowArrow(p, c2x, c2y, x1, y1, stroke)

		if strings.TrimSpace(e.Label) != "" {
			mx := 0.125*x0 + 0.375*c1x + 0.375*c2x + 0.125*x1
			my := 0.125*y0 + 0.375*c1y + 0.375*c2y + 0.125*y1
			layout := p.ShapeText(e.Label, labelAttrs, 0)
			pw := layout.Width + theme.Space2
			ph := layout.Height + theme.SpaceHalf
			pr := ui.Rect{X: mx - pw/2, Y: my - ph/2, W: pw, H: ph}
			p.Fill(pr, pillBg, theme.RadiusXS)
			p.Border(pr, pillBorder, 1, theme.RadiusXS)
			tc := mutedText
			if active {
				tc = stroke
			} else {
				tc = mutedText.Alpha(0.6)
			}
			p.Text(layout, pr.X+theme.Space1, pr.Y+(ph-layout.Height)/2, tc)
		}
	}
}

func flowEdgeBezier(sr, dr ui.Rect, sc, srow, dc, drow int, offset float32) (x0, y0, c1x, c1y, c2x, c2y, x1, y1 float32) {
	switch {
	case dc > sc:
		x0, y0 = sr.X+sr.W, sr.Y+sr.H/2+offset
		x1, y1 = dr.X, dr.Y+dr.H/2+offset
		dx := float32(math.Max(float64(flowColGap)*0.6, float64(x1-x0)*0.45))
		return x0, y0, x0 + dx, y0, x1 - dx, y1, x1, y1
	case dc < sc:
		x0, y0 = sr.X, sr.Y+sr.H/2+offset
		x1, y1 = dr.X+dr.W, dr.Y+dr.H/2+offset
		dx := float32(math.Max(float64(flowColGap)*0.6, float64(x0-x1)*0.45))
		return x0, y0, x0 - dx, y0, x1 + dx, y1, x1, y1
	case drow > srow:
		x0, y0 = sr.X+sr.W/2+offset, sr.Y+sr.H
		x1, y1 = dr.X+dr.W/2+offset, dr.Y
		dy := float32(math.Max(14, float64(y1-y0)*0.5))
		return x0, y0, x0, y0 + dy, x1, y1 - dy, x1, y1
	default:
		x0, y0 = sr.X+sr.W/2+offset, sr.Y
		x1, y1 = dr.X+dr.W/2+offset, dr.Y+dr.H
		dy := float32(math.Max(14, float64(y0-y1)*0.5))
		return x0, y0, x0, y0 - dy, x1, y1 + dy, x1, y1
	}
}

func drawFlowArrow(p *ui.Painter, fx, fy, tx, ty float32, col s.Color) {
	dx := float64(tx - fx)
	dy := float64(ty - fy)
	dist := math.Hypot(dx, dy)
	if dist < 0.001 {
		return
	}
	ux, uy := float32(dx/dist), float32(dy/dist)
	px, py := -uy, ux
	back := flowArrowSize
	half := flowArrowSize * 0.62
	tri := new(ui.Path).
		MoveTo(tx, ty).
		LineTo(tx-ux*back+px*half, ty-uy*back+py*half).
		LineTo(tx-ux*back-px*half, ty-uy*back-py*half).
		Close()
	p.FillPath(tri, col)
}

func viewFlowDetailCard(ov *extOverviewState, nodes []gateway.ExtensionOverviewNode, step *gateway.ExtensionOverviewStep, selID string) {
	var badge, title, body, tone string
	isNode := false
	if selID != "" {
		for _, n := range nodes {
			if n.ID == selID {
				isNode = true
				badge = n.Badge
				title = n.Title
				body = n.Detail
				if strings.TrimSpace(body) == "" {
					body = n.Subtitle
				}
				tone = n.Tone
				break
			}
		}
	}
	if !isNode && step != nil {
		badge = step.Label
		title = step.Title
		body = step.Description
		tone = "accent"
	}
	if strings.TrimSpace(title) == "" && strings.TrimSpace(body) == "" {
		return
	}
	fg, bg, _ := overviewToneColors(tone)
	detailKey := "step:" + title
	if isNode {
		detailKey = "node:" + selID
	}
	ui.Column().Key(detailKey).Style(
		s.Width(s.Fill),
		s.Padding(theme.Space3, theme.Space4),
		s.Gap(theme.Space1),
		s.Radius(theme.RadiusLG),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
		kit.ViewSwitchMotion(),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
			if strings.TrimSpace(badge) != "" {
				kit.Tag(badge, fg, bg)
			}
			ui.Text(title).Style(
				theme.Text(theme.TextMD),
				s.FontWeight(theme.WeightSemibold),
				s.TextColor(theme.TextStrong),
				s.Grow(1),
				s.MinWidth(0),
			)
			if isNode {
				theme.SmallIconButton("x", locales.CommonClose()).OnClick(func() {
					ov.SelectedNode.Set("")
				})
			}
		})
		if strings.TrimSpace(body) != "" {
			ui.Text(body).Style(
				theme.Text(theme.TextSM),
				s.TextColor(s.Palette.TextMuted),
			)
		}
		if !isNode && step != nil && step.Preview != nil && len(step.Preview.Lines) > 0 {
			ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space2, 0, 0, 0), s.Gap(theme.Space2)).Children(func() {
				if strings.TrimSpace(step.Preview.Header) != "" || strings.TrimSpace(step.Preview.Badge) != "" {
					ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
						ui.Text(step.Preview.Header).Style(
							theme.Text(theme.TextXS),
							s.FontWeight(theme.WeightSemibold),
							s.TextColor(s.Palette.TextMuted),
							s.Grow(1),
							s.MinWidth(0),
						)
						if strings.TrimSpace(step.Preview.Badge) != "" {
							pfg, pbg, _ := overviewToneColors(step.Preview.BadgeTone)
							kit.Tag(step.Preview.Badge, pfg, pbg)
						}
					})
				}
				viewPreviewLines(step.Preview.Lines)
			})
		}
	})
}
