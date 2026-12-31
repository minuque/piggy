package boardedit

import (
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"
)

func fakeFit(text string, _ int, size, line, room float64) (string, float64, float64) {
	var out []string
	most := 0
	for _, paragraph := range strings.Split(text, "\n") {
		runes := []rune(paragraph)
		for room > 0 && float64(len(runes))*size > room {
			n := max(int(room/size), 1)
			out, runes, most = append(out, string(runes[:n])), runes[n:], max(most, n)
		}
		out, most = append(out, string(runes)), max(most, len(runes))
	}
	return strings.Join(out, "\n"), float64(most) * size, float64(len(out)) * size * line
}

func parse(t *testing.T, raw string) *Doc {
	t.Helper()
	d, err := Parse(json.RawMessage(raw), fakeFit)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func linked(t *testing.T) (d *Doc, a, b, arrow string) {
	t.Helper()
	d = parse(t, "[]").Edit(func(e *Edit) {
		a = e.AddShape(Rectangle, Box{0, 0, 100, 60}, nil)
		b = e.AddShape(Rectangle, Box{300, 0, 100, 60}, nil)
		arrow = e.AddLine(Arrow, Point{100, 30}, Point{300, 30}, a, b, nil)
		e.SetText(arrow, "请求")
		e.SetText(a, "左")
	})
	return d, a, b, arrow
}

func pathOf(d *Doc, id string) [2]Point {
	path := d.Get(id).Path()
	return [2]Point{path[0], path[len(path)-1]}
}

func TestArrowsAndLabelsFollowTheirShapes(t *testing.T) {
	d, a, b, arrow := linked(t)
	if got := pathOf(d, arrow); got != [2]Point{{104, 30}, {296, 30}} {
		t.Fatalf("path = %v", got)
	}
	moved := d.Edit(func(e *Edit) { e.Move([]string{b}, 0, 300) })
	path := pathOf(moved, arrow)
	if path[1][1] <= 200 || path[0] == (Point{104, 30}) {
		t.Fatalf("箭头没有跟着图形走：%v", path)
	}
	label := moved.Label(moved.Get(arrow)).Box().Center()
	if want := midpoint(moved.Get(arrow).Path()); math.Hypot(label[0]-want[0], label[1]-want[1]) > 0.1 {
		t.Fatalf("label at %v, want %v", label, want)
	}
	both := d.Edit(func(e *Edit) { e.Move([]string{a, b}, 10, 20) })
	if got := pathOf(both, arrow); got != [2]Point{{114, 50}, {306, 50}} {
		t.Fatalf("两头一起移动时箭头应整体平移：%v", got)
	}
	if got := both.Label(both.Get(a)).Box().Center(); got != (Point{60, 50}) {
		t.Fatalf("label at %v", got)
	}
	alone := d.Edit(func(e *Edit) { e.Move([]string{arrow}, 0, 40) })
	if alone.Get(arrow).binding("startBinding") != "" || len(alone.Get(b).bound()) != 0 {
		t.Fatal("单独拖走箭头应断开连接")
	}
	near, followers := d.Around(d.Carried([]string{b}))
	preview := near.Following(d.Carried([]string{b}), 0, 300)
	if len(followers) != 2 || pathOf(preview, arrow) != path {
		t.Fatalf("拖动预览和松手结果不一致：%v != %v", pathOf(preview, arrow), path)
	}
}

func TestElbowArrowsKeepTheirRightAngles(t *testing.T) {
	d := parse(t, `[{"id":"a","type":"rectangle","x":0,"y":0,"width":100,"height":60,"boundElements":[{"id":"e","type":"arrow"}]},
{"id":"b","type":"rectangle","x":300,"y":200,"width":100,"height":60,"boundElements":[{"id":"e","type":"arrow"}]},
{"id":"e","type":"arrow","x":104,"y":30,"width":192,"height":200,"elbowed":true,"points":[[0,0],[96,0],[96,200],[192,200]],"fixedSegments":[1],"startBinding":{"elementId":"a","focus":0,"gap":4},"endBinding":{"elementId":"b","focus":0,"gap":4}}]`)
	moved := d.Edit(func(e *Edit) { e.Move([]string{"b"}, 40, -90) })
	path := moved.Get("e").Path()
	for i := 1; i < len(path); i++ {
		if path[i][0] != path[i-1][0] && path[i][1] != path[i-1][1] {
			t.Fatalf("折线箭头被拉斜了：%v", path)
		}
	}
	if on, _ := moved.Get("e").fields["elbowed"].(bool); !on {
		t.Fatal("elbowed was lost")
	}
}

func TestResizeRewrapsLabelsAndGrows(t *testing.T) {
	d, a, _, _ := linked(t)
	d = d.Edit(func(e *Edit) { e.SetText(a, "这是一段很长的说明文字需要换行") })
	from := d.Get(a).Box()
	small := d.Edit(func(e *Edit) { e.Resize([]string{a}, from, Box{0, 0, 70, 20}, false) })
	box, label := small.Get(a).Box(), small.Label(small.Get(a))
	if !strings.Contains(label.Str("text"), "\n") || box.Height < label.Box().Height {
		t.Fatalf("box %v, label %q %v", box, label.Str("text"), label.Box())
	}
	if label.Source() != "这是一段很长的说明文字需要换行" {
		t.Fatalf("source = %q", label.Source())
	}
}

func TestUndoRestoresAndKeepsTheAgentsEdits(t *testing.T) {
	d, a, b, arrow := linked(t)
	s := NewSheet(d)
	s.Commit(s.Doc.Edit(func(e *Edit) { e.Move([]string{a}, 50, 0) }))
	s.Commit(s.Doc.Edit(func(e *Edit) { e.Remove([]string{b}) }))
	if s.Doc.Get(arrow).binding("endBinding") != "" {
		t.Fatal("a deleted shape must let go of its arrow")
	}
	remote := d.Edit(func(e *Edit) {
		e.AddShape(Ellipse, Box{0, 500, 80, 80}, nil)
	})
	s.Merge(remote)
	if s.Doc.Len() != d.Len() || s.Doc.Has(b) {
		t.Fatalf("合并后应有 AI 新画的，也保留本地删除：%d 个", s.Doc.Len())
	}
	if !s.Undo() || !s.Doc.Has(b) || s.Doc.Get(arrow).binding("endBinding") != b {
		t.Fatal("撤销删除应连同箭头连接一起恢复")
	}
	if !s.Undo() || s.Doc.Get(a).Box() != d.Get(a).Box() || s.Undo() {
		t.Fatal("undo must reach the start and stop")
	}
	if s.Doc.Len() != d.Len()+1 {
		t.Fatal("撤销不能带走 AI 画的内容")
	}
	if !s.Redo() || !s.Redo() || s.Redo() || s.Doc.Has(b) || s.Doc.Get(a).Box().X != 50 {
		t.Fatal("redo must replay both edits")
	}
}

func TestMergeFollowsVersions(t *testing.T) {
	d, a, b, _ := linked(t)
	s := NewSheet(d)
	s.Commit(s.Doc.Edit(func(e *Edit) { e.Style([]string{a}, Fields{"strokeColor": "#e03131"}) }))
	if !s.Dirty() {
		t.Fatal("an edit must be saved")
	}
	s.Merge(d.Edit(func(e *Edit) { e.Style([]string{b}, Fields{"strokeColor": "#1971c2"}) }))
	if s.Doc.Get(a).Str("strokeColor") != "#e03131" || s.Doc.Get(b).Str("strokeColor") != "#1971c2" || !s.Dirty() {
		t.Fatal("both sides' edits must survive")
	}
	s.Saved(Revisions(s.Doc))
	if s.Dirty() {
		t.Fatal("nothing is left to save")
	}
	s.Merge(s.Doc.Edit(func(e *Edit) { e.Remove([]string{b}) }))
	if s.Doc.Has(b) || s.Dirty() {
		t.Fatal("the agent's deletion must land")
	}
}

func TestPastedCopiesStandAlone(t *testing.T) {
	d, a, b, arrow := linked(t)
	raw, _ := json.Marshal(d.Copy([]string{a, b}, nil))
	clip, ok := ReadClip(string(raw))
	if !ok || len(clip.Elements) != 5 {
		t.Fatalf("clip = %d elements", len(clip.Elements))
	}
	var ids []string
	next := d.Edit(func(e *Edit) { ids = e.Paste(clip, func(Box) Point { return Point{1000, 1000} }) })
	if next.Len() != d.Len()*2 || len(ids) != 3 || slices.Contains(ids, a) {
		t.Fatalf("pasted %v into %d", ids, next.Len())
	}
	moved := next.Edit(func(e *Edit) { e.Move([]string{ids[1]}, 0, 200) })
	if pathOf(moved, arrow) != pathOf(d, arrow) || pathOf(moved, ids[2]) == pathOf(next, ids[2]) {
		t.Fatal("副本的连接应指向副本，不影响原件")
	}
	if _, ok := ReadClip("普通文字"); ok {
		t.Fatal("plain text is not a clip")
	}
}

func TestUnknownFieldsAndOrderSurvive(t *testing.T) {
	d := parse(t, `[{"id":"a","type":"rectangle","x":0,"y":0,"width":10,"height":10,"index":"a0","customData":{"k":[1,2]},"version":3},{"id":"b","type":"embeddable","x":0,"y":0,"width":10,"height":10,"index":"a1","link":"https://example.com"}]`)
	d = d.Edit(func(e *Edit) {
		e.Move([]string{"a"}, 5, 5)
		e.AddShape(Diamond, Box{0, 0, 10, 10}, nil)
	})
	raw, _ := json.Marshal(d)
	var list []Fields
	_ = json.Unmarshal(raw, &list)
	if len(list) != 3 || list[0]["customData"] == nil || list[0]["version"] != 4.0 || list[1]["link"] != "https://example.com" {
		t.Fatalf("saved %s", raw)
	}
	for i := 1; i < len(list); i++ {
		if list[i]["index"].(string) <= list[i-1]["index"].(string) {
			t.Fatalf("Excalidraw 要求 index 递增：%v, %v", list[i-1]["index"], list[i]["index"])
		}
	}
}

func TestFramesCarryAndCollect(t *testing.T) {
	var frame, box string
	d := parse(t, "[]").Edit(func(e *Edit) {
		box = e.AddShape(Rectangle, Box{20, 20, 50, 50}, nil)
		frame = e.AddShape(Frame, Box{0, 0, 200, 200}, nil)
	})
	d = d.Edit(func(e *Edit) { e.Move([]string{frame}, 100, 0) })
	if d.Get(box).frame() != frame || d.Get(box).Box().X != 120 {
		t.Fatalf("box = %v in %q", d.Get(box).Box(), d.Get(box).frame())
	}
	d = d.Edit(func(e *Edit) { e.Move([]string{box}, 500, 0); e.Settle([]string{box}) })
	if d.Get(box).frame() != "" {
		t.Fatal("拖出画框应脱离画框")
	}
}
