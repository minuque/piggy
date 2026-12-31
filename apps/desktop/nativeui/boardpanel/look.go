package boardpanel

import (
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boardedit"
)

type look struct {
	Stroke, Fill, FillStyle, Dash string
	Width, Size                   float64
}

var defaultLook = look{Stroke: strokes[0], Fill: fills[0], FillStyle: "solid", Dash: "solid", Width: widths[1], Size: boardedit.FontSize}

var (
	strokes = []string{"#1e1e1e", "#e03131", "#f08c00", "#2f9e44", "#1971c2", "#6741d9"}
	fills   = []string{"transparent", "#ffc9c9", "#ffec99", "#b2f2bb", "#a5d8ff", "#d0bfff"}
	widths  = []float64{1, 2, 4}
	sizes   = []float64{16, 20, 28, 36}
)

func (l look) fields(kind string) boardedit.Fields {
	out := boardedit.Fields{"strokeColor": l.Stroke}
	switch kind {
	case boardedit.Text:
		out["fontSize"] = l.Size
		return out
	case boardedit.Rectangle, boardedit.Diamond, boardedit.Ellipse:
		out["backgroundColor"], out["fillStyle"] = l.Fill, l.FillStyle
	}
	out["strokeWidth"], out["strokeStyle"] = l.Width, l.Dash
	return out
}

func lookOf(doc *boardedit.Doc, el *boardedit.Element, was look) look {
	text := el
	if el.Kind != boardedit.Text {
		text = doc.Label(el)
		was.Width, was.Dash = el.Num("strokeWidth", was.Width), el.Str("strokeStyle")
	}
	if el.Holds() {
		was.Fill, was.FillStyle = el.Str("backgroundColor"), el.Str("fillStyle")
	}
	if text != nil {
		was.Size = text.Num("fontSize", was.Size)
	}
	was.Stroke = el.Str("strokeColor")
	return was
}

type traits struct {
	stroke, fill, line, text bool
	link                     string
	now                      look
}

func traitsOf(kind string) traits {
	drawn := kind != boardedit.Frame && kind != boardedit.Image && kind != toolSelect
	closed := kind == boardedit.Rectangle || kind == boardedit.Diamond || kind == boardedit.Ellipse
	return traits{stroke: drawn, fill: closed, line: drawn && kind != boardedit.Text, text: kind == boardedit.Text}
}

func (s *State) traits() traits {
	editing, tool := s.Editing.Get(), s.tool.Get()
	now := s.look.Get()
	s.history.Get()
	picked := s.picked.Get()
	b := s.book(s.Session.Get())
	if b == nil {
		return traits{}
	}
	if editing && tool != toolSelect {
		out := traitsOf(tool)
		out.now = now
		return out
	}
	doc := b.doc()
	var out traits
	first := true
	if picked == nil || picked.sessionID != b.sessionID {
		return out
	}
	for _, id := range picked.ids {
		el := doc.Get(id)
		if el == nil {
			continue
		}
		if link := el.Str("link"); out.link == "" && webLink(link) {
			out.link = link
		}
		if !editing {
			continue
		}
		own := traitsOf(el.Kind)
		out.stroke, out.fill, out.line, out.text = out.stroke || own.stroke, out.fill || own.fill, out.line || own.line, out.text || own.text || doc.Label(el) != nil
		if first && own.stroke {
			out.now, first = lookOf(doc, el, now), false
		}
	}
	return out
}

func webLink(link string) bool {
	return strings.HasPrefix(link, "https://") || strings.HasPrefix(link, "http://")
}

func (s *State) pickTool(tool string) {
	s.Settle()
	s.tool.Set(tool)
	if tool != toolSelect {
		s.setSelection(s.Session.Peek(), []string{})
	}
}

func (s *State) restyle(fields boardedit.Fields) {
	s.Settle()
	next := s.look.Peek()
	for name, value := range fields {
		switch name {
		case "strokeColor":
			next.Stroke = value.(string)
		case "backgroundColor":
			next.Fill = value.(string)
		case "fillStyle":
			next.FillStyle = value.(string)
		case "strokeStyle":
			next.Dash = value.(string)
		case "strokeWidth":
			next.Width = value.(float64)
		case "fontSize":
			next.Size = value.(float64)
		}
	}
	s.look.Set(next)
	if ids := s.selectedIDs(s.Session.Peek()); len(ids) > 0 {
		s.change(func(e *boardedit.Edit) { e.Style(ids, fields) })
	}
}
