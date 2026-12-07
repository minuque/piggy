package transcript

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

type LightboxImage struct {
	Source ui.ImageSource
	Title  string
}

func (s *State) OpenLightbox(images []LightboxImage, index int) {
	if len(images) == 0 {
		return
	}
	if index < 0 {
		index = 0
	}
	if index >= len(images) {
		index = len(images) - 1
	}
	s.LightboxImages.Set(images)
	s.LightboxIndex.Set(index)
	s.LightboxOpen.Set(true)
}

func (s *State) CloseLightbox() {
	s.LightboxOpen.Set(false)
	s.LightboxImages.Set(nil)
	s.LightboxIndex.Set(0)
}

func (s *State) StepLightbox(delta int) {
	imgs := s.LightboxImages.Peek()
	if len(imgs) <= 1 {
		return
	}
	next := s.LightboxIndex.Peek() + delta
	if next < 0 || next >= len(imgs) {
		return
	}
	s.LightboxIndex.Set(next)
}

func decodeLightboxImages(st *State, keyPrefix string, images []gateway.ContentPart, fallbackTitle string) []LightboxImage {
	if len(images) == 0 {
		return nil
	}
	title := strings.TrimSpace(fallbackTitle)
	if title == "" {
		title = "图片"
	}
	decoded := make([]LightboxImage, 0, len(images))
	for idx, img := range images {
		src := st.DecodeInlineImage(fmt.Sprintf("%s:%d", keyPrefix, idx), img.Data, img.MimeType)
		if src == nil {
			continue
		}
		decoded = append(decoded, LightboxImage{
			Source: src,
			Title:  title,
		})
	}
	return decoded
}

func viewImageThumbnails(st *State, keyPrefix string, images []gateway.ContentPart, title string, thumbW, thumbH float32, fit ui.Fit, alignEnd bool) {
	decoded := decodeLightboxImages(st, keyPrefix, images, title)
	if len(decoded) == 0 {
		return
	}
	row := ui.Row().Style(style.Gap(8), style.Wrap(true))
	if alignEnd {
		row.Style(style.Justify(style.End), style.MaxWidth(style.Fill))
	}
	row.Children(func() {
		for idx, item := range decoded {
			i := idx
			src := item.Source
			btn := ui.ButtonBase().
				Key(fmt.Sprintf("thumb:%s:%d", keyPrefix, i)).
				Label(fmt.Sprintf("预览%s %d", item.Title, i+1)).
				Tooltip("点击放大预览").
				Style(
					style.Radius(8),
					style.Background(theme.SurfaceCard),
					style.BorderWidth(1),
					style.BorderColor(theme.BorderSubtle),
					style.Overflow(style.Clip),
					style.Cursor(style.CursorPointer),
					style.Hover(style.BorderColor(style.Palette.Accent)),
				).
				OnClick(func() {
					st.OpenLightbox(decoded, i)
				})
			btn.Children(func() {
				imgEl := ui.Image(func() ui.ImageSource { return src }).Fit(fit)
				if thumbW > 0 && thumbH > 0 {
					imgEl.Style(style.Width(thumbW), style.Height(thumbH))
				} else if thumbH > 0 {
					w, h := ui.ImageSize(src)
					if w > 0 && h > 0 {
						scaledW := min(float32(240), max(float32(56), thumbH*(w/h)))
						imgEl.Style(style.Width(scaledW), style.Height(thumbH))
					} else {
						imgEl.Style(style.Height(thumbH))
					}
				}
			})
		}
	})
}

func viewImageLightbox(ts *theme.ThemeState, st *State) {
	ui.Watch(st.LightboxOpen.Get, func(open, _ bool) {
		if !open {
			st.LightboxImages.Set(nil)
			st.LightboxIndex.Set(0)
		}
	})
	ui.DialogBase(st.LightboxOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(
			style.Background(style.RGBA(0, 0, 0, 0.84)),
			style.Align(style.Center),
			style.Justify(style.Center),
		)
		ui.Shortcut(0, ui.KeyLeft, func() {
			st.StepLightbox(-1)
		})
		ui.Shortcut(0, ui.KeyRight, func() {
			st.StepLightbox(1)
		})
		panel.
			Key("image-lightbox").
			Label("图片预览").
			Focusable().
			AutoFocus().
			Style(
				style.Width(style.Fill),
				style.Height(style.Fill),
				style.Background(style.Transparent),
			)

		ui.Box().
			Key("lightbox-scrim").
			Style(
				style.Position(style.Absolute),
				style.Left(0),
				style.Right(0),
				style.Top(0),
				style.Bottom(0),
			).
			OnClick(func() {
				st.CloseLightbox()
			})

		ui.Column().Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Padding(44, 64, 24, 64),
			style.Gap(12),
		).PassThrough(true).Children(func() {
			ui.Box().Style(
				style.Grow(1),
				style.Width(style.Fill),
				style.MinHeight(0),
				style.Align(style.Center),
				style.Justify(style.Center),
			).PassThrough(true).Children(func() {
				ui.Dynamic(func() {
					imgs := st.LightboxImages.Get()
					idx := st.LightboxIndex.Get()
					if idx < 0 || idx >= len(imgs) {
						return
					}
					cur := imgs[idx]
					imgW, imgH := ui.ImageSize(cur.Source)
					frame := ui.Box().Style(
						style.MaxWidth(style.Fill),
						style.MaxHeight(style.Fill),
						style.Radius(8),
						style.Overflow(style.Clip),
						style.Shadow(style.BoxShadow{X: 0, Y: 12, Blur: 32, Spread: 0, Color: style.RGBA(0, 0, 0, 0.45)}),
					)
					frame.Children(func() {
						imgEl := ui.Image(func() ui.ImageSource { return cur.Source }).
							Fit(ui.ScaleDown).
							Key("lightbox-image").
							Style(style.MaxWidth(style.Fill), style.MaxHeight(style.Fill))
						if imgW > 0 && imgH > 0 {
							imgEl.Style(style.Width(imgW), style.Height(imgH))
						}
					})
				})
			})

			ui.Row().Style(
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Gap(8),
				style.Padding(4, 12),
				style.Radius(999),
				style.Background(style.RGBA(20, 22, 28, 0.78)),
			).Children(func() {
				ui.Text(func() string {
					imgs := st.LightboxImages.Get()
					idx := st.LightboxIndex.Get()
					if idx < 0 || idx >= len(imgs) {
						return ""
					}
					cur := imgs[idx]
					parts := make([]string, 0, 3)
					if cur.Title != "" {
						parts = append(parts, cur.Title)
					}
					if w, h := ui.ImageSize(cur.Source); w > 0 && h > 0 {
						parts = append(parts, fmt.Sprintf("%d × %d", int(w), int(h)))
					}
					if len(imgs) > 1 {
						parts = append(parts, fmt.Sprintf("%d / %d", idx+1, len(imgs)))
					}
					return strings.Join(parts, " · ")
				}).Style(
					style.Font(ts.MonoFont),
					style.FontSize(12),
					style.TextColor(style.RGBA(255, 255, 255, 0.9)),
				)
			})
		})

		ui.Show(func() bool {
			return len(st.LightboxImages.Get()) > 1 && st.LightboxIndex.Get() > 0
		}, func() {
			viewLightboxControl("lightbox-prev", "上一张", "chevron-left", func() {
				st.StepLightbox(-1)
			}).Style(
				style.Position(style.Absolute),
				style.Left(16),
				style.Top(style.Percent(50)),
				style.Margin(-18, 0, 0, 0),
			)
		})

		ui.Show(func() bool {
			imgs := st.LightboxImages.Get()
			return len(imgs) > 1 && st.LightboxIndex.Get() < len(imgs)-1
		}, func() {
			viewLightboxControl("lightbox-next", "下一张", "chevron-right", func() {
				st.StepLightbox(1)
			}).Style(
				style.Position(style.Absolute),
				style.Right(16),
				style.Top(style.Percent(50)),
				style.Margin(-18, 0, 0, 0),
			)
		})

		viewLightboxControl("lightbox-close", "关闭预览", "x", func() {
			st.CloseLightbox()
		}).Style(
			style.Position(style.Absolute),
			style.Top(16),
			style.Right(16),
		)
	})
}

func viewLightboxControl(key, label, icon string, onClick func()) ui.Element {
	fg := style.RGBA(255, 255, 255, 0.94)
	b := ui.ButtonBase().
		Key(key).
		Label(label).
		Tooltip(label).
		Style(
			style.Width(36),
			style.Height(36),
			style.Radius(18),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Background(style.RGBA(255, 255, 255, 0.14)),
			style.Hover(style.Background(style.RGBA(255, 255, 255, 0.24))),
			style.Cursor(style.CursorPointer),
		).
		OnClick(onClick)
	return b.Children(func() {
		theme.GlyphFor(b, icon, 18, fg)
	})
}
