package transcript

import (
	"cmp"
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

func collectGeneratedImages(row session.TimelineRow) []genImageItem {
	var out []genImageItem
	for idx, step := range row.Steps {
		entry := step.Tool
		if entry == nil || !entry.IsGeneratedImages() {
			continue
		}
		keyPrefix := fmt.Sprintf("%s:tl:%d", row.ID, idx)
		switch {
		case entry.Running:
			out = append(out, genImageItem{
				key:       keyPrefix + ":genrun",
				kind:      genImageRunning,
				startedAt: entry.StartedAt,
			})
		case entry.IsError && entry.ImageTotal() == 0:
			subj, _ := session.ModelToolOf(entry)
			reason := cmp.Or(session.FirstLine(strings.TrimSpace(subj.ErrorMessage)), session.FirstLine(strings.TrimSpace(entry.Output)), entry.Target)
			out = append(out, genImageItem{
				key:     keyPrefix + ":genfail",
				kind:    genImageFailed,
				errText: reason,
			})
		default:
			for _, sp := range collectToolStepThumbs(keyPrefix, entry) {
				sp.Attachable = true
				out = append(out, genImageItem{
					key:  sp.Key,
					kind: genImageReady,
					spec: sp,
				})
			}
		}
	}
	return out
}

func viewGeneratedImagesBox(ts *theme.ThemeState, st *State, slot *RowSlot) {
	itemsMemo := ui.NewMemoFunc(func() []genImageItem {
		return collectGeneratedImages(slot.Row.Get())
	}, func(a, b []genImageItem) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i].key != b[i].key || a[i].kind != b[i].kind || a[i].errText != b[i].errText || a[i].spec != b[i].spec || a[i].startedAt != b[i].startedAt {
				return false
			}
		}
		return true
	})

	ui.Show(func() bool { return len(itemsMemo.Get()) > 0 }, func() {
		ui.Box().Key("gen-images:"+slot.ID).Style(
			style.Width(style.Fill),
			style.Padding(theme.Space3),
			style.Radius(theme.RadiusMD),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
		).Children(func() {
			ui.Dynamic(func() {
				items := itemsMemo.Get()
				var ready []ToolThumbSpec
				for _, it := range items {
					if it.kind == genImageReady {
						ready = append(ready, it.spec)
					}
				}
				ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space2), style.Wrap(true), style.Align(style.Center)).Children(func() {
					for i, it := range items {
						switch it.kind {
						case genImageRunning:
							startedAt := it.startedAt
							ui.Box().Key(it.key).Style(
								style.Width(genImageTileW),
								style.Height(genImageTileH),
								style.Radius(theme.RadiusMD),
								style.Background(style.Palette.Surface),
								style.Overflow(style.Clip),
								style.NoShrink(true),
							).Children(func() {
								kit.ImageWaitCanvas()
								ui.Box().Style(
									style.Position(style.Absolute),
									style.Right(theme.Space1),
									style.Top(theme.Space1),
									style.Padding(theme.SpaceHalf, theme.Space2),
									style.Radius(theme.RadiusFull),
									style.Background(style.Palette.Surface.Alpha(0.88)),
								).Children(func() {
									kit.NumberText(kit.NumberQuick, func() string {
										if startedAt > 0 {
											return formatElapsedSec(max(int64(0), st.ClockSig.Get()-startedAt))
										}
										return locales.TaskGenerating()
									},
										style.Font(ts.MonoFont),
										theme.Text(theme.TextXS),
										style.TextColor(style.Palette.TextMuted),
										kit.NumberQuick.EaseWidth(),
									)
								})
							})
						case genImageFailed:
							ui.Column().Key(it.key).Style(
								style.Width(genImageTileW),
								style.Height(genImageTileH),
								style.Padding(theme.Space2),
								style.Radius(theme.RadiusSM),
								style.BorderWidth(1),
								style.BorderColor(theme.Line(style.Palette.Danger)),
								style.Align(style.Center),
								style.Justify(style.Center),
								style.Gap(theme.Space1),
								style.NoShrink(true),
							).Children(func() {
								theme.StaticIcon("circle-alert", theme.IconMD, style.Palette.Danger).Style(theme.TextIcon(theme.TextXS))
								ui.Text(cmp.Or(it.errText, locales.ToolImagesNotGenerated())).Style(
									theme.Text(theme.TextXS),
									style.TextColor(style.Palette.Danger),
									style.SingleLine(true),
									style.MaxWidth(style.Fill),
								)
							})
						default:
							viewThumb(st.Images.Thumb(st.imageRef(it.spec)), func() {
								ui.Box().Key(it.key+":wait").Style(
									style.Width(genImageTileW),
									style.Height(genImageTileH),
									style.Radius(theme.RadiusSM),
									style.Background(theme.SurfaceCard),
									style.BorderWidth(1),
									style.BorderColor(theme.BorderSubtle),
									style.Align(style.Center),
									style.Justify(style.Center),
									style.NoShrink(true),
								).Children(func() {
									kit.Spinner(theme.IconMD, theme.Cyan)
								})
							}, func(src func() ui.ImageSource) {
								var btn ui.Element
								btn = ui.ButtonBase().
									Key(it.key).
									Label(locales.ImagePreviewIndex(it.spec.Title, i+1)).
									Tooltip(locales.ImageZoomHint()).
									Style(
										style.Width(genImageTileW),
										style.Height(genImageTileH),
										style.Radius(theme.RadiusSM),
										style.Background(theme.SurfaceCard),
										style.BorderWidth(1),
										style.BorderColor(theme.BorderSubtle),
										style.Overflow(style.Clip),
										style.Cursor(style.CursorPointer),
										style.NoShrink(true),
										style.Hover(style.BorderColor(style.Palette.Accent)),
									).
									OnClick(func() {
										st.OpenLightboxFrom(st.lightboxImages(ready), slices.IndexFunc(ready, func(sp ToolThumbSpec) bool { return sp.Key == it.spec.Key }), btn.Bounds())
									}).
									Children(func() {
										ui.Image(src).Fit(ui.Cover).Style(
											style.Width(genImageTileW),
											style.Height(genImageTileH),
											ui.Animate(kit.FadeTx),
											style.Enter(style.Opacity(0)),
										)
									})
							})
						}
					}
				})
			})
		})
	})
}
