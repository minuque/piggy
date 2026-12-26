package kit

import (
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type NoResultsSpec struct {
	Key         string
	Title       string
	Description string
	ClearKey    string
	OnClear     func()
	Secondary   *EmptyAction
}

const (
	noResultsTile  = 64
	noResultsIcon  = 30
	noResultsSweep = 5
)

func NoResults(spec NoResultsSpec) {
	c := ui.Current()
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.Gap(theme.Space3),
		s.Padding(theme.Space6, theme.Space5),
	}
	attrs = append(attrs, emptyMotionAttrs(c)...)
	col := ui.Column().Style(attrs...)
	if spec.Key != "" {
		col.Key(spec.Key)
	}
	col.Children(func() {
		noResultsTileView()
		ui.Text(spec.Title).Role(ui.RoleStatus).Style(
			theme.Text(theme.TextXL),
			s.FontWeight(theme.WeightSemibold),
			s.TextColor(s.Palette.Text),
			s.TextAlign(s.Center),
			s.MaxWidth(360),
			s.Balance(true),
		)
		if strings.TrimSpace(spec.Description) != "" {
			ui.Text(spec.Description).Style(
				theme.Text(theme.TextMD),
				s.TextColor(s.Palette.TextMuted),
				s.TextAlign(s.Center),
				s.MaxWidth(340),
				s.Balance(true),
			)
		}
		if spec.OnClear == nil && spec.Secondary == nil {
			return
		}
		ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.Padding(theme.Space1, 0, 0, 0)).Children(func() {
			if spec.OnClear != nil {
				btn := SecondaryButton(locales.CommonClearSearch()).OnClick(spec.OnClear)
				if spec.ClearKey != "" {
					btn.Key(spec.ClearKey)
				}
			}
			if a := spec.Secondary; a != nil {
				btn := GhostButton(a.Label).OnClick(a.OnClick)
				if a.Key != "" {
					btn.Key(a.Key)
				}
			}
		})
	})
}

func noResultsTileView() {
	sweep := ui.Keyframes([]ui.Keyframe{
		{At: 0, Value: 0},
		{At: 1400 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
	}, ui.KeyframeOptions{Repeat: ui.RepeatForever, Delay: 300 * time.Millisecond, RepeatDelay: 1600 * time.Millisecond})
	ui.Box().Role(ui.RoleNone).Style(
		s.Width(noResultsTile),
		s.Height(noResultsTile),
		s.Radius(theme.Radius2XL),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
		s.Justify(s.Center),
		s.Align(s.Center),
		s.NoShrink(true),
	).Children(func() {
		theme.DuotoneIcon("search", noResultsIcon, s.Palette.TextMuted).Style(
			s.X(func() float32 {
				return noResultsSweep * float32(math.Sin(2*math.Pi*float64(sweep.Get())))
			}),
			s.Y(func() float32 {
				return noResultsSweep * 0.6 * float32(math.Cos(2*math.Pi*float64(sweep.Get()))-1)
			}),
		)
	})
}
