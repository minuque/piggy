package boarddraw

import (
	"bytes"
	"image"
	"image/draw"
	"sync"
	"testing"
)

const hitScene = `[
{"id":"frame","type":"frame","x":-50,"y":-50,"width":600,"height":300},
{"id":"box","type":"rectangle","x":0,"y":0,"width":200,"height":100,"boundElements":[{"type":"text","id":"label"}]},
{"id":"label","type":"text","x":50,"y":38,"width":100,"height":25,"text":"内容","fontSize":20,"containerId":"box"},
{"id":"dot","type":"ellipse","x":140,"y":10,"width":40,"height":40},
{"id":"line","type":"arrow","x":220,"y":50,"width":100,"height":100,"points":[[0,0],[100,100]]},
{"id":"bar","type":"rectangle","x":350,"y":0,"width":200,"height":20,"angle":1.5707963}]`

func TestAtFindsTheMostSpecificElement(t *testing.T) {
	b := open(t, hitScene)
	for _, tc := range []struct {
		x, y float64
		want string
	}{
		{20, 80, "box"}, {100, 50, "box"}, {160, 30, "dot"}, {143, 13, "box"},
		{270, 100, "line"}, {300, 60, "frame"}, {450, 90, "bar"}, {370, 10, "frame"}, {-200, 0, ""},
	} {
		if got := b.At(tc.x, tc.y, 2); got != tc.want {
			t.Errorf("At(%v, %v) = %q, want %q", tc.x, tc.y, got, tc.want)
		}
	}
}

func TestDrawingAPartSkipsNothingThatShows(t *testing.T) {
	b := open(t, hitScene)
	whole := b.render(Box{-60, -60, 640, 320}, 1, false, nil)
	part := b.render(Box{100, 0, 200, 120}, 1, false, nil)
	want := image.NewRGBA(part.Rect)
	draw.Draw(want, want.Rect, whole, image.Pt(160, 60), draw.Src)
	if !bytes.Equal(want.Pix, part.Pix) {
		t.Fatal("视口裁剪漏画了看得见的元素")
	}
}

func TestTilesJoinIntoTheWholePicture(t *testing.T) {
	b := open(t, hitScene)
	const side, cols, rows = 100, 6, 3
	joined := image.NewRGBA(image.Rect(0, 0, side*cols, side*rows))
	var wg sync.WaitGroup
	for row := range rows {
		for col := range cols {
			wg.Go(func() {
				at := image.Rect(col*side, row*side, (col+1)*side, (row+1)*side)
				draw.Draw(joined, at, b.Tile(col, row, side, 1, false), image.Point{}, draw.Src)
			})
		}
	}
	wg.Wait()
	whole := b.render(Box{0, 0, side * cols, side * rows}, 1, false, nil)
	for i := range whole.Pix {
		if d := int(whole.Pix[i]) - int(joined.Pix[i]); d > 2 || d < -2 {
			t.Fatalf("图块接缝处和整张图不一致：(%d, %d)", i/4%(side*cols), i/4/(side*cols))
		}
	}
}
