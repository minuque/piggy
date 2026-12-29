package transcript

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math/rand"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestAnnotateEraseTopmostAndUndo(t *testing.T) {
	stroke := annotateOp{
		kind:   annotateOpStroke,
		color:  theme.AnnotateRed,
		width:  4,
		points: []annotatePoint{{X: 10, Y: 10}, {X: 100, Y: 10}, {X: 100, Y: 100}},
	}
	arrow := annotateOp{
		kind:  annotateOpArrow,
		color: theme.AnnotateGreen,
		width: 4,
		start: annotatePoint{X: 20, Y: 20},
		end:   annotatePoint{X: 90, Y: 90},
	}
	text := annotateOp{
		kind:  annotateOpText,
		color: theme.White,
		text:  "批注中文",
		at:    annotatePoint{X: 30, Y: 30},
		size:  20,
	}

	ops := []annotateOp{stroke, arrow, text}
	var stack [][]annotateOp

	next, hit := eraseTopmostOp(ops, annotatePoint{X: 55, Y: 40}, 8)
	if !hit || len(next) != 2 {
		t.Fatalf("expected text hit erased, hit=%v len=%d", hit, len(next))
	}
	if next[0].kind != annotateOpStroke || next[1].kind != annotateOpArrow {
		t.Fatalf("expected topmost text removed first, got %v %v", next[0].kind, next[1].kind)
	}
	stack = append(stack, ops)
	ops = next

	next, hit = eraseTopmostOp(ops, annotatePoint{X: 55, Y: 55}, 8)
	if !hit || len(next) != 1 || next[0].kind != annotateOpStroke {
		t.Fatalf("expected arrow erased, hit=%v len=%d", hit, len(next))
	}
	stack = append(stack, ops)
	ops = next

	next, hit = eraseTopmostOp(ops, annotatePoint{X: 100, Y: 55}, 8)
	if !hit || len(next) != 0 {
		t.Fatalf("expected stroke erased, hit=%v len=%d", hit, len(next))
	}
	stack = append(stack, ops)
	ops = next

	if _, hit := eraseTopmostOp(ops, annotatePoint{X: 10, Y: 10}, 8); hit {
		t.Fatal("expected miss on empty ops")
	}

	ops, stack, ok := undoAnnotate(ops, stack)
	if !ok || len(ops) != 1 || ops[0].kind != annotateOpStroke {
		t.Fatalf("first undo mismatch: ok=%v len=%d", ok, len(ops))
	}
	ops, stack, ok = undoAnnotate(ops, stack)
	if !ok || len(ops) != 2 || ops[1].kind != annotateOpArrow {
		t.Fatalf("second undo mismatch: ok=%v len=%d", ok, len(ops))
	}
	ops, stack, ok = undoAnnotate(ops, stack)
	if !ok || len(ops) != 3 || ops[2].kind != annotateOpText {
		t.Fatalf("third undo mismatch: ok=%v len=%d", ok, len(ops))
	}
	if _, _, ok := undoAnnotate(ops, stack); ok {
		t.Fatal("undo on empty stack should return false")
	}
}

func TestAnnotateTextStrokeContrast(t *testing.T) {
	if got := annotateTextStrokeColor(theme.White); got != theme.Black {
		t.Fatalf("white text should get black stroke, got %+v", got)
	}
	if got := annotateTextStrokeColor(theme.AnnotateAmber); got != theme.Black {
		t.Fatalf("amber text should get black stroke, got %+v", got)
	}
	if got := annotateTextStrokeColor(theme.AnnotateRed); got != theme.White {
		t.Fatalf("red text should get white stroke, got %+v", got)
	}
	if got := annotateTextStrokeColor(theme.AnnotateGreen); got != theme.White {
		t.Fatalf("green text should get white stroke, got %+v", got)
	}
	if got := annotateTextStrokeColor(theme.Black); got != theme.White {
		t.Fatalf("black text should get white stroke, got %+v", got)
	}
}

func hostRendersText(sample string) bool {
	img := ui.RenderDraw(80, 48, 1, func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, theme.Black, 0)
		p.Glyphs(ui.Shape(sample, ui.Font{Size: 22}), 4, 30, theme.White)
	})
	for y := 0; y < 48; y++ {
		for x := 0; x < 80; x++ {
			c := img.RGBAAt(x, y)
			if c.R > 210 && c.G > 210 && c.B > 210 {
				return true
			}
		}
	}
	return false
}

func hasWhiteTextPixels(out *image.RGBA) bool {
	for y := 75; y < 110; y++ {
		for x := 38; x < 200; x++ {
			c := out.RGBAAt(x, y)
			if c.R > 210 && c.G > 210 && c.B > 210 {
				return true
			}
		}
	}
	return false
}

func TestAnnotateRenderAndEncodeExport(t *testing.T) {
	base := image.NewRGBA(image.Rect(0, 0, 240, 160))
	for y := range 160 {
		for x := range 240 {
			base.SetRGBA(x, y, color.RGBA{R: 20, G: 30, B: 45, A: 255})
		}
	}
	var srcBuf bytes.Buffer
	if err := png.Encode(&srcBuf, base); err != nil {
		t.Fatalf("encode base png: %v", err)
	}
	src, err := ui.DecodeImage(srcBuf.Bytes())
	if err != nil {
		t.Fatalf("decode base image: %v", err)
	}
	ops := []annotateOp{
		{
			kind:   annotateOpStroke,
			color:  theme.AnnotateRed,
			width:  6,
			points: []annotatePoint{{X: 20, Y: 40}, {X: 80, Y: 40}, {X: 120, Y: 70}},
		},
		{
			kind:  annotateOpArrow,
			color: theme.AnnotateGreen,
			width: 5,
			start: annotatePoint{X: 30, Y: 120},
			end:   annotatePoint{X: 150, Y: 120},
		},
		{
			kind:  annotateOpText,
			color: theme.White,
			text:  "NOTE",
			at:    annotatePoint{X: 40, Y: 80},
			size:  22,
		},
	}

	out := renderAnnotatedImage(src, 240, 160, ops)
	if out == nil || out.Bounds().Dx() != 240 || out.Bounds().Dy() != 160 {
		t.Fatalf("unexpected rendered image bounds: %v", out)
	}
	redFound := false
	greenFound := false
	for y := 30; y < 50; y++ {
		for x := 30; x < 70; x++ {
			c := out.RGBAAt(x, y)
			if c.R > 180 && c.G < 120 && c.B < 120 {
				redFound = true
			}
		}
	}
	for y := 110; y < 130; y++ {
		for x := 50; x < 155; x++ {
			c := out.RGBAAt(x, y)
			if c.G > 160 && c.R < 100 {
				greenFound = true
			}
		}
	}
	if !redFound {
		t.Fatal("expected rendered output to contain red stroke pixels")
	}
	if !greenFound {
		t.Fatal("expected rendered output to contain green arrow pixels")
	}
	if hostRendersText("") {
		t.Fatal("hostRendersText must return false on empty text")
	}
	if hostRendersText("A") && !hasWhiteTextPixels(out) {
		t.Fatal("expected rendered output to contain rendered text pixels")
	}

	t.Run("cjk", func(t *testing.T) {
		if !hostRendersText("中") {
			t.Skip("host has no CJK font")
		}
		cjkOut := renderAnnotatedImage(src, 240, 160, []annotateOp{
			{
				kind:  annotateOpText,
				color: theme.White,
				text:  "中文标注测试",
				at:    annotatePoint{X: 40, Y: 80},
				size:  22,
			},
		})
		if !hasWhiteTextPixels(cjkOut) {
			t.Fatal("expected rendered output to contain rendered Chinese text pixels")
		}
	})

	mimeType, data, err := encodeAnnotatedImage(out, 3*1024*1024)
	if err != nil || mimeType != "image/png" {
		t.Fatalf("expected png export, got mime=%q err=%v", mimeType, err)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Fatalf("exported png invalid: %v", err)
	}

	rng := rand.New(rand.NewSource(42))
	noisy := image.NewRGBA(image.Rect(0, 0, 220, 220))
	for y := range 220 {
		for x := range 220 {
			noisy.SetRGBA(x, y, color.RGBA{
				R: uint8(rng.Intn(256)),
				G: uint8(rng.Intn(256)),
				B: uint8(rng.Intn(256)),
				A: 255,
			})
		}
	}
	var rawPNG bytes.Buffer
	_ = png.Encode(&rawPNG, noisy)
	limit := rawPNG.Len() - 1024
	if limit <= 0 {
		t.Fatal("expected noisy png large enough for fallback test")
	}
	jMime, jData, err := encodeAnnotatedImage(noisy, limit)
	if err != nil || jMime != "image/jpeg" {
		t.Fatalf("expected jpeg fallback when png exceeds limit, got mime=%q len=%d limit=%d err=%v", jMime, len(jData), limit, err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(jData)); err != nil {
		t.Fatalf("exported jpeg invalid: %v", err)
	}
	if w, h := clampExportSize(4000, 2000); w != 2560 || h != 1280 {
		t.Fatalf("expected clamped export size 2560x1280, got %dx%d", w, h)
	}
}
