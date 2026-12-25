package genui

import (
	"reflect"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const missingShown = 3

type Field struct {
	Label    string
	Required bool
}

type input interface{ field() Field }

type revealer interface {
	reveal(c Context, childID string)
}

func (c Context) draft() *ui.Signal[*gateway.GenuiValue] {
	return Local(c, "value", func() *ui.Signal[*gateway.GenuiValue] {
		return ui.NewSignalFunc[*gateway.GenuiValue](nil, func(a, b *gateway.GenuiValue) bool { return reflect.DeepEqual(a, b) })
	})
}

func (c Context) Waiting() bool {
	return c.State() == session.GenuiWaiting
}

func (c Context) Editable() bool {
	return c.Waiting() && c.Answering.Get() != c.CallID
}

func (c Context) Value() (gateway.GenuiValue, bool) {
	card := c.card()
	switch {
	case card.State == session.GenuiWaiting:
		if v := c.draft().Get(); v != nil {
			return *v, true
		}
	case card.State == session.GenuiSubmitted && card.Outcome != nil:
		v, ok := card.Outcome.Values[c.Element.ID]
		return v, ok
	}
	return gateway.GenuiValue{}, false
}

func (c Context) SetValue(v gateway.GenuiValue) {
	c.draft().Set(&v)
}

func (c Context) ClearValue() {
	c.draft().Set(nil)
}

func (c Context) Control(el ui.Element) {
	c.plan.nodes[c.Element.ID].control = el
}

func (c Context) at(id string) Context {
	c.Element = c.plan.nodes[id].element
	return c
}

func (c Context) missing() []string {
	var ids []string
	for _, id := range c.plan.inputs {
		if c.plan.nodes[id].parsed.field.Required {
			if _, ok := c.at(id).Value(); !ok {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

func (c Context) reveal(id string) {
	child := id
	for up, ok := c.plan.parent[child]; ok; up, ok = c.plan.parent[child] {
		if show := c.plan.nodes[up].parsed.reveal; show != nil {
			show(c.at(up), child)
		}
		child = up
	}
	c.HoldPlace()
	ui.Flush()
	if n := c.plan.nodes[id]; n.control.Valid() {
		n.control.Focus()
		n.box.ScrollIntoView(ui.ScrollIntoViewOptions{Align: style.Center})
	}
}

func (c Context) submit() {
	if !ui.Untrack(c.Editable) || len(ui.Untrack(c.missing)) > 0 {
		return
	}
	values := make(map[string]gateway.GenuiValue)
	for _, id := range c.plan.inputs {
		if v := c.at(id).draft().Peek(); v != nil {
			values[id] = *v
		}
	}
	c.Respond(c.CallID, gateway.GenuiOutcome{Status: gateway.GenuiSubmitted, Values: values})
}

func viewActions(c Context, submitLabel string) {
	if submitLabel == "" {
		submitLabel = locales.CommonSubmit()
	}
	missing := ui.NewMemoFunc(c.missing, slices.Equal)
	ui.Show(c.Waiting, func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Gap(theme.Space2),
			style.Align(style.Center),
			style.Justify(style.End),
			style.Wrap(true),
		).Children(func() {
			ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Gap(theme.Space1), style.Align(style.Center), style.Wrap(true)).Children(func() {
				ui.Dynamic(func() { viewMissing(c, missing.Get()) })
			})
			ui.Row().Style(style.Gap(theme.Space2), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				kit.SmallButton(kit.ButtonSecondary, locales.BoardSkip()).Key(c.Key("skip")).
					Disabled(func() bool { return !c.Editable() }).
					OnClick(func() {
						if ui.Untrack(c.Editable) {
							c.Respond(c.CallID, gateway.GenuiOutcome{Status: gateway.GenuiDeclined})
						}
					})
				kit.SmallButton(kit.ButtonPrimary, submitLabel).Key(c.Key("submit")).
					Disabled(func() bool { return !c.Editable() || len(missing.Get()) > 0 }).
					OnClick(c.submit)
			})
		})
	})
}

func viewMissing(c Context, ids []string) {
	if len(ids) == 0 {
		return
	}
	ui.Text(locales.GenuiMissing(len(ids))).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted), style.NoShrink(true))
	for _, id := range ids[:min(len(ids), missingShown)] {
		label := c.plan.nodes[id].parsed.field.Label
		kit.SmallGhostButton(label).Key(c.Key("missing:" + id)).
			Label(locales.GenuiGoFill(label)).
			Style(style.TextColor(style.Palette.Text)).
			Disabled(func() bool { return !c.Editable() }).
			OnClick(func() { c.reveal(id) })
	}
}
