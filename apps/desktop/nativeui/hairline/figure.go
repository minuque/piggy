package hairline

import "math"

const (
	Width  = 400
	Height = 320
)

type Class uint16

const (
	Edge Class = 1 << iota
	Lit
	Low
	Hollow
	Dashed
	Dot
	Faded
	Bare
)

type Node struct {
	Class   Class
	Path    Path
	Center  Vec2
	RX, RY  float64
	Opacity float64
	Kids    []*Node
}

func (n *Node) add(kid *Node) *Node {
	kid.Opacity = 1
	n.Kids = append(n.Kids, kid)
	return kid
}

func (n *Node) group() *Node { return n.add(&Node{}) }

func (n *Node) path(class Class, d Path) *Node { return n.add(&Node{Class: class, Path: d}) }

func (n *Node) ellipse(class Class, center Vec2, rx, ry float64) *Node {
	return n.add(&Node{Class: class, Center: center, RX: rx, RY: ry})
}

func (n *Node) flatDot(cam *camera, r float64, class Class) *Node {
	return n.ellipse(class, Vec2{}, r*cam.s, r*cam.s*cam.k)
}

func (n *Node) EllipsePoint(turn float64) Vec2 {
	sin, cos := math.Sincos(turn * 2 * math.Pi)
	return Vec2{n.Center[0] + n.RX*cos, n.Center[1] + n.RY*sin}
}

func (n *Node) light(on bool) {
	if on {
		n.Class |= Lit
	} else {
		n.Class &^= Lit
	}
}

func (n *Node) Walk(visit func(*Node)) {
	visit(n)
	for _, kid := range n.Kids {
		kid.Walk(visit)
	}
}

type solid struct{ g, sil, crease *Node }

func (n *Node) solid() solid {
	g := n.group()
	return solid{g, g.path(Edge, nil), g.path(Hollow|Low, nil)}
}

func (s solid) put(p solidPath) {
	s.sil.Path = p.sil
	s.crease.Path = p.crease
}

type Figure struct {
	Root    *Node
	reduced bool
	awake   bool
	last    float64
	tick    func(dt, now float64) bool
	move    func(p Vec2, now float64)
	leave   func(now float64)
}

func newFigure() *Figure { return &Figure{Root: &Node{Opacity: 1}, last: math.NaN()} }

func (f *Figure) Move(x, y, now float64) {
	if f.move != nil {
		f.move(Vec2{x, y}, now)
		f.awake = true
	}
}

func (f *Figure) Leave(now float64) {
	if f.leave != nil {
		f.leave(now)
		f.awake = true
	}
}

func (f *Figure) Advance(now float64, reduced bool) bool {
	f.reduced = reduced
	if !f.awake || f.tick == nil {
		f.last = math.NaN()
		return false
	}
	dt := 0.0
	if !math.IsNaN(f.last) {
		dt = clamp((now-f.last)/1000, 0, 0.05)
	}
	f.last = now
	f.awake = f.tick(dt, now)
	if !f.awake {
		f.last = math.NaN()
	}
	return f.awake
}

type Name string

const (
	Branches Name = "branches"
	Drawer   Name = "drawer"
	Hub      Name = "hub"
	Laptop   Name = "laptop"
	Lockers  Name = "lockers"
	Loupe    Name = "loupe"
	Padlock  Name = "padlock"
	Phosphor Name = "phosphor"
	Plot     Name = "plot"
	Plug     Name = "plug"
	Query    Name = "query"
	Riffle   Name = "riffle"
	Router   Name = "router"
	Terminal Name = "terminal"
)

var builders = map[Name]func() *Figure{
	Branches: newBranches,
	Drawer:   newDrawer,
	Hub:      newHub,
	Laptop:   newLaptop,
	Lockers:  newLockers,
	Loupe:    newLoupe,
	Padlock:  newPadlock,
	Phosphor: newPhosphor,
	Plot:     newPlot,
	Plug:     newPlug,
	Query:    newQuery,
	Riffle:   newRiffle,
	Router:   newRouter,
	Terminal: newTerminal,
}

func New(name Name) *Figure {
	build := builders[name]
	if build == nil {
		panic("hairline: unknown figure " + string(name))
	}
	return build()
}
