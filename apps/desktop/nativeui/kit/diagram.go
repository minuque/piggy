package kit

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type Diagram struct {
	Key        string
	Label      string
	SVG        *ui.SVG
	Source     func() string
	ShowSource *ui.Signal[bool]
	ViewSource func()
	Open       func(origin ui.Rect)
}

func ViewDiagram(d Diagram) ui.Element {
	var box ui.Element
	open := func() { d.Open(box.Bounds()) }
	box = ui.Column().Group().Style(style.Width(style.Fill), style.Padding(theme.Space8, 0, 0, 0)).Role(ui.RoleGroup).Label(d.Label)
	return box.Children(func() {
		viewDiagramTools(d, open)
		ui.Show(d.ShowSource, d.ViewSource, func() { viewDiagramPicture(d, open) })
	})
}

func viewDiagramTools(d Diagram, open func()) {
	hoverTools(d.ShowSource.Get, func() {
		diagramButton(d.Key+"-toggle", "code", func() string {
			if d.ShowSource.Get() {
				return locales.MermaidShowDiagram()
			}
			return locales.MermaidShowSource()
		}, func() {
			d.ShowSource.Update(func(v bool) bool { return !v })
		})
		theme.SmallCopyIconButton(func() {
			mygo.Clipboard.WriteText(d.Source())
		}).Key(d.Key + "-copy").Style(style.Radius(theme.RadiusFull))
		diagramButton(d.Key+"-fullscreen", "maximize-2", locales.MermaidFullscreen, open)
	})
}

func hoverTools(pinned func() bool, tools func()) {
	ui.Row().Style(
		style.Position(style.Absolute),
		style.Top(theme.SpaceHalf),
		style.Right(theme.Space1),
		style.Align(style.Center),
		style.Gap(theme.SpaceHalf),
		style.Padding(theme.SpaceHalf),
		style.Radius(theme.RadiusFull),
		style.Background(style.Palette.Background),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Opacity(func() float32 {
			if pinned() {
				return 1
			}
			return 0
		}),
		style.GroupHover(style.Opacity(1)),
		style.GroupFocusWithin(style.Opacity(1)),
		style.FocusWithin(style.Opacity(1)),
		ui.Animate(FadeTx),
	).Children(tools)
}

func pillStyle() style.Attr {
	return style.Of(
		style.Padding(theme.Space1),
		style.Radius(theme.RadiusFull),
		style.Background(style.Transparent),
		style.BorderWidth(0),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(theme.HoverBg)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
	)
}

func diagramButton(key, icon string, label func() string, onClick func()) {
	b := ui.Button("").
		Key(key).
		Label(label).
		Tooltip(label).
		Style(pillStyle()).
		OnClick(onClick)
	b.Children(func() {
		theme.StaticIconFor(b, icon, theme.IconMD, style.Palette.TextMuted, style.Palette.Text)
	})
}

func viewDiagramPicture(d Diagram, open func()) {
	w, h := d.SVG.Size()
	ui.Row().Style(
		style.Width(style.Fill),
		style.Justify(style.Center),
	).Children(func() {
		ui.ButtonBase().
			Label(locales.MermaidFullscreen()).
			Style(
				style.MaxWidth(style.Percent(100)),
				style.Cursor(style.CursorZoomIn),
				style.Radius(theme.RadiusXS),
			).
			OnClick(open).
			Children(func() {
				img := ui.Image(d.SVG).Fit(ui.Contain)
				is := style.Of(style.MaxWidth(style.Percent(100)))
				if w > 0 && h > 0 {
					is = style.Of(is, style.Width(w), style.Height(style.Auto), style.AspectRatio(w/h))
				}
				img.Style(is).Label(d.Label)
			})
	})
}
