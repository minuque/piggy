package boardpanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boarddraw"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boardedit"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func floatingBar() s.Attr {
	return s.Of(
		s.Align(s.Center),
		s.Gap(theme.SpaceHalf),
		s.Padding(theme.SpaceHalf),
		s.Radius(theme.RadiusMD),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	)
}

func barDivider() {
	ui.Box().Style(s.Width(1), s.Height(theme.IconLG), s.Background(s.Palette.Border), s.NoShrink(true))
}

func pressedFill(on func() bool) s.Attr {
	return s.Background(func() s.Color {
		if on() {
			return theme.HoverBg
		}
		return s.Transparent
	})
}

func viewTools(st *State) {
	tools := []struct{ tool, icon, label string }{
		{toolSelect, "cursor", locales.BoardToolSelect()},
		{boardedit.Rectangle, "square", locales.BoardToolRectangle()},
		{boardedit.Diamond, "diamond", locales.BoardToolDiamond()},
		{boardedit.Ellipse, "circle", locales.BoardToolEllipse()},
		{boardedit.Arrow, "arrow-up-right", locales.BoardToolArrow()},
		{boardedit.Line, "minus", locales.BoardToolLine()},
		{boardedit.Text, "type", locales.BoardToolText()},
		{boardedit.Freedraw, "pen", locales.BoardToolPen()},
		{boardedit.Frame, "frame", locales.BoardToolFrame()},
	}
	ui.Row().PassThrough(true).Style(
		s.Position(s.Absolute),
		s.Top(theme.Space3),
		s.Left(0),
		s.Right(0),
		s.Justify(s.Center),
	).Children(func() {
		ui.Row().Key("board-tools").Style(floatingBar()).Children(func() {
			for _, it := range tools {
				on := func() bool { return st.tool.Get() == it.tool }
				theme.SmallIconButtonFunc(func() string { return it.icon }, func() string { return it.label }, on).
					Key("board-tool:" + it.tool).Style(pressedFill(on)).OnClick(func() { st.pickTool(it.tool) })
			}
			barDivider()
			theme.SmallIconButton("undo-2", locales.CommonUndo()).Key("board-undo").
				Disabled(func() bool { return !st.can((*boardedit.Sheet).CanUndo) }).OnClick(st.Undo)
			theme.SmallIconButton("redo-2", locales.BoardRedo()).Key("board-redo").
				Disabled(func() bool { return !st.can((*boardedit.Sheet).CanRedo) }).OnClick(st.Redo)
		})
	})
}

func viewStyles(st *State) {
	now := ui.NewMemo(st.traits)
	shown := func() traits {
		t := now.Get()
		t.now = look{}
		return t
	}
	ui.DynamicOn(shown, func(t traits) {
		if !t.stroke && !t.fill && !t.line && !t.text && t.link == "" {
			return
		}
		ui.Row().Key("board-styles").Style(
			s.Position(s.Absolute),
			s.Left(theme.Space3),
			s.Bottom(theme.Space3),
			floatingBar(),
		).Children(func() {
			current := func() look { return now.Get().now }
			if t.stroke {
				colorButton("board-stroke", locales.BoardStroke(), false, func() string { return current().Stroke }, func() {
					swatches("board-stroke:", strokes, func() string { return current().Stroke }, func(raw string) { st.restyle(boardedit.Fields{"strokeColor": raw}) })
				})
			}
			if t.fill {
				colorButton("board-fill", locales.BoardFill(), true, func() string { return current().Fill }, func() {
					swatches("board-fill:", fills, func() string { return current().Fill }, func(raw string) { st.restyle(boardedit.Fields{"backgroundColor": raw}) })
					choices("board-fill-style:", []choice{
						{"solid", locales.BoardFillSolid(), drawFill("solid")},
						{"hachure", locales.BoardFillHachure(), drawFill("hachure")},
						{"cross-hatch", locales.BoardFillCross(), drawFill("cross-hatch")},
					}, func() string { return current().FillStyle }, func(name string) { st.restyle(boardedit.Fields{"fillStyle": name}) })
				})
			}
			if t.line {
				iconPopover("board-line", "line-style", locales.BoardLine(), func() {
					names := map[string]float64{"thin": widths[0], "bold": widths[1], "extra": widths[2]}
					choices("board-width:", []choice{
						{"thin", locales.BoardWidthThin(), drawLine(1, "solid")},
						{"bold", locales.BoardWidthBold(), drawLine(2, "solid")},
						{"extra", locales.BoardWidthExtra(), drawLine(4, "solid")},
					}, func() string {
						for name, width := range names {
							if width == current().Width {
								return name
							}
						}
						return ""
					}, func(name string) { st.restyle(boardedit.Fields{"strokeWidth": names[name]}) })
					choices("board-dash:", []choice{
						{"solid", locales.BoardDashSolid(), drawLine(2, "solid")},
						{"dashed", locales.BoardDashDashed(), drawLine(2, "dashed")},
						{"dotted", locales.BoardDashDotted(), drawLine(2, "dotted")},
					}, func() string { return current().Dash }, func(name string) { st.restyle(boardedit.Fields{"strokeStyle": name}) })
				})
			}
			if t.text {
				iconPopover("board-size", "text-size", locales.BoardFontSize(), func() { fontSizes(st, current) })
			}
			if t.link != "" {
				theme.SmallIconButton("external-link", locales.BoardOpenLink()).Key("board-link").OnClick(func() {
					if st.Actions.OpenExternal != nil {
						st.Actions.OpenExternal(t.link)
					}
				})
			}
		})
	})
}

func popover(button ui.Element, body func()) {
	open := ui.NewSignal(false)
	button.OnClick(func() { open.Set(!open.Peek()) })
	ui.Popover(button, open, func(panel ui.Element) {
		panel.Style(theme.PopoverSurface(), s.Padding(theme.Space2), kit.PopoverMotion(ui.SideTop))
		ui.Column().Style(s.Gap(theme.Space2)).Children(body)
	})
}

func iconPopover(key, icon, label string, body func()) {
	popover(theme.SmallIconButton(icon, label).Key(key), body)
}

func colorButton(key, label string, filled bool, current func() string, body func()) {
	button := ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		s.Padding(theme.Space1),
		s.Radius(theme.RadiusSM),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.HoverBg)),
	)
	button.Children(func() { colorDot(current, filled) })
	popover(button, body)
}

func colorDot(raw func() string, filled bool) {
	c := ui.Current()
	dot := ui.Box().Style(s.Width(theme.IconLG), s.Height(theme.IconLG), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		value := raw()
		clear := value == "" || value == "transparent"
		if filled {
			if !clear {
				p.Fill(r, boarddraw.Shade(value, c.Theme().Dark), theme.RadiusSM)
			}
			p.Border(r, c.Theme().Border, 1, theme.RadiusSM)
			if clear {
				slant(p, r.X+3, r.Y+r.H-3, r.X+r.W-3, r.Y+3, c.Theme().TextMuted)
			}
			return
		}
		p.Border(r, boarddraw.Shade(value, c.Theme().Dark), 3, r.H/2)
	})
	ui.Watch(raw, func(_, _ string) { dot.Repaint() })
}

func optionStyle(on func() bool) s.Attr {
	return s.Of(
		s.Padding(theme.Space1),
		s.Radius(theme.RadiusSM),
		s.Cursor(s.CursorPointer),
		s.Justify(s.Center),
		pressedFill(on),
		s.Hover(s.Background(theme.HoverBg)),
	)
}

func swatches(prefix string, colors []string, current func() string, pick func(string)) {
	ui.Row().Style(s.Gap(theme.SpaceHalf)).Children(func() {
		for _, raw := range colors {
			label := raw
			if raw == fills[0] {
				label = locales.BoardColorNone()
			}
			ui.ButtonBase().Key(prefix + raw).Label(label).Style(optionStyle(func() bool { return current() == raw })).
				OnClick(func() { pick(raw) }).
				Children(func() { colorDot(func() string { return raw }, true) })
		}
	})
}

type choice struct {
	name, label string
	draw        func(p *ui.Painter, r ui.Rect, ink s.Color)
}

func choices(prefix string, list []choice, current func() string, pick func(string)) {
	c := ui.Current()
	ui.Row().Style(s.Gap(theme.SpaceHalf)).Children(func() {
		for _, it := range list {
			ui.ButtonBase().Key(prefix+it.name).Label(it.label).Tooltip(it.label).
				Style(optionStyle(func() bool { return current() == it.name }), s.Grow(1)).
				OnClick(func() { pick(it.name) }).
				Children(func() {
					ui.Box().Style(s.Width(theme.ControlLG), s.Height(theme.IconLG)).Draw(func(p *ui.Painter, r ui.Rect) { it.draw(p, r, c.Theme().Text) })
				})
		}
	})
}

func drawLine(width float32, dash string) func(*ui.Painter, ui.Rect, s.Color) {
	gaps := map[string][2]float32{"dashed": {6, 4}, "dotted": {2, 3}}[dash]
	return func(p *ui.Painter, r ui.Rect, ink s.Color) {
		y := r.Y + r.H/2
		step, gap := gaps[0], gaps[1]
		if step == 0 {
			step = r.W
		}
		for x := r.X; x < r.X+r.W; x += step + gap {
			p.Line(x, y, min(x+step, r.X+r.W), y, width, ink)
		}
	}
}

func slant(p *ui.Painter, x0, y0, x1, y1 float32, ink s.Color) {
	p.StrokePath(new(ui.Path).MoveTo(x0, y0).LineTo(x1, y1), 1, ink)
}

func drawFill(kind string) func(*ui.Painter, ui.Rect, s.Color) {
	const gap = 5
	return func(p *ui.Painter, r ui.Rect, ink s.Color) {
		box := ui.Rect{X: r.X + (r.W-r.H)/2, Y: r.Y, W: r.H, H: r.H}
		if kind == "solid" {
			p.Fill(box, ink.Alpha(0.35), theme.RadiusXS)
		} else {
			p.Clip(box, theme.RadiusXS, func() {
				for at := float32(gap); at < box.W*2; at += gap {
					slant(p, box.X+at-box.H, box.Y+box.H, box.X+at, box.Y, ink)
					if kind == "cross-hatch" {
						slant(p, box.X+at-box.H, box.Y, box.X+at, box.Y+box.H, ink)
					}
				}
			})
		}
		p.Border(box, ink, 1, theme.RadiusXS)
	}
}

func fontSizes(st *State, current func() look) {
	labels := []string{locales.BoardSizeSmall(), locales.BoardSizeMedium(), locales.BoardSizeLarge(), locales.BoardSizeHuge()}
	ui.Row().Style(s.Gap(theme.SpaceHalf)).Children(func() {
		for i, size := range sizes {
			ui.ButtonBase().Key("board-size:"+labels[i]).Label(labels[i]).
				Style(optionStyle(func() bool { return current().Size == size }), s.MinWidth(theme.ControlLG)).
				OnClick(func() { st.restyle(boardedit.Fields{"fontSize": size}) }).
				Children(func() {
					ui.Text(labels[i]).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.Text), s.SingleLine(true))
				})
		}
	})
}
