package transcript

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	genImageTileW float32 = 120
	genImageTileH float32 = 90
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
	spec    ToolThumbSpec
	errText string
}

type genThumbState struct {
	key  string
	src  ui.ImageSource
	done bool
}

func genImageThumbs(slot *session.ImageSlot) []ToolThumbSpec {
	if len(slot.Files) == 0 {
		return collectToolStepThumbs(slot.Key, slot.Source)
	}
	return collectToolStepThumbs(slot.Key, &session.ToolCallEntry{
		ToolName:   slot.Source.ToolName,
		Target:     slot.Source.Target,
		ImageFiles: slot.Files,
	})
}

func collectGeneratedImages(row session.TimelineRow) []genImageItem {
	var out []genImageItem
	for _, slot := range row.ImageSlots {
		switch slot.State {
		case session.ImageSlotWaiting:
			out = append(out, genImageItem{key: slot.Key, kind: genImageRunning})
		case session.ImageSlotFailed:
			out = append(out, genImageItem{key: slot.Key, kind: genImageFailed, errText: slot.Err})
		case session.ImageSlotReady:
			for i, spec := range genImageThumbs(slot) {
				key := slot.Key
				if i > 0 {
					key = fmt.Sprintf("%s:%d", slot.Key, i)
				}
				out = append(out, genImageItem{key: key, kind: genImageReady, spec: spec})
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

func viewGenImageTile(st *State, readySpecs *ui.Memo[[]ToolThumbSpec], item *ui.Store[genImageItem]) {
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

	ui.Show(tileVisible, func() {
		ui.Box().Key("gen-tile:"+tileKey).Style(
			style.Width(genImageTileW),
			style.Height(genImageTileH),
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
						style.SingleLine(true),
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
						ui.Image(thumbSrc).Fit(ui.Cover).Style(
							style.Width(genImageTileW),
							style.Height(genImageTileH),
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
			if it.kind == genImageReady {
				ready = append(ready, it.spec)
			}
		}
		return ready
	}, sameToolThumbSpecs)

	ui.Show(func() bool { return len(itemsMemo.Get()) > 0 }, func() {
		ui.Row().Key("gen-images:"+slot.ID).Style(
			style.Width(style.Fill),
			style.Gap(theme.Space2),
			style.Wrap(true),
			style.Align(style.Center),
			ui.Animate(kit.ImageRevealTx),
			style.Enter(style.Opacity(0)),
		).Children(func() {
			ui.ForStore(itemsMemo.Get, func(it genImageItem) string { return it.key }, func(item *ui.Store[genImageItem]) {
				viewGenImageTile(st, readyMemo, item)
			})
		})
	})
}
