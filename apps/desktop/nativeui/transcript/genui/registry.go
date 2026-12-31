package genui

import (
	"bytes"
	"encoding/json"
)

const (
	narrowWidth float32 = 160
	wideWidth   float32 = 260
)

type Renderer struct {
	minWidth float32
	parse    func(json.RawMessage) (parsed, error)
}

type parsed struct {
	refs   []string
	field  *Field
	reveal func(c Context, childID string)
	draw   func(Context)
}

type container interface{ refs() []string }

type checked interface{ check() error }

func Define[P any](minWidth float32, draw func(Context, P)) Renderer {
	return Renderer{minWidth: minWidth, parse: func(raw json.RawMessage) (parsed, error) {
		var props P
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&props); err != nil {
			return parsed{}, err
		}
		if c, ok := any(props).(checked); ok {
			if err := c.check(); err != nil {
				return parsed{}, err
			}
		}
		out := parsed{draw: func(c Context) { draw(c, props) }}
		if c, ok := any(props).(container); ok {
			out.refs = c.refs()
		}
		if in, ok := any(props).(input); ok {
			field := in.field()
			out.field = &field
		}
		if r, ok := any(props).(revealer); ok {
			out.reveal = r.reveal
		}
		return out, nil
	}}
}

func Builtins() map[string]Renderer {
	return map[string]Renderer{
		"text":   Define(narrowWidth, viewText),
		"stat":   Define(narrowWidth, viewStat),
		"table":  Define(wideWidth, viewTable),
		"chart":  Define(wideWidth, viewChart),
		"image":  Define(narrowWidth, viewImage),
		"svg":    Define(wideWidth, viewSVG),
		"row":    Define(wideWidth, viewRow),
		"group":  Define(wideWidth, viewGroup),
		"tabs":   Define(wideWidth, viewTabs),
		"choice": Define(narrowWidth, viewChoice),
		"input":  Define(narrowWidth, viewInput),
	}
}
