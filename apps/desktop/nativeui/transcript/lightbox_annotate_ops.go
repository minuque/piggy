package transcript

import (
	"context"
	"fmt"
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
)

type annotateSession struct {
	editing     *ui.Signal[bool]
	tool        *ui.Signal[annotateTool]
	color       *ui.Signal[style.Color]
	rev         *ui.Signal[uint64]
	ops         []annotateOp
	undoStack   [][]annotateOp
	draftStroke *ui.Signal[*annotateOp]
	draftArrow  *ui.Signal[*annotateOp]
	textOpen    *ui.Signal[bool]
	textValue   *ui.Signal[string]
	textAnchor  *ui.Signal[annotatePoint]
	natW        float32
	natH        float32
	frameW      float32
	frameH      float32
	saveSeq     int
	panelEl     ui.Element
	inputEl     *ui.TextInputElement
}

func newAnnotateSession() *annotateSession {
	return &annotateSession{
		editing:     ui.NewSignal(false),
		tool:        ui.NewSignal(annotateDraw),
		color:       ui.NewSignal(theme.AnnotateRed),
		rev:         ui.NewSignal(uint64(0)),
		draftStroke: ui.NewSignal[*annotateOp](nil),
		draftArrow:  ui.NewSignal[*annotateOp](nil),
		textOpen:    ui.NewSignal(false),
		textValue:   ui.NewSignal(""),
		textAnchor:  ui.NewSignal(annotatePoint{}),
	}
}

func (a *annotateSession) bump() {
	a.rev.Set(a.rev.Peek() + 1)
}

func (s *State) canAnnotateLightboxImage(img *LightboxImage) bool {
	return img != nil && img.OnSaveEdit != nil && !img.Diagram
}

func (a *annotateSession) enter(c *ui.Context, natW, natH float32, resetView func()) {
	resetView()
	a.natW = natW
	a.natH = natH
	a.tool.Set(annotateDraw)
	if c != nil && c.Theme() != nil {
		a.color.Set(c.Theme().Resolve(style.Palette.Accent))
	} else {
		a.color.Set(theme.AnnotateRed)
	}
	a.ops = nil
	a.undoStack = nil
	a.draftStroke.Set(nil)
	a.draftArrow.Set(nil)
	a.textOpen.Set(false)
	a.textValue.Set("")
	a.bump()
	a.editing.Set(true)
}

func (a *annotateSession) exit() {
	a.editing.Set(false)
	a.ops = nil
	a.undoStack = nil
	a.draftStroke.Set(nil)
	a.draftArrow.Set(nil)
	a.textOpen.Set(false)
	a.textValue.Set("")
	a.bump()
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

func (a *annotateSession) pushUndo() {
	a.undoStack = append(a.undoStack, slices.Clone(a.ops))
}

func (a *annotateSession) appendOp(op annotateOp) {
	a.pushUndo()
	a.ops = append(slices.Clone(a.ops), op)
	a.bump()
}

func (a *annotateSession) eraseAt(pt annotatePoint) {
	tol := annotateScreenEraseTol * a.naturalScale()
	next, hit := eraseTopmostOp(a.ops, pt, tol)
	if !hit {
		return
	}
	a.pushUndo()
	a.ops = next
	a.bump()
}

func (a *annotateSession) undo() {
	nextOps, nextStack, ok := undoAnnotate(a.ops, a.undoStack)
	if !ok {
		return
	}
	a.ops = nextOps
	a.undoStack = nextStack
	a.bump()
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
	a.focusPanel()
}

func (a *annotateSession) selectTool(t annotateTool) {
	if a.textOpen.Peek() {
		a.commitText()
	}
	a.tool.Set(t)
}

func (a *annotateSession) selectColor(col style.Color) {
	a.color.Set(col)
	if a.tool.Peek() == annotateErase {
		a.tool.Set(annotateDraw)
	}
}

func (a *annotateSession) finish(c *ui.Context, st *State, source func() lightboxSource) {
	if a.textOpen.Peek() {
		a.commitText()
	}
	ops := a.ops
	if len(ops) == 0 {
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
	rgba := renderAnnotatedImage(shown.src, natW, natH, ops)
	mimeType, data, err := encodeAnnotatedImage(rgba, session.MaxAttachmentImageBytes)
	if err == nil {
		err = shown.of.OnSaveEdit(mimeType, data)
	}
	if err != nil {
		if c != nil {
			c.AddToast(ui.Toast{Title: locales.LightboxAnnotateSaveFailed(err.Error()), Type: "error"})
		}
		return
	}
	a.saveSeq++
	updated := *shown.of
	updated.MimeType = mimeType
	updated.Ref = kit.ImageRef{
		Key: fmt.Sprintf("%s#edit-%d", shown.of.Ref.Key, a.saveSeq),
		Fetch: func(context.Context) (kit.EncodedImage, error) {
			return kit.EncodedImage{Data: data, MimeType: mimeType}, nil
		},
	}
	if decoded, decErr := ui.DecodeImage(data); decErr == nil {
		updated.Source = decoded
	} else {
		updated.Source = nil
	}
	imgs := slices.Clone(st.LightboxImages.Peek())
	idx := st.LightboxIndex.Peek()
	if idx >= 0 && idx < len(imgs) {
		imgs[idx] = updated
		st.LightboxImages.Set(imgs)
	}
	a.exit()
	if c != nil {
		c.AddToast(ui.Toast{Title: locales.LightboxAnnotateSaved(), Type: "success"})
	}
}
