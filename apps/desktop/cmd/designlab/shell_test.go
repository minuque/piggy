package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func openLab(t *testing.T, start string) (*labShell, *ui.Tester) {
	t.Helper()
	sh := newLabShell(start)
	tt := ui.NewTester(sh.view, 1160, 780)
	t.Cleanup(tt.Close)
	return sh, tt
}

func TestEveryPageShowsItsSections(t *testing.T) {
	sh, tt := openLab(t, "scene-workbench")
	keys := map[string]bool{}
	for _, p := range sh.pages {
		if keys[p.key] {
			t.Errorf("页面 key 重复：%s", p.key)
		}
		keys[p.key] = true
		sh.open(p.key, "")
		tt.Frame()
		seen := map[string]bool{}
		for _, name := range p.sectionTitles() {
			if seen[name] {
				t.Errorf("%s 小节重名 %q，搜索会跳错", p.key, name)
			}
			seen[name] = true
			if _, ok := sh.anchors[name]; !ok {
				t.Errorf("%s 缺少小节 %q", p.key, name)
			}
		}
	}
	for _, sc := range scenarios {
		if sc.page != "" && !keys[sc.page] {
			t.Errorf("场景 %s 指向不存在的页面 %s", sc.key, sc.page)
		}
	}
}

func TestSearchFlow(t *testing.T) {
	sh, tt := openLab(t, "scene-workbench")
	if err := tt.Focus("搜索"); err != nil {
		t.Fatal(err)
	}
	tt.Type("图标")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if sh.page.Peek() == "scene-workbench" || sh.query.Peek() != "" {
		t.Fatalf("回车没有跳转：page=%s query=%q", sh.page.Peek(), sh.query.Peek())
	}
	page := sh.page.Peek()
	if err := tt.Focus("搜索"); err != nil {
		t.Fatal(err)
	}
	tt.Type("zzzz")
	tt.Frame()
	title := ""
	for _, p := range sh.pages {
		if p.key == page {
			title = p.title
		}
	}
	if err := tt.Click(title); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if sh.query.Peek() != "" || sh.page.Peek() != page {
		t.Fatalf("搜索时点当前页没有回去：query=%q page=%s", sh.query.Peek(), sh.page.Peek())
	}
}

func TestScrollIsKept(t *testing.T) {
	sh, tt := openLab(t, "token-color")
	tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 400)
	tt.Advance(time.Second)
	y := sh.scrolls["token-color"].Y()
	sh.open("buttons", "")
	tt.Advance(time.Second)
	sh.open("token-color", "")
	tt.Advance(time.Second)
	if got := sh.scrolls["token-color"].Y(); y == 0 || got != y {
		t.Fatalf("滚动位置 %v -> %v", y, got)
	}
}

func TestOverlaysOpen(t *testing.T) {
	sh, tt := openLab(t, "buttons")
	for _, it := range []struct{ page, click, want string }{
		{"dialogs", "普通确认", "切换到新分支？"},
		{"dialogs", "危险确认", "删除这个会话？"},
		{"dialogs", "多个选择", "中断并退出"},
		{"dialogs", "带输入内容", "重命名会话"},
		{"dialogs", "超长说明", "确认并继续执行后面的全部步骤"},
		{"palette", "打开命令面板", "偏好设置"},
		{"toasts", "超长内容", "安装失败"},
		{"notes", "添加备注", ""},
	} {
		sh.open(it.page, "")
		tt.Advance(time.Second)
		if err := tt.Click(it.click); err != nil {
			t.Fatal(err)
		}
		tt.Advance(400 * time.Millisecond)
		if it.want != "" && !tt.HasText(it.want) {
			t.Errorf("%s：没有出现 %q", it.click, it.want)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
	}
	sh.open("menus", "")
	tt.Advance(time.Second)
	if err := tt.Click("打开菜单"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("重命名"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("选了：重命名") {
		t.Error("菜单选择没有生效")
	}
}

func TestSidebarOpensOneGroup(t *testing.T) {
	sh, tt := openLab(t, "buttons")
	if err := tt.Click("图标"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for name, open := range sh.groups {
		if open.Peek() != (name == "图标") {
			t.Errorf("分组 %s 展开=%v", name, open.Peek())
		}
	}
}

func TestFilterPageAndPartMatching(t *testing.T) {
	sh := newLabShell("tags")
	p, ok := sh.findPage("tags")
	if !ok {
		t.Fatal("missing tags page")
	}
	all, count := filterPage(p, "")
	if count != len(p.parts) || len(all.parts) != len(p.parts) {
		t.Fatalf("empty filter count=%d want=%d", count, len(p.parts))
	}
	hit, count := filterPage(p, "diff")
	if count != 1 || hit.parts[0].title != p.parts[1].title {
		t.Fatalf("diff filter got count=%d parts=%v", count, hit.parts)
	}
	_, count = filterPage(p, "nonexistent-part")
	if count != 0 {
		t.Fatalf("unmatched filter got count=%d", count)
	}
	emptyPage, ok := sh.findPage("empty-first")
	if !ok {
		t.Fatal("missing empty-first page")
	}
	framesHit, frameCount := filterPage(emptyPage, "card & row")
	if frameCount != 1 || len(framesHit.frames) != 1 {
		t.Fatalf("frame filter got count=%d", frameCount)
	}
}

func TestBareModeAndSizing(t *testing.T) {
	prevBare, prevPart, prevTheme := labBare, labPartFilter, labTheme
	t.Cleanup(func() {
		labBare, labPartFilter, labTheme = prevBare, prevPart, prevTheme
	})
	labBare, labPartFilter, labTheme = true, "diff", "light"
	sh := newLabShell("tags")
	p, _ := sh.findPage("tags")
	w, h, _, _ := shellWindowSize(p, false, "")
	if w != 1160 || h != 780 {
		t.Fatalf("non-bare size=%dx%d", w, h)
	}
	w, h, _, _ = shellWindowSize(p, true, "")
	if w != labContentWidth || h != estimateBareHeight(p) {
		t.Fatalf("bare size=%dx%d want=%dx%d", w, h, labContentWidth, estimateBareHeight(p))
	}
	singlePart, _ := filterPage(p, "diff")
	w, h, _, _ = shellWindowSize(p, true, "diff")
	if w != labContentWidth || h != estimateBareHeight(singlePart) {
		t.Fatalf("bare single-part size=%dx%d want=%dx%d", w, h, labContentWidth, estimateBareHeight(singlePart))
	}
	btnPage, _ := sh.findPage("buttons")
	_, btnH, _, _ := shellWindowSize(btnPage, true, "")
	if btnH <= h || btnH < 720 {
		t.Fatalf("4-part buttons bare height=%d should grow above single-part %d", btnH, h)
	}

	tt := ui.NewTester(sh.view, float32(w), float32(h))
	t.Cleanup(tt.Close)
	tt.Frame()
	if tt.HasText("Design Lab") || tt.HasText("搜索组件或 Token") {
		t.Fatal("bare mode should hide top bar")
	}
	if len(sh.anchors) != 1 {
		t.Fatalf("bare part anchors=%d want=1", len(sh.anchors))
	}

	bare := true
	resp, err := sh.applyControl("buttons", "dark", "", &bare, 0, 0)
	if err != nil {
		t.Fatalf("applyControl failed: %v", err)
	}
	if !resp.OK || resp.Width != labContentWidth || resp.Height != btnH {
		t.Fatalf("unexpected control response: %+v", resp)
	}
	tt.Frame()
	if sh.page.Peek() != "buttons" || sh.mode.Peek() != 2 || labTheme != "dark" {
		t.Fatalf("control did not update state: page=%s mode=%d theme=%s", sh.page.Peek(), sh.mode.Peek(), labTheme)
	}
	if _, err := sh.applyControl("tags", "light", "missing-part", &bare, 0, 0); err == nil {
		t.Fatal("expected error for unmatched part")
	}
	if resp, err := sh.applyControl("tokens", "light", "", &bare, 0, 0); err != nil || !resp.OK || sh.page.Peek() != "token-color" {
		t.Fatalf("expected alias tokens -> token-color, got resp=%+v err=%v page=%s", resp, err, sh.page.Peek())
	}
}
