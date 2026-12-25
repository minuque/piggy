package transcript

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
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
		if entry == nil || entry.ToolName != "generate_images" {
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
		case entry.IsError:
			subj, _ := session.ModelToolOf(entry)
			reason := cmp.Or(session.FirstLine(strings.TrimSpace(subj.ErrorMessage)), session.FirstLine(strings.TrimSpace(entry.Output)), entry.Target)
			out = append(out, genImageItem{
				key:     keyPrefix + ":genfail",
				kind:    genImageFailed,
				errText: reason,
			})
		default:
			for _, sp := range collectToolStepThumbs(keyPrefix, entry) {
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
				st.ImageRev.Get()
				decoded := make([]LightboxImage, 0, len(items))
				decodedIdx := make([]int, len(items))
				resolved := make([]ui.ImageSource, len(items))
				waiting := make([]bool, len(items))
				for i, it := range items {
					decodedIdx[i] = -1
					if it.kind != genImageReady {
						continue
					}
					src, loading := st.thumbSource(it.spec)
					waiting[i] = loading
					if src != nil {
						resolved[i] = src
						decodedIdx[i] = len(decoded)
						decoded = append(decoded, LightboxImage{Source: src, Title: it.spec.Title})
					}
				}
				ui.Row().Style(style.Width(style.Fill), style.Gap(theme.Space2), style.Wrap(true), style.Align(style.Center)).Children(func() {
					for i, it := range items {
						switch it.kind {
						case genImageRunning:
							startedAt := it.startedAt
							ui.Row().Key(it.key).Style(
								style.Width(genImageTileW),
								style.Height(genImageTileH),
								style.Radius(theme.RadiusSM),
								style.Background(theme.SurfaceCard),
								style.BorderWidth(1),
								style.BorderColor(theme.BorderSubtle),
								style.Align(style.Center),
								style.Justify(style.Center),
								style.Gap(theme.Space2),
								style.NoShrink(true),
							).Children(func() {
								theme.StaticIcon("circle-dashed", theme.IconMD, theme.Cyan).Style(theme.TextIcon(theme.TextSM))
								ui.Text(func() string {
									if startedAt > 0 {
										return formatElapsedSec(max(int64(0), st.ClockSig.Get()-startedAt))
									}
									return locales.TaskGenerating()
								}).Style(
									style.Font(ts.BodyFont),
									theme.Text(theme.TextSM),
									style.TextColor(style.Palette.TextMuted),
									style.FontFeatures("tnum"),
								)
							})
						case genImageFailed:
							ui.Column().Key(it.key).Style(
								style.Width(genImageTileW),
								style.Height(genImageTileH),
								style.Padding(theme.Space2),
								style.Radius(theme.RadiusSM),
								style.BorderWidth(1),
								style.BorderColor(style.Palette.Danger.Alpha(0.4)),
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
							src := resolved[i]
							if src == nil {
								if !waiting[i] {
									continue
								}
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
									theme.StaticIcon("circle-dashed", theme.IconMD, theme.Cyan)
								})
								continue
							}
							lbIdx := decodedIdx[i]
							imgSrc := src
							ui.ButtonBase().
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
									st.OpenLightbox(decoded, lbIdx)
								}).
								Children(func() {
									ui.Image(func() ui.ImageSource { return imgSrc }).Fit(ui.Cover).Style(style.Width(genImageTileW), style.Height(genImageTileH))
								})
						}
					}
				})
			})
		})
	})
}
