package transcript

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

type LightboxImage struct {
	Source ui.ImageSource
	Title  string
}

func imageCacheKey(key, raw string) string {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "/api/v1/") {
		return trimmed
	}
	return key
}

func decodeImageBytes(data []byte, mimeType string) (ui.ImageSource, error) {
	if strings.Contains(strings.ToLower(mimeType), "svg") {
		return ui.ParseSVG(data)
	}
	return ui.DecodeBitmap(data)
}

func (s *State) IsImageLoading(key, raw string) bool {
	return s.imageLoading[imageCacheKey(key, raw)]
}

func (s *State) DecodeInlineImage(key, raw, mimeType string) ui.ImageSource {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	cacheKey := imageCacheKey(key, trimmed)
	if src, ok := s.ImageCache[cacheKey]; ok {
		return src
	}
	if strings.HasPrefix(trimmed, "/api/v1/") {
		if s.hub == nil || s.hub.Client == nil || s.imageLoading[cacheKey] || s.imageFailed[cacheKey] {
			return nil
		}
		s.imageLoading[cacheKey] = true
		reqPath := trimmed
		mt := mimeType
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			data, contentType, err := s.hub.Client.FetchBytes(ctx, reqPath)
			var src ui.ImageSource
			if err == nil && len(data) > 0 {
				if contentType != "" {
					mt = contentType
				}
				src, err = decodeImageBytes(data, mt)
			}
			s.hub.RunUI(func() {
				delete(s.imageLoading, cacheKey)
				if err != nil || src == nil {
					s.imageFailed[cacheKey] = true
				} else {
					if len(s.ImageCache) > 64 {
						clear(s.ImageCache)
					}
					s.ImageCache[cacheKey] = src
				}
				s.ImageRev.Update(func(v uint64) uint64 { return v + 1 })
			})
		}()
		return nil
	}
	var (
		data []byte
		err  error
		mt   = mimeType
	)
	if strings.HasPrefix(trimmed, "data:") {
		comma := strings.IndexByte(trimmed, ',')
		if comma <= 0 {
			return nil
		}
		header := trimmed[:comma]
		payload := trimmed[comma+1:]
		if strings.Contains(header, ";base64") {
			data, err = base64.StdEncoding.DecodeString(payload)
			if err != nil {
				data, err = base64.RawStdEncoding.DecodeString(payload)
			}
		} else {
			data = []byte(payload)
		}
		if strings.Contains(strings.ToLower(header), "svg") {
			mt = "image/svg+xml"
		}
	} else {
		data, err = base64.StdEncoding.DecodeString(trimmed)
		if err != nil {
			data, err = base64.RawStdEncoding.DecodeString(trimmed)
		}
	}
	if err != nil || len(data) == 0 {
		return nil
	}
	src, err := decodeImageBytes(data, mt)
	if err != nil || src == nil {
		return nil
	}
	if len(s.ImageCache) > 64 {
		clear(s.ImageCache)
	}
	s.ImageCache[cacheKey] = src
	return src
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
