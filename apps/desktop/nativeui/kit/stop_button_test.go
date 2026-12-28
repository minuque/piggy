package kit

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestStopButtonTurnsRedOnHover(t *testing.T) {
	tt := ui.NewTester(func() { StopButton("Stop") }, 200, 80)
	defer tt.Close()
	tt.Frame()
	red := func() int {
		img, n := tt.Image(), 0
		for i := 0; i < len(img.Pix); i += 4 {
			if int(img.Pix[i])-int(img.Pix[i+1]) > 80 {
				n++
			}
		}
		return n
	}
	rest := red()
	if err := tt.Hover("Stop"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if hovered := red(); hovered < 10*(rest+1) {
		t.Fatalf("hovered stop button must show its label in Danger, red pixels %d -> %d", rest, hovered)
	}
}
