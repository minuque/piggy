package boarddraw

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"
)

func pieces(elements ...string) []Piece {
	out := make([]Piece, len(elements))
	for i, data := range elements {
		sum := uint64(17)
		for _, c := range data {
			sum = sum*31 + uint64(c)
		}
		out[i] = Piece{Stamp: sum, JSON: json.RawMessage(data)}
	}
	return out
}

func compose2(t testing.TB, last *Board, elements ...string) *Board {
	t.Helper()
	b, err := Compose(Content{Pieces: pieces(elements...)}, testFonts, last)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

const (
	frameAt = `{"id":"f","type":"frame","x":-40,"y":-60,"width":420,"height":260,"name":"组"}`
	boxAt   = `{"id":"box","type":"rectangle","x":%d,"y":0,"width":%d,"height":90,"seed":7,"backgroundColor":"#a5d8ff","fillStyle":"hachure","frameId":"f","boundElements":[{"type":"text","id":"t"}]}`
	labelAt = `{"id":"t","type":"text","x":20,"y":30,"width":100,"height":25,"text":"一段会换行的比较长的说明","fontSize":20,"containerId":"box","textAlign":"center","verticalAlign":"middle","frameId":"f"}`
	arrowAt = `{"id":"e","type":"arrow","x":%d,"y":120,"width":100,"height":40,"seed":3,"points":[[0,0],[100,40]]}`
)

func TestRebuildingOnlyChangesMatchesAFreshDrawing(t *testing.T) {
	first := compose2(t, nil, frameAt, fmt.Sprintf(boxAt, 0, 160), labelAt, fmt.Sprintf(arrowAt, 10))
	for name, next := range map[string][]string{
		"move":    {frameAt, fmt.Sprintf(boxAt, 60, 160), labelAt, fmt.Sprintf(arrowAt, 90)},
		"resize":  {frameAt, fmt.Sprintf(boxAt, 0, 90), labelAt, fmt.Sprintf(arrowAt, 10)},
		"remove":  {fmt.Sprintf(boxAt, 0, 160), labelAt},
		"reorder": {fmt.Sprintf(arrowAt, 10), frameAt, fmt.Sprintf(boxAt, 0, 160), labelAt},
	} {
		region := Box{-60, -90, 480, 320}
		got := compose2(t, first, next...).render(region, 1, false, nil)
		want := compose2(t, nil, next...).render(region, 1, false, nil)
		if !bytes.Equal(got.Pix, want.Pix) {
			t.Errorf("%s: 增量重建和整张重画不一致", name)
		}
	}
}

func TestOnlyWhatChangedIsRepainted(t *testing.T) {
	first := compose2(t, nil, frameAt, fmt.Sprintf(boxAt, 0, 160), labelAt, fmt.Sprintf(arrowAt, 10))
	if same := compose2(t, first, frameAt, fmt.Sprintf(boxAt, 0, 160), labelAt, fmt.Sprintf(arrowAt, 10)); len(same.Changes(first)) != 0 {
		t.Fatal("没有改动时不该重画任何图块")
	}
	moved := compose2(t, first, frameAt, fmt.Sprintf(boxAt, 0, 160), labelAt, fmt.Sprintf(arrowAt, 90))
	if got := moved.Changes(first); len(got) != 2 {
		t.Fatalf("changes = %v, want the arrow before and after", got)
	}
}

func TestLiftedPartIsTransparent(t *testing.T) {
	b := compose2(t, nil, frameAt, fmt.Sprintf(boxAt, 0, 160), labelAt).Part(func(id string) bool { return id == "box" || id == "t" }, true)
	tile := b.Tile(0, 0, 200, 1, false)
	if _, _, _, a := tile.At(190, 190).RGBA(); a != 0 {
		t.Fatal("拖起来的一层不能带底色，否则会盖住下面的内容")
	}
	if _, _, _, a := tile.At(0, 45).RGBA(); a == 0 {
		t.Fatal("the lifted box is missing")
	}
}

func BenchmarkCompose(b *testing.B) {
	var list []string
	for i := range 400 {
		x, y := i%20*220, i/20*160
		list = append(list,
			fmt.Sprintf(`{"id":"r%d","type":"rectangle","x":%d,"y":%d,"width":160,"height":80,"seed":%d,"backgroundColor":"#a5d8ff","fillStyle":"hachure","boundElements":[{"type":"text","id":"t%d"}]}`, i, x, y, i+1, i),
			fmt.Sprintf(`{"id":"t%d","type":"text","x":%d,"y":%d,"width":100,"height":25,"text":"节点 %d","fontSize":20,"containerId":"r%d","textAlign":"center"}`, i, x+20, y+25, i, i))
	}
	all := pieces(list...)
	first, err := Compose(Content{Pieces: all}, testFonts, nil)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("one", func(b *testing.B) {
		n := 0
		for b.Loop() {
			n++
			all[0] = Piece{Stamp: uint64(1e9 + n), JSON: json.RawMessage(fmt.Sprintf(`{"id":"r0","type":"rectangle","x":%d,"y":0,"width":160,"height":80,"seed":1,"backgroundColor":"#a5d8ff","fillStyle":"hachure","boundElements":[{"type":"text","id":"t0"}]}`, n%50))}
			if _, err := Compose(Content{Pieces: all}, testFonts, first); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("fit", func(b *testing.B) {
		for b.Loop() {
			testFonts.Fit("一段文字 with words", 5, 20, 1.25, 100)
		}
	})
}
