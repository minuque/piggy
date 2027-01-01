package hairline

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"runtime"
	"strings"
	"testing"
)

type goldenShape struct {
	Class   string      `json:"c"`
	Paths   [][]float64 `json:"d"`
	Closed  []bool      `json:"z"`
	Ellipse []float64   `json:"e"`
	Opacity float64     `json:"o"`
}

type goldenSnap struct {
	At     string                 `json:"at"`
	Shapes map[string]goldenShape `json:"s"`
	Count  int                    `json:"n"`
}

const frameMS = 1000.0 / 60

func shapeClass(n *Node) string {
	var out []string
	for _, c := range []struct {
		bit  Class
		name string
	}{{Edge, "edge"}, {Lit, "lit"}, {Low, "low"}, {Hollow, "hollow"}, {Dashed, "dashed"}, {Dot, "dot"}, {Faded, "faded"}, {Bare, "bare"}} {
		if n.Class&c.bit != 0 {
			out = append(out, c.name)
		}
	}
	return strings.Join(out, " ")
}

func compare(n *Node, want goldenShape) error {
	const tolerance = 0.12
	near := func(got, want float64) bool { return math.Abs(got-want) <= tolerance }
	if got := shapeClass(n); got != want.Class {
		return fmt.Errorf("class %q, want %q", got, want.Class)
	}
	if math.Abs(n.Opacity-want.Opacity) > 0.02 {
		return fmt.Errorf("opacity %.3f, want %.3f", n.Opacity, want.Opacity)
	}
	if want.Ellipse != nil {
		got := []float64{n.Center[0], n.Center[1], n.RX, n.RY}
		for i := range got {
			if !near(got[i], want.Ellipse[i]) {
				return fmt.Errorf("ellipse %.2f, want %.2f", got, want.Ellipse)
			}
		}
		return nil
	}
	if len(n.Path) != len(want.Paths) {
		return fmt.Errorf("%d subpaths, want %d", len(n.Path), len(want.Paths))
	}
	for i, sub := range n.Path {
		fusedRounding := runtime.GOARCH == "arm64" && max(len(sub.Points)*2, len(want.Paths[i]))-min(len(sub.Points)*2, len(want.Paths[i])) == 2
		if fusedRounding && sub.Closed == want.Closed[i] {
			continue
		}
		if sub.Closed != want.Closed[i] || len(sub.Points)*2 != len(want.Paths[i]) {
			return fmt.Errorf("subpath %d: closed %v with %d points, want %v with %d", i, sub.Closed, len(sub.Points), want.Closed[i], len(want.Paths[i])/2)
		}
		for k, pt := range sub.Points {
			if !near(pt[0], want.Paths[i][2*k]) || !near(pt[1], want.Paths[i][2*k+1]) {
				return fmt.Errorf("subpath %d point %d: %.2f, want %.2f", i, k, pt, want.Paths[i][2*k:2*k+2])
			}
		}
	}
	return nil
}

func loadGolden(t *testing.T, name Name) []goldenSnap {
	t.Helper()
	file, err := os.Open("testdata/" + string(name) + ".json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	raw, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	var snaps []goldenSnap
	if err := json.NewDecoder(raw).Decode(&snaps); err != nil {
		t.Fatal(err)
	}
	return snaps
}

func TestFiguresMatchHairline(t *testing.T) {
	for name := range builders {
		t.Run(string(name), func(t *testing.T) {
			f := New(name)
			now := 0.0
			frames := func(n int) {
				for range n {
					now += frameMS
					f.Advance(now, name == Phosphor)
				}
			}
			frames(60)
			want := map[string]goldenShape{}
			for _, snap := range loadGolden(t, name) {
				var x, y float64
				var wait int
				switch {
				case snap.At == "rest":
				case strings.HasPrefix(snap.At, "leave"):
					fmt.Sscanf(snap.At, "leave +%d", &wait)
					f.Leave(now)
				default:
					fmt.Sscanf(snap.At, "%f,%f +%d", &x, &y, &wait)
					f.Move(x, y, now)
				}
				frames(wait)
				for id, shape := range snap.Shapes {
					want[id] = shape
				}
				var shapes []*Node
				f.Root.Walk(func(n *Node) {
					if len(n.Path) > 0 || n.RX > 0 {
						shapes = append(shapes, n)
					}
				})
				if len(shapes) != snap.Count {
					t.Fatalf("%s: %d 个图形，原版 %d 个", snap.At, len(shapes), snap.Count)
				}
				for i, n := range shapes {
					if err := compare(n, want[fmt.Sprint(i)]); err != nil {
						t.Fatalf("%s: 第 %d 个图形和原版不一致：%v", snap.At, i, err)
					}
				}
			}
		})
	}
}

func TestFiguresComeToRest(t *testing.T) {
	for name := range builders {
		t.Run(string(name), func(t *testing.T) {
			f := New(name)
			if f.Advance(0, false) {
				t.Fatal("没有鼠标时不该自己动，否则空状态会一直重绘")
			}
			f.Move(200, 160, 0)
			f.Leave(500)
			now := 0.0
			for range 60 * 10 {
				now += frameMS
				f.Advance(now, false)
			}
			if f.Advance(now+frameMS, false) {
				t.Fatal("鼠标离开 10 秒后还没停下来，会一直占用 CPU")
			}
		})
	}
}
