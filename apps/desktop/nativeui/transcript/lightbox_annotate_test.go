package transcript

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math/rand"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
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

func makeSolidTestBitmap(t *testing.T, w, h int, c color.RGBA) ui.ImageSource {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, c)
		}
	}
	return ui.NewBitmap(img)
}

func countPixelsMatching(img *image.RGBA, r ui.Rect, match func(color.RGBA) bool) int {
	b := img.Bounds()
	x0 := max(b.Min.X, int(r.X))
	y0 := max(b.Min.Y, int(r.Y))
	x1 := min(b.Max.X, int(r.X+r.W))
	y1 := min(b.Max.Y, int(r.Y+r.H))
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if match(img.RGBAAt(x, y)) {
				n++
			}
		}
	}
	return n
}

func countDiffPixels(a, b *image.RGBA, r ui.Rect) int {
	ba := a.Bounds().Intersect(b.Bounds())
	x0 := max(ba.Min.X, int(r.X))
	y0 := max(ba.Min.Y, int(r.Y))
	x1 := min(ba.Max.X, int(r.X+r.W))
	y1 := min(ba.Max.Y, int(r.Y+r.H))
	diff := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			ca := a.RGBAAt(x, y)
			cb := b.RGBAAt(x, y)
			if ca.R != cb.R || ca.G != cb.G || ca.B != cb.B {
				diff++
			}
		}
	}
	return diff
}

func TestAnnotateDragPreviewsBeforePointerUp(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	src := makeSolidTestBitmap(t, 400, 300, color.RGBA{R: 20, G: 30, B: 45, A: 255})
	st.OpenLightbox([]LightboxImage{{
		Title:      "shot.png",
		Source:     src,
		Ref:        kit.ImageRef{Key: "drag-test"},
		OnSaveEdit: func(string, []byte) error { return nil },
	}}, 0)

	tt := ui.NewTester(func() {
		viewImageLightbox(ts, st)
	}, 900, 700)
	defer tt.Close()

	eventually(t, tt, "annotate button ready", func() bool {
		_, ok := tt.Find(locales.LightboxAnnotate())
		return ok
	})
	if err := tt.Click(locales.LightboxAnnotate()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(fmtColorLabel(theme.AnnotateRed)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	frame, ok := tt.Find(locales.ImagePreviewTitle("shot.png"))
	if !ok {
		t.Fatal("lightbox frame missing")
	}

	beforeStroke := tt.Image()
	p0 := ui.Point{X: frame.X + 60, Y: frame.Y + 80}
	p1 := ui.Point{X: frame.X + 260, Y: frame.Y + 80}
	tt.PressButton(p0, 0, 1)
	tt.Frame()
	tt.MoveTo(p1)
	tt.Frame()
	duringStroke := tt.Image()
	strokeBand := ui.Rect{X: frame.X + 70, Y: frame.Y + 60, W: 180, H: 40}
	if diff := countDiffPixels(beforeStroke, duringStroke, strokeBand); diff < 20 {
		t.Fatalf("expected live stroke pixels before PointerUp, diff=%d", diff)
	}
	tt.ReleaseButton(p1, 0)
	tt.Frame()

	if err := tt.Click(locales.LightboxAnnotateArrow()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(fmtColorLabel(theme.AnnotateGreen)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	beforeArrow := tt.Image()
	a0 := ui.Point{X: frame.X + 60, Y: frame.Y + 180}
	a1 := ui.Point{X: frame.X + 260, Y: frame.Y + 180}
	tt.PressButton(a0, 0, 1)
	tt.Frame()
	tt.MoveTo(a1)
	tt.Frame()
	duringArrow := tt.Image()
	arrowBand := ui.Rect{X: frame.X + 70, Y: frame.Y + 155, W: 200, H: 50}
	if diff := countDiffPixels(beforeArrow, duringArrow, arrowBand); diff < 20 {
		t.Fatalf("expected live arrow pixels before PointerUp, diff=%d", diff)
	}
	greenCount := countPixelsMatching(duringArrow, arrowBand, func(c color.RGBA) bool {
		return c.G > 140 && c.R < 100
	})
	if greenCount < 15 {
		t.Fatalf("expected live green arrow pixels before PointerUp, count=%d", greenCount)
	}
	tt.ReleaseButton(a1, 0)
	tt.Frame()
}

func fmtColorLabel(c style.Color) string {
	return string([]byte{
		hexDigit(c.R >> 4), hexDigit(c.R & 0xF),
		hexDigit(c.G >> 4), hexDigit(c.G & 0xF),
		hexDigit(c.B >> 4), hexDigit(c.B & 0xF),
	})
}

func hexDigit(v uint8) byte {
	if v < 10 {
		return '0' + v
	}
	return 'A' + (v - 10)
}

func TestAnnotateTextLivePreviewAndColorSwitch(t *testing.T) {
	if !hostRendersText("A") {
		t.Skip("host has no font for text preview test")
	}
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	src := makeSolidTestBitmap(t, 420, 300, color.RGBA{R: 20, G: 30, B: 45, A: 255})
	st.OpenLightbox([]LightboxImage{{
		Title:      "text.png",
		Source:     src,
		Ref:        kit.ImageRef{Key: "text-preview-test"},
		OnSaveEdit: func(string, []byte) error { return nil },
	}}, 0)

	tt := ui.NewTester(func() {
		viewImageLightbox(ts, st)
	}, 900, 700)
	defer tt.Close()

	eventually(t, tt, "annotate button ready", func() bool {
		_, ok := tt.Find(locales.LightboxAnnotate())
		return ok
	})
	if err := tt.Click(locales.LightboxAnnotate()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(locales.LightboxAnnotateText()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(fmtColorLabel(theme.AnnotateRed)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	frame, ok := tt.Find(locales.ImagePreviewTitle("text.png"))
	if !ok {
		t.Fatal("lightbox frame missing")
	}

	anchor := ui.Point{X: frame.X + 40, Y: frame.Y + 60}
	tt.ClickAt(anchor)
	tt.Frame()
	previewRect := ui.Rect{X: anchor.X - 4, Y: anchor.Y - 4, W: 220, H: 36}
	beforeType := tt.Image()

	tt.Type("HELLO")
	tt.Frame()
	afterType := tt.Image()
	if diff := countDiffPixels(beforeType, afterType, previewRect); diff < 15 {
		t.Fatalf("expected live text preview pixels while typing, diff=%d", diff)
	}
	redBefore := countPixelsMatching(afterType, previewRect, func(c color.RGBA) bool {
		return c.R > 160 && c.G < 110 && c.B < 110
	})
	if redBefore < 5 {
		t.Fatalf("expected red text preview pixels before color switch, count=%d", redBefore)
	}

	if err := tt.Click(fmtColorLabel(theme.AnnotateGreen)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	afterColor := tt.Image()
	greenAfter := countPixelsMatching(afterColor, previewRect, func(c color.RGBA) bool {
		return c.G > 140 && c.R < 110
	})
	if greenAfter < 5 {
		t.Fatalf("expected green text preview pixels after color switch, count=%d", greenAfter)
	}
}

func TestAnnotateAsyncSaveGuardsAndCancellation(t *testing.T) {
	src := makeSolidTestBitmap(t, 200, 150, color.RGBA{R: 15, G: 25, B: 40, A: 255})
	uiCh := make(chan func(), 16)
	hub := session.NewHub(&stubLightboxClient{}, "", session.HubHooks{RunUI: func(fn func()) { uiCh <- fn }})
	drain := func() {
		for {
			select {
			case fn := <-uiCh:
				fn()
			default:
				return
			}
		}
	}
	st := NewState(hub, nil)
	var saveCalls atomic.Int32
	onSave := func(string, []byte) error {
		saveCalls.Add(1)
		return nil
	}
	st.OpenLightbox([]LightboxImage{{
		Title:      "async.png",
		Source:     src,
		Ref:        kit.ImageRef{Key: "async-1"},
		OnSaveEdit: onSave,
	}}, 0)

	an := newAnnotateSession()
	an.enter(nil, 200, 150, func() {})
	an.appendOp(annotateOp{
		kind:   annotateOpStroke,
		color:  theme.AnnotateRed,
		width:  4,
		points: []annotatePoint{{X: 10, Y: 10}, {X: 100, Y: 100}},
	})

	started := make(chan struct{}, 4)
	release := make(chan struct{})
	var taskCalls atomic.Int32
	an.saveTask = func(ui.ImageSource, float32, float32, []annotateOp) (string, []byte, *image.RGBA, error) {
		n := taskCalls.Add(1)
		if n == 1 {
			started <- struct{}{}
		}
		<-release
		img := image.NewRGBA(image.Rect(0, 0, 200, 150))
		return "image/png", []byte("png-data"), img, nil
	}

	capturedSrc := func() lightboxSource {
		img := st.currentLightboxImage()
		return lightboxSource{of: img, src: src}
	}
	an.finish(nil, st, capturedSrc)
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("expected background save task to start without blocking")
	}
	if !an.saving.Peek() {
		t.Fatal("expected saving flag to stay true while background task runs")
	}
	an.finish(nil, st, capturedSrc)
	if got := taskCalls.Load(); got != 1 {
		t.Fatalf("duplicate finish should be ignored while saving, taskCalls=%d", got)
	}

	an.exit()
	close(release)
	var canceledFn func()
	select {
	case canceledFn = <-uiCh:
	case <-time.After(time.Second):
		t.Fatal("expected canceled task to post completion")
	}
	canceledFn()
	drain()
	if got := saveCalls.Load(); got != 0 {
		t.Fatalf("canceled save must not invoke OnSaveEdit, saveCalls=%d", got)
	}
	if an.saving.Peek() {
		t.Fatal("expected saving false after exit")
	}
	if st.LightboxImages.Peek()[0].Ref.Key != "async-1" {
		t.Fatal("canceled save must not mutate LightboxImages")
	}

	an.enter(nil, 200, 150, func() {})
	an.appendOp(annotateOp{
		kind:   annotateOpStroke,
		color:  theme.AnnotateRed,
		width:  4,
		points: []annotatePoint{{X: 20, Y: 20}, {X: 80, Y: 80}},
	})
	release2 := make(chan struct{})
	an.saveTask = func(ui.ImageSource, float32, float32, []annotateOp) (string, []byte, *image.RGBA, error) {
		<-release2
		img := image.NewRGBA(image.Rect(0, 0, 200, 150))
		return "image/png", []byte("png-data-2"), img, nil
	}
	an.finish(nil, st, capturedSrc)
	if !an.saving.Peek() {
		t.Fatal("expected saving true during second save")
	}
	close(release2)
	waitUntil(t, func() bool {
		drain()
		return !an.saving.Peek() && !an.editing.Peek()
	})
	if got := saveCalls.Load(); got != 1 {
		t.Fatalf("expected exactly one OnSaveEdit call on success, got %d", got)
	}
	updated := st.LightboxImages.Peek()[0]
	if updated.Source == nil {
		t.Fatal("expected updated Source reused from rendered bitmap")
	}
	if updated.Ref.Key != "async-1#edit-1" {
		t.Fatalf("unexpected updated ref key: %q", updated.Ref.Key)
	}
}

func TestAnnotateButtonDisabledUntilImageLoaded(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	release := make(chan struct{})
	released := false
	defer func() {
		if !released {
			close(release)
		}
	}()
	pngImg := image.NewRGBA(image.Rect(0, 0, 160, 120))
	var buf bytes.Buffer
	if err := png.Encode(&buf, pngImg); err != nil {
		t.Fatal(err)
	}
	pngBytes := buf.Bytes()

	st.OpenLightbox([]LightboxImage{{
		Title: "loading.png",
		Ref: kit.ImageRef{
			Key: "loading-test",
			Fetch: func(context.Context) (kit.EncodedImage, error) {
				<-release
				return kit.EncodedImage{Data: pngBytes, MimeType: "image/png"}, nil
			},
		},
		OnSaveEdit: func(string, []byte) error { return nil },
	}}, 0)

	tt := ui.NewTester(func() {
		viewImageLightbox(ts, st)
	}, 900, 700)
	defer tt.Close()

	eventually(t, tt, "annotate button rendered", func() bool {
		_, ok := tt.AccessNamed(locales.LightboxAnnotate())
		return ok
	})
	info, ok := tt.AccessNamed(locales.LightboxAnnotate())
	if !ok || !info.Disabled {
		t.Fatalf("expected annotate button disabled while image is loading, ok=%v info=%+v", ok, info)
	}
	if err := tt.Click(locales.LightboxAnnotate()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find(locales.LightboxAnnotateDone()); ok {
		t.Fatal("annotate mode must not open before image loads")
	}

	released = true
	close(release)
	eventually(t, tt, "annotate button enabled after load", func() bool {
		cur, ok := tt.AccessNamed(locales.LightboxAnnotate())
		return ok && !cur.Disabled
	})
	if err := tt.Click(locales.LightboxAnnotate()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find(locales.LightboxAnnotateDone()); !ok {
		t.Fatal("expected annotate mode to open after image loads")
	}
}

func TestEncodeAnnotatedLargeOpaquePhotoUsesJPEGDirectly(t *testing.T) {
	rng := rand.New(rand.NewSource(99))
	w, h := 1200, 900
	photo := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			photo.SetRGBA(x, y, color.RGBA{
				R: uint8(rng.Intn(256)),
				G: uint8(rng.Intn(256)),
				B: uint8(rng.Intn(256)),
				A: 255,
			})
		}
	}
	if !looksPhotographic(photo) {
		t.Fatal("expected noisy photo to be classified as photographic")
	}
	mt, data, displayImg, err := encodeAnnotatedResult(photo, 3*1024*1024)
	if err != nil || mt != "image/jpeg" {
		t.Fatalf("expected direct jpeg for large opaque photo, got mime=%q len=%d err=%v", mt, len(data), err)
	}
	if displayImg != photo {
		t.Fatal("expected opaque photo to reuse rgba without flatten copy")
	}
	if _, err := jpeg.Decode(bytes.NewReader(data)); err != nil {
		t.Fatalf("invalid jpeg: %v", err)
	}

	trans := image.NewRGBA(image.Rect(0, 0, 120, 80))
	trans.SetRGBA(10, 10, color.RGBA{R: 255, G: 0, B: 0, A: 128})
	mt, data, _, err = encodeAnnotatedResult(trans, 3*1024*1024)
	if err != nil || mt != "image/png" {
		t.Fatalf("expected png for small transparent image, got mime=%q err=%v", mt, err)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Fatalf("invalid png: %v", err)
	}
}

func TestCaptureOpensForAnnotationAndAttaches(t *testing.T) {
	ts := theme.NewThemeState()
	st := NewState(nil, nil)
	type saved struct {
		mime string
		size int
	}
	got := make(chan saved, 1)
	src := makeSolidTestBitmap(t, 200, 150, color.RGBA{R: 15, G: 25, B: 40, A: 255})
	capture := func() {
		st.OpenCapture(src, "页面", func(mimeType string, data []byte) error {
			got <- saved{mimeType, len(data)}
			return nil
		})
	}
	tt := ui.NewTester(func() { viewImageLightbox(ts, st) }, 900, 700)
	defer tt.Close()

	capture()
	eventually(t, tt, "annotating at once", func() bool {
		_, ok := tt.Find(locales.LightboxAnnotateDrawLabel())
		return ok
	})
	if _, ok := tt.Find(locales.LightboxAnnotateDone()); ok {
		t.Fatal("截图批注的完成按钮要说明会添加到聊天")
	}
	if err := tt.Click(locales.LightboxClose()); err != nil {
		t.Fatal(err)
	}
	eventually(t, tt, "cancelled", func() bool { return !st.LightboxOpen.Peek() })
	if len(got) != 0 {
		t.Fatal("a cancelled capture must not be attached")
	}

	capture()
	eventually(t, tt, "opened again", func() bool {
		_, ok := tt.Find(locales.LightboxAddToChat())
		return ok
	})
	if err := tt.Click(locales.LightboxAddToChat()); err != nil {
		t.Fatal(err)
	}
	eventually(t, tt, "attached and closed", func() bool { return !st.LightboxOpen.Peek() })
	if out := <-got; !strings.HasPrefix(out.mime, "image/") || out.size == 0 {
		t.Fatalf("attached = %+v", out)
	}
}
