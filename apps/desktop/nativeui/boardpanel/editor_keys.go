package boardpanel

import (
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/png"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boardedit"
	"golang.org/x/image/draw"
)

const (
	nudge        = 1.0
	nudgeFar     = 10.0
	copyOffset   = 20.0
	pictureShare = 0.5
	pictureSide  = 2560
)

var toolKeys = map[ui.Key]string{
	ui.KeyV: toolSelect, ui.KeyR: boardedit.Rectangle, ui.KeyD: boardedit.Diamond, ui.KeyO: boardedit.Ellipse, ui.KeyA: boardedit.Arrow,
	ui.KeyL: boardedit.Line, ui.KeyT: boardedit.Text, ui.KeyP: boardedit.Freedraw, ui.KeyF: boardedit.Frame,
}

var arrowKeys = map[ui.Key][2]float64{ui.KeyLeft: {-1, 0}, ui.KeyRight: {1, 0}, ui.KeyUp: {0, -1}, ui.KeyDown: {0, 1}}

func (e *editor) key(ev ui.KeyEvent) bool {
	command, shift := ev.Mods&ui.Cmd != 0, ev.Mods&ui.Shift != 0
	ids := e.ids()
	if command && ev.Key == ui.KeyC {
		return e.copy(ids)
	}
	if !e.st.Editing.Peek() || e.typing.Peek() != nil {
		return false
	}
	if command {
		return e.command(ev.Key, shift, ids)
	}
	if ev.Mods&^ui.Shift != 0 {
		return false
	}
	if by, ok := arrowKeys[ev.Key]; ok && len(ids) > 0 {
		step := nudge
		if shift {
			step = nudgeFar
		}
		e.st.change(func(edit *boardedit.Edit) { edit.Move(ids, by[0]*step, by[1]*step) })
		return true
	}
	switch ev.Key {
	case ui.KeyEscape:
		return e.back(ids)
	case ui.KeyDelete, ui.KeyBackspace:
		if len(ids) > 0 {
			e.st.change(func(edit *boardedit.Edit) { edit.Remove(ids) })
		}
		return true
	case ui.KeyEnter:
		if len(ids) == 1 {
			e.write(ids[0], boardedit.Point{})
		}
		return true
	}
	if tool, ok := toolKeys[ev.Key]; ok && !shift {
		e.st.pickTool(tool)
		return true
	}
	return false
}

func (e *editor) command(key ui.Key, shift bool, ids []string) bool {
	switch key {
	case ui.KeyA:
		if doc := e.doc(); doc != nil {
			e.choose(doc.Roots())
		}
	case ui.KeyX:
		if e.copy(ids) {
			e.st.change(func(edit *boardedit.Edit) { edit.Remove(ids) })
		}
	case ui.KeyV:
		e.paste()
	case ui.KeyD:
		if doc := e.doc(); doc != nil && len(ids) > 0 {
			e.insert(doc.Copy(ids, nil), func(box boardedit.Box) boardedit.Point {
				return boardedit.Point{box.X + copyOffset, box.Y + copyOffset}
			})
		}
	case ui.KeyZ:
		if shift {
			e.st.Redo()
		} else {
			e.st.Undo()
		}
	case ui.KeyY:
		e.st.Redo()
	default:
		return false
	}
	return true
}

func (e *editor) back(ids []string) bool {
	switch {
	case e.mode != resting:
		e.abort()
	case e.st.tool.Peek() != toolSelect:
		e.st.tool.Set(toolSelect)
	case len(ids) > 0:
		e.choose([]string{})
	default:
		return false
	}
	return true
}

func (e *editor) copy(ids []string) bool {
	b := e.st.current()
	if b == nil || len(ids) == 0 || e.st.Actions.WriteText == nil {
		return false
	}
	raw, err := json.Marshal(b.doc().Copy(ids, b.pictures()))
	if err != nil {
		return false
	}
	e.st.Actions.WriteText(string(raw))
	return true
}

func (e *editor) middle() boardedit.Point {
	size := e.size()
	return e.world(size.Width/2, size.Height/2)
}

func (e *editor) insert(clip boardedit.Clip, at func(boardedit.Box) boardedit.Point) {
	b := e.st.current()
	if b == nil {
		return
	}
	e.pin()
	if len(clip.Files) > 0 {
		b.keepFiles(clip.Files)
	}
	var ids []string
	e.st.change(func(edit *boardedit.Edit) { ids = edit.Paste(clip, at) })
	if doc := b.doc(); len(ids) > 0 && doc.Has(ids[0]) {
		e.choose(ids)
	}
}

func (e *editor) paste() {
	at := e.middle()
	text := ""
	if e.st.Actions.ReadText != nil {
		text = e.st.Actions.ReadText()
	}
	if clip, ok := boardedit.ReadClip(text); ok {
		e.insert(clip, func(box boardedit.Box) boardedit.Point {
			return boardedit.Point{at[0] - box.Width/2, at[1] - box.Height/2}
		})
		return
	}
	if text = strings.TrimSpace(text); text != "" {
		e.pin()
		id := ""
		style := e.st.look.Peek().fields(boardedit.Text)
		e.st.change(func(edit *boardedit.Edit) { id = edit.AddText(at, text, style) })
		e.choose([]string{id})
		return
	}
	if e.st.Actions.ReadImage == nil {
		return
	}
	b := e.st.current()
	go func() {
		data := e.st.Actions.ReadImage()
		if len(data) == 0 {
			return
		}
		picture, err := packPicture(data)
		if err != nil {
			e.st.report(err, func(text string) string { return locales.ErrBoardPaste(text) })
			return
		}
		e.st.runUI(func() {
			if b != nil && e.st.current() == b && e.st.Editing.Peek() {
				e.addPicture(b, picture, at)
			}
		})
	}()
}

type packedPicture struct {
	id            string
	file          json.RawMessage
	width, height float64
}

func packPicture(data []byte) (packedPicture, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return packedPicture{}, err
	}
	out := packedPicture{width: float64(config.Width), height: float64(config.Height)}
	if side := max(config.Width, config.Height); side > pictureSide {
		full, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return packedPicture{}, err
		}
		small := image.NewRGBA(image.Rect(0, 0, max(config.Width*pictureSide/side, 1), max(config.Height*pictureSide/side, 1)))
		draw.CatmullRom.Scale(small, small.Rect, full, full.Bounds(), draw.Src, nil)
		var packed bytes.Buffer
		if err := png.Encode(&packed, small); err != nil {
			return packedPicture{}, err
		}
		data = packed.Bytes()
	}
	sum := sha1.Sum(data)
	out.id = hex.EncodeToString(sum[:])
	out.file, err = json.Marshal(map[string]string{"id": out.id, "mimeType": "image/png", "dataURL": "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)})
	return out, err
}

func (e *editor) addPicture(b *book, picture packedPicture, at boardedit.Point) {
	e.pin()
	b.keepFiles(map[string]json.RawMessage{picture.id: picture.file})
	size, zoom := e.size(), e.camera().zoom
	k := min(1, float64(size.Width)*pictureShare/picture.width, float64(size.Height)*pictureShare/picture.height) / zoom
	width, height := picture.width*k, picture.height*k
	id := ""
	e.st.change(func(edit *boardedit.Edit) {
		id = edit.AddImage(picture.id, boardedit.Box{X: at[0] - width/2, Y: at[1] - height/2, Width: width, Height: height})
	})
	if slices.Contains(b.doc().Roots(), id) {
		e.choose([]string{id})
	}
}
