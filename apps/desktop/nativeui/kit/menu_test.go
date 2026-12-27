package kit

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMenuWidthFollowsItsLongestItem(t *testing.T) {
	width := func(label string) float32 {
		tt := ui.NewTester(func() {
			ui.Current().SetMenuPresentation(ui.PopoverMenus)
			ui.Text("target").ContextMenu(func(m *ui.Menu) {
				StyleMenu(m)
				MenuItem(m, label, "pin", func() {})
			})
		}, 400, 220)
		defer tt.Close()
		tt.Frame()
		if err := tt.RightClick("target"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		item, ok := tt.Find(label)
		if !ok {
			t.Fatalf("menu lacks %q", label)
		}
		return item.W
	}
	short, long := width("置顶"), width("取消置顶项目")
	if short >= long {
		t.Fatalf("菜单宽度应由最长一项决定，不设固定下限：short = %v, long = %v", short, long)
	}
}
