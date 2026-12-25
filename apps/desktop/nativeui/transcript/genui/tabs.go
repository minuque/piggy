package genui

import (
	"errors"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type tabProps struct {
	Label    string   `json:"label"`
	ChildIDs []string `json:"children"`
}

type tabsProps struct {
	Tabs []tabProps `json:"tabs"`
}

func (p tabsProps) refs() []string {
	var ids []string
	for _, tab := range p.Tabs {
		ids = append(ids, tab.ChildIDs...)
	}
	return ids
}

func (p tabsProps) check() error {
	if len(p.Tabs) == 0 {
		return errors.New("tabs is empty")
	}
	return nil
}

func (p tabsProps) reveal(c Context, childID string) {
	if i := slices.IndexFunc(p.Tabs, func(t tabProps) bool { return slices.Contains(t.ChildIDs, childID) }); i >= 0 {
		selectedTab(c).Set(i)
	}
}

func selectedTab(c Context) *ui.Signal[int] {
	return Local(c, "tab", func() *ui.Signal[int] { return ui.NewSignal(0) })
}

func viewTabs(c Context, p tabsProps) {
	selected := selectedTab(c)
	holdOnChange(c, selected.Get)
	labels := make([]string, len(p.Tabs))
	panels := make([]func(), len(p.Tabs))
	for i, tab := range p.Tabs {
		labels[i] = tab.Label
		panels[i] = func() { c.Children(tab.ChildIDs) }
	}
	ui.Column().Style(style.Width(style.Fill), style.Gap(theme.Space3)).Children(func() {
		ui.Tabs(selected, labels...).Style(
			style.Width(style.Fill),
			style.Wrap(true),
			theme.Text(theme.TextMD),
			style.BorderWidth(0, 0, 1, 0),
			style.BorderColor(theme.BorderSubtle),
		)
		ui.TabPanels(selected, panels...).Style(style.Width(style.Fill), style.Gap(theme.Space4))
	})
}
