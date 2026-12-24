package kit

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestNumberRollsOnlyWhenDirectionIsTrue(t *testing.T) {
	cases := []struct {
		prev, next string
		rolls      bool
	}{
		{"3", "4", true},
		{"99", "100", true},
		{"-12", "-15", true},
		{"$0.42", "$1.10", true},
		{"10s", "9s", true},
		{"运行 3 条命令", "运行 4 条命令", true},
		{"42.1k / 200k", "43.2k / 200k", true},
		{"42k / 200k", "42.1k / 200k", false},
		{"999", "1k", false},
		{"59s", "1m 00s", false},
		{"正在工作 11s", "正在工作 12s", true},
		{"正在工作 9s", "正在工作 10s", false},
		{"3 轮 9 步", "4 轮 13 步", false},
		{"1m 59s", "2m 00s", true},
		{"读取 a.go", "运行 3 条命令", false},
	}
	for _, c := range cases {
		if got := numberRolls(c.prev, c.next); got != c.rolls {
			t.Errorf("numberRolls(%q, %q) = %v, want %v", c.prev, c.next, got, c.rolls)
		}
	}
}

func TestNumberWidthSlidesNeighbour(t *testing.T) {
	value := ui.NewSignal("+99")
	tt := ui.NewTester(func() {
		ui.Row().Style(style.Gap(4)).Children(func() {
			NumberText(NumberQuick, value.Get, NumberQuick.EaseWidth())
			ui.Text("旁边")
		})
	}, 300, 60)
	defer tt.Close()
	tt.Advance(time.Second)
	x := func() float32 {
		r, ok := tt.Find("旁边")
		if !ok {
			t.Fatalf("missing neighbour in %q", tt.Texts())
		}
		return r.X
	}
	start := x()
	value.Set("+100")
	tt.Advance(60 * time.Millisecond)
	mid := x()
	tt.Advance(time.Second)
	end := x()
	if !(start < mid && mid < end) {
		t.Fatalf("neighbour jumped: start=%v mid=%v end=%v", start, mid, end)
	}
}
