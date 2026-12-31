package boardedit

import "math"

const (
	textPadding = 5
	arrowGap    = 4
	loopReach   = 60
	lineHeight  = 1.25
)

type Point [2]float64

type Box struct{ X, Y, Width, Height float64 }

func (b Box) Center() Point { return Point{b.X + b.Width/2, b.Y + b.Height/2} }

func (b Box) Contains(p Point) bool {
	return p[0] >= b.X && p[0] <= b.X+b.Width && p[1] >= b.Y && p[1] <= b.Y+b.Height
}

func (b Box) Union(o Box) Box {
	x, y := min(b.X, o.X), min(b.Y, o.Y)
	return Box{x, y, max(b.X+b.Width, o.X+o.Width) - x, max(b.Y+b.Height, o.Y+o.Height) - y}
}

func spanOf(points []Point) Box {
	box := Box{points[0][0], points[0][1], 0, 0}
	for _, p := range points[1:] {
		box = box.Union(Box{p[0], p[1], 0, 0})
	}
	return box
}

func labelRoom(kind string, width float64) float64 {
	switch kind {
	case Ellipse:
		width *= math.Sqrt2 / 2
	case Diamond:
		width /= 2
	}
	return max(width-textPadding*2, 1)
}

func containerSpan(kind string, content float64) float64 {
	span := content + textPadding*2
	switch kind {
	case Ellipse:
		span *= math.Sqrt2
	case Diamond:
		span *= 2
	}
	return math.Ceil(span)
}

func edgePoint(shape *Element, toward Point) Point {
	box := shape.Box()
	center := box.Center()
	at := turn(toward, center, -shape.Angle())
	dx, dy := at[0]-center[0], at[1]-center[1]
	if dx == 0 && dy == 0 {
		return center
	}
	a, b := box.Width/2+arrowGap, box.Height/2+arrowGap
	reach := max(math.Abs(dx)/a, math.Abs(dy)/b)
	switch shape.Kind {
	case Ellipse:
		reach = math.Hypot(dx/a, dy/b)
	case Diamond:
		reach = math.Abs(dx)/a + math.Abs(dy)/b
	}
	return turn(Point{center[0] + dx/reach, center[1] + dy/reach}, center, shape.Angle())
}

func turn(p, center Point, angle float64) Point {
	if angle == 0 {
		return p
	}
	sin, cos := math.Sincos(angle)
	dx, dy := p[0]-center[0], p[1]-center[1]
	return Point{center[0] + dx*cos - dy*sin, center[1] + dx*sin + dy*cos}
}

func selfLoop(box Box) []Point {
	center := box.Center()
	right, top := box.X+box.Width+arrowGap, box.Y-arrowGap
	return []Point{{right, center[1]}, {right + loopReach, center[1]}, {right + loopReach, top - loopReach}, {center[0], top - loopReach}, {center[0], top}}
}

func midpoint(points []Point) Point {
	total := 0.0
	for i := 1; i < len(points); i++ {
		total += math.Hypot(points[i][0]-points[i-1][0], points[i][1]-points[i-1][1])
	}
	left := total / 2
	for i := 1; i < len(points); i++ {
		from, to := points[i-1], points[i]
		length := math.Hypot(to[0]-from[0], to[1]-from[1])
		if length > 0 && left <= length {
			return Point{from[0] + (to[0]-from[0])*left/length, from[1] + (to[1]-from[1])*left/length}
		}
		left -= length
	}
	return points[0]
}

func bend(path []Point, start, end Point) []Point {
	out := append([]Point{}, path...)
	last := len(out) - 1
	level := math.Abs(out[1][1]-out[0][1]) <= math.Abs(out[1][0]-out[0][0])
	levelEnd := math.Abs(out[last][1]-out[last-1][1]) <= math.Abs(out[last][0]-out[last-1][0])
	if last == 1 {
		if level {
			middle := (start[0] + end[0]) / 2
			return []Point{start, {middle, start[1]}, {middle, end[1]}, end}
		}
		middle := (start[1] + end[1]) / 2
		return []Point{start, {start[0], middle}, {end[0], middle}, end}
	}
	out[0], out[last] = start, end
	if level {
		out[1][1] = start[1]
	} else {
		out[1][0] = start[0]
	}
	if levelEnd {
		out[last-1][1] = end[1]
	} else {
		out[last-1][0] = end[0]
	}
	return out
}
