package genui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const imageMaxHeight float32 = 360

type imageProps struct {
	Source gateway.GenuiMediaSource `json:"source"`
	Alt    string                   `json:"alt"`
}

type imageBox struct{ width, ratio float32 }

func fitImage(src ui.ImageSource) imageBox {
	w, h := ui.ImageSize(src)
	if w <= 0 || h <= 0 {
		return imageBox{width: imageMaxHeight, ratio: 1}
	}
	return imageBox{width: w * min(1, imageMaxHeight/h), ratio: w / h}
}

func viewImage(c Context, p imageProps) {
	box := Local(c, "box", func() *imageBox { return &imageBox{width: imageMaxHeight * 16 / 9, ratio: 16.0 / 9} })
	path, ok := c.MediaPath(p.Source)
	if !ok {
		viewNotice("image", locales.GenuiMediaMissing(), p.Alt)
		return
	}
	ui.Dynamic(func() {
		c.Images.Rev.Get()
		src := c.Images.LoadFile(path)
		if src == nil && !c.Images.Loading(path) {
			viewNotice("image", locales.GenuiMediaMissing(), p.Alt)
			return
		}
		if src != nil {
			*box = fitImage(src)
		}
		frame := style.Of(
			style.Width(box.width),
			style.MaxWidth(style.Fill),
			style.AspectRatio(box.ratio),
			style.Radius(theme.RadiusSM),
			style.Overflow(style.Clip),
		)
		if src == nil {
			ui.Box().Role(ui.RoleImage).Label(p.Alt).Style(frame, style.Background(theme.SurfaceCard), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				theme.StaticIcon("circle-dashed", theme.IconMD, theme.Cyan)
			})
			return
		}
		ui.ButtonBase().Key(c.Key("open")).Label(locales.ImagePreviewTitle(p.Alt)).Tooltip(p.Alt).
			Style(frame, style.Cursor(style.CursorPointer)).
			OnClick(func() { c.OpenImage(src, p.Alt) }).
			Children(func() {
				ui.Image(func() ui.ImageSource { return src }).Fit(ui.Contain).Style(style.Width(style.Fill), style.Height(style.Fill))
			})
	})
}
