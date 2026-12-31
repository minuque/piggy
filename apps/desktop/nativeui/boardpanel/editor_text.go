package boardpanel

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boarddraw"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boardedit"
)

const (
	typingLines = 60
	latin       = "abcdefghijklmnopqrstuvwxyz'"
)

func (e *editor) write(id string, at boardedit.Point) {
	doc := e.doc()
	if doc == nil {
		return
	}
	e.pin()
	look := e.st.look.Peek()
	spot := boardedit.NewSpot(at, look.Stroke, look.Size)
	if id != "" {
		known, ok := doc.Spot(id)
		if !ok {
			return
		}
		spot = known
		e.choose([]string{known.Root})
	} else {
		e.choose([]string{})
	}
	if spot.Shown != "" {
		e.hide(map[string]bool{spot.Shown: true})
	}
	e.written.Set(spot.Text)
	e.typing.Set(&spot)
	e.stage.Repaint()
}

func (e *editor) finishText() {
	spot := e.typing.Peek()
	if spot == nil {
		return
	}
	e.typing.Set(nil)
	text := e.written.Peek()
	e.hidden, e.still, e.stillOf = nil, nil, nil
	e.st.tool.Set(toolSelect)
	shown := map[string]bool{spot.Shown: true}
	switch {
	case spot.Root != "" && text != spot.Text:
		e.st.change(func(edit *boardedit.Edit) { edit.SetText(spot.Root, text) })
		if doc := e.doc(); doc != nil && doc.Has(spot.Root) {
			now, _ := doc.Spot(spot.Root)
			shown = map[string]bool{spot.Root: true, now.Shown: true}
		}
	case spot.Root == "" && strings.TrimSpace(text) != "":
		style := e.st.look.Peek().fields(boardedit.Text)
		id := ""
		e.st.change(func(edit *boardedit.Edit) {
			id = edit.AddText(boardedit.Point{spot.Box.X, spot.Box.Y}, strings.TrimRight(text, " \t\n"), style)
			edit.Settle([]string{id})
		})
		e.choose([]string{id})
		shown = map[string]bool{id: true}
	}
	if board := e.st.Drawing.Peek(); board != nil {
		e.overlay = board.Part(func(id string) bool { return id != "" && shown[id] }, true)
		e.landing = true
	}
	e.stage.Repaint()
}

func (e *editor) place(spot *boardedit.Spot) (at camera, box boardedit.Box) {
	e.st.camera.Get()
	text := e.written.Get()
	_, width, height := fonts().Fit(text, spot.Family, spot.Size, spot.LineHeight, spot.Room)
	box = spot.Box
	room := spot.Room
	if room == 0 {
		room = max(width, spot.Size) + spot.Size
	}
	switch {
	case spot.Middle:
		center := spot.Box.Center()
		box.X, box.Y = center[0]-room/2, center[1]-height/2
	case spot.Align == "center":
		box.X += (box.Width - room) / 2
	case spot.Align == "right":
		box.X += box.Width - room
	}
	box.Width, box.Height = room, height
	return e.camera(), box
}

func (e *editor) viewText() {
	c := ui.Current()
	ui.DynamicOn(e.typing.Get, func(spot *boardedit.Spot) {
		if spot == nil {
			return
		}
		align := s.Start
		switch spot.Align {
		case "center":
			align = s.Center
		case "right":
			align = s.End
		}
		field := ui.TextAreaBase(e.written).Lines(1, typingLines)
		field.Key("board-text").Label(locales.BoardToolText()).Style(
			s.Position(s.Absolute),
			s.Left(func() float32 { cam, box := e.place(spot); return float32(box.X*cam.zoom + cam.x) }),
			s.Top(func() float32 { cam, box := e.place(spot); return float32(box.Y*cam.zoom + cam.y) }),
			s.Width(func() float32 { cam, box := e.place(spot); return float32(box.Width * cam.zoom) }),
			s.Padding(0),
			s.BorderWidth(0),
			s.Background(s.Transparent),
			s.Font(func() string { return fonts().Stack(spot.Family, e.written.Get()+latin) }),
			s.FontSize(func() float32 { cam, _ := e.place(spot); return float32(spot.Size * cam.zoom) }),
			s.LineHeight(float32(spot.LineHeight)),
			s.TextAlign(align),
			s.TextColor(func() s.Color { return boarddraw.Shade(spot.Color, c.Theme().Dark) }),
		)
		field.OnKey(func(ev ui.KeyEvent) bool {
			if field.Composing() || ev.Key != ui.KeyEscape && (ev.Key != ui.KeyEnter || ev.Mods&ui.Cmd == 0) {
				return false
			}
			e.finishText()
			e.stage.Focus()
			return true
		})
		c.Post(func() {
			if e.typing.Peek() != spot {
				return
			}
			field.Focus()
			field.SetTextSelection(0, len([]rune(e.written.Peek())))
			field.OnFocus(func(on bool) {
				if !on && e.typing.Peek() == spot {
					e.finishText()
				}
			})
		})
	})
}
