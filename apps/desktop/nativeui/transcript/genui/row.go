package genui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type rowProps struct {
	ChildIDs []string `json:"children"`
}

func (p rowProps) refs() []string { return p.ChildIDs }

func viewRow(c Context, p rowProps) {
	ui.Box().Style(
		style.Width(style.Fill),
		style.Columns(style.RepeatAutoFit(style.Fr(1).Min(c.childMinWidth(p.ChildIDs)))),
		style.Gap(theme.Space4),
		style.Align(style.Start),
	).Children(func() { c.Children(p.ChildIDs) })
}
