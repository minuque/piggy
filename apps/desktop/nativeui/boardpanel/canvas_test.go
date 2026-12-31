package boardpanel

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boardedit"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func showBoard(t *testing.T, elements string) (*State, *fakeClient, *ui.Tester) {
	t.Helper()
	st, client := newBoard(t)
	client.draw(elements)
	tt := ui.NewTester(func() { View(st) }, 800, 600)
	t.Cleanup(tt.Close)
	st.SyncSession("s1")
	st.Show()
	eventually(t, st, "drawn", func() bool { return st.Phase.Peek() == Ready })
	tt.Frame()
	tt.Frame()
	return st, client, tt
}

func spotOf(st *State, x, y float64) ui.Point {
	cam := st.cameraFor(st.camera.Peek(), st.Drawing.Peek(), ui.Size{Width: 800, Height: 600})
	return ui.Point{X: float32(x*cam.zoom + cam.x), Y: float32(y*cam.zoom + cam.y)}
}

func wantPicked(t *testing.T, st *State, want ...string) {
	t.Helper()
	if got := st.selectedIDs("s1"); !slices.Equal(got, want) || st.Selected.Peek() != len(want) {
		t.Fatalf("selected = %v, want %v", got, want)
	}
}

func TestAgentChangesKeepTheView(t *testing.T) {
	st, client, tt := showBoard(t, twoBoxes)
	if _, ok := tt.Find(locales.ZoomIn()); !ok {
		t.Fatal("no canvas")
	}
	first := st.Drawing.Peek()
	st.camera.Set(camera{2, 30, 40})
	st.OnBoard(gateway.BoardSummary{SessionID: "s1", Rev: client.draw(`[{"id":"a","type":"rectangle","width":160,"height":80}]`)})
	eventually(t, st, "redraw", func() bool { return st.Drawing.Peek() != first })
	if st.camera.Peek() != (camera{2, 30, 40}) {
		t.Fatal("AI 改画板时视角不能跳")
	}
	st.OnBoard(gateway.BoardSummary{SessionID: "s1", Rev: client.draw("[]")})
	eventually(t, st, "blank", func() bool { return st.Count.Peek() == 0 })
	tt.Frame()
	if _, ok := tt.Find(locales.BoardNoSession()); !ok {
		t.Fatal("空画板应显示空状态")
	}
	st.Edit()
	tt.Frame()
	if _, ok := tt.Find(locales.BoardToolRectangle()); !ok {
		t.Fatal("空画板进入编辑后应有画布和工具")
	}
}

func TestClicksPickAndDragsPan(t *testing.T) {
	st, _, tt := showBoard(t, twoBoxes)
	at := func(x, y float64) ui.Point { return spotOf(st, x, y) }
	tt.ClickAt(at(80, 40))
	wantPicked(t, st, "a")
	tt.Press(at(320, 40), ui.Shift)
	tt.Release(at(320, 40))
	wantPicked(t, st, "a", "b")
	before := at(0, 0)
	tt.Drag(at(80, 40), ui.Point{X: at(80, 40).X + 50, Y: at(80, 40).Y + 30})
	if after := at(0, 0); math.Abs(float64(after.X-before.X-50)) > 1 || math.Abs(float64(after.Y-before.Y-30)) > 1 {
		t.Fatalf("panned %v → %v", before, after)
	}
	wantPicked(t, st, "a", "b")
	if st.can((*boardedit.Sheet).CanUndo) {
		t.Fatal("只看的时候不能改动内容")
	}
	tt.ClickAt(at(200, 200))
	wantPicked(t, st)
}

func TestZoomKeepsThePointUnderThePointer(t *testing.T) {
	st, _, tt := showBoard(t, twoBoxes)
	scene := func(p ui.Point) (float64, float64, float64) {
		cam := st.cameraFor(st.camera.Peek(), st.Drawing.Peek(), ui.Size{Width: 800, Height: 600})
		return (float64(p.X) - cam.x) / cam.zoom, (float64(p.Y) - cam.y) / cam.zoom, cam.zoom
	}
	p := ui.Point{X: 200, Y: 150}
	x, y, zoom := scene(p)
	tt.SendScroll(p, ui.ScrollEvent{DY: -120, Mods: ui.Ctrl})
	x2, y2, zoom2 := scene(p)
	if zoom2 <= zoom || math.Abs(x-x2) > 0.01 || math.Abs(y-y2) > 0.01 {
		t.Fatalf("zoom %v → %v moved (%v,%v) to (%v,%v)", zoom, zoom2, x, y, x2, y2)
	}
	tt.Scroll(p, 0, 60)
	if _, y3, _ := scene(p); y3 <= y2 {
		t.Fatal("the wheel must scroll the board")
	}
	if cam := (camera{1, 0, 0}).zoomed(1e9, 0, 0); cam.zoom != zoomMax {
		t.Fatalf("zoom = %v", cam.zoom)
	}
}

func manyElements(n int) string {
	var out []string
	for i := range n / 4 {
		x, y := i%20*220, i/20*160
		out = append(out, fmt.Sprintf(`{"id":"r%d","type":"rectangle","x":%d,"y":%d,"width":160,"height":80,"seed":%d,"backgroundColor":"#a5d8ff","fillStyle":"hachure","boundElements":[{"type":"text","id":"t%d"}]},{"id":"t%d","type":"text","x":%d,"y":%d,"width":100,"height":25,"text":"节点 node %d","fontSize":20,"containerId":"r%d","textAlign":"center"},{"id":"e%d","type":"ellipse","x":%d,"y":%d,"width":40,"height":30,"seed":%d},{"id":"l%d","type":"arrow","x":%d,"y":%d,"points":[[0,0],[50,0]],"seed":%d}`, i, x, y, i+1, i, i, x+20, y+25, i, i, i, x+60, y+90, i+1, i, x+165, y+40, i+1))
	}
	return "[" + strings.Join(out, ",") + "]"
}

func BenchmarkMoveBoard(b *testing.B) {
	for name, zoom := range map[string]float64{"all": 0.18, "close": 1} {
		b.Run(name, func(b *testing.B) {
			st, tt := benchBoard(b)
			n := 0.0
			for b.Loop() {
				n = math.Mod(n+3, 300)
				st.camera.Set(camera{zoom, -n, -n})
				tt.Frame()
			}
		})
	}
}

func BenchmarkDragShape(b *testing.B) {
	st, tt := benchBoard(b)
	st.camera.Set(camera{1, 0, 0})
	st.Edit()
	tt.Frame()
	tt.Press(ui.Point{X: 80, Y: 60}, 0)
	n := 0
	for b.Loop() {
		n++
		tt.MoveTo(ui.Point{X: float32(100 + n%300), Y: 90})
		tt.Frame()
	}
}

func benchBoard(b *testing.B) (*State, *ui.Tester) {
	b.Helper()
	st, client := newBoard(b)
	client.draw(manyElements(800))
	tt := ui.NewTester(func() { View(st) }, 1200, 900)
	b.Cleanup(tt.Close)
	st.SyncSession("s1")
	st.Show()
	eventually(b, st, "drawn", func() bool { return st.Phase.Peek() == Ready })
	tt.Frame()
	return st, tt
}
