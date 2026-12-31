package transcript

import (
	"context"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"unicode"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type annotateTool int

const (
	annotateDraw annotateTool = iota
	annotateArrow
	annotateText
	annotateErase
)

const (
	annotateScreenStrokeWidth float32 = 4
	annotateScreenFontSize    float32 = 20
	annotateScreenEraseTol    float32 = 10
	annotateToolbarRoom       float32 = theme.ControlMD + theme.Space3 + theme.Space3
)

type annotateSession struct {
	editing     *ui.Signal[bool]
	saving      *ui.Signal[bool]
	tool        *ui.Signal[annotateTool]
	color       *ui.Signal[style.Color]
	rev         *ui.Signal[uint64]
	textRev     *ui.Signal[uint64]
	draftRev    *ui.Signal[uint64]
	ops         []annotateOp
	undoStack   [][]annotateOp
	draftStroke *annotateOp
	draftArrow  *annotateOp
	textOpen    *ui.Signal[bool]
	textValue   *ui.Signal[string]
	textAnchor  *ui.Signal[annotatePoint]
	natW        float32
	natH        float32
	frameW      float32
	frameH      float32
	saveSeq     int
	saveGen     uint64
	saveTask    func(src ui.ImageSource, natW, natH float32, ops []annotateOp) (string, []byte, *image.RGBA, error)
	panelEl     ui.Element
	inputEl     *ui.TextInputElement
}

func newAnnotateSession() *annotateSession {
	return &annotateSession{
		editing:    ui.NewSignal(false),
		saving:     ui.NewSignal(false),
		tool:       ui.NewSignal(annotateDraw),
		color:      ui.NewSignal(theme.AnnotateRed),
		rev:        ui.NewSignal(uint64(0)),
		textRev:    ui.NewSignal(uint64(0)),
		draftRev:   ui.NewSignal(uint64(0)),
		textOpen:   ui.NewSignal(false),
		textValue:  ui.NewSignal(""),
		textAnchor: ui.NewSignal(annotatePoint{}),
	}
}

func annotateAccent(c *ui.Context) style.Color {
	return ui.Untrack(func() style.Color {
		if c != nil && c.Theme() != nil {
			return c.Theme().Resolve(style.Palette.Accent)
		}
		return theme.AnnotateRed
	})
}

func (a *annotateSession) bump() {
	a.rev.Set(a.rev.Peek() + 1)
}

func (a *annotateSession) bumpText() {
	a.textRev.Set(a.textRev.Peek() + 1)
}

func (a *annotateSession) bumpDraft() {
	a.draftRev.Set(a.draftRev.Peek() + 1)
}

func (s *State) canAnnotateLightboxImage(img *LightboxImage) bool {
	return img != nil && img.OnSaveEdit != nil && !img.Diagram
}

func (a *annotateSession) enter(c *ui.Context, natW, natH float32, resetView func()) {
	resetView()
	a.saveGen++
	a.saving.Set(false)
	a.natW = natW
	a.natH = natH
	a.tool.Set(annotateDraw)
	a.color.Set(annotateAccent(c))
	a.ops = nil
	a.undoStack = nil
	a.draftStroke = nil
	a.draftArrow = nil
	a.textOpen.Set(false)
	a.textValue.Set("")
	a.inputEl = nil
	a.bump()
	a.bumpText()
	a.bumpDraft()
	a.editing.Set(true)
}

func (a *annotateSession) exit() {
	a.saveGen++
	a.saving.Set(false)
	a.editing.Set(false)
	a.ops = nil
	a.undoStack = nil
	a.draftStroke = nil
	a.draftArrow = nil
	a.textOpen.Set(false)
	a.textValue.Set("")
	a.inputEl = nil
	a.bump()
	a.bumpText()
	a.bumpDraft()
	a.focusPanel()
}

func (a *annotateSession) focusPanel() {
	if a.panelEl.Valid() {
		a.panelEl.Focus()
	}
}

func (a *annotateSession) naturalScale() float32 {
	if a.frameW <= 0 || a.frameH <= 0 || a.natW <= 0 || a.natH <= 0 {
		return 1
	}
	return max(a.natW/a.frameW, a.natH/a.frameH)
}

func clampAnnotatePoint(p annotatePoint, natW, natH float32) annotatePoint {
	return annotatePoint{
		X: min(max(p.X, 0), max(natW, 0)),
		Y: min(max(p.Y, 0), max(natH, 0)),
	}
}

func pointerToNatural(x, y, frameW, frameH, natW, natH float32) annotatePoint {
	if frameW <= 0 || frameH <= 0 {
		return annotatePoint{}
	}
	return clampAnnotatePoint(annotatePoint{
		X: x * natW / frameW,
		Y: y * natH / frameH,
	}, natW, natH)
}

func pointToSegmentDist(p, a, b annotatePoint) float32 {
	dx := b.X - a.X
	dy := b.Y - a.Y
	lenSq := dx*dx + dy*dy
	if lenSq <= 1e-6 {
		return float32(math.Hypot(float64(p.X-a.X), float64(p.Y-a.Y)))
	}
	t := ((p.X-a.X)*dx + (p.Y-a.Y)*dy) / lenSq
	t = min(max(t, 0), 1)
	projX := a.X + t*dx
	projY := a.Y + t*dy
	return float32(math.Hypot(float64(p.X-projX), float64(p.Y-projY)))
}

func estimateTextBounds(op annotateOp) (float32, float32, float32, float32) {
	lines := strings.Split(op.text, "\n")
	var maxW float32
	for _, line := range lines {
		var w float32
		for _, r := range line {
			switch {
			case unicode.IsSpace(r):
				w += op.size * 0.35
			case unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r) || r > 0x2E80:
				w += op.size
			default:
				w += op.size * 0.6
			}
		}
		if w > maxW {
			maxW = w
		}
	}
	h := float32(len(lines)) * op.size * theme.LineTight
	if maxW < op.size*0.5 {
		maxW = op.size * 0.5
	}
	return op.at.X, op.at.Y, maxW, h
}

func hitTestAnnotateOp(op annotateOp, p annotatePoint, tol float32) bool {
	effTol := max(tol, op.width*1.5)
	switch op.kind {
	case annotateOpStroke:
		if len(op.points) == 0 {
			return false
		}
		if len(op.points) == 1 {
			return float32(math.Hypot(float64(p.X-op.points[0].X), float64(p.Y-op.points[0].Y))) <= effTol
		}
		for i := 0; i < len(op.points)-1; i++ {
			if pointToSegmentDist(p, op.points[i], op.points[i+1]) <= effTol {
				return true
			}
		}
		return false
	case annotateOpArrow:
		if pointToSegmentDist(p, op.start, op.end) <= effTol {
			return true
		}
		left, right, ok := arrowWings(op.start, op.end, op.width)
		if !ok {
			return false
		}
		return pointToSegmentDist(p, op.end, left) <= effTol || pointToSegmentDist(p, op.end, right) <= effTol
	case annotateOpText:
		x, y, w, h := estimateTextBounds(op)
		return p.X >= x-tol && p.X <= x+w+tol && p.Y >= y-tol && p.Y <= y+h+tol
	default:
		return false
	}
}

func eraseTopmostOp(ops []annotateOp, p annotatePoint, tol float32) ([]annotateOp, bool) {
	for i := len(ops) - 1; i >= 0; i-- {
		if hitTestAnnotateOp(ops[i], p, tol) {
			next := slices.Clone(ops)
			return slices.Delete(next, i, i+1), true
		}
	}
	return ops, false
}

func undoAnnotate(ops []annotateOp, stack [][]annotateOp) ([]annotateOp, [][]annotateOp, bool) {
	if len(stack) == 0 {
		return ops, stack, false
	}
	top := stack[len(stack)-1]
	nextStack := stack[:len(stack)-1]
	return slices.Clone(top), nextStack, true
}

func hasTextOp(ops []annotateOp) bool {
	for _, op := range ops {
		if op.kind == annotateOpText {
			return true
		}
	}
	return false
}

func sameTextOps(a, b []annotateOp) bool {
	i, j := 0, 0
	for {
		for i < len(a) && a[i].kind != annotateOpText {
			i++
		}
		for j < len(b) && b[j].kind != annotateOpText {
			j++
		}
		if i == len(a) || j == len(b) {
			return i == len(a) && j == len(b)
		}
		if a[i].text != b[j].text || a[i].color != b[j].color || a[i].at != b[j].at || a[i].size != b[j].size {
			return false
		}
		i++
		j++
	}
}

func (a *annotateSession) pushUndo() {
	a.undoStack = append(a.undoStack, slices.Clone(a.ops))
}

func (a *annotateSession) appendOp(op annotateOp) {
	a.pushUndo()
	a.ops = append(slices.Clone(a.ops), op)
	a.bump()
	if op.kind == annotateOpText {
		a.bumpText()
	}
}

func (a *annotateSession) eraseAt(pt annotatePoint) {
	tol := annotateScreenEraseTol * a.naturalScale()
	prev := a.ops
	next, hit := eraseTopmostOp(prev, pt, tol)
	if !hit {
		return
	}
	a.pushUndo()
	a.ops = next
	a.bump()
	if !sameTextOps(prev, next) {
		a.bumpText()
	}
}

func (a *annotateSession) undo() {
	if a.saving.Peek() {
		return
	}
	prev := a.ops
	nextOps, nextStack, ok := undoAnnotate(prev, a.undoStack)
	if !ok {
		return
	}
	a.ops = nextOps
	a.undoStack = nextStack
	a.bump()
	if !sameTextOps(prev, nextOps) {
		a.bumpText()
	}
}

func (a *annotateSession) commitText() {
	if !a.textOpen.Peek() {
		return
	}
	text := strings.TrimSpace(a.textValue.Peek())
	anchor := a.textAnchor.Peek()
	col := a.color.Peek()
	a.textOpen.Set(false)
	a.textValue.Set("")
	a.inputEl = nil
	if text != "" {
		a.appendOp(annotateOp{
			kind:  annotateOpText,
			color: col,
			text:  text,
			at:    anchor,
			size:  annotateScreenFontSize * a.naturalScale(),
		})
	}
	a.focusPanel()
}

func (a *annotateSession) cancelText() {
	if !a.textOpen.Peek() {
		return
	}
	a.textOpen.Set(false)
	a.textValue.Set("")
	a.inputEl = nil
	a.focusPanel()
}

func (a *annotateSession) selectTool(t annotateTool) {
	if a.saving.Peek() {
		return
	}
	if a.textOpen.Peek() {
		a.commitText()
	}
	a.tool.Set(t)
}

func (a *annotateSession) selectColor(col style.Color) {
	if a.saving.Peek() {
		return
	}
	a.color.Set(col)
	if a.tool.Peek() == annotateErase {
		a.tool.Set(annotateDraw)
	}
	if a.textOpen.Peek() && a.inputEl != nil && a.inputEl.Valid() {
		a.inputEl.Focus()
	}
}

func (a *annotateSession) finish(c *ui.Context, st *State, source func() lightboxSource) {
	if a.saving.Peek() {
		return
	}
	if a.textOpen.Peek() {
		a.commitText()
	}
	ops := slices.Clone(a.ops)
	if len(ops) == 0 && !ui.Untrack(st.capturing) {
		a.exit()
		return
	}
	if !st.LightboxOpen.Peek() {
		a.exit()
		return
	}
	shown := ui.Untrack(source)
	if shown.of == nil || shown.of.OnSaveEdit == nil || shown.src == nil {
		a.exit()
		return
	}
	natW, natH := ui.ImageSize(shown.src)
	if natW <= 0 || natH <= 0 {
		natW, natH = a.natW, a.natH
	}
	origImg := *shown.of
	origRefKey := shown.of.Ref.Key
	origIndex := st.LightboxIndex.Peek()
	onSave := shown.of.OnSaveEdit
	workerSrc := snapshotBaseImage(shown.src, natW, natH)

	a.saveGen++
	gen := a.saveGen
	a.saving.Set(true)

	dispatch := func(fn func()) {
		if c != nil {
			c.Post(fn)
			return
		}
		if st.hub != nil {
			st.hub.RunUI(fn)
			return
		}
		fn()
	}

	task := a.saveTask
	if task == nil {
		task = func(src ui.ImageSource, nw, nh float32, drawOps []annotateOp) (string, []byte, *image.RGBA, error) {
			rgba := renderAnnotatedImage(src, nw, nh, drawOps)
			return encodeAnnotatedResult(rgba, session.MaxAttachmentImageBytes)
		}
	}

	go func() {
		mimeType, data, displayImg, encErr := task(workerSrc, natW, natH, ops)
		var decoded ui.ImageSource
		if encErr == nil && displayImg != nil {
			decoded = ui.NewBitmap(displayImg)
		}
		dispatch(func() {
			if a.saveGen != gen || !a.editing.Peek() || !st.LightboxOpen.Peek() || st.LightboxIndex.Peek() != origIndex {
				return
			}
			imgs := st.LightboxImages.Peek()
			if origIndex < 0 || origIndex >= len(imgs) || imgs[origIndex].Ref.Key != origRefKey {
				return
			}
			a.saving.Set(false)
			err := encErr
			if err == nil {
				err = onSave(mimeType, data)
			}
			if origImg.Capture {
				if c != nil {
					kind, title := attachNotice(err, mimeType)
					c.AddToast(ui.Toast{Title: title, Type: kind})
				}
				if err == nil {
					st.CloseLightbox()
				}
				return
			}
			if err != nil {
				if c != nil {
					c.AddToast(ui.Toast{Title: locales.LightboxAnnotateSaveFailed(err.Error()), Type: "error"})
				}
				return
			}
			a.saveSeq++
			updated := origImg
			updated.MimeType = mimeType
			updated.Ref = kit.ImageRef{
				Key: fmt.Sprintf("%s#edit-%d", origRefKey, a.saveSeq),
				Fetch: func(context.Context) (kit.EncodedImage, error) {
					return kit.EncodedImage{Data: data, MimeType: mimeType}, nil
				},
			}
			updated.Source = decoded
			nextImgs := slices.Clone(imgs)
			nextImgs[origIndex] = updated
			st.LightboxImages.Set(nextImgs)
			a.exit()
			if c != nil {
				c.AddToast(ui.Toast{Title: locales.LightboxAnnotateSaved(), Type: "success"})
			}
		})
	}()
}
