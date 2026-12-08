package transcript

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/plugins/loading"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/locales"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

type ToolThumbSpec struct {
	Key      string
	Data     string
	MimeType string
	Title    string
}

func collectToolGroupThumbs(row session.TimelineRow) []ToolThumbSpec {
	var out []ToolThumbSpec
	for idx, step := range row.Steps {
		if step.Tool == nil || len(step.Tool.Images) == 0 {
			continue
		}
		out = append(out, collectToolStepThumbs(fmt.Sprintf("%s:tl:%d", row.ID, idx), step.Tool)...)
	}
	return out
}

func collectToolStepThumbs(key string, entry *session.ToolCallEntry) []ToolThumbSpec {
	if entry == nil || len(entry.Images) == 0 {
		return nil
	}
	title := strings.TrimSpace(entry.Target)
	if title == "" {
		title = strings.TrimSpace(entry.ToolName)
	}
	if title == "" {
		title = locales.ImageLabel()
	}
	out := make([]ToolThumbSpec, 0, len(entry.Images))
	for imgIdx, img := range entry.Images {
		out = append(out, ToolThumbSpec{
			Key:      fmt.Sprintf("%s:toolimg:%d", key, imgIdx),
			Data:     img.Data,
			MimeType: img.MimeType,
			Title:    title,
		})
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
		anyVisible := false
		for i, sp := range specs {
			decodedIdx[i] = -1
			src := st.DecodeInlineImage(sp.Key, sp.Data, sp.MimeType)
			if src != nil {
				resolved[i] = src
				decodedIdx[i] = len(decoded)
				decoded = append(decoded, LightboxImage{Source: src, Title: sp.Title})
				anyVisible = true
			} else if st.IsImageLoading(sp.Key, sp.Data) {
				anyVisible = true
			}
		}
		if !anyVisible {
			return
		}
		shown := min(len(specs), maxShown)
		rest := len(specs) - shown
		ui.Row().Style(style.Align(style.Center), style.Gap(4), style.NoShrink(true)).Children(func() {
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
							style.Padding(1, 3),
							style.Radius(4),
							style.Cursor(style.CursorPointer),
							style.TextColor(style.Palette.TextMuted),
							style.Hover(style.TextColor(style.Palette.Text)),
						).
						OnClick(func() {
							st.OpenLightbox(decoded, targetIdx)
						}).
						Children(func() {
							ui.Text(moreText).Style(style.Font(ts.MonoFont), style.FontSize(11.5))
						})
				} else {
					ui.Text(moreText).Style(style.Font(ts.MonoFont), style.FontSize(11.5), style.TextColor(style.Palette.TextMuted))
				}
			}
			for i := 0; i < shown; i++ {
				sp := specs[i]
				src := resolved[i]
				if src == nil {
					if !st.IsImageLoading(sp.Key, sp.Data) {
						continue
					}
					ui.Box().Key(fmt.Sprintf("mini-load:%s:%d", keyPrefix, i)).Style(
						style.Width(thumbW),
						style.Height(thumbH),
						style.Radius(4),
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
						style.Radius(4),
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
						style.Radius(4),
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
						style.Padding(4),
						style.Radius(8),
						style.Background(theme.TooltipBg),
						style.BorderWidth(1),
						style.BorderColor(theme.TooltipBorder),
						style.Shadow(style.BoxShadow{X: 0, Y: 6, Blur: 18, Spread: 0, Color: theme.TooltipShadow}),
					)
					ui.Image(func() ui.ImageSource { return imgSrc }).Fit(ui.Contain).Style(style.Width(pw), style.Height(ph), style.Radius(5))
				})
			}
		})
	})
}

func viewImageThumbnails(st *State, keyPrefix string, images []gateway.ContentPart, title string, thumbW, thumbH float32, fit ui.Fit, alignEnd bool) {
	if len(images) == 0 {
		return
	}
	displayTitle := strings.TrimSpace(title)
	if displayTitle == "" {
		displayTitle = locales.ImageLabel()
	}
	ui.Dynamic(func() {
		st.ImageRev.Get()
		resolved := make([]ui.ImageSource, len(images))
		decoded := make([]LightboxImage, 0, len(images))
		decodedIdx := make([]int, len(images))
		anyVisible := false
		for idx, img := range images {
			decodedIdx[idx] = -1
			cacheKey := fmt.Sprintf("%s:%d", keyPrefix, idx)
			src := st.DecodeInlineImage(cacheKey, img.Data, img.MimeType)
			if src != nil {
				resolved[idx] = src
				decodedIdx[idx] = len(decoded)
				decoded = append(decoded, LightboxImage{Source: src, Title: displayTitle})
				anyVisible = true
			} else if st.IsImageLoading(cacheKey, img.Data) {
				anyVisible = true
			}
		}
		if !anyVisible {
			return
		}
		row := ui.Row().Style(style.Gap(8), style.Wrap(true))
		if alignEnd {
			row.Style(style.Justify(style.End), style.MaxWidth(style.Fill))
		}
		row.Children(func() {
			for idx, img := range images {
				src := resolved[idx]
				cacheKey := fmt.Sprintf("%s:%d", keyPrefix, idx)
				if src == nil {
					if !st.IsImageLoading(cacheKey, img.Data) {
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
						style.Radius(8),
						style.Background(theme.SurfaceCard),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSubtle),
						style.Align(style.Center),
						style.Justify(style.Center),
					).Children(func() {
						loading.Ring(loading.Options{Size: 14, Color: style.Palette.TextMuted})
					})
					continue
				}
				lbIndex := decodedIdx[idx]
				imgSrc := src
				btn := ui.ButtonBase().
					Key(fmt.Sprintf("thumb:%s:%d", keyPrefix, idx)).
					Label(locales.ImagePreviewIndex(displayTitle, idx+1)).
					Tooltip(locales.ImageZoomHint()).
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
