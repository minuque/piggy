package boarddraw

import (
	"fmt"
	"math"
	"sort"
)

func patternFillPolygons(polygonList [][]point, o *roughOptions) opSet {
	switch o.fillStyle {
	case fillStyleZigzag:
		return zigzagFill(polygonList, o)
	case "cross-hatch":
		set := hachureFill(polygonList, o)
		o2 := o.clone()
		o2.hachureAngle = o.hachureAngle + 90
		set2 := hachureFill(polygonList, o2)
		set.ops = append(set.ops, set2.ops...)
		return set
	default:
		return hachureFill(polygonList, o)
	}
}

func hachureFill(polygonList [][]point, o *roughOptions) opSet {
	lines := polygonHachureLines(polygonList, o)
	return opSet{kind: setFillSketch, ops: renderHachureLines(lines, o)}
}

func renderHachureLines(lines [][2]point, o *roughOptions) []roughOp {

	if !o.budget.spend(len(lines) * 4) {
		return nil
	}
	ops := make([]roughOp, 0, len(lines)*4)
	for _, line := range lines {
		ops = append(ops, doubleLine(line[0][0], line[0][1], line[1][0], line[1][1], o, true)...)
	}
	return ops
}

func zigzagFill(polygonList [][]point, o *roughOptions) opSet {
	gap := o.hachureGap
	if gap < 0 {
		gap = o.strokeWidth * 4
	}
	gap = math.Max(gap, 0.1)
	o2 := o.clone()
	o2.hachureGap = gap
	lines := polygonHachureLines(polygonList, o2)
	zigZagAngle := (math.Pi / 180) * o.hachureAngle
	var zigzagLines [][2]point
	dgx := gap * 0.5 * math.Cos(zigZagAngle)
	dgy := gap * 0.5 * math.Sin(zigZagAngle)
	for _, line := range lines {
		p1, p2 := line[0], line[1]
		if lineLength(p1, p2) != 0 {
			zigzagLines = append(zigzagLines,
				[2]point{{p1[0] - dgx, p1[1] + dgy}, p2},
				[2]point{{p1[0] + dgx, p1[1] - dgy}, p2},
			)
		}
	}
	return opSet{kind: setFillSketch, ops: renderHachureLines(zigzagLines, o)}
}

func lineLength(p1, p2 point) float64 {
	return math.Sqrt(math.Pow(p1[0]-p2[0], 2) + math.Pow(p1[1]-p2[1], 2))
}

func polygonHachureLines(polygonList [][]point, o *roughOptions) [][2]point {
	angle := o.hachureAngle + 90
	gap := o.hachureGap
	if gap < 0 {
		gap = o.strokeWidth * 4
	}
	gap = roundUp(math.Max(gap, 0.1))
	skipOffset := 1.0
	if o.roughness >= 1 {
		var r float64
		if o.randomizer != nil {
			r = o.randomizer.next()
		}
		if r > 0.7 {
			skipOffset = gap
		}
	}
	if skipOffset == 0 {
		skipOffset = 1
	}
	return hachureLines(polygonList, gap, angle, skipOffset, o.budget)
}

func rotatePoints(points []point, center point, degrees float64) {
	angle := (math.Pi / 180) * degrees
	cos := math.Cos(angle)
	sin := math.Sin(angle)
	cx, cy := center[0], center[1]
	for i := range points {
		x, y := points[i][0], points[i][1]
		points[i][0] = ((x - cx) * cos) - ((y - cy) * sin) + cx
		points[i][1] = ((x - cx) * sin) + ((y - cy) * cos) + cy
	}
}

type hachureEdge struct {
	ymin, ymax, x, islope float64
}

type activeEdge struct {
	edge *hachureEdge
}

const maxHachureScanLines = 2_000_000

func hachureLines(polygons [][]point, hachureGap, hachureAngle, stepOffset float64, budget *workBudget) [][2]point {
	gap := math.Max(hachureGap, 0.1)

	rotated := make([][]point, len(polygons))
	for i, polygon := range polygons {
		rotated[i] = append([]point(nil), polygon...)
		if hachureAngle != 0 {
			rotatePoints(rotated[i], point{0, 0}, hachureAngle)
		}
	}
	lines := straightHachureLines(rotated, gap, stepOffset, budget)
	if !budget.ok() {
		return nil
	}
	if hachureAngle != 0 {
		for i := range lines {
			pts := lines[i][:]
			rotatePoints(pts, point{0, 0}, -hachureAngle)
		}
	}
	return lines
}

func straightHachureLines(polygons [][]point, gap, stepOffset float64, budget *workBudget) [][2]point {
	var vertexArray [][]point
	for _, polygon := range polygons {
		if len(polygon) == 0 {
			continue
		}
		vertices := append([]point(nil), polygon...)
		if vertices[0] != vertices[len(vertices)-1] {
			vertices = append(vertices, vertices[0])
		}
		if len(vertices) > 2 {
			vertexArray = append(vertexArray, vertices)
		}
	}
	var lines [][2]point
	gap = math.Max(gap, 0.1)
	var edges []*hachureEdge
	for _, vertices := range vertexArray {
		for i := 0; i < len(vertices)-1; i++ {
			p1 := vertices[i]
			p2 := vertices[i+1]
			if p1[1] != p2[1] {
				ymin := math.Min(p1[1], p2[1])
				x := p2[0]
				if ymin == p1[1] {
					x = p1[0]
				}
				edges = append(edges, &hachureEdge{
					ymin:   ymin,
					ymax:   math.Max(p1[1], p2[1]),
					x:      x,
					islope: (p2[0] - p1[0]) / (p2[1] - p1[1]),
				})
			}
		}
	}
	if len(edges) > maxFillEdges {
		budget.fail(fmt.Sprintf("a pattern fill with %d edges (at most %d)", len(edges), maxFillEdges))
		return nil
	}
	sort.SliceStable(edges, func(i, j int) bool {
		e1, e2 := edges[i], edges[j]
		if e1.ymin != e2.ymin {
			return e1.ymin < e2.ymin
		}
		if e1.x != e2.x {
			return e1.x < e2.x
		}
		return e1.ymax < e2.ymax
	})
	if len(edges) == 0 {
		return lines
	}
	var active []activeEdge
	y := edges[0].ymin
	iteration := 0
	for len(active) > 0 || len(edges) > 0 {
		if iteration > maxHachureScanLines {
			break
		}

		if !budget.step(len(active) + 1) {
			return lines
		}
		if len(edges) > 0 {
			ix := -1
			for i := range edges {
				if edges[i].ymin > y {
					break
				}
				ix = i
			}
			for _, edge := range edges[:ix+1] {
				active = append(active, activeEdge{edge: edge})
			}
			edges = edges[ix+1:]
		}
		filtered := active[:0]
		for _, ae := range active {
			if ae.edge.ymax > y {
				filtered = append(filtered, ae)
			}
		}
		active = filtered
		sort.SliceStable(active, func(i, j int) bool {
			return active[i].edge.x < active[j].edge.x
		})
		if stepOffset != 1 || math.Mod(float64(iteration), gap) == 0 {
			if len(active) > 1 {
				for i := 0; i < len(active); i += 2 {
					next := i + 1
					if next >= len(active) {
						break
					}
					if !budget.spend(1) {
						return lines
					}
					ce := active[i].edge
					ne := active[next].edge
					lines = append(lines, [2]point{{roundUp(ce.x), y}, {roundUp(ne.x), y}})
				}
			}
		}
		y += stepOffset
		for _, ae := range active {
			ae.edge.x += stepOffset * ae.edge.islope
		}
		iteration++
	}
	return lines
}
