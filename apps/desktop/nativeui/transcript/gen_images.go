package transcript

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	genImageManyH  float32 = 120
	genImageAspect         = kit.MediaW / kit.MediaH
)

type genImageItemKind int

const (
	genImageReady genImageItemKind = iota
	genImageRunning
	genImageFailed
)

type genImageItem struct {
	key     string
	kind    genImageItemKind
	media   session.MediaKind
	since   int64
	file    string
	spec    ToolThumbSpec
	errText string
	redraw  bool
}

type genThumbState struct {
	key  string
	src  ui.ImageSource
	done bool
}

func readyMediaItems(slot *session.ImageSlot) []genImageItem {
	entry := slot.Source
	if len(slot.Files) > 0 {
		var images []string
		for _, file := range slot.Files {
			if session.MediaKindOf(file) == session.MediaImage {
				images = append(images, file)
			}
		}
		entry = &session.ToolCallEntry{Target: entry.Target, ImageFiles: images}
	}
	var out []genImageItem
	for _, spec := range collectToolStepThumbs(slot.Key, entry) {
		out = append(out, genImageItem{kind: genImageReady, spec: spec})
	}
	for _, file := range slot.Files {
		if kind := session.MediaKindOf(file); kind != session.MediaImage {
			out = append(out, genImageItem{kind: genImageReady, media: kind, file: file})
		}
	}
	return out
}

func collectGeneratedImages(row session.TimelineRow) []genImageItem {
	var out []genImageItem
	for _, slot := range row.ImageSlots {
		switch slot.State {
		case session.ImageSlotWaiting:
			out = append(out, genImageItem{key: slot.Key, kind: genImageRunning, media: slot.Kind, since: slot.Start, redraw: slot.Redraw})
		case session.ImageSlotFailed:
			out = append(out, genImageItem{key: slot.Key, kind: genImageFailed, media: slot.Kind, errText: slot.Err})
		case session.ImageSlotReady:
			for i, item := range readyMediaItems(slot) {
				item.key = slot.Key
				if i > 0 {
					item.key = fmt.Sprintf("%s:%d", slot.Key, i)
				}
				out = append(out, item)
			}
		}
	}
	return out
}

func sameGenImageItems(a, b []genImageItem) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func sameToolThumbSpecs(a, b []ToolThumbSpec) bool {
	return slices.Equal(a, b)
}

func fitGenImage(src ui.ImageSource, height float32) (float32, float32) {
	w, h := ui.ImageSize(src)
	if w <= 0 || h <= 0 {
		return height * genImageAspect, height
	}
	scale := min(kit.MediaW/w, height/h)
	return w * scale, h * scale
}

func viewWaitCaption(ts *theme.ThemeState, st *State, item *ui.Store[genImageItem]) {
	ui.Row().Style(style.Gap(theme.Space2), style.Align(style.Center)).Children(func() {
		ui.Text(func() string {
			switch item.Get().media {
			case session.MediaSpeech:
				return locales.ToolSpeechGenerating()
			case session.MediaVideo:
				return locales.ToolVideoGenerating()
			case session.MediaDrawing:
				if item.Get().redraw {
					return locales.GenuiRedrawing()
				}
				return locales.GenuiDrawing()
			}
			return locales.ToolImagesGenerating()
		}).Style(theme.Text(theme.TextSM), style.TextColor(style.Palette.TextMuted), style.NoWrap(true))
		ui.Show(func() bool { return item.Get().since > 0 }, func() {
			ui.Text(func() string {
				return kit.FormatClock(time.Duration(st.ClockSig.Get()-item.Get().since) * time.Millisecond)
			}).Style(
				style.Font(ts.MonoFont()),
				theme.Text(theme.TextXS),
				style.FontFeatures("tnum"),
				style.TextColor(style.Palette.TextMuted),
			)
		})
	})
}

func viewMediaTile(ts *theme.ThemeState, st *State, item *ui.Store[genImageItem]) {
	ui.Dynamic(func() {
		it := item.Get()
		speech := it.media == session.MediaSpeech
		switch it.kind {
		case genImageRunning:
			if speech {
				kit.ViewSpeechWait()
			} else {
				kit.ViewVideoWait()
			}
		case genImageFailed:
			reason := locales.ToolVideoNotGenerated()
			if speech {
				reason = locales.ToolSpeechNotGenerated()
			}
			kit.ViewMediaFailed(speech, false, cmp.Or(it.errText, reason))
		default:
			disk, _ := resolveArtifactDiskPath(ui.Untrack(st.activeCwd), it.file)
			view := kit.MediaView{Stage: st.Media, Path: disk, Open: st.OpenPath}
			if speech {
				kit.ViewAudio(ts, view)
			} else {
				kit.ViewVideo(ts, view)
			}
		}
	})
}

func viewGenImageTile(st *State, height func() float32, readySpecs *ui.Memo[[]ToolThumbSpec], item *ui.Store[genImageItem]) {
	tileKey := item.Peek().key
	inset := style.Of(
		style.Position(style.Absolute),
		style.Top(0),
		style.Left(0),
		style.Right(0),
		style.Bottom(0),
	)

	refMemo := ui.NewMemoFunc(func() kit.ImageRef {
		it := item.Get()
		if it.kind != genImageReady {
			return kit.ImageRef{}
		}
		return st.imageRef(it.spec)
	}, func(a, b kit.ImageRef) bool { return a.Key == b.Key })

	shown := ui.NewSignal(genThumbState{})
	loaded := ui.NewAsync(func() string {
		ref := refMemo.Get()
		if ref.Key == "" || st.Images.PeekThumb(ref) != nil {
			return ""
		}
		return ref.Key
	}, func(ctx context.Context, key string) (genThumbState, error) {
		if key == "" {
			return genThumbState{}, nil
		}
		ref := ui.Untrack(refMemo.Get)
		if ref.Key != key || ref.Fetch == nil {
			return genThumbState{key: key, done: true}, nil
		}
		return genThumbState{key: key, src: st.Images.LoadThumb(ctx, ref), done: true}, nil
	})
	ui.Watch(loaded.Get, func(v, _ genThumbState) { shown.Set(v) })

	thumbSrc := func() ui.ImageSource {
		ref := refMemo.Get()
		if ref.Key == "" {
			return nil
		}
		if hit := st.Images.PeekThumb(ref); hit != nil {
			return hit
		}
		if v := shown.Get(); v.key == ref.Key {
			return v.src
		}
		return nil
	}

	unreadable := func() bool {
		ref := refMemo.Get()
		if ref.Key == "" || st.Images.PeekThumb(ref) != nil {
			return false
		}
		v := shown.Get()
		return v.key == ref.Key && v.done && v.src == nil
	}
	isFailed := func() bool { return item.Get().kind == genImageFailed || unreadable() }
	isReadyLoaded := func() bool { return item.Get().kind == genImageReady && thumbSrc() != nil }
	isWaiting := func() bool {
		it := item.Get()
		if it.kind == genImageRunning {
			return true
		}
		if it.kind != genImageReady {
			return false
		}
		ref := refMemo.Get()
		if ref.Key == "" {
			return false
		}
		if st.Images.PeekThumb(ref) != nil {
			return false
		}
		v := shown.Get()
		return v.key != ref.Key || !v.done
	}
	tileVisible := func() bool {
		return isWaiting() || isFailed() || isReadyLoaded()
	}

	hovered := ui.NewSignal(false)
	tileSize := ui.NewMemo(func() ui.Size {
		h := height()
		if src := thumbSrc(); src != nil && item.Get().kind == genImageReady {
			w, h := fitGenImage(src, h)
			return ui.Size{Width: w, Height: h}
		}
		return ui.Size{Width: h * genImageAspect, Height: h}
	})
	tileW := func() style.Length { return style.Px(tileSize.Get().Width) }
	tileH := func() style.Length { return style.Px(tileSize.Get().Height) }

	ui.Show(tileVisible, func() {
		ui.Box().Key("gen-tile:"+tileKey).Style(
			style.Width(tileW),
			style.MaxWidth(style.Fill),
			style.Height(tileH),
			style.Radius(theme.RadiusMD),
			style.Background(style.Palette.Surface),
			style.Overflow(style.Clip),
			style.NoShrink(true),
			ui.Animate(kit.ImageRevealTx),
			style.Enter(style.Opacity(0)),
			style.Exit(style.Opacity(0)),
		).Children(func() {
			ui.Show(isWaiting, func() {
				ui.Box().Key(tileKey+":wait").Style(
					inset,
					ui.Animate(kit.ImageRevealTx),
					style.Exit(style.Opacity(0)),
				).Children(func() {
					kit.ImageWaitCanvas()
				})
			})

			ui.Show(isFailed, func() {
				ui.Column().Key(tileKey+":fail").Style(
					inset,
					style.Padding(theme.Space2),
					style.Radius(theme.RadiusMD),
					style.BorderWidth(1),
					style.BorderColor(theme.Line(style.Palette.Danger)),
					style.Align(style.Center),
					style.Justify(style.Center),
					style.Gap(theme.Space1),
					ui.Animate(kit.ImageRevealTx),
					style.Enter(style.Opacity(0)),
				).Children(func() {
					theme.StaticIcon("circle-alert", theme.IconMD, style.Palette.Danger).Style(theme.TextIcon(theme.TextXS))
					ui.Text(func() string {
						if unreadable() {
							return locales.ReasonImageFile()
						}
						return cmp.Or(item.Get().errText, locales.ToolImagesNotGenerated())
					}).Style(
						theme.Text(theme.TextXS),
						style.TextColor(style.Palette.Danger),
						style.MaxLines(kit.FailureLines),
						style.TextAlign(style.Center),
						style.MaxWidth(style.Fill),
					)
				})
			})

			ui.Show(isReadyLoaded, func() {
				var btn ui.Element
				btn = ui.ButtonBase().
					Key(tileKey).
					Label(func() string {
						it := item.Get()
						ready := readySpecs.Get()
						idx := slices.IndexFunc(ready, func(sp ToolThumbSpec) bool { return sp.Key == it.spec.Key })
						if idx < 0 {
							idx = 0
						}
						return locales.ImagePreviewIndex(it.spec.Title, idx+1)
					}).
					Tooltip(locales.ImageZoomHint()).
					Style(
						inset,
						style.Background(theme.SurfaceCard),
						style.Cursor(style.CursorPointer),
						ui.Animate(kit.ImageRevealTx),
						style.Enter(style.Opacity(0), style.Scale(1.03)),
					).
					OnHover(hovered.Set).
					OnClick(func() {
						it := item.Peek()
						ready := readySpecs.Peek()
						idx := slices.IndexFunc(ready, func(sp ToolThumbSpec) bool { return sp.Key == it.spec.Key })
						if idx < 0 {
							idx = 0
						}
						st.OpenLightboxFrom(st.lightboxImages(ready), idx, btn.Bounds())
					}).
					Children(func() {
						ui.Image(thumbSrc).Fit(ui.Contain).Style(
							style.Width(style.Fill),
							style.Height(style.Fill),
						)
					})
				ui.Box().PassThrough(true).Style(
					inset,
					style.Radius(theme.RadiusMD),
					style.BorderWidth(1),
					style.BorderColor(func() style.Color {
						if hovered.Get() {
							return style.Palette.Accent
						}
						return theme.BorderSubtle
					}),
					ui.Animate(kit.ImageRevealTx),
					style.Enter(style.Opacity(0)),
				)
			})
		})
	})
}

func viewGeneratedImagesBox(ts *theme.ThemeState, st *State, slot *RowSlot) {
	itemsMemo := ui.NewMemoFunc(func() []genImageItem {
		return collectGeneratedImages(slot.Row.Get())
	}, sameGenImageItems)

	readyMemo := ui.NewMemoFunc(func() []ToolThumbSpec {
		items := itemsMemo.Get()
		var ready []ToolThumbSpec
		for _, it := range items {
			if it.kind == genImageReady && it.media == session.MediaImage {
				ready = append(ready, it.spec)
			}
		}
		return ready
	}, sameToolThumbSpecs)

	tileH := ui.NewMemo(func() float32 {
		images := 0
		for _, it := range itemsMemo.Get() {
			if it.media.Pictured() {
				images++
			}
		}
		if images > 1 {
			return genImageManyH
		}
		return kit.MediaH
	})

	ui.Show(func() bool { return len(itemsMemo.Get()) > 0 }, func() {
		ui.Row().Key("gen-images:"+slot.ID).Style(
			style.Width(style.Fill),
			style.Gap(theme.Space2),
			style.Wrap(true),
			style.Align(style.End),
			ui.Animate(kit.ImageRevealTx),
			style.Enter(style.Opacity(0)),
		).Children(func() {
			ui.ForStore(itemsMemo.Get, func(it genImageItem) string { return it.key }, func(item *ui.Store[genImageItem]) {
				ui.Column().Style(style.Gap(theme.Space1), style.MaxWidth(style.Fill), style.Width(func() style.Length {
					if item.Get().media.Pictured() {
						return style.Auto
					}
					return style.Fill
				})).Children(func() {
					ui.Show(func() bool { return item.Get().kind == genImageRunning }, func() { viewWaitCaption(ts, st, item) })
					ui.Show(func() bool { return item.Get().media.Pictured() }, func() {
						viewGenImageTile(st, tileH.Get, readyMemo, item)
					}, func() { viewMediaTile(ts, st, item) })
				})
			})
		})
	})
}
