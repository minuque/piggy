package boarddraw

import "math"

type opKind uint8

const (
	opMove opKind = iota
	opBCurveTo
	opLineTo
)

type roughOp struct {
	kind opKind
	data []float64
}

type opSetKind uint8

const (
	setPath opSetKind = iota
	setFillPath
	setFillSketch
)

type opSet struct {
	kind opSetKind
	ops  []roughOp
}

type drawable struct {
	shape string
	sets  []opSet
	o     *roughOptions
}

type point = [2]float64

type roughOptions struct {
	maxRandomnessOffset    float64
	roughness              float64
	bowing                 float64
	stroke                 string
	strokeWidth            float64
	curveTightness         float64
	curveFitting           float64
	curveStepCount         float64
	fillStyle              string
	fillWeight             float64
	hachureAngle           float64
	hachureGap             float64
	dashOffset             float64
	dashGap                float64
	zigzagOffset           float64
	seed                   int64
	disableMultiStroke     bool
	disableMultiStrokeFill bool
	preserveVertices       bool
	fillShapeRoughnessGain float64
	fill                   string
	strokeLineDash         []float64

	randomizer *roughRandom

	budget *workBudget
}

func defaultRoughOptions() roughOptions {
	return roughOptions{
		maxRandomnessOffset:    2,
		roughness:              1,
		bowing:                 1,
		stroke:                 "#000",
		strokeWidth:            1,
		curveTightness:         0,
		curveFitting:           0.95,
		curveStepCount:         9,
		fillStyle:              "hachure",
		fillWeight:             -1,
		hachureAngle:           -41,
		hachureGap:             -1,
		dashOffset:             -1,
		dashGap:                -1,
		zigzagOffset:           -1,
		fillShapeRoughnessGain: 0.8,
	}
}

func (o *roughOptions) clone() *roughOptions {
	c := *o
	return &c
}

func roughGen(options *roughOptions) *roughOptions {
	if options == nil {
		d := defaultRoughOptions()
		return &d
	}
	return options.clone()
}

func genLine(x1, y1, x2, y2 float64, options *roughOptions) drawable {
	o := roughGen(options)
	return drawable{shape: "line", sets: []opSet{roughLine(x1, y1, x2, y2, o)}, o: o}
}

func genRectangle(x, y, width, height float64, options *roughOptions) drawable {
	o := roughGen(options)
	var paths []opSet
	outline := roughRectangle(x, y, width, height, o)
	if o.fill != "" {
		points := []point{{x, y}, {x + width, y}, {x + width, y + height}, {x, y + height}}
		if o.fillStyle == fillStyleSolid {
			paths = append(paths, solidFillPolygon([][]point{points}, o))
		} else {
			paths = append(paths, patternFillPolygons([][]point{points}, o))
		}
	}
	if o.stroke != paintNone {
		paths = append(paths, outline)
	}
	return drawable{shape: "rectangle", sets: paths, o: o}
}

func genEllipse(x, y, width, height float64, options *roughOptions) drawable {
	o := roughGen(options)
	var paths []opSet
	params := generateEllipseParams(width, height, o)
	response := ellipseWithParams(x, y, o, params)
	if o.fill != "" {
		if o.fillStyle == fillStyleSolid {
			shape := ellipseWithParams(x, y, o, params).opset
			shape.kind = setFillPath
			paths = append(paths, shape)
		} else {
			paths = append(paths, patternFillPolygons([][]point{response.estimatedPoints}, o))
		}
	}
	if o.stroke != paintNone {
		paths = append(paths, response.opset)
	}
	return drawable{shape: "ellipse", sets: paths, o: o}
}

func genCircle(x, y, diameter float64, options *roughOptions) drawable {
	d := genEllipse(x, y, diameter, diameter, options)
	d.shape = arrowheadCircle
	return d
}

func genLinearPath(points []point, options *roughOptions) drawable {
	o := roughGen(options)
	return drawable{shape: "linearPath", sets: []opSet{roughLinearPath(points, false, o)}, o: o}
}

func genPolygon(points []point, options *roughOptions) drawable {
	o := roughGen(options)
	var paths []opSet
	outline := roughLinearPath(points, true, o)
	if o.fill != "" {
		if o.fillStyle == fillStyleSolid {
			paths = append(paths, solidFillPolygon([][]point{points}, o))
		} else {
			paths = append(paths, patternFillPolygons([][]point{points}, o))
		}
	}
	if o.stroke != paintNone {
		paths = append(paths, outline)
	}
	return drawable{shape: "polygon", sets: paths, o: o}
}

func genCurve(points []point, options *roughOptions) drawable {
	o := roughGen(options)
	var paths []opSet
	outline := roughCurve(points, o)
	if o.fill != "" && o.fill != paintNone {
		if o.fillStyle == fillStyleSolid {
			fillOptions := o.clone()
			fillOptions.disableMultiStroke = true
			if o.roughness != 0 {
				fillOptions.roughness = o.roughness + o.fillShapeRoughnessGain
			} else {
				fillOptions.roughness = 0
			}
			fillShape := roughCurve(points, fillOptions)
			paths = append(paths, opSet{kind: setFillPath, ops: mergedShape(fillShape.ops)})
		} else {
			var polyPoints []point
			switch {
			case len(points) == 0:
			case len(points) < 3:
				polyPoints = append(polyPoints, points...)
			case len(points) == 3:
				polyPoints = append(polyPoints, pointsOnBezierCurves(curveToBezier([]point{points[0], points[0], points[1], points[2]}, 0), 10, (1+o.roughness)/2, o.budget)...)
			default:
				polyPoints = append(polyPoints, pointsOnBezierCurves(curveToBezier(points, 0), 10, (1+o.roughness)/2, o.budget)...)
			}
			if len(polyPoints) > 0 {
				paths = append(paths, patternFillPolygons([][]point{polyPoints}, o))
			}
		}
	}
	if o.stroke != paintNone {
		paths = append(paths, outline)
	}
	return drawable{shape: "curve", sets: paths, o: o}
}

func genPath(segments []pathSegment, options *roughOptions) drawable {
	o := roughGen(options)
	var paths []opSet
	if len(segments) == 0 {
		return drawable{shape: "path", o: o}
	}
	normalized := normalizePath(segments)
	hasFill := o.fill != "" && o.fill != defaultBackgroundColor && o.fill != paintNone
	hasStroke := o.stroke != paintNone
	distance := (1 + o.roughness) / 2
	sets := pointsOnPath(normalized, 1, distance, o.budget)
	shape := svgPath(normalized, o)
	if hasFill {
		if o.fillStyle == fillStyleSolid {
			if len(sets) == 1 {
				fillOptions := o.clone()
				fillOptions.disableMultiStroke = true
				if o.roughness != 0 {
					fillOptions.roughness = o.roughness + o.fillShapeRoughnessGain
				} else {
					fillOptions.roughness = 0
				}
				fillShape := svgPath(normalized, fillOptions)
				paths = append(paths, opSet{kind: setFillPath, ops: mergedShape(fillShape.ops)})
			} else {
				paths = append(paths, solidFillPolygon(sets, o))
			}
		} else {
			paths = append(paths, patternFillPolygons(sets, o))
		}
	}
	if hasStroke {
		paths = append(paths, shape)
	}
	return drawable{shape: "path", sets: paths, o: o}
}

func mergedShape(input []roughOp) []roughOp {
	out := make([]roughOp, 0, len(input))
	for i, d := range input {
		if i == 0 || d.kind != opMove {
			out = append(out, d)
		}
	}
	return out
}

func roughLine(x1, y1, x2, y2 float64, o *roughOptions) opSet {
	return opSet{kind: setPath, ops: doubleLine(x1, y1, x2, y2, o, false)}
}

func roughLinearPath(points []point, closePath bool, o *roughOptions) opSet {
	n := len(points)
	switch {
	case n > 2:
		var ops []roughOp
		for i := 0; i < n-1; i++ {
			ops = append(ops, doubleLine(points[i][0], points[i][1], points[i+1][0], points[i+1][1], o, false)...)
		}
		if closePath {
			ops = append(ops, doubleLine(points[n-1][0], points[n-1][1], points[0][0], points[0][1], o, false)...)
		}
		return opSet{kind: setPath, ops: ops}
	case n == 2:
		return roughLine(points[0][0], points[0][1], points[1][0], points[1][1], o)
	}
	return opSet{kind: setPath}
}

func roughRectangle(x, y, width, height float64, o *roughOptions) opSet {
	points := []point{{x, y}, {x + width, y}, {x + width, y + height}, {x, y + height}}
	return roughLinearPath(points, true, o)
}

func roughCurve(points []point, o *roughOptions) opSet {
	if len(points) == 0 {
		return opSet{kind: setPath}
	}
	o1 := curveWithOffset(points, 1*(1+o.roughness*0.2), o)
	var o2 []roughOp
	if !o.disableMultiStroke {
		o2 = curveWithOffset(points, 1.5*(1+o.roughness*0.22), cloneOptionsAlterSeed(o))
	}
	return opSet{kind: setPath, ops: append(o1, o2...)}
}

type ellipseParams struct {
	increment, rx, ry float64
}

type ellipseResult struct {
	estimatedPoints []point
	opset           opSet
}

func generateEllipseParams(width, height float64, o *roughOptions) ellipseParams {
	psq := math.Sqrt(math.Pi * 2 * math.Sqrt((math.Pow(width/2, 2)+math.Pow(height/2, 2))/2))
	stepCount := math.Ceil(math.Max(o.curveStepCount, (o.curveStepCount/math.Sqrt(200))*psq))
	increment := (math.Pi * 2) / stepCount
	rx := math.Abs(width / 2)
	ry := math.Abs(height / 2)
	curveFitRandomness := 1 - o.curveFitting
	rx += offsetOpt(rx*curveFitRandomness, o, 1)
	ry += offsetOpt(ry*curveFitRandomness, o, 1)
	return ellipseParams{increment: increment, rx: rx, ry: ry}
}

func ellipseWithParams(x, y float64, o *roughOptions, params ellipseParams) ellipseResult {
	inner := offset(0.4, 1, o, 1)
	overlap := params.increment * offset(0.1, inner, o, 1)
	ap1, cp1 := computeEllipsePoints(params.increment, x, y, params.rx, params.ry, 1, overlap, o)
	o1 := roughCurveOps(ap1, nil, o)
	if !o.disableMultiStroke && o.roughness != 0 {
		ap2, _ := computeEllipsePoints(params.increment, x, y, params.rx, params.ry, 1.5, 0, o)
		o1 = append(o1, roughCurveOps(ap2, nil, o)...)
	}
	return ellipseResult{estimatedPoints: cp1, opset: opSet{kind: setPath, ops: o1}}
}

func svgPath(segments []pathSegment, o *roughOptions) opSet {
	var ops []roughOp
	first := point{0, 0}
	current := point{0, 0}
	for _, segment := range segments {
		data := segment.data
		switch segment.key {
		case 'M':
			current = point{data[0], data[1]}
			first = point{data[0], data[1]}
		case 'L':
			ops = append(ops, doubleLine(current[0], current[1], data[0], data[1], o, false)...)
			current = point{data[0], data[1]}
		case 'C':
			ops = append(ops, bezierTo(data[0], data[1], data[2], data[3], data[4], data[5], current, o)...)
			current = point{data[4], data[5]}
		case 'Z':
			ops = append(ops, doubleLine(current[0], current[1], first[0], first[1], o, false)...)
			current = first
		}
	}
	return opSet{kind: setPath, ops: ops}
}

func solidFillPolygon(polygonList [][]point, o *roughOptions) opSet {
	var ops []roughOp
	for _, points := range polygonList {
		if len(points) <= 2 {
			continue
		}
		off := o.maxRandomnessOffset
		x := points[0][0] + offsetOpt(off, o, 1)
		y := points[0][1] + offsetOpt(off, o, 1)
		ops = append(ops, roughOp{kind: opMove, data: []float64{x, y}})
		for i := 1; i < len(points); i++ {
			px := points[i][0] + offsetOpt(off, o, 1)
			py := points[i][1] + offsetOpt(off, o, 1)
			ops = append(ops, roughOp{kind: opLineTo, data: []float64{px, py}})
		}
	}
	return opSet{kind: setFillPath, ops: ops}
}

func doubleLine(x1, y1, x2, y2 float64, o *roughOptions, filling bool) []roughOp {
	singleStroke := o.disableMultiStroke
	if filling {
		singleStroke = o.disableMultiStrokeFill
	}
	o1 := roughLineOps(x1, y1, x2, y2, o, true, false)
	if singleStroke {
		return o1
	}
	o2 := roughLineOps(x1, y1, x2, y2, o, true, true)
	return append(o1, o2...)
}

func roughLineOps(x1, y1, x2, y2 float64, o *roughOptions, move, overlay bool) []roughOp {
	lengthSq := math.Pow(x1-x2, 2) + math.Pow(y1-y2, 2)
	length := math.Sqrt(lengthSq)
	roughnessGain := 1.0
	switch {
	case length < 200:
		roughnessGain = 1
	case length > 500:
		roughnessGain = 0.4
	default:
		roughnessGain = (-0.0016668)*length + 1.233334
	}
	off := o.maxRandomnessOffset
	if off*off*100 > lengthSq {
		off = length / 10
	}
	halfOffset := off / 2
	divergePoint := 0.2 + random(o)*0.2
	midDispX := o.bowing * o.maxRandomnessOffset * (y2 - y1) / 200
	midDispY := o.bowing * o.maxRandomnessOffset * (x1 - x2) / 200
	midDispX = offsetOpt(midDispX, o, roughnessGain)
	midDispY = offsetOpt(midDispY, o, roughnessGain)
	randomHalf := func() float64 { return offsetOpt(halfOffset, o, roughnessGain) }
	randomFull := func() float64 { return offsetOpt(off, o, roughnessGain) }
	preserve := o.preserveVertices
	var ops []roughOp
	if move {
		var mx, my float64
		if overlay {
			mx, my = x1, y1
			if !preserve {
				mx = x1 + randomHalf()
				my = y1 + randomHalf()
			}
		} else {
			mx, my = x1, y1
			if !preserve {
				mx = x1 + offsetOpt(off, o, roughnessGain)
				my = y1 + offsetOpt(off, o, roughnessGain)
			}
		}
		ops = append(ops, roughOp{kind: opMove, data: []float64{mx, my}})
	}
	rnd := randomFull
	if overlay {
		rnd = randomHalf
	}
	c1x := midDispX + x1 + (x2-x1)*divergePoint + rnd()
	c1y := midDispY + y1 + (y2-y1)*divergePoint + rnd()
	c2x := midDispX + x1 + 2*(x2-x1)*divergePoint + rnd()
	c2y := midDispY + y1 + 2*(y2-y1)*divergePoint + rnd()
	ex, ey := x2, y2
	if !preserve {
		ex = x2 + rnd()
		ey = y2 + rnd()
	}
	ops = append(ops, roughOp{kind: opBCurveTo, data: []float64{c1x, c1y, c2x, c2y, ex, ey}})
	return ops
}

func curveWithOffset(points []point, off float64, o *roughOptions) []roughOp {
	if len(points) == 0 {
		return nil
	}
	ps := make([]point, 0, len(points)+2)
	next := func(p point) point {
		x := p[0] + offsetOpt(off, o, 1)
		y := p[1] + offsetOpt(off, o, 1)
		return point{x, y}
	}
	ps = append(ps, next(points[0]), next(points[0]))
	for i := 1; i < len(points); i++ {
		ps = append(ps, next(points[i]))
		if i == len(points)-1 {
			ps = append(ps, next(points[i]))
		}
	}
	return roughCurveOps(ps, nil, o)
}

func roughCurveOps(points []point, closePoint *point, o *roughOptions) []roughOp {
	n := len(points)
	var ops []roughOp
	switch {
	case n > 3:
		s := 1 - o.curveTightness
		ops = append(ops, roughOp{kind: opMove, data: []float64{points[1][0], points[1][1]}})
		for i := 1; i+2 < n; i++ {
			v := points[i]
			b1x := v[0] + (s*points[i+1][0]-s*points[i-1][0])/6
			b1y := v[1] + (s*points[i+1][1]-s*points[i-1][1])/6
			b2x := points[i+1][0] + (s*points[i][0]-s*points[i+2][0])/6
			b2y := points[i+1][1] + (s*points[i][1]-s*points[i+2][1])/6
			ops = append(ops, roughOp{kind: opBCurveTo, data: []float64{b1x, b1y, b2x, b2y, points[i+1][0], points[i+1][1]}})
		}
		if closePoint != nil {
			ro := o.maxRandomnessOffset
			x := closePoint[0] + offsetOpt(ro, o, 1)
			y := closePoint[1] + offsetOpt(ro, o, 1)
			ops = append(ops, roughOp{kind: opLineTo, data: []float64{x, y}})
		}
	case n == 3:
		ops = append(ops,
			roughOp{kind: opMove, data: []float64{points[1][0], points[1][1]}},
			roughOp{kind: opBCurveTo, data: []float64{points[1][0], points[1][1], points[2][0], points[2][1], points[2][0], points[2][1]}},
		)
	case n == 2:
		ops = append(ops, roughLineOps(points[0][0], points[0][1], points[1][0], points[1][1], o, true, true)...)
	}
	return ops
}

func computeEllipsePoints(increment, cx, cy, rx, ry, off, overlap float64, o *roughOptions) (allPoints, corePoints []point) {
	if o.roughness == 0 {
		increment /= 4
		allPoints = append(allPoints, point{cx + rx*math.Cos(-increment), cy + ry*math.Sin(-increment)})
		for angle := 0.0; angle <= math.Pi*2; angle += increment {
			p := point{cx + rx*math.Cos(angle), cy + ry*math.Sin(angle)}
			corePoints = append(corePoints, p)
			allPoints = append(allPoints, p)
		}
		allPoints = append(allPoints,
			point{cx + rx*math.Cos(0), cy + ry*math.Sin(0)},
			point{cx + rx*math.Cos(increment), cy + ry*math.Sin(increment)},
		)
		return allPoints, corePoints
	}
	radOffset := offsetOpt(0.5, o, 1) - (math.Pi / 2)
	px := offsetOpt(off, o, 1) + cx + 0.9*rx*math.Cos(radOffset-increment)
	py := offsetOpt(off, o, 1) + cy + 0.9*ry*math.Sin(radOffset-increment)
	allPoints = append(allPoints, point{px, py})
	endAngle := math.Pi*2 + radOffset - 0.01
	for angle := radOffset; angle < endAngle; angle += increment {
		x := offsetOpt(off, o, 1) + cx + rx*math.Cos(angle)
		y := offsetOpt(off, o, 1) + cy + ry*math.Sin(angle)
		p := point{x, y}
		corePoints = append(corePoints, p)
		allPoints = append(allPoints, p)
	}
	x := offsetOpt(off, o, 1) + cx + rx*math.Cos(radOffset+math.Pi*2+overlap*0.5)
	y := offsetOpt(off, o, 1) + cy + ry*math.Sin(radOffset+math.Pi*2+overlap*0.5)
	allPoints = append(allPoints, point{x, y})
	x = offsetOpt(off, o, 1) + cx + 0.98*rx*math.Cos(radOffset+overlap)
	y = offsetOpt(off, o, 1) + cy + 0.98*ry*math.Sin(radOffset+overlap)
	allPoints = append(allPoints, point{x, y})
	x = offsetOpt(off, o, 1) + cx + 0.9*rx*math.Cos(radOffset+overlap*0.5)
	y = offsetOpt(off, o, 1) + cy + 0.9*ry*math.Sin(radOffset+overlap*0.5)
	allPoints = append(allPoints, point{x, y})
	return allPoints, corePoints
}

func bezierTo(x1, y1, x2, y2, x, y float64, current point, o *roughOptions) []roughOp {
	ops := make([]roughOp, 0, 4)
	base := o.maxRandomnessOffset
	if base == 0 {
		base = 1
	}
	ros := [2]float64{base, base + 0.3}
	iterations := 2
	if o.disableMultiStroke {
		iterations = 1
	}
	preserve := o.preserveVertices
	for i := 0; i < iterations; i++ {
		if i == 0 {
			ops = append(ops, roughOp{kind: opMove, data: []float64{current[0], current[1]}})
		} else {
			mx, my := current[0], current[1]
			if !preserve {
				mx = current[0] + offsetOpt(ros[0], o, 1)
				my = current[1] + offsetOpt(ros[0], o, 1)
			}
			ops = append(ops, roughOp{kind: opMove, data: []float64{mx, my}})
		}
		fx, fy := x, y
		if !preserve {
			fx = x + offsetOpt(ros[i], o, 1)
			fy = y + offsetOpt(ros[i], o, 1)
		}
		c1x := x1 + offsetOpt(ros[i], o, 1)
		c1y := y1 + offsetOpt(ros[i], o, 1)
		c2x := x2 + offsetOpt(ros[i], o, 1)
		c2y := y2 + offsetOpt(ros[i], o, 1)
		ops = append(ops, roughOp{kind: opBCurveTo, data: []float64{c1x, c1y, c2x, c2y, fx, fy}})
	}
	return ops
}
