package transcript

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	lightboxMinZoom float32 = 0.5
	lightboxMaxZoom float32 = 6.0
)

var (
	lightboxCheckerA = style.Hex("#1B1D24")
	lightboxCheckerB = style.Hex("#232630")
	lightboxDialogTx = &ui.Transition{
		Animation:    ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut},
		ExitDuration: 110 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
		Pose:         true,
	}
)

func computeFittedImageSize(imgW, imgH, maxW, maxH float32) (float32, float32, float32) {
	if imgW <= 0 || imgH <= 0 {
		w := min(float32(480), max(float32(160), maxW*0.7))
		h := min(float32(360), max(float32(120), maxH*0.7))
		return w, h, 1
	}
	if maxW <= 0 || maxH <= 0 {
		return imgW, imgH, 1
	}
	fitScale := min(maxW/imgW, maxH/imgH)
	if fitScale > 1 {
		fitScale = 1
	}
	return max(1, imgW*fitScale), max(1, imgH*fitScale), fitScale
}

func clampLightboxZoom(z float32) float32 {
	return min(lightboxMaxZoom, max(lightboxMinZoom, z))
}

func clampLightboxPan(panX, panY, dispW, dispH, stageW, stageH float32) (float32, float32) {
	maxX := max(float32(0), (dispW-stageW)/2+48)
	maxY := max(float32(0), (dispH-stageH)/2+48)
	if dispW <= stageW {
		maxX = 0
	}
	if dispH <= stageH {
		maxY = 0
	}
	return min(maxX, max(-maxX, panX)), min(maxY, max(-maxY, panY))
}

func drawCheckerboard(p *ui.Painter, r ui.Rect) {
	p.Fill(r, lightboxCheckerA, 0)
	const tile float32 = 10
	vis := p.Visible()
	x0 := max(r.X, vis.X)
	y0 := max(r.Y, vis.Y)
	x1 := min(r.X+r.W, vis.X+vis.W)
	y1 := min(r.Y+r.H, vis.Y+vis.H)
	if x1 <= x0 || y1 <= y0 {
		return
	}
	startCol := int(math.Floor(float64((x0 - r.X) / tile)))
	startRow := int(math.Floor(float64((y0 - r.Y) / tile)))
	for row := startRow; ; row++ {
		ty := r.Y + float32(row)*tile
		if ty >= y1 {
			break
		}
		th := min(tile, y1-ty)
		for col := startCol; ; col++ {
			tx := r.X + float32(col)*tile
			if tx >= x1 {
				break
			}
			if (row+col)&1 == 1 {
				tw := min(tile, x1-tx)
				p.Fill(ui.Rect{X: tx, Y: ty, W: tw, H: th}, lightboxCheckerB, 0)
			}
		}
	}
}

func viewImageLightbox(ts *theme.ThemeState, st *State) {
	ui.Watch(st.LightboxOpen.Get, func(open, _ bool) {
		if !open {
			st.LightboxImages.Set(nil)
			st.LightboxIndex.Set(0)
		}
	})
	ui.DialogBase(st.LightboxOpen, func(backdrop, panel ui.Element) {
		c := ui.Current()
		bar := c.TitleBar()
		zoomSig := ui.NewSignal(float32(1))
		panXSig := ui.NewSignal(float32(0))
		panYSig := ui.NewSignal(float32(0))
		stageWSig := ui.NewSignal(float32(0))
		stageHSig := ui.NewSignal(float32(0))

		resetView := func() {
			zoomSig.Set(1)
			panXSig.Set(0)
			panYSig.Set(0)
		}
		ui.Watch(st.LightboxIndex.Get, func(_, _ int) {
			resetView()
		})

		currentImage := func() (LightboxImage, bool) {
			imgs := st.LightboxImages.Peek()
			idx := st.LightboxIndex.Peek()
			if idx < 0 || idx >= len(imgs) {
				return LightboxImage{}, false
			}
			return imgs[idx], true
		}

		currentMetrics := func() (float32, float32, float32, float32, float32) {
			sw, sh := stageWSig.Get(), stageHSig.Get()
			imgs := st.LightboxImages.Get()
			idx := st.LightboxIndex.Get()
			if idx < 0 || idx >= len(imgs) {
				return 0, 0, 1, sw, sh
			}
			iw, ih := ui.ImageSize(imgs[idx].Source)
			fw, fh, fitScale := computeFittedImageSize(iw, ih, sw, sh)
			return fw, fh, fitScale, sw, sh
		}

		setZoom := func(next float32) {
			clamped := clampLightboxZoom(next)
			zoomSig.Set(clamped)
			if clamped <= 1.001 {
				panXSig.Set(0)
				panYSig.Set(0)
				return
			}
			cur, ok := currentImage()
			if !ok {
				return
			}
			iw, ih := ui.ImageSize(cur.Source)
			fw, fh, _ := computeFittedImageSize(iw, ih, stageWSig.Peek(), stageHSig.Peek())
			px, py := clampLightboxPan(panXSig.Peek(), panYSig.Peek(), fw*clamped, fh*clamped, stageWSig.Peek(), stageHSig.Peek())
			panXSig.Set(px)
			panYSig.Set(py)
		}

		toggleNaturalZoom := func() {
			if math.Abs(float64(zoomSig.Peek()-1)) > 0.02 {
				resetView()
				return
			}
			cur, ok := currentImage()
			if !ok {
				return
			}
			iw, ih := ui.ImageSize(cur.Source)
			_, _, fitScale := computeFittedImageSize(iw, ih, stageWSig.Peek(), stageHSig.Peek())
			if fitScale > 0 && fitScale < 0.96 {
				setZoom(1 / fitScale)
				return
			}
			setZoom(2)
		}

		topSafe := func() float32 {
			return max(bar.Get().Height, float32(42)) + 8
		}

		backdrop.Style(
			style.Background(style.RGBA(8, 9, 12, 0.86)),
			style.Align(style.Center),
			style.Justify(style.Center),
		)

		ui.Shortcut(0, ui.KeyLeft, func() { st.StepLightbox(-1) })
		ui.Shortcut(0, ui.KeyRight, func() { st.StepLightbox(1) })
		ui.Shortcut(0, ui.KeyEqual, func() { setZoom(zoomSig.Peek() * 1.25) })
		ui.Shortcut(0, ui.KeyMinus, func() { setZoom(zoomSig.Peek() / 1.25) })
		ui.Shortcut(0, ui.Key0, resetView)

		panel.
			Key("image-lightbox").
			Label(locales.LightboxLabel()).
			Focusable().
			AutoFocus().
			Style(
				style.Width(style.Fill),
				style.Height(style.Fill),
				style.Background(style.Transparent),
				style.Enter(style.Opacity(0), style.Scale(0.97)),
				style.Exit(style.Opacity(0), style.Scale(0.98)),
				ui.Animate(lightboxDialogTx),
			)

		ui.Column().Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Padding(func() style.Edges { return style.Pad(topSafe(), 64, 20, 64) }),
			style.Gap(12),
		).Children(func() {
			var dragging bool
			var moved bool
			var pressX, pressY float32
			var startPanX, startPanY float32
			var frameEl ui.Element

			stage := ui.Box().
				Key("lightbox-stage").
				Style(
					style.Grow(1),
					style.Width(style.Fill),
					style.MinHeight(0),
					style.Align(style.Center),
					style.Justify(style.Center),
					style.Overflow(style.Clip),
				).
				OnScroll(func(ev ui.ScrollEvent) bool {
					_, dy := ev.Distance()
					if dy == 0 {
						return false
					}
					factor := float32(math.Pow(1.0025, float64(-dy)))
					setZoom(zoomSig.Peek() * factor)
					return true
				}).
				OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button != 0 {
							return
						}
						dragging = true
						moved = false
						pressX, pressY = ev.Window.X, ev.Window.Y
						startPanX, startPanY = panXSig.Peek(), panYSig.Peek()
					case ui.PointerMove:
						if !dragging {
							return
						}
						dx := ev.Window.X - pressX
						dy := ev.Window.Y - pressY
						if math.Hypot(float64(dx), float64(dy)) > 4 {
							moved = true
						}
						if zoomSig.Peek() > 1.001 {
							cur, ok := currentImage()
							if !ok {
								return
							}
							iw, ih := ui.ImageSize(cur.Source)
							fw, fh, _ := computeFittedImageSize(iw, ih, stageWSig.Peek(), stageHSig.Peek())
							z := zoomSig.Peek()
							px, py := clampLightboxPan(startPanX+dx, startPanY+dy, fw*z, fh*z, stageWSig.Peek(), stageHSig.Peek())
							panXSig.Set(px)
							panYSig.Set(py)
						}
					case ui.PointerRelease:
						if !dragging {
							return
						}
						dragging = false
						if moved {
							return
						}
						inFrame := frameEl.Bounds().Contains(ev.Window)
						if inFrame {
							if ev.Clicks >= 2 {
								toggleNaturalZoom()
							}
							return
						}
						st.CloseLightbox()
					case ui.PointerCancel:
						dragging = false
					}
				})

			stageSize := stage.Size()
			ui.Watch(func() ui.Size { return stageSize.Get() }, func(sz, _ ui.Size) {
				if sz.Width > 0 && sz.Height > 0 {
					stageWSig.Set(sz.Width)
					stageHSig.Set(sz.Height)
				}
			})

			stage.Children(func() {
				ui.Dynamic(func() {
					imgs := st.LightboxImages.Get()
					idx := st.LightboxIndex.Get()
					if idx < 0 || idx >= len(imgs) {
						return
					}
					cur := imgs[idx]
					frameEl = ui.Box().
						Key("lightbox-frame").
						Style(
							style.Width(func() style.Length {
								fw, _, _, _, _ := currentMetrics()
								return style.Px(fw * zoomSig.Get())
							}),
							style.Height(func() style.Length {
								_, fh, _, _, _ := currentMetrics()
								return style.Px(fh * zoomSig.Get())
							}),
							style.X(panXSig.Get),
							style.Y(panYSig.Get),
							style.Radius(8),
							style.BorderWidth(1),
							style.BorderColor(style.RGBA(255, 255, 255, 0.14)),
							style.Overflow(style.Clip),
							style.Shadow(style.BoxShadow{X: 0, Y: 14, Blur: 36, Spread: 0, Color: style.RGBA(0, 0, 0, 0.5)}),
						).
						Draw(drawCheckerboard)
					frameEl.Children(func() {
						ui.Image(func() ui.ImageSource { return cur.Source }).
							Fit(ui.Contain).
							Key("lightbox-image").
							Style(style.Width(style.Fill), style.Height(style.Fill))
					})
				})
			})

			ui.Column().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Show(func() bool { return len(st.LightboxImages.Get()) > 1 }, func() {
					viewLightboxFilmstrip(st)
				})
				viewLightboxToolbar(ts, st, currentMetrics, zoomSig, setZoom, resetView)
			})
		})

		ui.Show(func() bool {
			return len(st.LightboxImages.Get()) > 1 && st.LightboxIndex.Get() > 0
		}, func() {
			viewLightboxControl("lightbox-prev", locales.LightboxPrev(), "chevron-left", func() {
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
			viewLightboxControl("lightbox-next", locales.LightboxNext(), "chevron-right", func() {
				st.StepLightbox(1)
			}).Style(
				style.Position(style.Absolute),
				style.Right(16),
				style.Top(style.Percent(50)),
				style.Margin(-18, 0, 0, 0),
			)
		})

		viewLightboxControl("lightbox-close", locales.LightboxClose(), "x", func() {
			st.CloseLightbox()
		}).Style(
			style.Position(style.Absolute),
			style.Top(func() style.Length { return style.Px(topSafe()) }),
			style.Right(16),
		)
	})
}

func viewLightboxFilmstrip(st *State) {
	ui.Row().Style(
		style.Align(style.Center),
		style.Gap(6),
		style.Padding(5, 8),
		style.Radius(10),
		style.Background(style.RGBA(18, 20, 26, 0.84)),
		style.BorderWidth(1),
		style.BorderColor(style.RGBA(255, 255, 255, 0.12)),
	).Children(func() {
		ui.Dynamic(func() {
			imgs := st.LightboxImages.Get()
			curIdx := st.LightboxIndex.Get()
			for i, item := range imgs {
				idx := i
				src := item.Source
				active := idx == curIdx
				borderCol := style.RGBA(255, 255, 255, 0.14)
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
						style.Radius(5),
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
					ui.Image(func() ui.ImageSource { return src }).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
				})
			}
		})
	})
}

func viewLightboxToolbar(
	ts *theme.ThemeState,
	st *State,
	currentMetrics func() (float32, float32, float32, float32, float32),
	zoomSig *ui.Signal[float32],
	setZoom func(float32),
	resetView func(),
) {
	fg := style.RGBA(255, 255, 255, 0.92)
	muted := style.RGBA(255, 255, 255, 0.68)
	ui.Row().Style(
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Gap(8),
		style.Padding(4, 6, 4, 14),
		style.Radius(999),
		style.Background(style.RGBA(18, 20, 26, 0.88)),
		style.BorderWidth(1),
		style.BorderColor(style.RGBA(255, 255, 255, 0.14)),
		style.Shadow(style.BoxShadow{X: 0, Y: 6, Blur: 20, Spread: 0, Color: style.RGBA(0, 0, 0, 0.35)}),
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
			style.TextColor(fg),
			style.SingleLine(true),
			style.MaxWidth(360),
		)

		ui.Box().Style(style.Width(1), style.Height(14), style.Background(style.RGBA(255, 255, 255, 0.16)))

		ui.Row().Style(style.Align(style.Center), style.Gap(2)).Children(func() {
			viewLightboxToolIcon("lightbox-zoom-out", locales.ZoomOut(), "minus", muted, fg, func() {
				setZoom(zoomSig.Peek() / 1.25)
			})
			ui.ButtonBase().
				Key("lightbox-zoom-reset").
				Label(locales.ZoomReset()).
				Tooltip(locales.ZoomResetTooltip()).
				Style(
					style.Padding(3, 6),
					style.Radius(999),
					style.Cursor(style.CursorPointer),
					style.Hover(style.Background(style.RGBA(255, 255, 255, 0.12))),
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
						style.Font(ts.MonoFont),
						style.FontSize(11.5),
						style.TextColor(fg),
					)
				})
			viewLightboxToolIcon("lightbox-zoom-in", locales.ZoomIn(), "plus", muted, fg, func() {
				setZoom(zoomSig.Peek() * 1.25)
			})
		})
	})
}

func viewLightboxToolIcon(key, label, icon string, color, hoverColor style.Color, onClick func()) {
	b := ui.ButtonBase().
		Key(key).
		Label(label).
		Tooltip(label).
		Style(
			style.Width(24),
			style.Height(24),
			style.Radius(12),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Cursor(style.CursorPointer),
			style.Hover(style.Background(style.RGBA(255, 255, 255, 0.12))),
		).
		OnClick(onClick)
	b.Children(func() {
		theme.GlyphFor(b, icon, 13, color)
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
			style.Background(style.RGBA(18, 20, 26, 0.72)),
			style.BorderWidth(1),
			style.BorderColor(style.RGBA(255, 255, 255, 0.16)),
			style.Hover(style.Background(style.RGBA(34, 38, 48, 0.88))),
			style.Cursor(style.CursorPointer),
		).
		OnClick(onClick)
	return b.Children(func() {
		theme.GlyphFor(b, icon, 18, fg)
	})
}
