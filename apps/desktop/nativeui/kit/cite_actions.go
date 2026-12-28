package kit

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type CiteDest struct {
	Side   bool
	Target string
}

type SideTarget struct {
	ID    string
	Title string
}

type SideCite struct {
	Available func() bool
	Targets   func() []SideTarget
	NewTarget string
}

func (h SideCite) ready() bool { return h.Available != nil && h.Available() }

type CiteSpec struct {
	ChatKey   string
	SideKey   string
	ChatLabel string
	Side      SideCite
	Cite      func(CiteDest)
	Height    float32
	Flat      bool
	Drags     *CiteDrags
	Drag      func() *CiteDrag
}

func CiteActions(spec CiteSpec) {
	ui.Row().Style(style.Gap(theme.Space1), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		label := spec.ChatLabel
		if label == "" {
			label = locales.CiteChat()
		}
		spec.Drags.Source(citeButton(spec.ChatKey, "message-square-plus", label, locales.CiteChat(), spec.Height, spec.Flat, func() {
			spec.Cite(CiteDest{})
		}), theme.RadiusSM, spec.Drag)
		sideCiteButton(spec.SideKey, locales.SideChat(), spec.Side, spec.Height, spec.Flat, func(target string) {
			spec.Cite(CiteDest{Side: true, Target: target})
		})
	})
}

func SideCiteButton(key, label string, host SideCite, pick func(target string)) {
	sideCiteButton(key, label, host, 0, true, pick)
}

func SideCiteIconButton(key, label string, host SideCite, pick func(target string)) {
	sideCiteGroup(key, host, 0, pick, func() {
		theme.SmallStaticIconButton("message-square-share", label).Key(key).OnClick(func() { pick("") })
	})
}

func sideCiteButton(key, label string, host SideCite, height float32, flat bool, pick func(target string)) {
	sideCiteGroup(key, host, height, pick, func() {
		citeButton(key, "message-square-share", label, label, height, flat, func() { pick("") })
	})
}

func sideCiteGroup(key string, host SideCite, height float32, pick func(target string), primary func()) {
	ui.Dynamic(func() {
		if !host.ready() {
			return
		}
		ui.Row().Style(style.Gap(theme.SpaceHalf), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			primary()
			var targets []SideTarget
			if host.Targets != nil {
				targets = host.Targets()
			}
			if len(targets) < 2 {
				return
			}
			more := theme.SmallStaticIconButton("chevron-down", locales.SideChatPick()).Key(key + "-more")
			if height > 0 {
				more.Style(style.Height(height), style.Padding(0, theme.SpaceHalf))
			}
			more.Menu(func(m *ui.Menu) {
				StyleMenu(m)
				for _, target := range targets {
					MenuItem(m, target.Title, "message-square", func() { pick(target.ID) })
				}
				MenuItem(m, locales.SideChatNew(), "list-plus", func() { pick(host.NewTarget) })
			})
		})
	})
}

func citeButton(key, icon, label, text string, height float32, flat bool, onClick func()) ui.Element {
	btn := SmallGhostButton("").Key(key).Label(label)
	if height > 0 {
		btn.Style(style.Height(height))
	} else if !flat {
		btn.Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	}
	btn.Children(func() {
		theme.StaticIconFor(btn, icon, theme.IconMD, style.Palette.TextMuted, style.Palette.Text).Style(theme.TextIcon(theme.TextSM))
		ui.Text(text).Style(style.SingleLine(true))
	})
	return btn.OnClick(onClick)
}
