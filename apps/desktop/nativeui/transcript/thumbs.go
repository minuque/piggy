package transcript

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type ToolThumbSpec struct {
	Key      string
	Data     string
	MimeType string
	Title    string
	File     string
}

func collectToolGroupThumbs(row session.TimelineRow) []ToolThumbSpec {
	var out []ToolThumbSpec
	for idx, step := range row.Steps {
		if step.Tool != nil && step.Tool.ToolName == "generate_images" {
			continue
		}
		out = append(out, collectToolStepThumbs(fmt.Sprintf("%s:tl:%d", row.ID, idx), step.Tool)...)
	}
	return out
}

func imageThumbs(keyPrefix, title string, images []gateway.ContentPart) []ToolThumbSpec {
	out := make([]ToolThumbSpec, len(images))
	for i, img := range images {
		out[i] = ToolThumbSpec{Key: fmt.Sprintf("%s:%d", keyPrefix, i), Data: img.Data, MimeType: img.MimeType, Title: title}
	}
	return out
}

func fitPreviewSize(w, h, maxW, maxH float32) (float32, float32) {
	if w <= 0 || h <= 0 {
		return 160, 120
	}
	scale := min(maxW/w, maxH/h)
	if scale > 1 {
		scale = 1
	}
	return max(48, w*scale), max(36, h*scale)
}

func viewToolMiniThumbs(ts *theme.ThemeState, st *State, keyPrefix string, specs []ToolThumbSpec, interactive bool) {
	if len(specs) == 0 {
		return
	}
	const maxShown = 3
	thumbW, thumbH := float32(27), float32(20)
	if !interactive {
		thumbW, thumbH = 24, 18
	}
	ui.Dynamic(func() {
		st.ImageRev.Get()
		resolved := make([]ui.ImageSource, len(specs))
		decoded := make([]LightboxImage, 0, len(specs))
		decodedIdx := make([]int, len(specs))
		waiting := make([]bool, len(specs))
		anyVisible := false
		for i, sp := range specs {
			decodedIdx[i] = -1
			src, loading := st.thumbSource(sp)
			waiting[i] = loading
			if src != nil {
				resolved[i] = src
				decodedIdx[i] = len(decoded)
				decoded = append(decoded, LightboxImage{Source: src, Title: sp.Title})
				anyVisible = true
			} else if loading {
				anyVisible = true
			}
		}
		if !anyVisible {
			return
		}
		shown := min(len(specs), maxShown)
		rest := len(specs) - shown
		ui.Row().Style(style.Align(style.Center), style.Gap(theme.Space1), style.NoShrink(true)).Children(func() {
			if rest > 0 {
				moreText := fmt.Sprintf("+%d", rest)
				if interactive && len(decoded) > 0 {
					targetIdx := decodedIdx[shown]
					if targetIdx < 0 {
						targetIdx = len(decoded) - 1
					}
					ui.ButtonBase().
						Key("thumb-more:"+keyPrefix).
						Label(locales.ImagePreviewMore()).
						Style(
							style.Padding(theme.SpaceHalf, theme.Space1),
							style.Radius(theme.RadiusXS),
							style.Cursor(style.CursorPointer),
							style.TextColor(style.Palette.TextMuted),
							style.Hover(style.TextColor(style.Palette.Text)),
						).
						OnClick(func() {
							st.OpenLightbox(decoded, targetIdx)
						}).
						Children(func() {
							ui.Text(moreText).Style(style.Font(ts.BodyFont), theme.Text(theme.TextSM))
						})
				} else {
					ui.Text(moreText).Style(style.Font(ts.BodyFont), theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
				}
			}
			for i := 0; i < shown; i++ {
				sp := specs[i]
				src := resolved[i]
				if src == nil {
					if !waiting[i] {
						continue
					}
					ui.Box().Key(fmt.Sprintf("mini-load:%s:%d", keyPrefix, i)).Style(
						style.Width(thumbW),
						style.Height(thumbH),
						style.Radius(theme.RadiusXS),
						style.Background(theme.SurfaceCard),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
					)
					continue
				}
				imgSrc := src
				if !interactive {
					ui.Box().Key(fmt.Sprintf("mini:%s:%d", keyPrefix, i)).Style(
						style.Width(thumbW),
						style.Height(thumbH),
						style.Radius(theme.RadiusXS),
						style.Background(theme.SurfaceCard),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
						style.Overflow(style.Clip),
					).Children(func() {
						ui.Image(func() ui.ImageSource { return imgSrc }).Fit(ui.Cover).Style(style.Width(thumbW), style.Height(thumbH))
					})
					continue
				}
				lbIdx := decodedIdx[i]
				btn := ui.ButtonBase().
					Key(fmt.Sprintf("mini:%s:%d", keyPrefix, i)).
					Label(locales.ImagePreviewTitle(sp.Title)).
					Style(
						style.Width(thumbW),
						style.Height(thumbH),
						style.Radius(theme.RadiusXS),
						style.Background(theme.SurfaceCard),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
						style.Overflow(style.Clip),
						style.Cursor(style.CursorPointer),
						style.Hover(style.BorderColor(style.Palette.Accent)),
					).
					OnClick(func() {
						st.OpenLightbox(decoded, lbIdx)
					})
				btn.Children(func() {
					ui.Image(func() ui.ImageSource { return imgSrc }).Fit(ui.Cover).Style(style.Width(thumbW), style.Height(thumbH))
				})
				ui.TooltipBase(btn, sp.Title, func(tip ui.Element) {
					nw, nh := ui.ImageSize(imgSrc)
					pw, ph := fitPreviewSize(nw, nh, 260, 200)
					tip.Style(
						style.Padding(theme.Space1),
						theme.TooltipSurface(),
					)
					ui.Image(func() ui.ImageSource { return imgSrc }).Fit(ui.Contain).Style(style.Width(pw), style.Height(ph), style.Radius(theme.RadiusXS))
				})
			}
		})
	})
}

func viewImageThumbnails(st *State, keyPrefix string, images []gateway.ContentPart, title string, thumbW, thumbH float32, fit ui.Fit, alignEnd bool) {
	displayTitle := cmp.Or(strings.TrimSpace(title), locales.ImageLabel())
	viewThumbnails(st, keyPrefix, imageThumbs(keyPrefix, displayTitle, images), thumbW, thumbH, fit, alignEnd)
}

func viewThumbnails(st *State, keyPrefix string, specs []ToolThumbSpec, thumbW, thumbH float32, fit ui.Fit, alignEnd bool) {
	if len(specs) == 0 {
		return
	}
	ui.Dynamic(func() {
		st.ImageRev.Get()
		resolved := make([]ui.ImageSource, len(specs))
		decoded := make([]LightboxImage, 0, len(specs))
		decodedIdx := make([]int, len(specs))
		waiting := make([]bool, len(specs))
		anyVisible := false
		for idx, sp := range specs {
			decodedIdx[idx] = -1
			src, loading := st.thumbSource(sp)
			waiting[idx] = loading
			if src != nil {
				resolved[idx] = src
				decodedIdx[idx] = len(decoded)
				decoded = append(decoded, LightboxImage{Source: src, Title: sp.Title})
				anyVisible = true
			} else if loading {
				anyVisible = true
			}
		}
		if !anyVisible {
			return
		}
		row := ui.Row().Style(style.Gap(theme.Space2), style.Wrap(true))
		if alignEnd {
			row.Style(style.Justify(style.End), style.MaxWidth(style.Fill))
		}
		row.Children(func() {
			for idx, sp := range specs {
				src := resolved[idx]
				if src == nil {
					if !waiting[idx] {
						continue
					}
					w := thumbW
					h := thumbH
					if w <= 0 {
						w = max(float32(96), h)
					}
					if h <= 0 {
						h = 90
					}
					ui.Box().Key(fmt.Sprintf("thumb-loading:%s:%d", keyPrefix, idx)).Style(
						style.Width(w),
						style.Height(h),
						style.Radius(theme.RadiusMD),
						style.Background(theme.SurfaceCard),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
						style.Align(style.Center),
						style.Justify(style.Center),
					).Children(func() {
						theme.StaticIcon("circle-dashed", 14, theme.Cyan)
					})
					continue
				}
				lbIndex := decodedIdx[idx]
				imgSrc := src
				btn := ui.ButtonBase().
					Key(fmt.Sprintf("thumb:%s:%d", keyPrefix, idx)).
					Label(locales.ImagePreviewIndex(sp.Title, idx+1)).
					Tooltip(locales.ImageZoomHint()).
					Style(
						style.Radius(theme.RadiusMD),
						style.Background(theme.SurfaceCard),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
						style.Overflow(style.Clip),
						style.Cursor(style.CursorPointer),
						style.Hover(style.BorderColor(style.Palette.Accent)),
					).
					OnClick(func() {
						st.OpenLightbox(decoded, lbIndex)
					})
				btn.Children(func() {
					imgEl := ui.Image(func() ui.ImageSource { return imgSrc }).Fit(fit)
					if thumbW > 0 && thumbH > 0 {
						imgEl.Style(style.Width(thumbW), style.Height(thumbH))
					} else if thumbH > 0 {
						w, h := ui.ImageSize(imgSrc)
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
	})
}
