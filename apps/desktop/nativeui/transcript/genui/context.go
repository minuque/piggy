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
	Theme       *theme.ThemeState
	Renderers   map[string]Renderer
	Locals      *Store
	Markdown    func(key, text string)
	OpenImage   func(image kit.ImageRef, title string)
	OpenDiagram func(svg *ui.SVG, title string, origin ui.Rect)
	HoldPlace   func()
	Answering   *ui.Signal[string]
	Respond     func(callID string, outcome gateway.GenuiOutcome)
	Reply       func(key string, card *session.GenuiCard)
}

func NewHost(ts *theme.ThemeState) *Host {
	return &Host{Theme: ts, Renderers: Builtins(), Locals: NewStore(storeLimit), Answering: ui.NewSignal("")}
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
	n.box = ui.Box().Key(c.Key("el")).Style(style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true))
	n.box.Children(func() {
		if n.err != nil {
			viewPlaceholder(c)
			return
		}
		n.parsed.draw(c)
	})
}

func holdOnChange[T comparable](c Context, get func() T) {
	mounted := false
	ui.Watch(get, func(_, _ T) {
		if mounted {
			c.HoldPlace()
		}
		mounted = true
	})
}
