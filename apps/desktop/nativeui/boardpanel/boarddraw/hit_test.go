package boarddraw

import (
	"bytes"
	"image"
	"image/draw"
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
