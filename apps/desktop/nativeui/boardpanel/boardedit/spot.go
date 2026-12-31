package boardedit

import (
	"math"
	"slices"
)

const (
	frameNameSize = 14
	labelReach    = 0.7
)

type Spot struct {
	Root, Shown string
	Text        string
	Color       string
	Align       string
	Family      int
	Size        float64
	LineHeight  float64
	Room        float64
	Box         Box
	Middle      bool
}

func Fresh() Fields { return Fields{"id": newID(), "seed": nonce()} }

func NewSpot(at Point, color string, size float64) Spot {
	return Spot{Color: color, Family: fontFamily, Size: size, LineHeight: lineHeight, Align: "left", Box: Box{X: at[0], Y: at[1] - size*lineHeight/2}}
}

func (d *Doc) Spot(id string) (Spot, bool) {
	el := d.Get(d.Root(id))
	if el == nil {
		return Spot{}, false
	}
	spot := Spot{Root: el.ID, Color: el.Str("strokeColor"), Family: fontFamily, Size: FontSize, LineHeight: lineHeight, Align: "left", Box: el.Box()}
	text := el
	switch {
	case el.Kind == Text:
	case el.Kind == Frame:
		spot.Text, spot.Color, spot.Size = el.Str("name"), strokeColor, frameNameSize
		spot.Box.Y -= spot.Size * lineHeight
		return spot, true
	case el.Holds() || el.Linear():
		text = d.Label(el)
		spot.Middle, spot.Align = true, "center"
	default:
		return Spot{}, false
	}
	if text != nil {
		spot.Shown, spot.Text, spot.Color = text.ID, text.Source(), text.Str("strokeColor")
		spot.Family, spot.Size, spot.LineHeight = int(text.Num("fontFamily", fontFamily)), text.Num("fontSize", FontSize), text.Num("lineHeight", lineHeight)
	}
	switch {
	case el.Linear():
		spot.Room = lineRoom(el, spot.Size)
		at := midpoint(el.Path())
		spot.Box = Box{X: at[0], Y: at[1]}
	case spot.Middle:
		spot.Room = labelRoom(el.Kind, el.num("width"))
	default:
		if align := el.Str("textAlign"); align != "" {
			spot.Align = align
		}
		if auto, ok := el.fields["autoResize"].(bool); ok && !auto {
			spot.Room = el.num("width")
		}
	}
	return spot, true
}

func lineRoom(el *Element, size float64) float64 {
	span := el.Span()
	return max(math.Hypot(span.Width, span.Height)*labelReach, size*6)
}

func (d *Doc) TargetAt(at Point, except string) string {
	found, smallest := "", math.Inf(1)
	for _, el := range slices.Backward(d.items) {
		if el.Kind == Frame || !el.Bindable() || el.ID == except {
			continue
		}
		box := el.Box()
		if area := box.Width * box.Height; box.Contains(turn(at, box.Center(), -el.Angle())) && area < smallest {
			found, smallest = el.ID, area
		}
	}
	return found
}

func (d *Doc) FileIDs() map[string]bool {
	ids := map[string]bool{}
	for _, el := range d.items {
		if id := el.Str("fileId"); id != "" {
			ids[id] = true
		}
	}
	return ids
}
