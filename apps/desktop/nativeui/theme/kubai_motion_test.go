package theme

import (
	"math"
	"testing"
)

func TestTurnPose(t *testing.T) {
	f := &fxSpec{T: "turn", Ms: 900, Step: 61.48, At: numList{-30.74, 30.74, -92.22}, Edge: numList{66, 90}}
	if !f.looping() {
		t.Fatal("turn must loop")
	}
	if got := f.length(3); got != 900 {
		t.Fatalf("length = %v, want 900", got)
	}
	for i := range 3 {
		p := f.pose(0, i, 3)
		wantA := 1.0
		if i == 2 {
			wantA = 0
		}
		if math.Abs(p.gx-1) > 1e-9 || math.Abs(p.a-wantA) > 1e-9 {
			t.Fatalf("group %d at e=0: gx=%v a=%v, want 1/%v", i, p.gx, p.a, wantA)
		}
	}
	p := f.pose(450, 0, 3)
	if math.Abs(p.gx) > 1e-9 {
		t.Fatalf("west at half loop: gx=%v, want 0", p.gx)
	}
	wrapped := f.pose(900, 1, 3)
	start := f.pose(0, 1, 3)
	if math.Abs(wrapped.gx-start.gx) > 1e-9 || math.Abs(wrapped.a-start.a) > 1e-9 {
		t.Fatalf("loop wrap mismatch: %v/%v vs %v/%v", wrapped.gx, wrapped.a, start.gx, start.a)
	}
	edge := f.pose(900*(90.0-30.74)/61.48, 1, 3)
	if math.Abs(edge.a) > 1e-9 {
		t.Fatalf("east at edge-on: a=%v, want 0", edge.a)
	}
}
