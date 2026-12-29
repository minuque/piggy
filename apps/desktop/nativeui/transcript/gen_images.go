package transcript

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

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
	key       string
	kind      genImageItemKind
	spec      ToolThumbSpec
	startedAt int64
	errText   string
}

type genImageSlot struct {
	key       string
	jobID     string
	kind      genImageItemKind
	startedAt int64
	errText   string
	thumbs    []ToolThumbSpec
	pending   bool
	active    bool
	dropped   bool
	shot      bool
}

type genThumbState struct {
	key  string
	src  ui.ImageSource
	done bool
}

func genImageErrReason(entry *session.ToolCallEntry) string {
	subj, _ := session.ModelToolOf(entry)
	return cmp.Or(session.FirstLine(strings.TrimSpace(subj.ErrorMessage)), session.FirstLine(strings.TrimSpace(entry.Output)), entry.Target)
}

func genImageThumbs(keyPrefix string, entry *session.ToolCallEntry) []ToolThumbSpec {
	thumbs := collectToolStepThumbs(keyPrefix, entry)
	for i := range thumbs {
		thumbs[i].Attachable = true
	}
	return thumbs
}

func matchPendingGenSlot(slots []genImageSlot, jobID string) int {
	if jobID != "" {
		for i := range slots {
			if slots[i].pending && slots[i].jobID == jobID {
				return i
			}
		}
		for i := range slots {
			if slots[i].pending && slots[i].jobID == "" {
				return i
			}
		}
		return -1
	}
	for i := range slots {
		if slots[i].pending {
			return i
		}
	}
	return -1
}

func isPendingShot(s genImageSlot) bool { return s.shot && s.pending }

func collectScreenshotImage(slots []genImageSlot, keyPrefix string, entry *session.ToolCallEntry) []genImageSlot {
	last := len(slots) - 1
	if last < 0 || !isPendingShot(slots[last]) {
		slots = append(slots, genImageSlot{
			key:       keyPrefix + ":0",
			kind:      genImageRunning,
			startedAt: entry.StartedAt,
			pending:   true,
			shot:      true,
		})
		last = len(slots) - 1
	}
	slot := &slots[last]
	slot.active = entry.Running
	if !entry.Running && entry.ImageTotal() > 0 {
		slot.pending = false
		slot.kind = genImageReady
		slot.thumbs = genImageThumbs(keyPrefix, entry)
	}
	return slots
}

func collectGeneratedImages(row session.TimelineRow) []genImageItem {
	var slots []genImageSlot
	videoJobs := map[string]bool{}
	for idx, step := range row.Steps {
		entry := step.Tool
		if entry == nil {
			continue
		}
		keyPrefix := fmt.Sprintf("%s:tl:%d", row.ID, idx)
		if entry.ScreenshotImage {
			slots = collectScreenshotImage(slots, keyPrefix, entry)
			continue
		}
		slots = slices.DeleteFunc(slots, isPendingShot)
		if entry.IsVideoGenerator() {
			if id := entry.GenerationJobID(); id != "" {
				videoJobs[id] = true
			}
			continue
		}
		if !entry.IsGeneratedImages() {
			continue
		}
		slotKey := keyPrefix + ":0"
		role := entry.ImageGenRole()
		if role == session.ImageGenPoll {
			pollID := entry.GenerationJobID()
			if pollID != "" && videoJobs[pollID] {
				continue
			}
			slotIdx := matchPendingGenSlot(slots, pollID)
			switch {
			case entry.Running:
				if slotIdx >= 0 {
					if slots[slotIdx].jobID == "" && pollID != "" {
						slots[slotIdx].jobID = pollID
					}
					slots[slotIdx].active = true
				} else {
					slots = append(slots, genImageSlot{
						key:       slotKey,
						jobID:     pollID,
						kind:      genImageRunning,
						startedAt: entry.StartedAt,
						pending:   true,
						active:    true,
					})
				}
			case entry.IsError && entry.ImageTotal() == 0:
				reason := genImageErrReason(entry)
				if slotIdx >= 0 {
					slots[slotIdx].pending = false
					slots[slotIdx].active = false
					slots[slotIdx].kind = genImageFailed
					slots[slotIdx].errText = reason
				} else {
					slots = append(slots, genImageSlot{
						key:     slotKey,
						kind:    genImageFailed,
						errText: reason,
					})
				}
			case entry.ImageTotal() > 0:
				thumbs := genImageThumbs(keyPrefix, entry)
				if slotIdx >= 0 {
					slots[slotIdx].pending = false
					slots[slotIdx].active = false
					slots[slotIdx].kind = genImageReady
					slots[slotIdx].thumbs = thumbs
				} else {
					slots = append(slots, genImageSlot{
						key:    slotKey,
						kind:   genImageReady,
						thumbs: thumbs,
					})
				}
			default:
				if entry.HasVideoArtifact() {
					if pollID != "" {
						videoJobs[pollID] = true
					}
					if slotIdx >= 0 {
						slots[slotIdx].pending = false
						slots[slotIdx].active = false
						slots[slotIdx].dropped = true
					}
					continue
				}
				if slotIdx >= 0 {
					if slots[slotIdx].jobID == "" && pollID != "" {
						slots[slotIdx].jobID = pollID
					}
				} else {
					slots = append(slots, genImageSlot{
						key:       slotKey,
						jobID:     pollID,
						kind:      genImageRunning,
						startedAt: entry.StartedAt,
						pending:   true,
					})
				}
			}
			continue
		}

		switch {
		case entry.Running:
			slots = append(slots, genImageSlot{
				key:       slotKey,
				jobID:     entry.GenerationJobID(),
				kind:      genImageRunning,
				startedAt: entry.StartedAt,
				pending:   true,
				active:    true,
			})
		case entry.IsError && entry.ImageTotal() == 0:
			slots = append(slots, genImageSlot{
				key:     slotKey,
				kind:    genImageFailed,
				errText: genImageErrReason(entry),
			})
		case entry.ImageTotal() > 0:
			slots = append(slots, genImageSlot{
				key:    slotKey,
				kind:   genImageReady,
				thumbs: genImageThumbs(keyPrefix, entry),
			})
		case role == session.ImageGenAsync:
			slots = append(slots, genImageSlot{
				key:       slotKey,
				jobID:     entry.GenerationJobID(),
				kind:      genImageRunning,
				startedAt: entry.StartedAt,
				pending:   true,
			})
		}
	}

	var out []genImageItem
	for _, s := range slots {
		if s.dropped {
			continue
		}
		if s.pending {
			if !row.Live && !s.active {
				continue
			}
			out = append(out, genImageItem{
				key:       s.key,
				kind:      genImageRunning,
				startedAt: s.startedAt,
			})
			continue
		}
		if s.kind == genImageFailed {
			out = append(out, genImageItem{
				key:     s.key,
				kind:    genImageFailed,
				errText: s.errText,
			})
			continue
		}
		for i, sp := range s.thumbs {
			itemKey := s.key
			if i > 0 {
				itemKey = fmt.Sprintf("%s:%d", s.key, i)
			}
			out = append(out, genImageItem{
				key:  itemKey,
				kind: genImageReady,
				spec: sp,
			})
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

	isFailed := func() bool { return item.Get().kind == genImageFailed }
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
