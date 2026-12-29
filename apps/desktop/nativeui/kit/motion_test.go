package kit

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestLightboxOriginPointClampsAndFallsBack(t *testing.T) {
	if ox, oy, ok := lightboxOriginPoint(ui.Rect{}, ui.Size{Width: 1200, Height: 800}); ok || ox != 0.5 || oy != 0.5 {
		t.Fatalf("empty origin = (%v,%v,%v), want (0.5,0.5,false)", ox, oy, ok)
	}
	ox, oy, ok := lightboxOriginPoint(ui.Rect{X: 300, Y: 200, W: 120, H: 90}, ui.Size{Width: 1200, Height: 800})
	if !ok || ox < 0.29 || ox > 0.31 || oy < 0.30 || oy > 0.32 {
		t.Fatalf("mid origin = (%v,%v,%v), want ~(0.30,0.306,true)", ox, oy, ok)
	}
	cx, cy, ok := lightboxOriginPoint(ui.Rect{X: 0, Y: 790, W: 10, H: 10}, ui.Size{Width: 1200, Height: 800})
	if !ok || cx != 0.08 || cy != 0.92 {
		t.Fatalf("clamped origin = (%v,%v,%v), want (0.08,0.92,true)", cx, cy, ok)
	}
}
