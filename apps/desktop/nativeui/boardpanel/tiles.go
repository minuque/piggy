package boardpanel

import (
	"math"
	"runtime"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boarddraw"
)

const (
	tileSide     = 512
	tileMargin   = 1
	tilesKept    = 160
	overviewSide = 1280
	sharpenDelay = 100 * time.Millisecond
	surveyDelay  = 400 * time.Millisecond
	stretchMax   = 4
	workersMax   = 2
	landingsMax  = 1
)

type tileAt struct{ col, row int }

type tileLayer struct {
	board *boarddraw.Board
	scale float64
	dark  bool
	tiles map[tileAt]*ui.Bitmap
}

type tileCache struct {
	c        *ui.Context
	repaint  func()
	workers  int
	busy     map[tileAt]bool
	landed   []func()
	now, old *tileLayer
	overview *ui.Bitmap
	whole    boarddraw.Box
	wanted   float64
	settle   func()
	gone     bool
	missing  bool
	bare     bool
	fresh    func()
}

func newTileCache(c *ui.Context, repaint func()) *tileCache {
	t := &tileCache{c: c, repaint: repaint, workers: min(max(runtime.NumCPU()/2, 1), workersMax), busy: map[tileAt]bool{}}
	ui.OnCleanup(func() {
		t.gone = true
		t.calm()
		if t.fresh != nil {
			t.fresh()
		}
	})
	return t
}

func (t *tileCache) calm() {
	if t.settle != nil {
		t.settle()
		t.settle = nil
	}
}

func (t *tileCache) paint(p *ui.Painter, r ui.Rect, board *boarddraw.Board, cam camera, dark bool) {
	pixel := float64(p.Scale())
	scale := cam.zoom * pixel
	landing := t.landed[:min(len(t.landed), landingsMax)]
	t.landed = t.landed[len(landing):]
	for _, land := range landing {
		land()
	}
	if len(t.landed) > 0 {
		p.RepaintAfter(time.Millisecond)
	}
	if t.now != nil && t.now.board != board && t.now.dark == dark && t.now.board.SamePaper(board) {
		t.swap(board)
		t.surveyLater()
	}
	switch {
	case t.now == nil || t.now.board != board || t.now.dark != dark:
		t.start(board, scale, dark)
		t.drawOverview()
	case t.now.scale == scale:
		t.calm()
	case scale > t.now.scale*stretchMax || scale < t.now.scale/stretchMax:
		t.start(board, scale, dark)
	case t.wanted != scale || t.settle == nil:
		t.calm()
		t.settle = t.c.After(sharpenDelay, func() {
			t.settle = nil
			t.start(t.now.board, scale, dark)
			t.repaint()
		})
	}
	t.wanted = scale
	view := boarddraw.Box{X: -cam.x / cam.zoom, Y: -cam.y / cam.zoom, Width: float64(r.W) / cam.zoom, Height: float64(r.H) / cam.zoom}
	t.missing = t.request(view)
	at := func(x, y float64) (float32, float32) {
		edge := func(origin float32, offset, v float64) float32 {
			return float32(math.Round((float64(origin)+offset+v*cam.zoom)*pixel) / pixel)
		}
		return edge(r.X, cam.x, x), edge(r.Y, cam.y, y)
	}
	if t.missing {
		if t.overview != nil {
			x0, y0 := at(t.whole.X, t.whole.Y)
			x1, y1 := at(t.whole.X+t.whole.Width, t.whole.Y+t.whole.Height)
			p.ImageRegion(t.overview, ui.Rect{}, ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0})
		}
		t.old.paint(p, at, view)
	} else {
		t.old = nil
	}
	t.now.paint(p, at, view)
}

func (t *tileCache) start(board *boarddraw.Board, scale float64, dark bool) {
	if t.now != nil && len(t.now.tiles) > 0 {
		t.old = t.now
	}
	t.now = &tileLayer{board: board, scale: scale, dark: dark, tiles: map[tileAt]*ui.Bitmap{}}
	t.busy, t.landed = map[tileAt]bool{}, nil
}

func (t *tileCache) swap(board *boarddraw.Board) {
	last := t.now
	dirty := board.Changes(last.board)
	unit := tileSide / last.scale
	next := map[tileAt]*ui.Bitmap{}
	for key, tile := range last.tiles {
		box := boarddraw.Box{X: float64(key.col) * unit, Y: float64(key.row) * unit, Width: unit, Height: unit}
		if !slices.ContainsFunc(dirty, box.Meets) {
			next[key] = tile
		}
	}
	if t.old != nil && t.old.scale == last.scale {
		for key, tile := range t.old.tiles {
			if last.tiles[key] == nil {
				last.tiles[key] = tile
			}
		}
	}
	t.start(board, last.scale, last.dark)
	t.now.tiles = next
}

func (t *tileCache) surveyLater() {
	if t.fresh != nil {
		t.fresh()
	}
	t.fresh = t.c.After(surveyDelay, func() {
		t.fresh = nil
		if t.now != nil {
			t.drawOverview()
		}
	})
}

func (t *tileCache) forget() { t.now, t.old, t.missing = nil, nil, false }

func (t *tileCache) drawOverview() {
	if t.bare {
		return
	}
	layer := t.now
	go func() {
		picture, whole := layer.board.Overview(layer.dark, overviewSide)
		bitmap := ui.NewBitmap(picture)
		t.c.Post(func() {
			if !t.gone && t.now != nil && t.now.board == layer.board && t.now.dark == layer.dark {
				t.overview, t.whole = bitmap, whole
				t.repaint()
			}
		})
	}()
}

func (l *tileLayer) span(view boarddraw.Box, margin int) (from, to tileAt) {
	unit := tileSide / l.scale
	index := func(v float64) int { return int(math.Floor(v / unit)) }
	return tileAt{index(view.X) - margin, index(view.Y) - margin}, tileAt{index(view.X+view.Width) + margin, index(view.Y+view.Height) + margin}
}

func (l *tileLayer) paint(p *ui.Painter, at func(x, y float64) (float32, float32), view boarddraw.Box) {
	if l == nil {
		return
	}
	unit := tileSide / l.scale
	from, to := l.span(view, 0)
	for key, tile := range l.tiles {
		if key.col < from.col || key.col > to.col || key.row < from.row || key.row > to.row {
			continue
		}
		x0, y0 := at(float64(key.col)*unit, float64(key.row)*unit)
		x1, y1 := at(float64(key.col+1)*unit, float64(key.row+1)*unit)
		p.ImageRegion(tile, ui.Rect{}, ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0})
	}
}

func (t *tileCache) request(view boarddraw.Box) (missing bool) {
	layer := t.now
	inFrom, inTo := layer.span(view, 0)
	from, to := layer.span(view, tileMargin)
	bounds := layer.board.Bounds()
	reach := 60.0
	first, last := layer.span(boarddraw.Box{X: bounds.X - reach, Y: bounds.Y - reach, Width: bounds.Width + reach*2, Height: bounds.Height + reach*2}, 0)
	for _, visible := range []bool{true, false} {
		for row := max(from.row, first.row); row <= min(to.row, last.row); row++ {
			for col := max(from.col, first.col); col <= min(to.col, last.col); col++ {
				key := tileAt{col, row}
				inside := col >= inFrom.col && col <= inTo.col && row >= inFrom.row && row <= inTo.row
				if inside != visible || layer.tiles[key] != nil {
					continue
				}
				missing = missing || inside
				if !t.busy[key] && len(t.busy) < t.workers {
					t.render(layer, key)
				}
			}
		}
	}
	if len(layer.tiles) > tilesKept {
		for key := range layer.tiles {
			if key.col < from.col || key.col > to.col || key.row < from.row || key.row > to.row {
				delete(layer.tiles, key)
			}
		}
	}
	return missing
}

func (t *tileCache) render(layer *tileLayer, key tileAt) {
	busy := t.busy
	busy[key] = true
	go func() {
		bitmap := ui.NewBitmap(layer.board.Tile(key.col, key.row, tileSide, layer.scale, layer.dark))
		t.c.Post(func() {
			delete(busy, key)
			if !t.gone && t.now == layer {
				t.landed = append(t.landed, func() { layer.tiles[key] = bitmap })
				t.repaint()
			}
		})
	}()
}
