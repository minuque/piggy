package transcript

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	minimapMinItems     = 2
	minimapPitch        = 8
	minimapWidth        = 28
	minimapStrip        = 24
	minimapLeft         = 12
	minimapNav          = 26
	minimapPreview      = 400
	minimapTooltipDelay = 500 * time.Millisecond
	minimapTooltipWarm  = 400 * time.Millisecond
)

var minimapTx = &ui.Transition{
	Animation: ui.Animation{Duration: theme.MotionBase, Ease: ui.EaseOut},
	Pose:      true,
	Colors:    true,
	Opacity:   true,
}

type minimapItem struct {
	ID    string
	Row   int
	User  *RowSlot
	Reply *RowSlot
}

func minimapItems(slots []*RowSlot) []minimapItem {
	var items []minimapItem
	for i, sl := range slots {
		switch sl.Role {
		case "user":
			items = append(items, minimapItem{ID: sl.ID, Row: i, User: sl})
		case "assistant":
			if n := len(items); n > 0 {
				items[n-1].Reply = sl
			}
		}
	}
	return items
}

func minimapCurrent(items []minimapItem, visible [2]int) int {
	cur := 0
	for k, it := range items {
		if it.Row >= visible[0] && it.Row < visible[1] {
			return k
		}
		if it.Row < visible[0] {
			cur = k
		}
	}
	return cur
}

func minimapGutter(chatWidth, width float32) float32 {
	if chatWidth <= 0 {
		return 0
	}
	return (width - min(width-48, chatWidth)) / 2
}

func compactPreview(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if r := []rune(text); len(r) > minimapPreview {
		return string(r[:minimapPreview]) + "…"
	}
	return text
}

func minimapUserText(sl *RowSlot) string {
	text := sl.Text.Peek()
	if msg := sl.Row.Peek().UserMsg; msg != nil && msg.CopyText != "" {
		text = msg.CopyText
	}
	if text = compactPreview(text); text != "" {
		return text
	}
	return locales.MinimapNoText()
}

func viewMinimap(st *State, p *SessionPane, size ui.Reader[ui.Size], bottomInset func() float32, chatWidth func() float32) {
	items := ui.NewMemoFunc(func() []minimapItem {
		return minimapItems(p.RowsSig.Get())
	}, func(a, b []minimapItem) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})
	index := ui.NewMemoFunc(func() map[string]int {
		m := make(map[string]int)
		for k, it := range items.Get() {
			m[it.ID] = k
		}
		return m
	}, nil)
	current := ui.NewMemo(func() int {
		return minimapCurrent(items.Get(), p.visible.Get())
	})
	shown := func() bool {
		return len(items.Get()) >= minimapMinItems &&
			minimapGutter(chatWidth(), size.Get().Width) >= minimapLeft+minimapWidth
	}
	ui.Show(shown, func() {
		hover := ui.NewSignal(-1)
		stageHover := ui.NewSignal(false)
		avail := func() float32 { return size.Get().Height - bottomInset() }
		railH := func() float32 {
			return min(float32(len(items.Get())-1)*minimapPitch, avail()*0.8)
		}
		tickTop := func(k int) float32 {
			n := len(items.Get())
			if n <= 1 {
				return minimapNav
			}
			return minimapNav + railH()*float32(k)/float32(n-1) - minimapPitch/2
		}
		emphasized := func() int {
			if h := hover.Get(); h >= 0 && h < len(items.Get()) {
				return h
			}
			return current.Get()
		}
		jump := func(k int) {
			list := items.Peek()
			if k < 0 || k >= len(list) {
				return
			}
			st.startGlide(p, pendingGlide{id: list[k].ID, align: style.Start})
			st.flashRow(p, list[k].ID)
		}

		c := ui.Current()
		minimapTheme := func() *ui.Theme {
			base := c.Theme()
			if base == nil {
				return nil
			}
			derived := *base
			derived.TooltipDelay = minimapTooltipDelay
			derived.TooltipWarm = minimapTooltipWarm
			return &derived
		}
		stage := ui.Themed(minimapTheme).Key("transcript-minimap").Style(
			style.Position(style.Absolute),
			style.Left(minimapLeft),
			style.Top(func() float32 { return (avail()-railH())/2 - minimapNav }),
			style.Width(minimapWidth),
			style.Height(func() float32 { return railH() + 2*minimapNav }),
			style.Background(style.Transparent),
		).OnHover(func(in bool) {
			stageHover.Set(in)
			if !in {
				hover.Set(-1)
			}
		})
		stage.Children(func() {
			ui.Show(stageHover.Get, func() {
				minimapNavButton("arrow-up", locales.MinimapPrevious(), style.Top(0),
					func() bool { return current.Get() > 0 },
					func() { jump(current.Peek() - 1) })
				minimapNavButton("arrow-down", locales.MinimapNext(), style.Bottom(0),
					func() bool { return current.Get() < len(items.Get())-1 },
					func() { jump(current.Peek() + 1) })
			})
			ui.For(items, func(it minimapItem) string { return it.ID }, func(it minimapItem) {
				k := func() int { return index.Get()[it.ID] }
				tick := ui.ButtonBase().Key("minimap:"+it.ID).Style(
					style.Position(style.Absolute),
					style.Left(0),
					style.Top(func() float32 { return tickTop(k()) }),
					style.Width(style.Fill),
					style.Height(minimapPitch),
					style.Direction(style.Horizontal),
					style.Align(style.Center),
					style.Justify(style.Center),
					style.Cursor(style.CursorPointer),
				).OnHover(func(in bool) {
					if in {
						hover.Set(k())
					} else if hover.Peek() == k() {
						hover.Set(-1)
					}
				}).OnClick(func() { jump(k()) })
				tick.Children(func() {
					ui.Box().Style(
						style.Width(minimapStrip),
						style.Height(2),
						style.Radius(theme.Radius2XS),
						style.Origin(0.5, 0.5),
						style.ScaleX(func() float32 {
							if hover.Get() < 0 {
								return 0.333
							}
							switch d := abs(k() - emphasized()); d {
							case 0:
								return 1
							case 1:
								return 0.667
							case 2:
								return 0.417
							}
							return 0.333
						}),
						style.Background(func() style.Color {
							v := p.visible.Get()
							switch {
							case k() == emphasized():
								return style.Palette.Text
							case it.Row >= v[0] && it.Row < v[1]:
								return style.Palette.TextMuted
							}
							return theme.Marker
						}),
						ui.Animate(minimapTx),
					)
				})
				ui.TooltipBase(tick, func() string { return minimapUserText(it.User) }, func(tip ui.Element) {
					tip.Style(
						style.Width(320),
						style.Padding(theme.Space2, theme.Space3),
						style.Gap(theme.Space1),
						theme.TooltipSurface(),
					)
					ui.Text(minimapUserText(it.User)).Style(theme.Text(theme.TextMD), style.TextColor(style.Palette.Text), style.MaxLines(1))
					if it.Reply != nil {
						if reply := compactPreview(it.Reply.Text.Peek()); reply != "" {
							ui.Text(reply).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted), style.MaxLines(3))
						}
					}
				})
				tick.TooltipPlacement(ui.Placement{Side: ui.SideRight, Offset: 8})
			})
		})
	})
}

func minimapNavButton(icon, label string, edge style.Attr, enabled func() bool, onClick func()) {
	ui.Row().Key("minimap-nav:"+icon).Style(
		style.Position(style.Absolute),
		style.Left(0),
		style.Right(0),
		edge,
		style.Justify(style.Center),
		ui.Animate(minimapTx),
		style.Enter(style.Opacity(0)),
		style.Exit(style.Opacity(0)),
	).Children(func() {
		theme.SmallIconButton(icon, label).Disabled(func() bool { return !enabled() }).OnClick(onClick)
	})
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
