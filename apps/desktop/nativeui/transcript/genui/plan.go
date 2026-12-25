package genui

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type node struct {
	element  gateway.GenuiElement
	minWidth float32
	parsed   parsed
	err      error
	box      ui.Element
	control  ui.Element
}

type plan struct {
	nodes  map[string]*node
	parent map[string]string
	roots  []string
	inputs []string
}

func newPlan(elements []gateway.GenuiElement, renderers map[string]Renderer) *plan {
	p := &plan{nodes: make(map[string]*node, len(elements)), parent: make(map[string]string)}
	for _, el := range elements {
		n := &node{element: el, minWidth: narrowWidth}
		if r, ok := renderers[el.Type]; !ok {
			n.err = errUnknownType
		} else {
			n.minWidth = r.minWidth
			n.parsed, n.err = r.parse(el.Raw)
		}
		p.nodes[el.ID] = n
		if n.parsed.field != nil {
			p.inputs = append(p.inputs, el.ID)
		}
	}
	for _, el := range elements {
		for _, ref := range p.nodes[el.ID].parsed.refs {
			if _, taken := p.parent[ref]; !taken && p.nodes[ref] != nil && !p.within(el.ID, ref) {
				p.parent[ref] = el.ID
			}
		}
	}
	for _, el := range elements {
		if _, nested := p.parent[el.ID]; !nested {
			p.roots = append(p.roots, el.ID)
		}
	}
	return p
}

func (p *plan) within(id, ancestor string) bool {
	for {
		if id == ancestor {
			return true
		}
		up, ok := p.parent[id]
		if !ok {
			return false
		}
		id = up
	}
}
