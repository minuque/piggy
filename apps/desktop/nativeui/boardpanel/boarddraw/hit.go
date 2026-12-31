package boarddraw

import (
	"math"

	"github.com/egoist/mygo/ui"
)

const paintReach = 40

func (b Box) grown(by float64) Box {
	return Box{b.X - by, b.Y - by, b.Width + by*2, b.Height + by*2}
}

func (b Box) meets(o Box) bool {
	return b.X <= o.X+o.Width && o.X <= b.X+b.Width && b.Y <= o.Y+o.Height && o.Y <= b.Y+b.Height
}

func (b Box) Meets(o Box) bool { return b.meets(o) }

func (b Box) union(o Box) Box {
	x, y := min(b.X, o.X), min(b.Y, o.Y)
	return Box{x, y, max(b.X+b.Width, o.X+o.Width) - x, max(b.Y+b.Height, o.Y+o.Height) - y}
}

func (b Box) contains(p point) bool {
	return p[0] >= b.X && p[0] <= b.X+b.Width && p[1] >= b.Y && p[1] <= b.Y+b.Height
}

func (b *Board) Bounds() Box { return b.bounds }

func (b *Board) Len() int { return len(b.items) }

func (b *Board) SamePaper(o *Board) bool { return b.scene.viewBackground == o.scene.viewBackground }

func (b *Board) Paper(p *ui.Painter, r ui.Rect, dark bool) {
	paper := ink{dark: dark, opacity: 1}
	p.Fill(r, paper.color(defaultViewBackground, defaultViewBackground), 0)
	p.Fill(r, paper.color(b.scene.viewBackground, defaultViewBackground), 0)
}

func (b *Board) ElementBox(id string) (Box, bool) {
	for i := range b.items {
		if b.items[i].el.id == id && id != "" {
			return b.items[i].box, true
		}
	}
	return Box{}, false
}

func (b *Board) At(x, y, slack float64) string {
	at := point{x, y}
	found, smallest := "", math.Inf(1)
	for i := range b.items {
		it := &b.items[i]
		el := it.el
		if el.id == "" || !it.box.grown(slack+el.strokeWidth).contains(at) {
			continue
		}
		if it.frame != nil && b.scene.frameEnabled && b.scene.frameClip && !(Box{it.frame.x, it.frame.y, it.frame.width, it.frame.height}).contains(at) {
			continue
		}
		area := it.box.Width * it.box.Height
		if isLinear(el) || el.kind == elementTypeFreedraw {
			area = 0
		}
		if area > smallest || !touches(it, rotatePoint(at, it.center, -el.angle), slack) {
			continue
		}
		found, smallest = el.id, area
		if container := b.container(el); el.kind == elementTypeText && container != nil {
			found = container.id
		}
	}
	return found
}

func touches(it *item, at point, slack float64) bool {
	el := it.el
	if isLinear(el) || el.kind == elementTypeFreedraw {
		local := point{at[0] - el.x, at[1] - el.y}
		reach := slack + el.strokeWidth/2
		for i, p := range el.points {
			if segmentDistance(local, el.points[max(i-1, 0)], p) <= reach {
				return true
			}
		}
		return false
	}
	halfW, halfH := el.width/2+slack, el.height/2+slack
	dx, dy := math.Abs(at[0]-it.center[0]), math.Abs(at[1]-it.center[1])
	switch el.kind {
	case elementTypeEllipse:
		return math.Hypot(dx/halfW, dy/halfH) <= 1
	case elementTypeDiamond:
		return dx/halfW+dy/halfH <= 1
	}
	return dx <= halfW && dy <= halfH
}

func segmentDistance(p, a, b point) float64 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	along := 0.0
	if length := dx*dx + dy*dy; length > 0 {
		along = min(max(((p[0]-a[0])*dx+(p[1]-a[1])*dy)/length, 0), 1)
	}
	return math.Hypot(p[0]-a[0]-along*dx, p[1]-a[1]-along*dy)
}
