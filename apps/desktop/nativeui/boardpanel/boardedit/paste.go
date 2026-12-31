package boardedit

import (
	"encoding/json"
	"maps"
	"slices"
)

const clipboardType = "excalidraw/clipboard"

type Clip struct {
	Type     string                     `json:"type"`
	Elements []json.RawMessage          `json:"elements"`
	Files    map[string]json.RawMessage `json:"files,omitempty"`
}

func ReadClip(text string) (Clip, bool) {
	var clip Clip
	if json.Unmarshal([]byte(text), &clip) != nil || clip.Type != clipboardType && clip.Type != "excalidraw" || len(clip.Elements) == 0 {
		return Clip{}, false
	}
	return clip, true
}

func (d *Doc) Copy(ids []string, files map[string]json.RawMessage) Clip {
	taken := d.carried(ids)
	clip := Clip{Type: clipboardType, Files: map[string]json.RawMessage{}}
	for _, el := range d.items {
		if !taken[el.ID] {
			continue
		}
		clip.Elements = append(clip.Elements, el.JSON())
		if id := el.Str("fileId"); files[id] != nil {
			clip.Files[id] = files[id]
		}
	}
	return clip
}

func (e *Edit) Paste(clip Clip, place func(Box) Point) []string {
	raw, _ := json.Marshal(clip.Elements)
	incoming, err := Parse(raw, e.fit)
	if err != nil || len(incoming.items) == 0 {
		return nil
	}
	names := map[string]string{}
	fresh := func(old string) string {
		if names[old] == "" {
			names[old] = newID()
		}
		return names[old]
	}
	kept := func(id string) any {
		if incoming.Has(id) {
			return fresh(id)
		}
		return nil
	}
	span, _ := incoming.SpanOf(incoming.Roots())
	at := place(span)
	dx, dy := at[0]-span.X, at[1]-span.Y
	var roots []string
	for _, el := range incoming.items {
		groups := make([]any, 0)
		for _, group := range el.groups() {
			groups = append(groups, fresh("group:"+group))
		}
		bound := make([]any, 0)
		for _, entry := range el.bound() {
			if id, kind := boundID(entry); incoming.Has(id) {
				bound = append(bound, Fields{"type": kind, "id": fresh(id)})
			}
		}
		changes := Fields{
			"id": fresh(el.ID), "x": round(el.num("x") + dx), "y": round(el.num("y") + dy), "groupIds": groups, "boundElements": bound,
			"frameId": kept(el.frame()), "index": nil, "seed": nonce(), "version": 1.0, "versionNonce": nonce(),
		}
		if el.Kind == Text {
			changes["containerId"] = kept(el.container())
		}
		for _, end := range ends {
			if link, ok := el.fields[end].(Fields); ok {
				changes[end] = nil
				if target := kept(el.binding(end)); target != nil {
					moved := maps.Clone(link)
					moved["elementId"] = target
					changes[end] = moved
				}
			}
		}
		e.append(el.with(changes))
		if incoming.Root(el.ID) == el.ID {
			roots = append(roots, fresh(el.ID))
		}
	}
	return roots
}

func (e *Edit) AddImage(file string, box Box) string {
	return e.make(Image, box, Fields{"fileId": file, "status": "saved", "scale": []any{1.0, 1.0}, "crop": nil, "strokeColor": "transparent"}, "").ID
}

func (e *Edit) AddStroke(points []Point, pressures []float64, simulate bool, style Fields) string {
	fields := maps.Clone(style)
	if fields == nil {
		fields = Fields{}
	}
	maps.Copy(fields, pathFields(points))
	weights := make([]any, len(pressures))
	for i, p := range pressures {
		weights[i] = p
	}
	maps.Copy(fields, Fields{"pressures": weights, "simulatePressure": simulate, "lastCommittedPoint": nil})
	return e.make(Freedraw, Box{fields["x"].(float64), fields["y"].(float64), fields["width"].(float64), fields["height"].(float64)}, fields, "").ID
}

func (d *Doc) Around(moved map[string]bool) (near *Doc, followers map[string]bool) {
	followers = map[string]bool{}
	wanted := map[string]bool{}
	for _, el := range d.items {
		from, to := el.binding(ends[0]), el.binding(ends[1])
		if !el.Linear() || moved[el.ID] || !moved[from] && !moved[to] {
			continue
		}
		followers[el.ID], wanted[el.ID], wanted[from], wanted[to] = true, true, true, true
		if label := d.Label(el); label != nil {
			followers[label.ID], wanted[label.ID] = true, true
		}
	}
	return d.Subset(wanted), followers
}

func (d *Doc) Subset(ids map[string]bool) *Doc {
	part := &Doc{fit: d.fit}
	for _, el := range d.items {
		if ids[el.ID] {
			part.items = append(part.items, el)
		}
	}
	part.reindex()
	return part
}

func (d *Doc) Following(moved map[string]bool, dx, dy float64) *Doc {
	return d.Edit(func(e *Edit) {
		for _, el := range slices.Clone(e.items) {
			if moved[el.ID] {
				e.set(el.ID, Fields{"x": el.num("x") + dx, "y": el.num("y") + dy})
			}
		}
		e.follow(moved)
	})
}
