package boardpanel

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boarddraw"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const twoBoxes = `[{"id":"a","type":"rectangle","x":0,"y":0,"width":160,"height":80},{"id":"b","type":"ellipse","x":240,"y":0,"width":160,"height":80}]`

func showBoard(t *testing.T, elements string) (*State, *fakeEngine, *fakeClient, *ui.Tester, *int) {
	t.Helper()
	st, eng, client, created := newBoard(t)
	client.elements = elements
	tt := ui.NewTester(func() { View(st) }, 800, 600)
	t.Cleanup(tt.Close)
	st.SyncSession("s1")
	st.Show()
	eventually(t, "drawn", func() bool { return st.Phase.Peek() == Ready })
	tt.Frame()
	tt.Frame()
	return st, eng, client, tt, created
}

func (c *fakeClient) draw(elements string) {
	c.mu.Lock()
	c.elements = elements
	c.mu.Unlock()
}

func TestLookingAtTheBoardStartsNoPage(t *testing.T) {
	st, _, client, tt, created := showBoard(t, twoBoxes)
	if _, ok := tt.Find(locales.ZoomIn()); !ok || *created != 0 {
		t.Fatalf("canvas = %v, pages = %d", ok, *created)
	}
	first := st.Drawing.Peek()
	st.camera.Set(camera{2, 30, 40})
	client.draw(`[{"id":"a","type":"rectangle","width":160,"height":80}]`)
	st.OnBoard(gateway.BoardSummary{SessionID: "s1", Rev: "r5", ElementCount: 1})
	eventually(t, "redraw", func() bool { return st.Drawing.Peek() != first })
	if st.camera.Peek() != (camera{2, 30, 40}) {
		t.Fatal("AI 改画板时视角不能跳")
	}
	client.draw("[]")
	st.OnBoard(gateway.BoardSummary{SessionID: "s1", Rev: "r6"})
	eventually(t, "blank", func() bool { return st.Drawing.Peek() == nil })
	tt.Frame()
	if _, ok := tt.Find(locales.BoardNoSession()); !ok || *created != 0 {
		t.Fatal("空画板应显示空状态，且不启动网页")
	}
}

func TestEditingSavesBeforeReturningToTheDrawing(t *testing.T) {
	st, eng, client, _, created := showBoard(t, twoBoxes)
	st.setSelection("s1", []string{"a", "b"})
	st.Edit()
	eventually(t, "page", func() bool {
		return st.Phase.Peek() == Ready && slices.Contains(eng.lines(), `loadScene("s1","light",["a","b"])`)
	})
	eng.mu.Lock()
	eng.fail["flush"] = errors.New("offline")
	eng.mu.Unlock()
	told := make(chan string, 1)
	st.Actions.Notify = func(_, text string) { told <- text }
	st.Done()
	<-told
	if !st.Editing.Peek() {
		t.Fatal("没保存成功就不能退出编辑")
	}
	eng.mu.Lock()
	delete(eng.fail, "flush")
	eng.mu.Unlock()
	client.draw(`[{"id":"a","type":"rectangle","width":160,"height":80}]`)
	st.Done()
	eventually(t, "viewing", func() bool { return !st.Editing.Peek() })
	eventually(t, "sleep", func() bool { return slices.Contains(eng.lines(), "suspend") })
	if got := st.selectedIDs("s1"); !slices.Equal(got, []string{"a"}) || *created != 1 {
		t.Fatalf("selected = %v, pages = %d", got, *created)
	}
	if _, ok := st.Drawing.Peek().ElementBox("b"); ok {
		t.Fatal("the drawing is older than the edit")
	}
}

func TestClicksPickAndDragsPan(t *testing.T) {
	st, _, _, tt, _ := showBoard(t, twoBoxes)
	at := func(x, y float64) ui.Point {
		cam := st.cameraFor(st.camera.Peek(), st.Drawing.Peek(), ui.Size{Width: 800, Height: 600})
		return ui.Point{X: float32(x*cam.zoom + cam.x), Y: float32(y*cam.zoom + cam.y)}
	}
	picked := func(want ...string) {
		t.Helper()
		if got := st.selectedIDs("s1"); !slices.Equal(got, want) || st.Selected.Peek() != len(want) {
			t.Fatalf("selected = %v, want %v", got, want)
		}
	}
	tt.ClickAt(at(80, 40))
	picked("a")
	tt.Press(at(320, 40), ui.Shift)
	tt.Release(at(320, 40))
	picked("a", "b")
	before := at(0, 0)
	tt.Drag(at(80, 40), ui.Point{X: at(80, 40).X + 50, Y: at(80, 40).Y + 30})
	if after := at(0, 0); math.Abs(float64(after.X-before.X-50)) > 1 || math.Abs(float64(after.Y-before.Y-30)) > 1 {
		t.Fatalf("panned %v → %v", before, after)
	}
	picked("a", "b")
	tt.ClickAt(at(200, 200))
	picked()
}

func TestZoomKeepsThePointUnderThePointer(t *testing.T) {
	st, _, _, tt, _ := showBoard(t, twoBoxes)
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
	board, err := boarddraw.Open(boarddraw.Source{Elements: json.RawMessage(manyElements(800))}, fonts())
	if err != nil {
		b.Fatal(err)
	}
	for name, zoom := range map[string]float64{"all": 0.18, "close": 1} {
		b.Run(name, func(b *testing.B) {
			st := NewState()
			st.Session.Set("s1")
			st.Phase.Set(Ready)
			st.Drawing.Set(board)
			tt := ui.NewTester(func() { View(st) }, 1200, 900)
			defer tt.Close()
			n := 0.0
			for b.Loop() {
				n = math.Mod(n+3, 300)
				st.camera.Set(camera{zoom, -n, -n})
				tt.Frame()
			}
		})
	}
}
