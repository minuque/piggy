package boarddraw

import "math"

func distanceSq(p1, p2 point) float64 {
	return math.Pow(p1[0]-p2[0], 2) + math.Pow(p1[1]-p2[1], 2)
}

func lerpPoint(a, b point, t float64) point {
	return point{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t}
}

func distanceToSegmentSq(p, v, w point) float64 {
	l2 := distanceSq(v, w)
	if l2 == 0 {
		return distanceSq(p, v)
	}
	t := ((p[0]-v[0])*(w[0]-v[0]) + (p[1]-v[1])*(w[1]-v[1])) / l2
	t = math.Max(0, math.Min(1, t))
	return distanceSq(p, lerpPoint(v, w, t))
}

func flatness(points []point, off int) float64 {
	p1, p2, p3, p4 := points[off], points[off+1], points[off+2], points[off+3]
	ux := 3*p2[0] - 2*p1[0] - p4[0]
	ux *= ux
	uy := 3*p2[1] - 2*p1[1] - p4[1]
	uy *= uy
	vx := 3*p3[0] - 2*p4[0] - p1[0]
	vx *= vx
	vy := 3*p3[1] - 2*p4[1] - p1[1]
	vy *= vy
	if ux < vx {
		ux = vx
	}
	if uy < vy {
		uy = vy
	}
	return ux + uy
}

func pointsOnBezierCurveWithSplitting(points []point, off int, tolerance float64, out []point, depth int, budget *workBudget) []point {
	if !budget.spend(1) {
		return out
	}
	if flatness(points, off) < tolerance || depth > 48 {
		p0 := points[off]
		if len(out) > 0 {
			if math.Sqrt(distanceSq(out[len(out)-1], p0)) > 1 {
				out = append(out, p0)
			}
		} else {
			out = append(out, p0)
		}
		return append(out, points[off+3])
	}
	const t = 0.5
	p1, p2, p3, p4 := points[off], points[off+1], points[off+2], points[off+3]
	q1 := lerpPoint(p1, p2, t)
	q2 := lerpPoint(p2, p3, t)
	q3 := lerpPoint(p3, p4, t)
	r1 := lerpPoint(q1, q2, t)
	r2 := lerpPoint(q2, q3, t)
	red := lerpPoint(r1, r2, t)
	out = pointsOnBezierCurveWithSplitting([]point{p1, q1, r1, red}, 0, tolerance, out, depth+1, budget)
	return pointsOnBezierCurveWithSplitting([]point{red, r2, q3, p4}, 0, tolerance, out, depth+1, budget)
}

func simplifyPoints(points []point, start, end int, epsilon float64, out []point, budget *workBudget) []point {

	if !budget.step(end - start) {
		return out
	}
	s := points[start]
	e := points[end-1]
	maxDistSq := 0.0
	maxNdx := 1
	for i := start + 1; i < end-1; i++ {
		d := distanceToSegmentSq(points[i], s, e)
		if d > maxDistSq {
			maxDistSq = d
			maxNdx = i
		}
	}
	if math.Sqrt(maxDistSq) > epsilon {
		out = simplifyPoints(points, start, maxNdx+1, epsilon, out, budget)
		out = simplifyPoints(points, maxNdx, end, epsilon, out, budget)
	} else {
		if len(out) == 0 {
			out = append(out, s)
		}
		out = append(out, e)
	}
	return out
}

func simplify(points []point, distance float64, budget *workBudget) []point {
	if len(points) == 0 {
		return nil
	}
	return simplifyPoints(points, 0, len(points), distance, nil, budget)
}

func pointsOnBezierCurves(points []point, tolerance, distance float64, budget *workBudget) []point {
	var newPoints []point
	numSegments := (len(points) - 1) / 3
	for i := 0; i < numSegments; i++ {
		newPoints = pointsOnBezierCurveWithSplitting(points, i*3, tolerance, newPoints, 0, budget)
	}
	if distance > 0 && len(newPoints) > 0 {
		return simplifyPoints(newPoints, 0, len(newPoints), distance, nil, budget)
	}
	return newPoints
}

func curveToBezier(pointsIn []point, curveTightness float64) []point {
	n := len(pointsIn)
	if n < 3 {
		return append([]point(nil), pointsIn...)
	}
	var out []point
	if n == 3 {
		return append(out, pointsIn[0], pointsIn[1], pointsIn[2], pointsIn[2])
	}
	points := []point{pointsIn[0], pointsIn[0]}
	for i := 1; i < n; i++ {
		points = append(points, pointsIn[i])
		if i == n-1 {
			points = append(points, pointsIn[i])
		}
	}
	s := 1 - curveTightness
	out = append(out, points[0])
	for i := 1; i+2 < len(points); i++ {
		v := points[i]
		b1 := point{v[0] + (s*points[i+1][0]-s*points[i-1][0])/6, v[1] + (s*points[i+1][1]-s*points[i-1][1])/6}
		b2 := point{points[i+1][0] + (s*points[i][0]-s*points[i+2][0])/6, points[i+1][1] + (s*points[i][1]-s*points[i+2][1])/6}
		out = append(out, b1, b2, points[i+1])
	}
	return out
}

type pathSegment struct {
	key  byte
	data []float64
}

func normalizePath(segments []pathSegment) []pathSegment {
	out := make([]pathSegment, 0, len(segments))
	var cx, cy float64
	for _, segment := range segments {
		d := segment.data
		switch segment.key {
		case 'M', 'L':
			out = append(out, pathSegment{key: segment.key, data: []float64{d[0], d[1]}})
			cx, cy = d[0], d[1]
		case 'C':
			out = append(out, pathSegment{key: 'C', data: append([]float64(nil), d...)})
			cx, cy = d[4], d[5]
		case 'Q':
			x1, y1, x, y := d[0], d[1], d[2], d[3]
			c1x := cx + 2*(x1-cx)/3
			c1y := cy + 2*(y1-cy)/3
			c2x := x + 2*(x1-x)/3
			c2y := y + 2*(y1-y)/3
			out = append(out, pathSegment{key: 'C', data: []float64{c1x, c1y, c2x, c2y, x, y}})
			cx, cy = x, y
		case 'Z':
			out = append(out, pathSegment{key: 'Z'})
		}
	}
	return out
}

func pointsOnPath(segments []pathSegment, tolerance, distance float64, budget *workBudget) [][]point {
	var sets [][]point
	var current []point
	start := point{0, 0}
	var pending []point
	appendPendingCurve := func() {
		if len(pending) >= 4 {
			current = append(current, pointsOnBezierCurves(pending, tolerance, 0, budget)...)
		}
		pending = nil
	}
	appendPendingPoints := func() {
		appendPendingCurve()
		if len(current) > 0 {
			sets = append(sets, current)
			current = nil
		}
	}
	for _, segment := range segments {
		d := segment.data
		switch segment.key {
		case 'M':
			appendPendingPoints()
			start = point{d[0], d[1]}
			current = append(current, start)
		case 'L':
			appendPendingCurve()
			current = append(current, point{d[0], d[1]})
		case 'C':
			if len(pending) == 0 {
				last := start
				if len(current) > 0 {
					last = current[len(current)-1]
				}
				pending = append(pending, last)
			}
			pending = append(pending, point{d[0], d[1]}, point{d[2], d[3]}, point{d[4], d[5]})
		case 'Z':
			appendPendingCurve()
			current = append(current, start)
		}
	}
	appendPendingPoints()
	if distance == 0 {
		return sets
	}
	var out [][]point
	for _, set := range sets {
		simplified := simplify(set, distance, budget)
		if len(simplified) > 0 {
			out = append(out, simplified)
		}
	}
	return out
}

func roundUp(x float64) float64 { return math.Floor(x + 0.5) }
