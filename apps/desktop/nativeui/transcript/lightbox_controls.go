package transcript

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func viewLightboxFilmstrip(st *State) {
	ui.Row().Style(
		style.Align(style.Center),
		style.Gap(theme.Space2),
		style.Padding(theme.Space1, theme.Space2),
		style.Radius(theme.RadiusLG),
		style.Background(theme.MediaPanel),
		style.BorderWidth(1),
		style.BorderColor(theme.MediaLine),
	).Children(func() {
		ui.Dynamic(func() {
			imgs := st.LightboxImages.Get()
			curIdx := st.LightboxIndex.Get()
			for i, item := range imgs {
				idx := i
				active := idx == curIdx
				borderCol := theme.MediaLine
				opacity := float32(0.58)
				if active {
					borderCol = style.Palette.Accent
					opacity = 1
				}
				btn := ui.ButtonBase().
					Key(fmt.Sprintf("lightbox-strip:%d", idx)).
					Label(locales.LightboxGoTo(idx+1)).
					Style(
						style.Width(42),
						style.Height(30),
						style.Radius(theme.RadiusXS),
						style.BorderWidth(func() float32 {
							if active {
								return 1.5
							}
							return 1
						}),
						style.BorderColor(borderCol),
						style.Opacity(opacity),
						style.Overflow(style.Clip),
						style.Cursor(style.CursorPointer),
						style.Hover(style.Opacity(1)),
					).
					OnClick(func() {
						st.LightboxIndex.Set(idx)
					})
				btn.Children(func() {
					src := func() ui.ImageSource { return item.Source }
					if item.Source == nil {
						src = st.Images.Thumb(item.Ref)
					}
					ui.Image(src).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
				})
			}
		})
	})
}

func viewLightboxToolbar(
	ts *theme.ThemeState,
	st *State,
	source func() lightboxSource,
	currentMetrics func() (float32, float32, float32, float32, float32),
	zoomSig *ui.Signal[float32],
	setZoom func(float32),
	resetView func(),
) {
	isDiagram := func() bool {
		imgs := st.LightboxImages.Get()
		idx := st.LightboxIndex.Get()
		return idx >= 0 && idx < len(imgs) && imgs[idx].Diagram
	}
	ui.DynamicOn(isDiagram, func(diagram bool) {
		bg := theme.MediaPanel
		fg := theme.MediaText
		muted := theme.MediaTextMuted
		hoverBg := theme.MediaHover
		lineCol := theme.MediaLine
		if diagram {
			bg = style.Palette.Background
			fg = style.Palette.Text
			muted = style.Palette.TextMuted
			hoverBg = theme.HoverBg
			lineCol = style.Palette.Border
		}
		ui.Row().Style(
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Gap(theme.Space2),
			style.Padding(theme.Space1, theme.Space2, theme.Space1, theme.Space4),
			style.Radius(theme.RadiusFull),
			style.Background(bg),
			style.BorderWidth(1),
			style.BorderColor(lineCol),
			style.Shadow(theme.ShadowDialog),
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
				if w, h := ui.ImageSize(source().src); w > 0 && h > 0 {
					parts = append(parts, fmt.Sprintf("%d × %d", int(w), int(h)))
				}
				if len(imgs) > 1 {
					parts = append(parts, fmt.Sprintf("%d / %d", idx+1, len(imgs)))
				}
				return strings.Join(parts, " · ")
			}).Style(
				theme.Text(theme.TextSM),
				style.TextColor(fg),
				style.SingleLine(true),
				style.MaxWidth(360),
			)

			ui.Box().Style(style.Width(1), style.Height(14), style.Background(lineCol))

			ui.Row().Style(style.Align(style.Center), style.Gap(theme.SpaceHalf)).Children(func() {
				viewLightboxToolIcon("lightbox-zoom-out", locales.ZoomOut(), "minus", muted, hoverBg, func() {
					setZoom(zoomSig.Peek() / 1.15)
				})
				ui.ButtonBase().
					Key("lightbox-zoom-reset").
					Label(locales.ZoomReset()).
					Tooltip(locales.ZoomResetTooltip()).
					Style(
						style.Padding(theme.Space1, theme.Space2),
						style.Radius(theme.RadiusFull),
						style.Cursor(style.CursorPointer),
						style.Hover(style.Background(hoverBg)),
					).
					OnClick(resetView).
					Children(func() {
						ui.Text(func() string {
							_, _, fitScale, _, _ := currentMetrics()
							pct := int(math.Round(float64(fitScale * zoomSig.Get() * 100)))
							if pct < 1 {
								pct = 1
							}
							return fmt.Sprintf("%d%%", pct)
						}).Style(
							style.FontFeatures("tnum"),
							theme.Text(theme.TextSM),
							style.TextColor(fg),
						)
					})
				viewLightboxToolIcon("lightbox-zoom-in", locales.ZoomIn(), "plus", muted, hoverBg, func() {
					setZoom(zoomSig.Peek() * 1.15)
				})
			})
		})
	})
}

func viewLightboxToolIcon(key, label, icon string, color, hoverBg style.Color, onClick func()) {
	b := ui.ButtonBase().
		Key(key).
		Label(label).
		Tooltip(label).
		Style(
			style.Width(theme.ControlSM),
			style.Height(theme.ControlSM),
			style.Radius(theme.RadiusXL),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Cursor(style.CursorPointer),
			style.Hover(style.Background(hoverBg)),
		).
		OnClick(onClick)
	b.Children(func() {
		theme.GlyphFor(b, icon, theme.IconMD, color)
	})
}

func viewLightboxControlWithDisabled(key, label string, isDiagram, disabled func() bool, renderIcon func(b ui.Element, fg style.Color), onClick func()) ui.Element {
	wrap := ui.Box()
	wrap.Children(func() {
		ui.DynamicOn(isDiagram, func(diagram bool) {
			bg := theme.MediaPanel
			hoverBg := theme.MediaPanelHover
			borderCol := theme.MediaLine
			fg := theme.MediaText
			if diagram {
				bg = style.Palette.Background
				hoverBg = theme.HoverBg
				borderCol = style.Palette.Border
				fg = style.Palette.Text
			}
			isDisabled := func() bool {
				return disabled != nil && disabled()
			}
			b := ui.ButtonBase().
				Key(key).
				Label(label).
				Tooltip(label).
				Disabled(isDisabled).
				Style(
					style.Width(theme.ControlXL),
					style.Height(theme.ControlXL),
					style.Radius(theme.RadiusFull),
					style.Align(style.Center),
					style.Justify(style.Center),
					style.Background(bg),
					style.BorderWidth(1),
					style.BorderColor(borderCol),
					style.Hover(style.Background(hoverBg)),
					style.Cursor(func() style.CursorShape {
						if isDisabled() {
							return style.CursorDefault
						}
						return style.CursorPointer
					}),
					style.Opacity(func() float32 {
						if isDisabled() {
							return 0.42
						}
						return 1
					}),
				).
				OnClick(onClick)
			b.Children(func() {
				renderIcon(b, fg)
			})
		})
	})
	return wrap
}

func viewLightboxControlWith(key, label string, isDiagram func() bool, renderIcon func(b ui.Element, fg style.Color), onClick func()) ui.Element {
	return viewLightboxControlWithDisabled(key, label, isDiagram, nil, renderIcon, onClick)
}

func viewLightboxControl(key, label, icon string, isDiagram func() bool, onClick func()) ui.Element {
	return viewLightboxControlWith(key, label, isDiagram, func(b ui.Element, fg style.Color) {
		theme.GlyphFor(b, icon, theme.IconXL, fg)
	}, onClick)
}

func viewLightboxControlDisabled(key, label, icon string, isDiagram, disabled func() bool, onClick func()) ui.Element {
	return viewLightboxControlWithDisabled(key, label, isDiagram, disabled, func(b ui.Element, fg style.Color) {
		theme.GlyphFor(b, icon, theme.IconXL, fg)
	}, onClick)
}

func viewLightboxStaticControl(key, label, icon string, isDiagram func() bool, onClick func()) ui.Element {
	return viewLightboxControlWith(key, label, isDiagram, func(b ui.Element, fg style.Color) {
		theme.StaticIconFor(b, icon, theme.IconXL, fg, fg)
	}, onClick)
}
