package genui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type groupProps struct {
	Title    string   `json:"title"`
	ChildIDs []string `json:"children"`
}

func (p groupProps) refs() []string { return p.ChildIDs }

func viewGroup(c Context, p groupProps) {
	el := ui.Column().Role(ui.RoleGroup).Style(style.Width(style.Fill), style.Gap(theme.Space3))
	if p.Title != "" {
		el.Label(p.Title)
	}
	el.Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space1)).Children(func() {
			if p.Title != "" {
				ui.Text(p.Title).Role(ui.RoleHeading).Style(theme.Text(theme.TextMD), style.FontWeight(theme.WeightSemibold))
			}
			ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(theme.BorderSubtle))
		})
		c.Children(p.ChildIDs)
	})
}
