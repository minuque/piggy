package boardedit

import (
	"encoding/json"
	"maps"
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"sync/atomic"
	"time"
)

const (
	Rectangle = "rectangle"
	Diamond   = "diamond"
	Ellipse   = "ellipse"
	Arrow     = "arrow"
	Line      = "line"
	Text      = "text"
	Frame     = "frame"
	Freedraw  = "freedraw"
	Image     = "image"
)

var stamps atomic.Uint64

type Fields = map[string]any

type Element struct {
	ID    string
	Kind  string
	Stamp uint64

	fields Fields
	raw    atomic.Pointer[json.RawMessage]
}

type revision struct{ version, nonce float64 }

func newElement(fields Fields) *Element {
	id, _ := fields["id"].(string)
	kind, _ := fields["type"].(string)
	return &Element{ID: id, Kind: kind, Stamp: stamps.Add(1), fields: fields}
}

func (e *Element) with(changes Fields) *Element {
	fields := maps.Clone(e.fields)
	maps.Copy(fields, changes)
	return newElement(fields)
}

func (e *Element) bumped() *Element {
	return e.with(Fields{"version": e.num("version") + 1, "versionNonce": nonce(), "updated": float64(time.Now().UnixMilli())})
}

func (e *Element) revision() revision { return revision{e.num("version"), e.num("versionNonce")} }

func (e *Element) JSON() json.RawMessage {
	if known := e.raw.Load(); known != nil {
		return *known
	}
	made, _ := json.Marshal(e.fields)
	raw := json.RawMessage(made)
	e.raw.Store(&raw)
	return raw
}

func (e *Element) num(name string) float64 {
	v, _ := e.fields[name].(float64)
	return v
}

func (e *Element) Num(name string, fallback float64) float64 {
	if v, ok := e.fields[name].(float64); ok {
		return v
	}
	return fallback
}

func (e *Element) Str(name string) string {
	v, _ := e.fields[name].(string)
	return v
}

func (e *Element) Box() Box {
	return Box{e.num("x"), e.num("y"), e.num("width"), e.num("height")}
}

func (e *Element) Span() Box {
	points := e.Path()
	if len(points) == 0 {
		return e.Box()
	}
	return spanOf(points)
}

func (e *Element) Angle() float64 { return e.num("angle") }

func (e *Element) Linear() bool { return e.Kind == Arrow || e.Kind == Line }

func (e *Element) Holds() bool {
	return e.Kind == Rectangle || e.Kind == Diamond || e.Kind == Ellipse
}

func (e *Element) Bindable() bool {
	return e.Holds() || e.Kind == Text && e.container() == "" || e.Kind == Image || e.Kind == Frame
}

func (e *Element) Source() string {
	if v, ok := e.fields["originalText"].(string); ok {
		return v
	}
	return e.Str("text")
}

func (e *Element) container() string { return e.Str("containerId") }
func (e *Element) frame() string     { return e.Str("frameId") }

func (e *Element) groups() []string {
	list, _ := e.fields["groupIds"].([]any)
	out := make([]string, 0, len(list))
	for _, v := range list {
		if id, ok := v.(string); ok {
			out = append(out, id)
		}
	}
	return out
}

func (e *Element) binding(end string) string {
	link, _ := e.fields[end].(Fields)
	id, _ := link["elementId"].(string)
	return id
}

func (e *Element) bound() []any {
	list, _ := e.fields["boundElements"].([]any)
	return list
}

func boundID(entry any) (id, kind string) {
	link, _ := entry.(Fields)
	id, _ = link["id"].(string)
	kind, _ = link["type"].(string)
	return id, kind
}

func (e *Element) Path() []Point {
	list, _ := e.fields["points"].([]any)
	x, y := e.num("x"), e.num("y")
	out := make([]Point, 0, len(list))
	for _, v := range list {
		pair, _ := v.([]any)
		if len(pair) < 2 {
			continue
		}
		px, _ := pair[0].(float64)
		py, _ := pair[1].(float64)
		out = append(out, Point{x + px, y + py})
	}
	return out
}

func pathFields(points []Point) Fields {
	origin, span := points[0], spanOf(points)
	local := make([]any, len(points))
	for i, p := range points {
		local[i] = []any{round(p[0] - origin[0]), round(p[1] - origin[1])}
	}
	return Fields{"x": round(origin[0]), "y": round(origin[1]), "width": round(span.Width), "height": round(span.Height), "points": local}
}

func (e *Element) sameExcept(o *Element, ignored ...string) bool {
	if e == o {
		return true
	}
	if e == nil || o == nil {
		return false
	}
	for _, pair := range [][2]Fields{{e.fields, o.fields}, {o.fields, e.fields}} {
		for name, value := range pair[0] {
			if slices.Contains(ignored, name) {
				continue
			}
			if other, ok := pair[1][name]; !ok || !reflect.DeepEqual(value, other) {
				return false
			}
		}
	}
	return true
}

func (e *Element) same(o *Element) bool {
	return e.sameExcept(o, "version", "versionNonce", "updated", "index")
}

func (e *Element) LooksLike(o *Element) bool {
	return e.sameExcept(o, "version", "versionNonce", "updated", "index", "boundElements", "startBinding", "endBinding", "originalText")
}

func round(v float64) float64 { return math.Round(v*100) / 100 }

func nonce() float64 { return float64(rand.IntN(1<<31-1) + 1) }

const idLetters = "0123456789abcdefghijklmnopqrstuvwxyz"

func newID() string {
	id := make([]byte, 16)
	for i := range id {
		id[i] = idLetters[rand.IntN(len(idLetters))]
	}
	return string(id)
}

func indexKey(at int) string {
	const base = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	digits, room := 1, 62
	for at >= room {
		at -= room
		digits++
		room *= 62
	}
	key := make([]byte, digits)
	for i := digits - 1; i >= 0; i-- {
		key[i] = base[at%62]
		at /= 62
	}
	return string(rune('a'+digits-1)) + string(key)
}
