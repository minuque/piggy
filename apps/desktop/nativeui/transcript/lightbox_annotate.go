package transcript

import (
	"fmt"
	"math"
	"slices"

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
	accent := theme.AnnotateRed
	if c != nil && c.Theme() != nil {
		accent = c.Theme().Resolve(style.Palette.Accent)
	}
	return []style.Color{
		accent,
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

func viewAnnotateToolbar(ts *theme.ThemeState, st *State, c *ui.Context, an *annotateSession, topSafe func() float32, source func() lightboxSource) {
	ui.Show(an.editing.Get, func() {
		ui.Shortcut(0, ui.KeyD, func() { an.selectTool(annotateDraw) })
		ui.Shortcut(0, ui.KeyA, func() { an.selectTool(annotateArrow) })
		ui.Shortcut(0, ui.KeyT, func() { an.selectTool(annotateText) })
		ui.Shortcut(0, ui.KeyE, func() { an.selectTool(annotateErase) })
		ui.Shortcut(ui.Cmd, ui.KeyZ, func() {
			if !an.textOpen.Peek() {
				an.undo()
			}
		})
		ui.Shortcut(0, ui.KeyEnter, func() {
			if !an.textOpen.Peek() {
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
							return len(an.undoStack) > 0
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
							Label(locales.LightboxAnnotateDone()).
							Style(
								style.Height(theme.ControlMD),
								style.Padding(0, theme.Space3),
								style.Radius(theme.RadiusMD),
								style.Align(style.Center),
								style.Justify(style.Center),
								style.Background(style.Palette.Accent),
								style.Cursor(style.CursorPointer),
							).
							OnClick(func() { an.finish(c, st, source) }).
							Children(func() {
								ui.Text(locales.LightboxAnnotateDone()).Style(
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
			).
			OnPointer(func(ev ui.PointerEvent) {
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
						op := annotateOp{
							kind:   annotateOpStroke,
							color:  an.color.Peek(),
							width:  annotateScreenStrokeWidth * an.naturalScale(),
							points: []annotatePoint{pt},
						}
						an.draftStroke.Set(&op)
					case annotateArrow:
						if an.textOpen.Peek() {
							an.commitText()
						}
						drawing = true
						op := annotateOp{
							kind:  annotateOpArrow,
							color: an.color.Peek(),
							width: annotateScreenStrokeWidth * an.naturalScale(),
							start: pt,
							end:   pt,
						}
						an.draftArrow.Set(&op)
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
						cur := an.draftStroke.Peek()
						if cur == nil {
							return
						}
						minDist := 1.5 * an.naturalScale()
						last := cur.points[len(cur.points)-1]
						if float32(math.Hypot(float64(pt.X-last.X), float64(pt.Y-last.Y))) < minDist {
							return
						}
						next := *cur
						next.points = append(slices.Clone(cur.points), pt)
						an.draftStroke.Set(&next)
					case annotateArrow:
						cur := an.draftArrow.Peek()
						if cur == nil {
							return
						}
						next := *cur
						next.end = pt
						an.draftArrow.Set(&next)
					}
				case ui.PointerRelease:
					erasing = false
					if !drawing {
						return
					}
					drawing = false
					switch an.tool.Peek() {
					case annotateDraw:
						if cur := an.draftStroke.Peek(); cur != nil && len(cur.points) > 0 {
							an.appendOp(*cur)
						}
						an.draftStroke.Set(nil)
					case annotateArrow:
						if cur := an.draftArrow.Peek(); cur != nil {
							if _, _, ok := arrowWings(cur.start, cur.end, cur.width); ok {
								an.appendOp(*cur)
							}
						}
						an.draftArrow.Set(nil)
					}
				case ui.PointerCancel:
					drawing = false
					erasing = false
					an.draftStroke.Set(nil)
					an.draftArrow.Set(nil)
				}
			})

		layerSize := layer.Size()
		ui.Watch(layerSize.Get, func(sz, _ ui.Size) {
			if sz.Width > 0 && sz.Height > 0 {
				an.frameW = sz.Width
				an.frameH = sz.Height
			}
		})

		layer.Children(func() {
			scaleXY := func() (float32, float32) {
				if an.natW <= 0 || an.natH <= 0 || an.frameW <= 0 || an.frameH <= 0 {
					return 1, 1
				}
				return an.frameW / an.natW, an.frameH / an.natH
			}
			ui.Dynamic(func() {
				an.rev.Get()
				sx, sy := scaleXY()
				for _, op := range an.ops {
					cur := op
					switch cur.kind {
					case annotateOpStroke, annotateOpArrow:
						ui.Box().Style(
							style.Position(style.Absolute),
							style.Top(0),
							style.Left(0),
							style.Right(0),
							style.Bottom(0),
						).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
							drawAnnotateOp(p, r, cur, sx, sy)
						})
					case annotateOpText:
						viewAnnotateTextOp(cur, sx, sy)
					}
				}
			})
			ui.Box().Style(
				style.Position(style.Absolute),
				style.Top(0),
				style.Left(0),
				style.Right(0),
				style.Bottom(0),
			).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
				sx, sy := scaleXY()
				if s := an.draftStroke.Get(); s != nil {
					drawAnnotateOp(p, r, *s, sx, sy)
				}
				if ar := an.draftArrow.Get(); ar != nil {
					drawAnnotateOp(p, r, *ar, sx, sy)
				}
			})
			ui.Show(an.textOpen.Get, func() {
				sx, sy := scaleXY()
				anchor := an.textAnchor.Get()
				col := an.color.Get()
				previewText := an.textValue.Get()
				if previewText != "" {
					viewAnnotateTextOp(annotateOp{
						kind:  annotateOpText,
						color: col,
						text:  previewText,
						at:    anchor,
						size:  annotateScreenFontSize * an.naturalScale(),
					}, sx, sy)
				}
				inputW := min(float32(220), max(float32(120), an.frameW-theme.Space4))
				inputH := float32(theme.ControlLG)
				anchorX := anchor.X * sx
				anchorY := anchor.Y * sy
				left := min(max(float32(theme.Space1), anchorX), max(float32(theme.Space1), an.frameW-inputW-theme.Space1))
				top := anchorY + annotateScreenFontSize + theme.Space2
				if top+inputH > an.frameH-theme.Space1 {
					top = max(float32(theme.Space1), anchorY-inputH-theme.Space2)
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
						style.Left(left),
						style.Top(top),
						style.Width(inputW),
						style.Height(inputH),
						style.Padding(0, theme.Space2),
						style.Radius(theme.RadiusMD),
						style.Background(theme.MediaPanel),
						style.BorderWidth(1),
						style.BorderColor(theme.MediaLine),
						style.TextColor(col),
						theme.Text(theme.TextMD),
					)
			})
		})
	})
}
