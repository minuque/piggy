package boarddraw

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/tdewolff/font"
)

var (
	fontFiles = os.DirFS("../assets/fonts")
	testFonts = NewFonts(fontFiles)
)

func open(t *testing.T, elements string) *Board {
	t.Helper()
	b, err := Open(Source{Elements: json.RawMessage(elements)}, testFonts)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func pixel(img image.Image, x, y int) color.RGBA {
	return color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
}

func near(a, b color.RGBA) bool {
	apart := func(x, y uint8) bool { return max(x, y)-min(x, y) > 3 }
	return !apart(a.R, b.R) && !apart(a.G, b.G) && !apart(a.B, b.B)
}

func hasInk(img image.Image, area image.Rectangle, paper color.RGBA) bool {
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			if !near(pixel(img, x, y), paper) {
				return true
			}
		}
	}
	return false
}

var (
	paperLight = color.RGBA{255, 255, 255, 255}
	paperDark  = color.RGBA{18, 18, 18, 255}
)

func TestGridPictureMatchesTheCoordinatesTheAgentDrawsWith(t *testing.T) {
	b := open(t, `[{"id":"a","type":"rectangle","x":0,"y":0,"width":160,"height":80,"backgroundColor":"#a5d8ff"}]`)
	pic, err := b.GridPNG(false, 0)
	if err != nil {
		t.Fatal(err)
	}
	if pic.Step != 100 || pic.Region != (Box{-100, -100, 300, 300}) || pic.Width != 600 || pic.Height != 600 {
		t.Fatalf("picture = %+v", pic)
	}
	img, err := png.Decode(bytes.NewReader(pic.PNG))
	if err != nil {
		t.Fatal(err)
	}
	if got := pixel(img, 200+2*50, 200+2*30); !near(got, color.RGBA{0xa5, 0xd8, 0xff, 255}) {
		t.Fatalf("scene (50,30) drew %v: 网格坐标和图形位置对不上，AI 会照着错的坐标改图", got)
	}
	if line := pixel(img, 0, 500); near(line, paperLight) {
		t.Fatal("grid line is missing")
	}
}

func TestLargeBoardsKeepTheGridAndSizeBounded(t *testing.T) {
	b := open(t, `[{"id":"a","type":"rectangle","width":30000,"height":10}]`)
	pic, err := b.GridPNG(false, 20)
	if err != nil {
		t.Fatal(err)
	}
	if pic.Step != 1280 || max(pic.Width, pic.Height) > gridSideMax {
		t.Fatalf("step = %d, size = %dx%d", pic.Step, pic.Width, pic.Height)
	}
}

func TestDarkBoardsUseExcalidrawsFilterColors(t *testing.T) {
	b := open(t, `[{"id":"a","type":"rectangle","width":100,"height":100,"backgroundColor":"#a5d8ff","strokeColor":"transparent"}]`)
	img := b.Image(true, 4000)
	if got := pixel(img, 4, 4); !near(got, paperDark) {
		t.Fatalf("paper = %v", got)
	}
	if got := pixel(img, 140, 140); !near(got, color.RGBA{21, 65, 99, 255}) {
		t.Fatalf("fill = %v", got)
	}
}

func TestLabelsWrapInsideTheirShape(t *testing.T) {
	b := open(t, `[
		{"id":"a","type":"rectangle","width":160,"height":100,"boundElements":[{"type":"text","id":"t"}]},
		{"id":"t","type":"text","x":5,"y":10,"width":300,"height":25,"text":"一段比较长的文字会自动换行 wrap it","fontSize":20,"containerId":"a","textAlign":"center","verticalAlign":"middle"}]`)
	label := b.byID["t"]
	if label.text != "一段比较长的文\n字会自动换行\nwrap it" {
		t.Fatalf("label = %q", label.text)
	}
	if label.width > 150 || label.height != 75 {
		t.Fatalf("label size = %vx%v", label.width, label.height)
	}
}

func TestArrowLabelsCutTheLine(t *testing.T) {
	b := open(t, `[
		{"id":"a","type":"arrow","points":[[0,0],[300,0]],"roughness":0,"boundElements":[{"type":"text","id":"t"}]},
		{"id":"t","type":"text","width":40,"height":25,"text":"i","fontSize":20,"containerId":"a","textAlign":"center"}]`)
	img := b.Image(false, 4000)
	middle := img.Rect.Dy() / 2
	at := func(x int) image.Rectangle { return image.Rect(40+x*2-2, middle-30, 40+x*2+2, middle+30) }
	if !hasInk(img, at(60), paperLight) {
		t.Fatal("the line is missing")
	}
	if hasInk(img, at(144), paperLight) {
		t.Fatal("线要在标签处断开，否则文字和线叠在一起看不清")
	}
}

func TestFramesClipWhatTheyHold(t *testing.T) {
	b := open(t, `[
		{"id":"in","type":"rectangle","x":50,"y":20,"width":200,"height":40,"backgroundColor":"#ff0000","frameId":"f"},
		{"id":"f","type":"frame","width":100,"height":100,"name":"流程"},
		{"id":"out","type":"rectangle","x":290,"y":90,"width":10,"height":10}]`)
	img := b.Image(false, 4000)
	top := int(-b.bounds.Y+plainMargin) * 2
	if got := pixel(img, 40+2*80, top+2*40); !near(got, color.RGBA{255, 0, 0, 255}) {
		t.Fatalf("inside = %v", got)
	}
	if got := pixel(img, 40+2*150, top+2*40); !near(got, paperLight) {
		t.Fatalf("outside = %v", got)
	}
	if !hasInk(img, image.Rect(40, 20, 120, top-4), paperLight) {
		t.Fatal("the frame has no name")
	}
}

func TestImagesKeepTheirColorsInTheDark(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for i := range src.Pix {
		src.Pix[i] = []uint8{200, 30, 60, 255}[i%4]
	}
	var raw bytes.Buffer
	if err := png.Encode(&raw, src); err != nil {
		t.Fatal(err)
	}
	b, err := Open(Source{
		Elements: json.RawMessage(`[{"id":"a","type":"image","width":100,"height":100,"fileId":"p"},{"id":"b","type":"image","x":120,"width":100,"height":100,"fileId":"gone"}]`),
		Files:    json.RawMessage(`{"p":{"mimeType":"image/png","dataURL":"data:image/png;base64,` + base64.StdEncoding.EncodeToString(raw.Bytes()) + `"}}`),
	}, testFonts)
	if err != nil {
		t.Fatal(err)
	}
	img := b.Image(true, 4000)
	if got := pixel(img, 140, 140); !near(got, color.RGBA{200, 30, 60, 255}) {
		t.Fatalf("image = %v", got)
	}
	if got := pixel(img, 380, 140); near(got, paperDark) {
		t.Fatal("a lost image needs a placeholder")
	}
}

func TestOneBadElementDoesNotHideTheBoard(t *testing.T) {
	b := open(t, `[{"id":"a","type":"hologram","width":5,"height":5},{"id":"b","type":"line","points":"no"},{"id":"c","type":"ellipse","width":50,"height":50},{"id":"d","type":"rectangle","width":9,"height":9,"isDeleted":true}]`)
	if len(b.items) != 1 {
		t.Fatalf("items = %d", len(b.items))
	}
	for _, elements := range []string{`[]`, `[{"id":"d","type":"rectangle","width":9,"height":9,"isDeleted":true}]`} {
		if _, err := Open(Source{Elements: json.RawMessage(elements)}, testFonts); !errors.Is(err, ErrEmpty) {
			t.Fatalf("%s: %v", elements, err)
		}
	}
}

func TestHostileFillsStopEarly(t *testing.T) {
	points := make([]string, 4000)
	for i := range points {
		points[i] = `[` + map[bool]string{true: "0", false: "150000"}[i%2 == 0] + `,` + map[bool]string{true: "0", false: "150000"}[i%4 < 2] + `]`
	}
	points[len(points)-1] = "[0,0]"
	elements := `[{"id":"a","type":"line","strokeWidth":0.1,"backgroundColor":"#f00","fillStyle":"hachure","points":[` + strings.Join(points, ",") + `]}]`
	if _, err := Open(Source{Elements: json.RawMessage(elements)}, testFonts); !errors.Is(err, ErrTooComplex) {
		t.Fatalf("err = %v", err)
	}
}

func TestEveryBundledFontOpens(t *testing.T) {
	count := 0
	for name, faces := range testFonts.faces() {
		for _, it := range faces {
			count++
			packed, err := fs.ReadFile(fontFiles, it.file)
			if err != nil {
				t.Fatal(err)
			}
			if name == cjkFamily && count%20 != 0 {
				continue
			}
			if _, err := font.ParseWOFF2(packed); err != nil {
				t.Fatalf("%s: %v", it.file, err)
			}
		}
	}
	if count < 200 {
		t.Fatalf("fonts = %d: index.json 由 apps/board-ui/build.mjs 生成", count)
	}
	if stack := testFonts.stack(5, "a画"); strings.Count(stack, "board-") != 2 {
		t.Fatalf("stack = %q", stack)
	}
}

func BenchmarkBoard800(b *testing.B) {
	var elements []string
	for i := range 200 {
		x, y := i%20*220, i/20*160
		id := string(rune('a'+i%26)) + string(rune('0'+i/26))
		raw, _ := json.Marshal([]map[string]any{
			{"id": id, "type": "rectangle", "x": x, "y": y, "width": 160, "height": 80, "seed": i + 1, "backgroundColor": "#a5d8ff", "fillStyle": "hachure", "boundElements": []map[string]string{{"type": "text", "id": "t" + id}}},
			{"id": "t" + id, "type": "text", "x": x + 20, "y": y + 25, "width": 100, "height": 25, "text": "节点 node", "fontSize": 20, "containerId": id, "textAlign": "center"},
			{"id": "e" + id, "type": "ellipse", "x": x + 60, "y": y + 90, "width": 40, "height": 30, "seed": i + 1},
			{"id": "l" + id, "type": "arrow", "x": x + 165, "y": y + 40, "points": [][]int{{0, 0}, {50, 0}}, "seed": i + 1},
		})
		elements = append(elements, strings.Trim(string(raw), "[]"))
	}
	src := Source{Elements: json.RawMessage(`[` + strings.Join(elements, ",") + `]`)}
	for b.Loop() {
		board, err := Open(src, testFonts)
		if err != nil {
			b.Fatal(err)
		}
		if _, err := board.GridPNG(false, 0); err != nil {
			b.Fatal(err)
		}
	}
}
