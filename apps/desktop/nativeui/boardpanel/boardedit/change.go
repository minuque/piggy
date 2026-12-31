package boardedit

import (
	"cmp"
	"maps"
	"slices"
	"strings"
	"time"
)

const (
	fontFamily  = 5
	FontSize    = 20
	strokeColor = "#1e1e1e"
	frameColor  = "#bbb"
	fontMin     = 4
)

var ends = [2]string{"startBinding", "endBinding"}

func (e *Edit) Move(ids []string, dx, dy float64) {
	moved := e.carried(ids)
	for id := range moved {
		el := e.Get(id)
		if el.Kind == Arrow {
			for _, end := range ends {
				if target := el.binding(end); target != "" && !moved[target] {
					e.unbind(id, end)
				}
			}
		}
		e.set(id, Fields{"x": round(el.num("x") + dx), "y": round(el.num("y") + dy)})
	}
	e.follow(moved)
}

func (d *Doc) Carried(ids []string) map[string]bool { return d.carried(ids) }

func (d *Doc) carried(ids []string) map[string]bool {
	moved := map[string]bool{}
	take := func(el *Element) {
		if el == nil {
			return
		}
		moved[el.ID] = true
		if label := d.Label(el); label != nil {
			moved[label.ID] = true
		}
	}
	for _, id := range ids {
		el := d.Get(id)
		take(el)
		if el != nil && el.Kind == Frame {
			for _, item := range d.items {
				if item.frame() == id {
					take(item)
				}
			}
		}
	}
	for _, el := range d.items {
		from, to := el.binding(ends[0]), el.binding(ends[1])
		if el.Kind == Arrow && from != "" && to != "" && moved[from] && moved[to] {
			take(el)
		}
	}
	return moved
}

func (e *Edit) follow(moved map[string]bool) {
	for _, el := range slices.Clone(e.items) {
		if !el.Linear() || moved[el.ID] {
			continue
		}
		if moved[el.binding(ends[0])] || moved[el.binding(ends[1])] {
			e.route(el.ID)
		}
	}
}

func (e *Edit) route(id string) {
	el := e.Get(id)
	path := el.Path()
	if len(path) < 2 {
		return
	}
	from, to := e.Get(el.binding(ends[0])), e.Get(el.binding(ends[1]))
	start, end := path[0], path[len(path)-1]
	elbowed, _ := el.fields["elbowed"].(bool)
	inner := path[1 : len(path)-1]
	switch {
	case from != nil && from == to:
		if len(inner) == 0 {
			path = selfLoop(from.Box())
		}
	case elbowed:
		head, tail := path[1], path[len(path)-2]
		if from != nil {
			start = edgePoint(from, head)
		}
		if to != nil {
			end = edgePoint(to, tail)
		}
		path = bend(path, start, end)
	default:
		head, tail := start, end
		if from != nil {
			head = from.Box().Center()
		}
		if to != nil {
			tail = to.Box().Center()
		}
		if len(inner) > 0 {
			head, tail = inner[len(inner)-1], inner[0]
		}
		if from != nil {
			start = edgePoint(from, tail)
		}
		if to != nil {
			end = edgePoint(to, head)
		}
		path = slices.Concat([]Point{start}, inner, []Point{end})
	}
	e.setPath(id, path)
}

func (e *Edit) setPath(id string, path []Point) {
	fields := pathFields(path)
	if _, ok := e.Get(id).fields["fixedSegments"]; ok {
		fields["fixedSegments"] = nil
	}
	e.set(id, fields)
	if label := e.Label(e.Get(id)); label != nil {
		e.centerLabel(id, label.ID)
	}
}

func (e *Edit) unbind(id, end string) {
	el := e.Get(id)
	target := el.binding(end)
	e.set(id, Fields{end: nil})
	if target != "" && e.Get(id).binding(ends[0]) != target && e.Get(id).binding(ends[1]) != target {
		if shape := e.Get(target); shape != nil {
			e.set(target, Fields{"boundElements": slices.DeleteFunc(slices.Clone(shape.bound()), func(entry any) bool { other, _ := boundID(entry); return other == id })})
		}
	}
}

func (e *Edit) link(shape, id, kind string) {
	bound := e.Get(shape).bound()
	if slices.ContainsFunc(bound, func(entry any) bool { other, _ := boundID(entry); return other == id }) {
		return
	}
	e.set(shape, Fields{"boundElements": append(slices.Clone(bound), Fields{"type": kind, "id": id})})
}

func (e *Edit) SetEnd(id string, last bool, at Point, target string) {
	el := e.Get(id)
	path := el.Path()
	if len(path) < 2 {
		return
	}
	end, spot := ends[0], 0
	if last {
		end, spot = ends[1], len(path)-1
	}
	path[spot] = at
	e.unbind(id, end)
	if elbowed, _ := el.fields["elbowed"].(bool); elbowed {
		path = bend(path, path[0], path[len(path)-1])
	}
	e.setPath(id, path)
	if shape := e.Get(target); el.Kind == Arrow && shape != nil && shape.Bindable() {
		e.set(id, Fields{end: Fields{"elementId": target, "focus": 0.0, "gap": float64(arrowGap)}})
		e.link(target, id, Arrow)
	}
	e.route(id)
}

func (e *Edit) SetPoint(id string, at int, to Point) {
	path := e.Get(id).Path()
	if at > 0 && at < len(path)-1 {
		path[at] = to
		e.setPath(id, path)
		e.route(id)
	}
}

func (e *Edit) Resize(ids []string, from, to Box, sideways bool) {
	scale := func(size, was float64) float64 {
		if was == 0 {
			return 1
		}
		return size / was
	}
	sx, sy := scale(to.Width, from.Width), scale(to.Height, from.Height)
	place := func(p Point) Point { return Point{to.X + (p[0]-from.X)*sx, to.Y + (p[1]-from.Y)*sy} }
	touched := map[string]bool{}
	for _, id := range ids {
		el := e.Get(id)
		if el == nil {
			continue
		}
		touched[id] = true
		if path := el.Path(); len(path) > 0 {
			for i := range path {
				path[i] = place(path[i])
			}
			e.setPath(id, path)
			if el.binding(ends[0]) != "" || el.binding(ends[1]) != "" {
				e.route(id)
			}
			continue
		}
		box := el.Box()
		at := place(Point{box.X, box.Y})
		if el.Kind == Text {
			if sideways {
				e.set(id, Fields{"x": round(at[0]), "width": round(max(box.Width*sx, el.Num("fontSize", FontSize))), "autoResize": false})
			} else {
				e.set(id, Fields{"x": round(at[0]), "y": round(at[1]), "width": round(box.Width * sx), "fontSize": max(round(el.Num("fontSize", FontSize)*sy), fontMin)})
			}
			e.fitText(id)
			continue
		}
		e.set(id, Fields{"x": round(at[0]), "y": round(at[1]), "width": round(box.Width * sx), "height": round(box.Height * sy)})
		if label := e.Label(el); label != nil {
			e.fitLabel(id, label.ID)
		}
	}
	e.follow(touched)
}

func (e *Edit) measured(el *Element, room float64) (string, float64, float64) {
	return e.fit(el.Source(), int(el.Num("fontFamily", fontFamily)), el.Num("fontSize", FontSize), el.Num("lineHeight", lineHeight), room)
}

func (e *Edit) fitText(id string) {
	el := e.Get(id)
	room := 0.0
	if auto, ok := el.fields["autoResize"].(bool); ok && !auto {
		room = el.num("width")
	}
	text, width, height := e.measured(el, room)
	fields := Fields{"text": text, "height": round(height)}
	if room == 0 {
		fields["width"] = round(width)
	}
	e.set(id, fields)
}

func (e *Edit) fitLabel(id, label string) {
	el, text := e.Get(id), e.Get(label)
	size := text.Num("fontSize", FontSize)
	room := labelRoom(el.Kind, el.num("width"))
	if el.Linear() {
		room = lineRoom(el, size)
	}
	wrapped, width, height := e.measured(text, room)
	e.set(label, Fields{"text": wrapped, "width": round(width), "height": round(height)})
	if need := containerSpan(el.Kind, height); !el.Linear() && need > el.num("height") {
		e.set(id, Fields{"height": need})
	}
	e.centerLabel(id, label)
}

func (e *Edit) centerLabel(id, label string) {
	el, box := e.Get(id), e.Get(label).Box()
	center := el.Box().Center()
	if path := el.Path(); len(path) > 0 {
		center = midpoint(path)
	}
	e.set(label, Fields{"x": round(center[0] - box.Width/2), "y": round(center[1] - box.Height/2)})
}

func (e *Edit) SetText(id, text string) {
	id = e.Root(id)
	el := e.Get(id)
	if el == nil {
		return
	}
	text = strings.TrimRight(strings.ReplaceAll(text, "\r\n", "\n"), " \t\n")
	if el.Kind == Text {
		if text == "" {
			e.Remove([]string{id})
			return
		}
		e.set(id, Fields{"originalText": text})
		e.fitText(id)
		e.follow(map[string]bool{id: true})
		return
	}
	if el.Kind == Frame {
		e.set(id, Fields{"name": text})
		return
	}
	label := e.Label(el)
	switch {
	case text == "" && label != nil:
		e.Remove([]string{label.ID})
	case text == "":
	case label != nil:
		e.set(label.ID, Fields{"originalText": text})
		e.fitLabel(id, label.ID)
		e.follow(map[string]bool{id: true})
	default:
		groups, _ := el.fields["groupIds"].([]any)
		made := e.make(Text, Box{Width: 1, Height: 1}, Fields{"strokeColor": el.Str("strokeColor"), "containerId": id, "verticalAlign": "middle", "textAlign": "center", "frameId": el.fields["frameId"], "groupIds": groups}, text)
		e.link(id, made.ID, Text)
		e.fitLabel(id, made.ID)
		e.follow(map[string]bool{id: true})
	}
}

func (e *Edit) make(kind string, box Box, fields Fields, text string) *Element {
	all := Fields{
		"id": newID(), "type": kind, "x": round(box.X), "y": round(box.Y), "width": round(box.Width), "height": round(box.Height),
		"angle": 0.0, "strokeColor": strokeColor, "backgroundColor": "transparent", "fillStyle": "solid", "strokeWidth": 2.0, "strokeStyle": "solid",
		"roughness": 1.0, "opacity": 100.0, "groupIds": []any{}, "frameId": nil, "index": nil, "roundness": nil, "seed": nonce(),
		"version": 1.0, "versionNonce": nonce(), "isDeleted": false, "boundElements": []any{}, "updated": float64(time.Now().UnixMilli()), "link": nil, "locked": false,
	}
	switch kind {
	case Rectangle:
		all["roundness"] = Fields{"type": 3.0}
	case Diamond:
		all["roundness"] = Fields{"type": 2.0}
	case Frame:
		all["strokeColor"], all["name"] = frameColor, nil
	case Text:
		maps.Copy(all, Fields{"text": text, "originalText": text, "fontSize": float64(FontSize), "fontFamily": float64(fontFamily), "textAlign": "left", "verticalAlign": "top", "containerId": nil, "autoResize": true, "lineHeight": lineHeight})
	case Arrow, Line:
		maps.Copy(all, Fields{"points": []any{}, "lastCommittedPoint": nil, "startBinding": nil, "endBinding": nil, "startArrowhead": nil, "endArrowhead": nil})
		if kind == Arrow {
			all["endArrowhead"], all["elbowed"] = "arrow", false
		}
	}
	maps.Copy(all, fields)
	el := newElement(all)
	e.append(el)
	return el
}

func (e *Edit) AddShape(kind string, box Box, style Fields) string {
	if kind == Frame {
		style = Fields{"id": cmp.Or(style["id"], any(newID()))}
	}
	id := e.make(kind, box, style, "").ID
	if kind == Frame {
		for _, inside := range e.Within(box) {
			if el := e.Get(inside); el.Kind != Frame {
				e.enframe(inside, id)
			}
		}
	}
	return id
}

func (e *Edit) AddLine(kind string, from, to Point, source, target string, style Fields) string {
	id := e.make(kind, Box{}, style, "").ID
	e.set(id, pathFields([]Point{from, to}))
	e.SetEnd(id, false, from, source)
	e.SetEnd(id, true, to, target)
	return id
}

func (e *Edit) AddText(at Point, text string, style Fields) string {
	id := e.make(Text, Box{X: at[0], Y: at[1]}, style, text).ID
	e.fitText(id)
	return id
}

func (e *Edit) enframe(id, frame string) {
	var value any
	if frame != "" {
		value = frame
	}
	el := e.Get(id)
	if el.frame() != frame {
		e.set(id, Fields{"frameId": value})
	}
	if label := e.Label(el); label != nil && label.frame() != frame {
		e.set(label.ID, Fields{"frameId": value})
	}
}

func (e *Edit) Settle(ids []string) {
	for _, id := range ids {
		el := e.Get(id)
		if el == nil || el.Kind == Frame {
			continue
		}
		center := el.Span().Center()
		home := ""
		for _, item := range e.items {
			if item.Kind == Frame && item.Box().Contains(center) {
				home = item.ID
			}
		}
		if parent := el.frame(); parent != "" && slices.Contains(ids, parent) {
			continue
		}
		e.enframe(id, home)
	}
}

func (e *Edit) Remove(ids []string) {
	gone := map[string]bool{}
	for _, id := range ids {
		if el := e.Get(id); el != nil {
			gone[id] = true
			if label := e.Label(el); label != nil {
				gone[label.ID] = true
			}
		}
	}
	e.drop(gone)
	e.repair()
}

func (e *Edit) Style(ids []string, fields Fields) {
	for _, id := range ids {
		el := e.Get(id)
		if el == nil {
			continue
		}
		own, text := maps.Clone(fields), Fields{}
		for _, name := range []string{"strokeColor", "fontSize"} {
			if v, ok := own[name]; ok {
				text[name] = v
			}
		}
		if el.Kind == Text {
			own = text
		}
		if el.Kind != Text {
			delete(own, "fontSize")
		}
		if el.Kind != Frame && len(own) > 0 {
			e.set(id, own)
		}
		label := e.Label(el)
		if label != nil && len(text) > 0 {
			e.set(label.ID, text)
		}
		if _, sized := text["fontSize"]; sized {
			switch {
			case el.Kind == Text:
				e.fitText(id)
			case label != nil:
				e.fitLabel(id, label.ID)
			}
			e.follow(map[string]bool{id: true})
		}
	}
}
