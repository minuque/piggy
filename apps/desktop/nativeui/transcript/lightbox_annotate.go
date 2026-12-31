package transcript

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

var (
	annotateArrowGlyph  = ui.MustParsePath("M7 17 L17 7 M7 7 L17 7 L17 17").Cap(ui.RoundCap).Join(ui.RoundJoin)
	annotateTextGlyph   = ui.MustParsePath("M5 7 L5 5 L19 5 L19 7 M9 19 L15 19 M12 5 L12 19").Cap(ui.RoundCap).Join(ui.RoundJoin)
	annotateEraserGlyph = ui.MustParsePath("M7 21 L20 8 L14 2 L3 13 L11 21 Z M7 21 L20 21 M9 7 L15 13").Cap(ui.RoundCap).Join(ui.RoundJoin)
)

func annotateScaledIcon(path *ui.Path, size float32, col style.Color) ui.Element {
	return ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		sc := min(r.W, r.H) / 24
		if sc <= 0 {
			return
		}
		ox := r.X + (r.W-24*sc)*0.5
		oy := r.Y + (r.H-24*sc)*0.5
		p.Transform(ui.Matrix{A: sc, D: sc, X: ox, Y: oy}, func() {
			p.StrokePath(path, 2, col)
		})
	})
}

func viewAnnotateToolButton(ts *theme.ThemeState, key, text, tooltip string, active func() bool, icon func(col style.Color), onClick func()) {
	b := ui.ButtonBase().
		Key(key).
		Label(tooltip).
		Tooltip(tooltip).
		Style(
			style.Height(theme.ControlMD),
			style.Padding(0, theme.Space2+2),
			style.Gap(theme.Space1+2),
			style.Radius(theme.RadiusMD),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Cursor(style.CursorPointer),
			style.Background(func() style.Color {
				if active() {
					return theme.MediaHover
				}
				return style.Transparent
			}),
			style.BorderWidth(1),
			style.BorderColor(func() style.Color {
				if active() {
					return theme.MediaLine
				}
				return style.Transparent
			}),
			style.Hover(style.Background(theme.MediaPanelHover)),
		).
		OnClick(onClick)
	b.Children(func() {
		ui.DynamicOn(active, func(on bool) {
			col := theme.MediaTextMuted
			if on {
				col = theme.MediaText
			}
			icon(col)
			ui.Text(text).Style(
				style.Font(ts.UIFont),
				theme.Text(theme.TextSM),
				style.FontWeight(theme.WeightMedium),
				style.TextColor(col),
				style.SingleLine(true),
			)
		})
	})
}

func annotateSwatchColors(c *ui.Context) []style.Color {
	return []style.Color{
		annotateAccent(c),
		theme.AnnotateRed,
		theme.AnnotateAmber,
		theme.AnnotateGreen,
		theme.White,
		theme.Black,
	}
}

func sameColor(a, b style.Color) bool {
	return a.R == b.R && a.G == b.G && a.B == b.B && a.A == b.A
}

func annotateDoneLabel(st *State) string {
	if st.capturing() {
		return locales.LightboxAddToChat()
	}
	return locales.LightboxAnnotateDone()
}

func viewAnnotateToolbar(ts *theme.ThemeState, st *State, c *ui.Context, an *annotateSession, topSafe func() float32, source func() lightboxSource) {
	ui.Show(an.editing.Get, func() {
		ui.Shortcut(0, ui.KeyD, func() { an.selectTool(annotateDraw) })
		ui.Shortcut(0, ui.KeyA, func() { an.selectTool(annotateArrow) })
		ui.Shortcut(0, ui.KeyT, func() { an.selectTool(annotateText) })
		ui.Shortcut(0, ui.KeyE, func() { an.selectTool(annotateErase) })
		ui.Shortcut(ui.Cmd, ui.KeyZ, func() {
			if !an.textOpen.Peek() && !an.saving.Peek() {
				an.undo()
			}
		})
		ui.Shortcut(0, ui.KeyEnter, func() {
			if !an.textOpen.Peek() && !an.saving.Peek() {
				an.finish(c, st, source)
			}
		})

		ui.Row().
			Style(
				style.Position(style.Absolute),
				style.Top(func() style.Length { return style.Px(topSafe()) }),
				style.Left(0),
				style.Right(0),
				style.Justify(style.Center),
			).
			PassThrough(true).
			Children(func() {
				ui.Row().
					Key("lightbox-annotate-toolbar").
					OverlayShortcut(0, ui.KeyEscape, func() {
						if an.textOpen.Peek() {
							an.cancelText()
							return
						}
						if ui.Untrack(st.capturing) {
							st.CloseLightbox()
							return
						}
						an.exit()
					}).
					Style(
						style.Align(style.Center),
						style.Gap(theme.Space2),
						style.Padding(theme.Space1+2, theme.Space2),
						style.Radius(theme.RadiusLG),
						style.Background(theme.MediaPanel),
						style.BorderWidth(1),
						style.BorderColor(theme.MediaLine),
						style.Shadow(theme.ShadowDialog),
					).
					Children(func() {
						ui.Row().Style(style.Align(style.Center), style.Gap(theme.SpaceHalf)).Children(func() {
							viewAnnotateToolButton(ts, "annotate-tool-draw", locales.LightboxAnnotateDrawLabel(), locales.LightboxAnnotateDraw(), func() bool {
								return an.tool.Get() == annotateDraw
							}, func(col style.Color) {
								theme.Glyph("pencil", theme.IconMD, col)
							}, func() { an.selectTool(annotateDraw) })
							viewAnnotateToolButton(ts, "annotate-tool-arrow", locales.LightboxAnnotateArrowLabel(), locales.LightboxAnnotateArrow(), func() bool {
								return an.tool.Get() == annotateArrow
							}, func(col style.Color) {
								annotateScaledIcon(annotateArrowGlyph, theme.IconMD, col)
							}, func() { an.selectTool(annotateArrow) })
							viewAnnotateToolButton(ts, "annotate-tool-text", locales.LightboxAnnotateTextLabel(), locales.LightboxAnnotateText(), func() bool {
								return an.tool.Get() == annotateText
							}, func(col style.Color) {
								annotateScaledIcon(annotateTextGlyph, theme.IconMD, col)
							}, func() { an.selectTool(annotateText) })
							viewAnnotateToolButton(ts, "annotate-tool-erase", locales.LightboxAnnotateEraseLabel(), locales.LightboxAnnotateErase(), func() bool {
								return an.tool.Get() == annotateErase
							}, func(col style.Color) {
								annotateScaledIcon(annotateEraserGlyph, theme.IconMD, col)
							}, func() { an.selectTool(annotateErase) })
						})

						ui.Box().Style(style.Width(1), style.Height(theme.IconLG), style.Background(theme.MediaLine))

						ui.Row().Style(style.Align(style.Center), style.Gap(theme.Space1)).Children(func() {
							for idx, swatch := range annotateSwatchColors(c) {
								col := swatch
								ui.ButtonBase().
									Key(fmt.Sprintf("annotate-color:%d", idx)).
									Label(fmt.Sprintf("%02X%02X%02X", col.R, col.G, col.B)).
									Style(
										style.Width(theme.ControlSM),
										style.Height(theme.ControlSM),
										style.Radius(theme.RadiusFull),
										style.Align(style.Center),
										style.Justify(style.Center),
										style.Cursor(style.CursorPointer),
										style.BorderWidth(func() float32 {
											if sameColor(an.color.Get(), col) {
												return 1.5
											}
											return 0
										}),
										style.BorderColor(theme.MediaText),
									).
									OnClick(func() { an.selectColor(col) }).
									Children(func() {
										ui.Box().Style(
											style.Width(theme.IconMD+2),
											style.Height(theme.IconMD+2),
											style.Radius(theme.RadiusFull),
											style.Background(col),
											style.BorderWidth(1),
											style.BorderColor(theme.MediaLine),
										)
									})
							}
						})

						ui.Box().Style(style.Width(1), style.Height(theme.IconLG), style.Background(theme.MediaLine))

						canUndo := func() bool {
							an.rev.Get()
							return len(an.undoStack) > 0 && !an.saving.Get()
						}
						undoBtn := ui.ButtonBase().
							Key("annotate-undo").
							Label(locales.CommonUndo()).
							Tooltip(locales.CommonUndo()).
							Disabled(func() bool { return !canUndo() }).
							Style(
								style.Height(theme.ControlMD),
								style.Padding(0, theme.Space2+2),
								style.Gap(theme.Space1+2),
								style.Radius(theme.RadiusMD),
								style.Align(style.Center),
								style.Justify(style.Center),
								style.Cursor(style.CursorPointer),
								style.Hover(style.Background(theme.MediaPanelHover)),
								style.Opacity(func() float32 {
									if canUndo() {
										return 1
									}
									return 0.42
								}),
							).
							OnClick(an.undo)
						undoBtn.Children(func() {
							theme.GlyphFor(undoBtn, "undo-2", theme.IconMD, theme.MediaText)
							ui.Text(locales.CommonUndo()).Style(
								style.Font(ts.UIFont),
								theme.Text(theme.TextSM),
								style.FontWeight(theme.WeightMedium),
								style.TextColor(theme.MediaText),
								style.SingleLine(true),
							)
						})

						ui.ButtonBase().
							Key("annotate-done").
							Label(func() string { return annotateDoneLabel(st) }).
							Disabled(an.saving.Get).
							Style(
								style.Height(theme.ControlMD),
								style.Padding(0, theme.Space3),
								style.Gap(theme.Space1+2),
								style.Radius(theme.RadiusMD),
								style.Align(style.Center),
								style.Justify(style.Center),
								style.Background(style.Palette.Accent),
								style.Cursor(func() style.CursorShape {
									if an.saving.Get() {
										return style.CursorDefault
									}
									return style.CursorPointer
								}),
								style.Opacity(func() float32 {
									if an.saving.Get() {
										return 0.65
									}
									return 1
								}),
							).
							OnClick(func() { an.finish(c, st, source) }).
							Children(func() {
								ui.Show(an.saving.Get, func() {
									kit.Spinner(theme.IconSM, theme.White)
								})
								ui.Text(func() string { return annotateDoneLabel(st) }).Style(
									style.Font(ts.UIFont),
									theme.Text(theme.TextSM),
									style.FontWeight(theme.WeightSemibold),
									style.TextColor(theme.White),
									style.SingleLine(true),
								)
							})
					})
			})
	})
}

func viewAnnotateOverlay(an *annotateSession, shownSrc ui.ImageSource) {
	ui.Show(an.editing.Get, func() {
		natW, natH := ui.ImageSize(shownSrc)
		if natW > 0 && natH > 0 {
			an.natW = natW
			an.natH = natH
		}
		var drawing bool
		var erasing bool
		layer := ui.Box().
			Key("lightbox-annotate-layer").
			Style(
				style.Position(style.Absolute),
				style.Top(0),
				style.Left(0),
				style.Right(0),
				style.Bottom(0),
				style.Cursor(func() style.CursorShape {
					switch an.tool.Get() {
					case annotateText:
						return style.CursorText
					case annotateErase:
						return style.CursorPointer
					default:
						return style.CursorCrosshair
					}
				}),
			)
		layer.OnPointer(func(ev ui.PointerEvent) {
			if an.saving.Peek() {
				drawing = false
				erasing = false
				return
			}
			pt := pointerToNatural(ev.X, ev.Y, an.frameW, an.frameH, an.natW, an.natH)
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				switch an.tool.Peek() {
				case annotateDraw:
					if an.textOpen.Peek() {
						an.commitText()
					}
					drawing = true
					pts := make([]annotatePoint, 1, 64)
					pts[0] = pt
					an.draftStroke = &annotateOp{
						kind:   annotateOpStroke,
						color:  an.color.Peek(),
						width:  annotateScreenStrokeWidth * an.naturalScale(),
						points: pts,
					}
					an.bumpDraft()
				case annotateArrow:
					if an.textOpen.Peek() {
						an.commitText()
					}
					drawing = true
					an.draftArrow = &annotateOp{
						kind:  annotateOpArrow,
						color: an.color.Peek(),
						width: annotateScreenStrokeWidth * an.naturalScale(),
						start: pt,
						end:   pt,
					}
					an.bumpDraft()
				case annotateText:
					if an.textOpen.Peek() {
						an.commitText()
					}
					an.textAnchor.Set(pt)
					an.textValue.Set("")
					an.textOpen.Set(true)
				case annotateErase:
					if an.textOpen.Peek() {
						an.commitText()
					}
					erasing = true
					an.eraseAt(pt)
				}
			case ui.PointerMove:
				if erasing {
					an.eraseAt(pt)
					return
				}
				if !drawing {
					return
				}
				switch an.tool.Peek() {
				case annotateDraw:
					cur := an.draftStroke
					if cur == nil {
						return
					}
					minDist := 1.5 * an.naturalScale()
					last := cur.points[len(cur.points)-1]
					if float32(math.Hypot(float64(pt.X-last.X), float64(pt.Y-last.Y))) < minDist {
						return
					}
					cur.points = append(cur.points, pt)
					an.bumpDraft()
				case annotateArrow:
					cur := an.draftArrow
					if cur == nil {
						return
					}
					cur.end = pt
					an.bumpDraft()
				}
			case ui.PointerRelease:
				erasing = false
				if !drawing {
					return
				}
				drawing = false
				switch an.tool.Peek() {
				case annotateDraw:
					if cur := an.draftStroke; cur != nil && len(cur.points) > 0 {
						op := *cur
						an.draftStroke = nil
						an.appendOp(op)
					}
					an.draftStroke = nil
					an.bumpDraft()
				case annotateArrow:
					if cur := an.draftArrow; cur != nil {
						op := *cur
						an.draftArrow = nil
						if _, _, ok := arrowWings(op.start, op.end, op.width); ok {
							an.appendOp(op)
						}
					}
					an.draftArrow = nil
					an.bumpDraft()
				}
			case ui.PointerCancel:
				drawing = false
				erasing = false
				an.draftStroke = nil
				an.draftArrow = nil
				an.bumpDraft()
			}
		})

		layerSize := layer.Size()
		var opsCanvas, draftCanvas ui.Element
		ui.Watch(layerSize.Get, func(sz, _ ui.Size) {
			if sz.Width > 0 && sz.Height > 0 {
				an.frameW = sz.Width
				an.frameH = sz.Height
				if opsCanvas.Valid() {
					opsCanvas.Repaint()
				}
				if draftCanvas.Valid() {
					draftCanvas.Repaint()
				}
				if hasTextOp(an.ops) {
					an.bumpText()
				}
			}
		})

		layer.Children(func() {
			fillAttrs := style.Of(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0))
			scaleFor := func(w, h float32) (float32, float32) {
				if an.natW <= 0 || an.natH <= 0 || w <= 0 || h <= 0 {
					return 1, 1
				}
				return w / an.natW, h / an.natH
			}
			layerDims := func() (float32, float32) {
				if sz := layerSize.Get(); sz.Width > 0 && sz.Height > 0 {
					return sz.Width, sz.Height
				}
				return an.frameW, an.frameH
			}
			scaleReactive := func() (float32, float32) {
				w, h := layerDims()
				return scaleFor(w, h)
			}
			opsCanvas = ui.Box().Style(fillAttrs).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
				sx, sy := scaleFor(r.W, r.H)
				for _, op := range an.ops {
					if op.kind == annotateOpStroke || op.kind == annotateOpArrow {
						drawAnnotateOp(p, r, op, sx, sy)
					}
				}
			})
			ui.Watch(an.rev.Get, func(_, _ uint64) {
				if opsCanvas.Valid() {
					opsCanvas.Repaint()
				}
			})
			ui.Dynamic(func() {
				an.textRev.Get()
				sx, sy := scaleReactive()
				for _, op := range an.ops {
					if op.kind == annotateOpText {
						viewAnnotateTextOp(op, sx, sy)
					}
				}
			})
			draftCanvas = ui.Box().Style(fillAttrs).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
				sx, sy := scaleFor(r.W, r.H)
				if s := an.draftStroke; s != nil {
					drawAnnotateOp(p, r, *s, sx, sy)
				}
				if ar := an.draftArrow; ar != nil {
					drawAnnotateOp(p, r, *ar, sx, sy)
				}
			})
			ui.Watch(an.draftRev.Get, func(_, _ uint64) {
				if draftCanvas.Valid() {
					draftCanvas.Repaint()
				}
			})
			ui.Show(an.textOpen.Get, func() {
				ui.OnCleanup(func() { an.inputEl = nil })
				ui.DynamicOn(func() style.Color {
					return annotateTextStrokeColor(an.color.Get())
				}, func(strokeCol style.Color) {
					ui.Text(an.textValue.Get).PassThrough(true).Style(
						style.Position(style.Absolute),
						style.Left(func() style.Length {
							sx, _ := scaleReactive()
							return style.Px(an.textAnchor.Get().X * sx)
						}),
						style.Top(func() style.Length {
							_, sy := scaleReactive()
							return style.Px(an.textAnchor.Get().Y * sy)
						}),
						style.FontSize(func() float32 {
							sx, _ := scaleReactive()
							return max(float32(1), annotateScreenFontSize*an.naturalScale()*sx)
						}),
						style.FontWeight(theme.WeightSemibold),
						style.LineHeight(theme.LineTight),
						style.TextColor(an.color.Get),
						ui.TextStroke(max(float32(1), annotateScreenFontSize*0.18), strokeCol),
					)
				})
				inputH := float32(theme.ControlLG)
				inputWidth := func() float32 {
					w, _ := layerDims()
					return min(float32(220), max(float32(120), w-theme.Space4))
				}
				input := kit.TextInput(an.textValue)
				an.inputEl = input
				input.Placeholder(locales.LightboxAnnotateTextPlaceholder()).
					OnTextKey(func(k ui.TextKey) bool {
						if input.Composing() {
							return false
						}
						switch k.Key {
						case ui.KeyEnter:
							an.commitText()
							return true
						case ui.KeyEscape:
							an.cancelText()
							return true
						}
						return false
					})
				input.Key("lightbox-annotate-text-input").
					AutoFocus().
					Style(
						style.Position(style.Absolute),
						style.Left(func() style.Length {
							w, h := layerDims()
							sx, _ := scaleFor(w, h)
							iw := inputWidth()
							return style.Px(min(max(float32(theme.Space1), an.textAnchor.Get().X*sx), max(float32(theme.Space1), w-iw-theme.Space1)))
						}),
						style.Top(func() style.Length {
							w, h := layerDims()
							_, sy := scaleFor(w, h)
							anchorY := an.textAnchor.Get().Y * sy
							top := anchorY + annotateScreenFontSize + theme.Space2
							if top+inputH > h-theme.Space1 {
								top = max(float32(theme.Space1), anchorY-inputH-theme.Space2)
							}
							return style.Px(top)
						}),
						style.Width(func() style.Length { return style.Px(inputWidth()) }),
						style.Height(inputH),
						style.Padding(0, theme.Space2),
						style.Radius(theme.RadiusMD),
						style.Background(theme.MediaPanel),
						style.BorderWidth(1),
						style.BorderColor(theme.MediaLine),
						style.TextColor(an.color.Get),
						theme.Text(theme.TextMD),
					)
			})
		})
	})
}
