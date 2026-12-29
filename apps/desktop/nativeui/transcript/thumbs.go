package transcript

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type ToolThumbSpec struct {
	Key        string
	Data       string
	MimeType   string
	Title      string
	File       string
	Attachable bool
	FileName   string
	SourceKey  string
}

func collectToolGroupThumbs(row session.TimelineRow) []ToolThumbSpec {
	var out []ToolThumbSpec
	for idx, step := range row.Steps {
		if step.Tool == nil || step.Tool.ImageTotal() == 0 || step.Tool.ToolName == "generate_images" {
			continue
		}
		out = append(out, collectToolStepThumbs(fmt.Sprintf("%s:tl:%d", row.ID, idx), step.Tool)...)
	}
	return out
}

func imageThumbs(keyPrefix, title string, images []gateway.ContentPart) []ToolThumbSpec {
	out := make([]ToolThumbSpec, len(images))
	for i, img := range images {
		out[i] = ToolThumbSpec{
			Key:       fmt.Sprintf("%s:%d", keyPrefix, i),
			Data:      img.Data,
			MimeType:  img.MimeType,
			Title:     title,
			SourceKey: lightboxSourceKey(img.Data),
		}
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

func viewThumb(src func() ui.ImageSource, waiting func(), content func(src func() ui.ImageSource)) {
	ui.Loading(waiting, func() {
		ui.Show(func() bool { return src() != nil }, func() { content(src) })
	})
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
	shown := min(len(specs), maxShown)
	rest := len(specs) - shown
	frame := style.Of(
		style.Width(thumbW),
		style.Height(thumbH),
		style.Radius(theme.RadiusXS),
		style.Background(theme.SurfaceCard),
		style.BorderWidth(1),
		style.BorderColor(theme.BorderSubtle),
	)
	ui.Row().Style(style.Align(style.Center), style.Gap(theme.Space1), style.NoShrink(true)).Children(func() {
		if rest > 0 {
			moreText := fmt.Sprintf("+%d", rest)
			if interactive {
				var moreBtn ui.Element
				moreBtn = ui.ButtonBase().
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
						st.OpenLightboxFrom(st.lightboxImages(specs), shown, moreBtn.Bounds())
					}).
					Children(func() {
						ui.Text(moreText).Style(style.Font(ts.BodyFont), theme.Text(theme.TextSM))
					})
			} else {
				ui.Text(moreText).Style(style.Font(ts.BodyFont), theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted))
			}
		}
		for i, sp := range specs[:shown] {
			load := st.Images.Thumb
			if !interactive {
				load = st.Images.MiniThumb
			}
			viewThumb(load(st.imageRef(sp)), func() {
				ui.Box().Key(fmt.Sprintf("mini-load:%s:%d", keyPrefix, i)).Style(frame)
			}, func(src func() ui.ImageSource) {
				if !interactive {
					ui.Box().Key(fmt.Sprintf("mini:%s:%d", keyPrefix, i)).Style(frame, style.Overflow(style.Clip)).Children(func() {
						ui.Image(src).Fit(ui.Cover).Style(style.Width(thumbW), style.Height(thumbH))
					})
					return
				}
				var btn ui.Element
				btn = ui.ButtonBase().
					Key(fmt.Sprintf("mini:%s:%d", keyPrefix, i)).
					Label(locales.ImagePreviewTitle(sp.Title)).
					Style(
						frame,
						style.Overflow(style.Clip),
						style.Cursor(style.CursorPointer),
						style.Hover(style.BorderColor(style.Palette.Accent)),
					).
					OnClick(func() {
						st.OpenLightboxFrom(st.lightboxImages(specs), i, btn.Bounds())
					})
				btn.Children(func() {
					ui.Image(src).Fit(ui.Cover).Style(style.Width(thumbW), style.Height(thumbH))
				})
				ui.TooltipBase(btn, sp.Title, func(tip ui.Element) {
					nw, nh := ui.ImageSize(ui.Untrack(src))
					pw, ph := fitPreviewSize(nw, nh, 260, 200)
					tip.Style(
						style.Padding(theme.Space1),
						theme.TooltipSurface(),
					)
					ui.Image(src).Fit(ui.Contain).Style(style.Width(pw), style.Height(ph), style.Radius(theme.RadiusXS))
				})
			})
		}
	})
}

func viewImageThumbnails(st *State, keyPrefix string, images []gateway.ContentPart, title string, thumbW, thumbH float32, fit ui.Fit, alignEnd bool) {
	displayTitle := cmp.Or(strings.TrimSpace(title), locales.ImageLabel())
	specs := imageThumbs(keyPrefix, displayTitle, images)
	for i := range specs {
		specs[i].Attachable = true
	}
	viewThumbnails(st, keyPrefix, specs, thumbW, thumbH, fit, alignEnd)
}

func viewThumbnails(st *State, keyPrefix string, specs []ToolThumbSpec, thumbW, thumbH float32, fit ui.Fit, alignEnd bool) {
	if len(specs) == 0 {
		return
	}
	row := ui.Row().Style(style.Gap(theme.Space2), style.Wrap(true))
	if alignEnd {
		row.Style(style.Justify(style.End), style.MaxWidth(style.Fill))
	}
	row.Children(func() {
		for idx, sp := range specs {
			viewThumb(st.Images.Thumb(st.imageRef(sp)), func() {
				w := thumbW
				if w <= 0 {
					w = max(float32(96), thumbH)
				}
				ui.Box().Key(fmt.Sprintf("thumb-loading:%s:%d", keyPrefix, idx)).Style(
					style.Width(w),
					style.Height(thumbH),
					style.Radius(theme.RadiusMD),
					style.Background(theme.SurfaceCard),
					style.BorderWidth(1),
					style.BorderColor(theme.BorderSubtle),
					style.Align(style.Center),
					style.Justify(style.Center),
				).Children(func() {
					kit.Spinner(theme.IconMD, theme.Cyan)
				})
			}, func(src func() ui.ImageSource) {
				var btn ui.Element
				btn = ui.ButtonBase().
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
						st.OpenLightboxFrom(st.lightboxImages(specs), idx, btn.Bounds())
					}).
					Children(func() {
						img := ui.Image(src).Fit(fit)
						w := thumbW
						if w <= 0 {
							if iw, ih := ui.ImageSize(ui.Untrack(src)); iw > 0 && ih > 0 {
								w = min(float32(240), max(float32(56), thumbH*(iw/ih)))
							}
						}
						if w > 0 {
							img.Style(style.Width(w))
						}
						img.Style(style.Height(thumbH))
					})
			})
		}
	})
}
