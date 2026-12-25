package genui

import (
	"path/filepath"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type Host struct {
	Theme     *theme.ThemeState
	Renderers map[string]Renderer
	Locals    *Store
	Images    *kit.ImageStore
	Markdown  func(key, text string)
	OpenImage func(src ui.ImageSource, title string)
	HoldPlace func()
}

func NewHost(ts *theme.ThemeState, images *kit.ImageStore) *Host {
	return &Host{Theme: ts, Renderers: Builtins(), Locals: NewStore(storeLimit), Images: images}
}

type Context struct {
	*Host
	CallID  string
	Element gateway.GenuiElement
	card    func() *session.GenuiCard
	plan    *plan
}

func (c Context) Key(name string) string {
	return "genui:" + c.CallID + ":" + c.Element.ID + ":" + name
}

func (c Context) State() session.GenuiState {
	return c.card().State
}

func (c Context) Value() (gateway.GenuiValue, bool) {
	card := c.card()
	if card.State != session.GenuiSubmitted || card.Outcome == nil {
		return gateway.GenuiValue{}, false
	}
	v, ok := card.Outcome.Values[c.Element.ID]
	return v, ok
}

func (c Context) MediaPath(source gateway.GenuiMediaSource) (string, bool) {
	return source.Path, source.Kind == "file" && filepath.IsAbs(source.Path)
}

func (c Context) Children(ids []string) {
	for _, id := range ids {
		if c.plan.parent[id] == c.Element.ID {
			c.child(id)
		}
	}
}

func (c Context) childMinWidth(ids []string) float32 {
	width := narrowWidth
	for _, id := range ids {
		if n := c.plan.nodes[id]; n != nil {
			width = max(width, n.minWidth)
		}
	}
	return width
}

func (c Context) child(id string) {
	n := c.plan.nodes[id]
	c.Element = n.element
	ui.Box().Key(c.Key("el")).Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true)).Children(func() {
		if n.err != nil {
			viewPlaceholder(c)
			return
		}
		n.parsed.draw(c)
	})
}
