package boardpanel

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boarddraw"
)

func TestTilesCoverTheViewAndFollowTheZoom(t *testing.T) {
	board, err := boarddraw.Open(boarddraw.Source{Elements: []byte(manyElements(400))}, fonts())
	if err != nil {
		t.Fatal(err)
	}
	cam := camera{zoom: 1}
	var cache *tileCache
	var stage ui.Element
	tt := ui.NewTester(func() {
		cache = newTileCache(ui.Current(), func() { stage.Repaint() })
		stage = ui.Box().Draw(func(p *ui.Painter, r ui.Rect) { cache.paint(p, r, board, cam, false) })
		stage.Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 900, 700)
	defer tt.Close()
	covered := func() bool {
		tt.Frame()
		from, to := cache.now.span(boarddraw.Box{X: -cam.x / cam.zoom, Y: -cam.y / cam.zoom, Width: 900 / cam.zoom, Height: 700 / cam.zoom}, 0)
		for row := max(from.row, 0); row <= to.row; row++ {
			for col := max(from.col, 0); col <= to.col; col++ {
				if cache.now.tiles[tileAt{col, row}] == nil {
					return false
				}
			}
		}
		return cache.old == nil
	}
	wait(t, "tiles", covered)
	sharp := cache.now
	cam = camera{zoom: 1.2}
	stage.Repaint()
	tt.Frame()
	if cache.now != sharp {
		t.Fatal("缩放过程中应拉伸现有图块，不能每一步都重画")
	}
	tt.Advance(sharpenDelay + 20*time.Millisecond)
	if cache.now.scale != 1.2 {
		t.Fatalf("scale = %v, want the settled zoom", cache.now.scale)
	}
	wait(t, "sharp tiles", covered)
	cam = camera{zoom: 1.2, x: -40, y: -30}
	stage.Repaint()
	before := cache.now
	wait(t, "panned", covered)
	if cache.now != before {
		t.Fatal("平移不该让图块作废")
	}
	kept := cache.now.tiles[tileAt{0, 0}]
	part := board.Part(func(id string) bool { return id != "r27" }, false)
	board = part
	stage.Repaint()
	tt.Frame()
	if cache.now.board != part || cache.now.tiles[tileAt{0, 0}] != kept {
		t.Fatal("改一个图形只该重画它碰到的图块")
	}
	wait(t, "changed", covered)
}
