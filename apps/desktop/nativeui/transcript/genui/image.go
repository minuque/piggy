package genui

import (
	"context"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	imageMaxHeight float32 = 360
	imageMaxSide           = 1600
)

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

func imageFile(path string, maxSide int) kit.ImageRef {
	return kit.ImageRef{Key: path, Fetch: func(context.Context) (kit.EncodedImage, error) {
		enc, err := kit.ReadImageFile(path)
		if maxSide > 0 {
			enc.MaxSide = maxSide
		}
		return enc, err
	}}
}

func viewImage(c Context, p imageProps) {
	box := Local(c, "box", func() *imageBox { return &imageBox{width: imageMaxHeight * 16 / 9, ratio: 16.0 / 9} })
	path, ok := c.MediaPath(p.Source)
	if !ok {
		viewNotice("image", locales.GenuiMediaMissing(), p.Alt)
		return
	}
	frame := func() style.Attr {
		return style.Of(
			style.Width(box.width),
			style.MaxWidth(style.Fill),
			style.AspectRatio(box.ratio),
			style.Radius(theme.RadiusSM),
			style.Overflow(style.Clip),
		)
	}
	loaded := ui.NewAsync(nil, func(ctx context.Context, _ struct{}) (ui.ImageSource, error) {
		src, err := imageFile(path, imageMaxSide).LoadFull(ctx)
		if err != nil {
			return nil, nil
		}
		return src, nil
	})
	ui.Loading(func() {
		ui.Box().Role(ui.RoleImage).Label(p.Alt).Style(frame(), style.Background(theme.SurfaceCard), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			theme.StaticIcon("circle-dashed", theme.IconMD, theme.Cyan)
		})
	}, func() {
		ui.Dynamic(func() {
			src := loaded.Get()
			if src == nil {
				viewNotice("image", locales.GenuiMediaMissing(), p.Alt)
				return
			}
			*box = fitImage(src)
			ui.ButtonBase().Key(c.Key("open")).Label(locales.ImagePreviewTitle(p.Alt)).Tooltip(p.Alt).
				Style(frame(), style.Cursor(style.CursorPointer)).
				OnClick(func() { c.OpenImage(imageFile(path, 0), p.Alt) }).
				Children(func() {
					ui.Image(func() ui.ImageSource { return src }).Fit(ui.Contain).Style(style.Width(style.Fill), style.Height(style.Fill))
				})
		})
	})
}
