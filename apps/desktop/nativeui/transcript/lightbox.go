package transcript

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	lightboxMinZoom        float32 = 0.5
	lightboxMaxZoom        float32 = 6.0
	diagramMaxDisplayScale float32 = 2.0
)

var (
	lightboxCheckerA = theme.MediaCheckerA
	lightboxCheckerB = theme.MediaCheckerB
)

func computeFittedMediaSize(imgW, imgH, maxW, maxH, maxFit float32) (float32, float32, float32) {
	if imgW <= 0 || imgH <= 0 {
		w := min(float32(480), max(float32(160), maxW*0.7))
		h := min(float32(360), max(float32(120), maxH*0.7))
		return w, h, 1
	}
	if maxW <= 0 || maxH <= 0 {
		return imgW, imgH, 1
	}
	fitScale := min(maxW/imgW, maxH/imgH)
	if fitScale > maxFit {
		fitScale = maxFit
	}
	return max(1, imgW*fitScale), max(1, imgH*fitScale), fitScale
}

func lightboxMaxFit(diagram bool) float32 {
	if diagram {
		return diagramMaxDisplayScale
	}
	return 1
}

func clampLightboxZoom(z float32) float32 {
	return min(lightboxMaxZoom, max(lightboxMinZoom, z))
}

func clampDiagramZoom(z, fitScale float32) float32 {
	if fitScale <= 0 {
		fitScale = 1
	}
	minZ := min(float32(1), lightboxMinZoom/fitScale)
	maxZ := max(float32(1), diagramMaxDisplayScale/fitScale)
	return min(maxZ, max(minZ, z))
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
			st.LightboxOrigin = ui.Rect{}
		}
	})
	kit.DialogBase(st.LightboxOpen, func(backdrop, panel ui.Element) {
		c := ui.Current()
		bar := c.TitleBar()
		zoomSig := ui.NewSignal(float32(1))
		panXSig := ui.NewSignal(float32(0))
		panYSig := ui.NewSignal(float32(0))
		stageWSig := ui.NewSignal(float32(0))
		stageHSig := ui.NewSignal(float32(0))
		an := newAnnotateSession()

		resetView := func() {
			zoomSig.Set(1)
			panXSig.Set(0)
			panYSig.Set(0)
		}
		ui.Watch(st.LightboxIndex.Get, func(_, _ int) {
			an.exit()
			resetView()
			if cur := st.currentLightboxImage(); cur != nil && cur.Capture {
				natW, natH := ui.ImageSize(cur.Source)
				an.enter(c, natW, natH, resetView)
			}
		})

		source := st.loadLightboxSource()
		currentImage := func() (LightboxImage, bool) {
			cur := ui.Untrack(source)
			if cur.src == nil {
				return LightboxImage{}, false
			}
			return LightboxImage{Source: cur.src, Diagram: cur.of.Diagram}, true
		}

		isDiagram := func() bool {
			cur := st.currentLightboxImage()
			return cur != nil && cur.Diagram
		}

		currentMetrics := func() (float32, float32, float32, float32, float32) {
			sw, sh := stageWSig.Get(), stageHSig.Get()
			cur := source()
			if cur.src == nil {
				return 0, 0, 1, sw, sh
			}
			iw, ih := ui.ImageSize(cur.src)
			fw, fh, fitScale := computeFittedMediaSize(iw, ih, sw, sh, lightboxMaxFit(cur.of.Diagram))
			return fw, fh, fitScale, sw, sh
		}

		setZoomAt := func(next float32, anchorX, anchorY float32, hasAnchor bool) {
			cur, ok := currentImage()
			if !ok {
				return
			}
			sw, sh := stageWSig.Peek(), stageHSig.Peek()
			iw, ih := ui.ImageSize(cur.Source)
			fw, fh, fitScale := computeFittedMediaSize(iw, ih, sw, sh, lightboxMaxFit(cur.Diagram))
			oldZoom := zoomSig.Peek()
			clamped := clampLightboxZoom(next)
			if cur.Diagram {
				clamped = clampDiagramZoom(next, fitScale)
			}
			zoomSig.Set(clamped)
			if fw*clamped <= sw && fh*clamped <= sh {
				panXSig.Set(0)
				panYSig.Set(0)
				return
			}
			px, py := panXSig.Peek(), panYSig.Peek()
			if hasAnchor && oldZoom > 0 {
				ratio := clamped / oldZoom
				px = anchorX - (anchorX-px)*ratio
				py = anchorY - (anchorY-py)*ratio
			}
			px, py = clampLightboxPan(px, py, fw*clamped, fh*clamped, sw, sh)
			panXSig.Set(px)
			panYSig.Set(py)
		}

		setZoom := func(next float32) {
			setZoomAt(next, 0, 0, false)
		}

		toggleNaturalZoom := func(anchorX, anchorY float32, hasAnchor bool) {
			if math.Abs(float64(zoomSig.Peek()-1)) > 0.02 {
				resetView()
				return
			}
			cur, ok := currentImage()
			if !ok {
				return
			}
			iw, ih := ui.ImageSize(cur.Source)
			_, _, fitScale := computeFittedMediaSize(iw, ih, stageWSig.Peek(), stageHSig.Peek(), lightboxMaxFit(cur.Diagram))
			if cur.Diagram {
				if fitScale > 0 && math.Abs(float64(fitScale-1)) > 0.02 {
					setZoomAt(1/fitScale, anchorX, anchorY, hasAnchor)
				}
				return
			}
			if fitScale > 0 && fitScale < 0.96 {
				setZoomAt(1/fitScale, anchorX, anchorY, hasAnchor)
				return
			}
			setZoomAt(2, anchorX, anchorY, hasAnchor)
		}

		topSafe := func() float32 {
			return max(bar.Get().Height, float32(42)) + 8
		}

		backdrop.Style(
			style.Background(theme.MediaScrim),
			style.Align(style.Center),
			style.Justify(style.Center),
			kit.DialogBackdropMotion(),
		)
		ui.Watch(isDiagram, func(diagram, _ bool) {
			if diagram {
				backdrop.Style(style.Background(style.Palette.Background))
			} else {
				backdrop.Style(style.Background(theme.MediaScrim))
			}
		})

		ui.Shortcut(0, ui.KeyLeft, func() {
			if !an.editing.Peek() {
				st.StepLightbox(-1)
			}
		})
		ui.Shortcut(0, ui.KeyRight, func() {
			if !an.editing.Peek() {
				st.StepLightbox(1)
			}
		})
		ui.Shortcut(0, ui.KeyEqual, func() {
			if !an.editing.Peek() {
				setZoom(zoomSig.Peek() * 1.15)
			}
		})
		ui.Shortcut(ui.Shift, ui.KeyEqual, func() {
			if !an.editing.Peek() {
				setZoom(zoomSig.Peek() * 1.15)
			}
		})
		ui.Shortcut(0, ui.KeyMinus, func() {
			if !an.editing.Peek() {
				setZoom(zoomSig.Peek() / 1.15)
			}
		})
		ui.Shortcut(0, ui.Key0, func() {
			if !an.editing.Peek() {
				resetView()
			}
		})

		panel.
			Key("image-lightbox").
			Label(func() string {
				if isDiagram() {
					return locales.DiagramPreviewLabel()
				}
				return locales.LightboxLabel()
			}).
			Focusable().
			AutoFocus().
			Style(
				style.Width(style.Fill),
				style.Height(style.Fill),
				style.Background(style.Transparent),
				kit.DialogPanelMotion(),
			)
		an.panelEl = panel

		var stage, tools ui.Element
		var pressedAt ui.Point
		var pressedOutside bool
		ui.Column().OnPointer(func(ev ui.PointerEvent) {
			if an.editing.Peek() {
				pressedOutside = false
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				pressedAt = ev.Window
				pressedOutside = ev.Button == 0 && !stage.Bounds().Contains(ev.Window) && !tools.Bounds().Contains(ev.Window)
			case ui.PointerRelease:
				if pressedOutside && math.Hypot(float64(ev.Window.X-pressedAt.X), float64(ev.Window.Y-pressedAt.Y)) <= 4 {
					st.CloseLightbox()
				}
				pressedOutside = false
			case ui.PointerCancel:
				pressedOutside = false
			}
		}).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Padding(func() style.Edges {
				top := topSafe()
				if an.editing.Get() {
					top += annotateToolbarRoom
				}
				return style.Pad(top, 2*theme.Space8, theme.Space5, 2*theme.Space8)
			}),
			style.Gap(theme.Space3),
		).Children(func() {
			var dragging bool
			var moved bool
			var pressX, pressY float32
			var startPanX, startPanY float32
			var frameEl ui.Element

			stage = ui.Box().
				Key("lightbox-stage").
				Style(
					style.Grow(1),
					style.Width(style.Fill),
					style.MinHeight(0),
					style.Align(style.Center),
					style.Justify(style.Center),
					style.Overflow(style.Clip),
					kit.LightboxStageMotion(st.LightboxOrigin, c.Size().Peek()),
				).
				OnScroll(func(ev ui.ScrollEvent) bool {
					if an.editing.Peek() {
						return false
					}
					_, dy := ev.Distance()
					if dy == 0 {
						return false
					}
					step := max(-120.0, min(120.0, float64(-dy)))
					factor := float32(math.Pow(1.0008, step))
					sb := stage.Bounds()
					anchorX := ev.X - sb.W/2
					anchorY := ev.Y - sb.H/2
					setZoomAt(zoomSig.Peek()*factor, anchorX, anchorY, true)
					return true
				}).
				OnPointer(func(ev ui.PointerEvent) {
					if an.editing.Peek() {
						return
					}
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
						cur, ok := currentImage()
						if !ok {
							return
						}
						sw, sh := stageWSig.Peek(), stageHSig.Peek()
						iw, ih := ui.ImageSize(cur.Source)
						fw, fh, _ := computeFittedMediaSize(iw, ih, sw, sh, lightboxMaxFit(cur.Diagram))
						z := zoomSig.Peek()
						if fw*z > sw || fh*z > sh {
							px, py := clampLightboxPan(startPanX+dx, startPanY+dy, fw*z, fh*z, sw, sh)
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
								sb := stage.Bounds()
								toggleNaturalZoom(ev.Window.X-(sb.X+sb.W/2), ev.Window.Y-(sb.Y+sb.H/2), true)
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
					shown := source()
					if shown.of == nil {
						return
					}
					if shown.src == nil {
						frameEl = ui.Box().Key("lightbox-frame")
						frameEl.Children(func() {
							if shown.failed {
								theme.StaticIcon("circle-alert", theme.IconXL, style.Palette.Danger)
							} else {
								kit.Spinner(theme.IconXL, theme.Cyan)
							}
						})
						return
					}
					cur := shown.of
					frameAttrs := []style.Attr{
						style.NoShrink(true),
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
					}
					if cur.Diagram {
						frameAttrs = append(frameAttrs, style.Cursor(style.CursorGrab))
					} else {
						frameAttrs = append(frameAttrs,
							style.Radius(theme.RadiusMD),
							style.BorderWidth(1),
							style.BorderColor(theme.MediaLine),
							style.Overflow(style.Clip),
							style.Shadow(theme.ShadowDialog),
						)
					}
					frameEl = ui.Box().Key("lightbox-frame").Label(locales.ImagePreviewTitle(cur.Title)).Style(frameAttrs...)
					if !cur.Diagram {
						frameEl.Draw(drawCheckerboard)
					}
					frameEl.Children(func() {
						ui.Image(func() ui.ImageSource { return shown.src }).
							Fit(ui.Contain).
							Key("lightbox-image").
							Style(style.Width(style.Fill), style.Height(style.Fill))
						viewAnnotateOverlay(an, shown.src)
					})
				})
			})

			tools = ui.Column().Style(
				style.Align(style.Center),
				style.Gap(theme.Space2),
				ui.Animate(kit.FadeTx),
				style.Enter(style.Opacity(0)),
				style.Exit(style.Opacity(0)),
			)
			tools.Children(func() {
				ui.Show(func() bool { return !an.editing.Get() }, func() {
					ui.Show(func() bool { return len(st.LightboxImages.Get()) > 1 }, func() {
						viewLightboxFilmstrip(st)
					})
					viewLightboxToolbar(ts, st, source, currentMetrics, zoomSig, setZoom, resetView)
				})
			})
		})

		viewAnnotateToolbar(ts, st, c, an, topSafe, source)

		ui.Show(func() bool {
			return !an.editing.Get() && len(st.LightboxImages.Get()) > 1 && st.LightboxIndex.Get() > 0
		}, func() {
			viewLightboxControl("lightbox-prev", locales.LightboxPrev(), "chevron-left", isDiagram, func() {
				st.StepLightbox(-1)
			}).Style(
				style.Position(style.Absolute),
				style.Left(16),
				style.Top(style.Percent(50)),
				style.Margin(-theme.Space4, 0, 0, 0),
			)
		})

		ui.Show(func() bool {
			imgs := st.LightboxImages.Get()
			return !an.editing.Get() && len(imgs) > 1 && st.LightboxIndex.Get() < len(imgs)-1
		}, func() {
			viewLightboxControl("lightbox-next", locales.LightboxNext(), "chevron-right", isDiagram, func() {
				st.StepLightbox(1)
			}).Style(
				style.Position(style.Absolute),
				style.Right(16),
				style.Top(style.Percent(50)),
				style.Margin(-theme.Space4, 0, 0, 0),
			)
		})

		ui.Show(func() bool { return !an.editing.Get() || st.capturing() }, func() {
			ui.Row().Style(
				style.Position(style.Absolute),
				style.Top(func() style.Length { return style.Px(topSafe()) }),
				style.Right(16),
				style.Gap(theme.Space2),
				style.Align(style.Center),
			).Children(func() {
				ui.Show(func() bool {
					return !an.editing.Get() && st.canAnnotateLightboxImage(st.currentLightboxImage())
				}, func() {
					viewLightboxControlDisabled("lightbox-annotate", locales.LightboxAnnotate(), "pencil", isDiagram, func() bool {
						return source().src == nil
					}, func() {
						shown := ui.Untrack(source)
						if shown.src == nil {
							return
						}
						if st.lightboxToastID != "" {
							c.CloseToast(st.lightboxToastID)
							st.lightboxToastID = ""
						}
						natW, natH := ui.ImageSize(shown.src)
						an.enter(c, natW, natH, resetView)
					})
				})
				ui.Show(func() bool {
					cur := st.currentLightboxImage()
					return !st.canAnnotateLightboxImage(cur) && st.canAttachLightboxImage(cur)
				}, func() {
					viewLightboxControl("lightbox-add-to-chat", locales.LightboxAddToChat(), "message-square-plus", isDiagram, func() {
						st.attachCurrentLightboxImage(c)
						st.CloseLightbox()
					})
				})
				viewLightboxControl("lightbox-close", locales.LightboxClose(), "x", isDiagram, func() {
					st.CloseLightbox()
				})
			})
		})
	})
}
