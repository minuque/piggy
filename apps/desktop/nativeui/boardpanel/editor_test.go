package boardpanel

import (
	"bytes"
	"image"
	"image/png"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boardedit"
)

const linkedBoxes = `[
{"id":"a","type":"rectangle","x":0,"y":0,"width":160,"height":80,"version":1,"versionNonce":1,"strokeColor":"#1e1e1e","boundElements":[{"type":"arrow","id":"go"}]},
{"id":"b","type":"rectangle","x":320,"y":0,"width":160,"height":80,"version":1,"versionNonce":2,"strokeColor":"#1e1e1e","boundElements":[{"type":"arrow","id":"go"}],"link":"https://example.com"},
{"id":"go","type":"arrow","x":164,"y":40,"width":152,"height":0,"points":[[0,0],[152,0]],"version":1,"versionNonce":3,"startBinding":{"elementId":"a","focus":0,"gap":4},"endBinding":{"elementId":"b","focus":0,"gap":4}}]`

type desk struct {
	*testing.T
	st *State
	tt *ui.Tester
}

func edit(t *testing.T, elements string) *desk {
	t.Helper()
	st, _, tt := showBoard(t, elements)
	st.Edit()
	tt.Frame()
	tt.Frame()
	return &desk{t, st, tt}
}

func (d *desk) at(x, y float64) ui.Point { return spotOf(d.st, x, y) }

func (d *desk) drag(x, y, toX, toY float64) {
	from, to := d.at(x, y), d.at(toX, toY)
	d.tt.Drag(from, to)
	d.tt.Frame()
}

func (d *desk) get(id string) *boardedit.Element { return d.st.current().doc().Get(id) }

func (d *desk) kinds(kind string) (out []*boardedit.Element) {
	for _, el := range d.st.current().doc().Elements() {
		if el.Kind == kind {
			out = append(out, el)
		}
	}
	return out
}

func (d *desk) near(what string, got, want float64) {
	d.Helper()
	if math.Abs(got-want) > 1 {
		d.Fatalf("%s = %v, want %v", what, got, want)
	}
}

func TestDraggingMovesShapesAndTheirArrows(t *testing.T) {
	d := edit(t, linkedBoxes)
	d.drag(80, 40, 80, 200)
	wantPicked(t, d.st, "a")
	d.near("a.y", d.get("a").Box().Y, 160)
	if path := d.get("go").Path(); path[0][1] < 100 || path[1][1] > 90 {
		t.Fatalf("箭头没有跟着框走：%v", path)
	}
	d.tt.Key(ui.Cmd, ui.KeyZ)
	d.near("undone", d.get("a").Box().Y, 0)
	d.tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	d.near("redone", d.get("a").Box().Y, 160)
	d.tt.Key(0, ui.KeyRight)
	d.near("nudged", d.get("a").Box().X, 1)
}

func TestMarqueeAndCornersWorkOnSeveral(t *testing.T) {
	d := edit(t, linkedBoxes)
	d.drag(-30, -30, 520, 120)
	wantPicked(t, d.st, "a", "b", "go")
	d.tt.ClickAt(d.at(80, 40))
	wantPicked(t, d.st, "a")
	gap := gripGap / d.st.camera.Peek().zoom
	d.drag(160+gap, 80+gap, 240+gap, 120+gap)
	d.near("width", d.get("a").Box().Width, 240)
	d.near("height", d.get("a").Box().Height, 120)
	d.tt.Key(0, ui.KeyDelete)
	if d.get("a") != nil || d.get("b") == nil {
		t.Fatal("删除只该去掉选中的")
	}
	wantPicked(t, d.st)
}

func TestToolsDrawEveryShape(t *testing.T) {
	d := edit(t, linkedBoxes)
	for i, label := range []string{locales.BoardToolRectangle(), locales.BoardToolDiamond(), locales.BoardToolEllipse(), locales.BoardToolLine(), locales.BoardToolFrame()} {
		if err := d.tt.Click(label); err != nil {
			t.Fatal(err)
		}
		d.drag(float64(i)*90, 120, float64(i)*90+60, 160)
		if d.st.tool.Peek() != toolSelect || d.st.Selected.Peek() != 1 {
			t.Fatalf("%s: 画完要回到选择并选中它", label)
		}
	}
	for kind, want := range map[string]int{boardedit.Rectangle: 3, boardedit.Diamond: 1, boardedit.Ellipse: 1, boardedit.Line: 1, boardedit.Frame: 1} {
		if got := len(d.kinds(kind)); got != want {
			t.Fatalf("%s = %d, want %d", kind, got, want)
		}
	}
	d.st.pickTool(boardedit.Freedraw)
	d.drag(0, 180, 60, 200)
	d.drag(80, 180, 120, 200)
	if len(d.kinds(boardedit.Freedraw)) != 2 || d.st.tool.Peek() != boardedit.Freedraw {
		t.Fatal("画笔要能连续画")
	}
}

func TestNewArrowSticksToTheShapesItTouches(t *testing.T) {
	d := edit(t, twoBoxes)
	d.st.pickTool(boardedit.Arrow)
	d.drag(80, 40, 320, 40)
	arrows := d.kinds(boardedit.Arrow)
	if len(arrows) != 1 {
		t.Fatalf("arrows = %d", len(arrows))
	}
	before := arrows[0].Path()
	if before[0][0] < 159 || before[1][0] > 241 {
		t.Fatalf("箭头应停在边框外：%v", before)
	}
	d.drag(300, 70, 300, 170)
	if after := d.get(arrows[0].ID).Path(); after[1][1] < before[1][1]+30 {
		t.Fatalf("箭头没有跟着走：%v → %v", before, after)
	}
}

func (d *desk) twice(x, y float64) {
	d.tt.PressButton(d.at(x, y), 0, 2)
	d.tt.ReleaseButton(d.at(x, y), 0)
	d.tt.Frame()
	d.tt.Frame()
}

func TestTypingLabelsAndFreeText(t *testing.T) {
	d := edit(t, twoBoxes)
	d.twice(80, 40)
	d.tt.Type("客户端")
	d.tt.Key(0, ui.KeyEscape)
	texts := d.kinds(boardedit.Text)
	if len(texts) != 1 || texts[0].Source() != "客户端" || texts[0].Str("containerId") != "a" {
		t.Fatalf("texts = %v", texts)
	}
	d.twice(80, 40)
	d.tt.Type("服务端")
	d.tt.ClickAt(d.at(200, 150))
	if got := d.kinds(boardedit.Text)[0].Source(); got != "服务端" {
		t.Fatalf("点到别处要提交文字，实际 %q", got)
	}
	d.st.pickTool(boardedit.Text)
	d.tt.ClickAt(d.at(100, 140))
	d.tt.Frame()
	d.tt.Type("r 键不切工具")
	d.st.ToggleEditing()
	if got := d.kinds(boardedit.Text); len(got) != 2 || got[1].Source() != "r 键不切工具" {
		t.Fatalf("退出编辑丢了正在输入的文字：%d", len(got))
	}
	d.st.Edit()
	d.st.pickTool(boardedit.Text)
	d.tt.ClickAt(d.at(20, 160))
	d.tt.Frame()
	d.tt.Key(0, ui.KeyEscape)
	if len(d.kinds(boardedit.Text)) != 2 {
		t.Fatal("空文字不该留下")
	}
}

func TestCopiesPasteAsNewElements(t *testing.T) {
	d := edit(t, linkedBoxes)
	clip := ""
	d.st.Actions.WriteText = func(text string) { clip = text }
	d.st.Actions.ReadText = func() string { return clip }
	d.tt.ClickAt(d.at(80, 40))
	d.tt.Key(ui.Cmd, ui.KeyA)
	d.tt.Key(ui.Cmd, ui.KeyC)
	if !strings.Contains(clip, `"type":"excalidraw/clipboard"`) {
		t.Fatalf("clip = %.80s", clip)
	}
	d.tt.Key(ui.Cmd, ui.KeyV)
	if d.st.Count.Peek() != 6 || d.st.Selected.Peek() != 3 {
		t.Fatalf("count = %d, selected = %d", d.st.Count.Peek(), d.st.Selected.Peek())
	}
	d.tt.Key(ui.Cmd, ui.KeyX)
	d.tt.Key(ui.Cmd, ui.KeyA)
	d.tt.Key(ui.Cmd, ui.KeyD)
	if d.st.Count.Peek() != 6 {
		t.Fatalf("count = %d", d.st.Count.Peek())
	}
	clip = "一段普通文字"
	d.tt.Key(ui.Cmd, ui.KeyV)
	if texts := d.kinds(boardedit.Text); len(texts) != 1 || texts[0].Source() != clip {
		t.Fatal("普通文字应贴成文字元素")
	}
}

func TestPastedPictureTravelsWithTheBoard(t *testing.T) {
	st, client, tt := showBoard(t, twoBoxes)
	st.Edit()
	tt.Frame()
	var data bytes.Buffer
	_ = png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 3000, 1500)))
	st.Actions.ReadImage = data.Bytes
	tt.ClickAt(spotOf(st, 80, 40))
	tt.Key(ui.Cmd, ui.KeyV)
	eventually(t, st, "picture", func() bool { return client.saved().Len() == 3 })
	doc := client.saved()
	el := doc.Elements()[2]
	if box := el.Box(); el.Kind != boardedit.Image || math.Abs(box.Width-2*box.Height) > 1 {
		t.Fatalf("picture = %s %v", el.Kind, el.Box())
	}
	client.mu.Lock()
	defer client.mu.Unlock()
	if !strings.Contains(client.files, el.Str("fileId")) || strings.Count(client.files, "data:image/png") != 1 {
		t.Fatal("图片内容没有随画板保存")
	}
}

func TestStylesFollowTheSelection(t *testing.T) {
	d := edit(t, linkedBoxes)
	if _, ok := d.tt.Find(locales.BoardStroke()); ok {
		t.Fatal("没选中东西时不显示样式条")
	}
	d.tt.ClickAt(d.at(400, 40))
	d.tt.Frame()
	for _, label := range []string{locales.BoardStroke(), locales.BoardFill(), locales.BoardLine(), locales.BoardOpenLink()} {
		if _, ok := d.tt.Find(label); !ok {
			t.Fatalf("missing %s", label)
		}
	}
	if err := d.tt.Click(locales.BoardFill()); err != nil {
		t.Fatal(err)
	}
	d.tt.Frame()
	if err := d.tt.Click(fills[2]); err != nil {
		t.Fatal(err)
	}
	if got := d.get("b").Str("backgroundColor"); got != fills[2] || d.get("a").Str("backgroundColor") == fills[2] {
		t.Fatalf("fill = %q", got)
	}
	opened := []string{}
	d.st.Actions.OpenExternal = func(url string) { opened = append(opened, url) }
	if err := d.tt.Click(locales.BoardOpenLink()); err != nil || !slices.Equal(opened, []string{"https://example.com"}) {
		t.Fatalf("opened = %v %v", opened, err)
	}
	if webLink("javascript:alert(1)") || webLink("file:///c:/") {
		t.Fatal("只能打开网页链接")
	}
}

func TestEscapeCancelsAGesture(t *testing.T) {
	d := edit(t, linkedBoxes)
	d.tt.Press(d.at(80, 40), 0)
	d.tt.MoveTo(d.at(80, 140))
	d.tt.Key(0, ui.KeyEscape)
	d.tt.Release(d.at(80, 140))
	d.near("a.y", d.get("a").Box().Y, 0)
}

func TestARejectedPasteChangesNothing(t *testing.T) {
	d := edit(t, twoBoxes)
	told := 0
	d.st.Actions.Notify = func(string, string) { told++ }
	d.st.Actions.ReadText = func() string {
		return `{"type":"excalidraw/clipboard","elements":[` + strings.Repeat(`{"id":"x","type":"rectangle","width":10,"height":10},`, 1) + `{"id":"y","type":"rectangle","width":1e300,"height":1e300}]}`
	}
	before := d.st.current().doc()
	d.tt.ClickAt(d.at(80, 40))
	d.tt.Key(ui.Cmd, ui.KeyV)
	eventually(t, d.st, "told", func() bool { return told == 1 || d.st.current().doc() != before })
	if d.st.Phase.Peek() != Ready || d.get("a") == nil {
		t.Fatal("坏内容不能弄坏画板")
	}
}
