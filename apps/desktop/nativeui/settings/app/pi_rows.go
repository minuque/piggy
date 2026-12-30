package app

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type inputSpec struct {
	field       string
	key         string
	label       string
	placeholder string
	suffix      string
}

func savedMark(d *piDraft) {
	ui.Show(d.Saved.Get, func() {
		ui.Row().Style(s.Gap(theme.Space1), s.Align(s.Center)).Children(func() {
			theme.StaticIcon("check", theme.IconMD, s.Palette.Success).Style(theme.TextIcon(theme.TextSM))
			ui.Text(locales.SettingsSaved()).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.Success))
		})
	})
}

func piInput(st *State, hub *session.Hub, p *piStore, spec inputSpec) {
	d := p.draft(spec.field)
	commit := func() { st.commitPiField(hub, p, spec.field) }
	savedMark(d)
	active := ui.Current().WindowActive()
	ui.Box().Style(s.Width(shared.ControlWidth), s.Position(s.Relative)).Children(func() {
		inp := kit.TextInput(d.Text).Placeholder(spec.placeholder).OnSubmit(commit)
		inp.Key(spec.key).Label(spec.label).Style(s.Width(s.Fill), s.Height(theme.ControlLG))
		if spec.suffix != "" {
			inp.Style(s.Padding(0, theme.Space7+theme.Space6, 0, theme.Space3))
		}
		inp.OnFocus(func(on bool) {
			if !on && active.Peek() {
				commit()
			}
		})
		if spec.suffix != "" {
			ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Right(theme.Space3), s.Align(s.Center)).Children(func() {
				ui.Text(spec.suffix).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.TextMuted))
			})
		}
	})
}

func switchControl(key, label string, value bool, onChange func(bool)) {
	on := ui.NewSignal(value)
	ui.Switch(on, "").Key(key).Label(label).OnChange(func() { onChange(on.Peek()) })
}

type choice struct {
	value string
	label string
}

func selectControl(key, label string, choices []choice, current string, width float32, onPick func(string)) {
	labels := make([]string, len(choices))
	for i, c := range choices {
		labels[i] = c.label
	}
	at := max(slices.IndexFunc(choices, func(c choice) bool { return c.value == current }), 0)
	selected := ui.NewSignal(labels[at])
	kit.Select(selected, labels).Key(key).Label(label).Style(s.Width(width), s.Height(theme.ControlLG)).OnChange(func() {
		if i := slices.Index(labels, selected.Peek()); i >= 0 {
			onPick(choices[i].value)
		}
	})
}
