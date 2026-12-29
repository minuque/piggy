package kit

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type SkeletonKind int

const (
	SkeletonList SkeletonKind = iota
	SkeletonChat
	SkeletonCode
	SkeletonDiffCards
	SkeletonSettings
	SkeletonPills
	SkeletonCompactCard
	SkeletonUsage
)

func skeletonPulseAlpha(p *ui.Painter) float32 {
	if p.ReduceMotion() {
		return 0.16
	}
	const period = 1400.0
	phase := float64(p.Now().UnixMilli()%int64(period)) / period
	wave := float32(0.5 - 0.5*math.Cos(phase*2*math.Pi))
	p.RepaintAfter(33 * time.Millisecond)
	return 0.11 + 0.11*wave
}

func skeletonBar(w s.Length, h, rad float32) {
	ui.Box().Role(ui.RoleNone).Style(
		s.Width(w),
		s.Height(h),
		s.Radius(rad),
		s.NoShrink(true),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		th := p.Theme()
		muted := th.Resolve(s.Palette.TextMuted)
		p.Fill(r, muted.Alpha(skeletonPulseAlpha(p)), rad)
	})
}

func Skeleton(kind SkeletonKind) {
	switch kind {
	case SkeletonChat:
		ui.Column().Role(ui.RoleNone).Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Padding(theme.Space6, theme.Space6)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MaxWidth(760), s.Gap(theme.Space5)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					ui.Column().Style(s.Width(s.Percent(58)), s.Padding(theme.Space3, theme.Space4), s.Radius(theme.RadiusXL), s.Background(theme.SurfaceCard), s.Gap(theme.Space2)).Children(func() {
						skeletonBar(s.Percent(85), 11, 5)
						skeletonBar(s.Percent(55), 11, 5)
					})
				})
				ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
					skeletonBar(s.Percent(40), 13, 6)
					skeletonBar(s.Percent(92), 11, 5)
					skeletonBar(s.Percent(86), 11, 5)
					skeletonBar(s.Percent(64), 11, 5)
				})
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					ui.Column().Style(s.Width(s.Percent(42)), s.Padding(theme.Space3, theme.Space4), s.Radius(theme.RadiusXL), s.Background(theme.SurfaceCard), s.Gap(theme.Space2)).Children(func() {
						skeletonBar(s.Percent(78), 11, 5)
					})
				})
				ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
					skeletonBar(s.Percent(76), 11, 5)
					skeletonBar(s.Percent(88), 11, 5)
					skeletonBar(s.Percent(50), 11, 5)
				})
			})
		})

	case SkeletonCode:
		ui.Column().Role(ui.RoleNone).Style(s.Width(s.Fill), s.Grow(1), s.Padding(theme.Space4, theme.Space5), s.Gap(theme.Space2)).Children(func() {
			widths := []float32{36, 62, 54, 78, 44, 70, 32, 66, 58, 48, 72, 40}
			for _, w := range widths {
				pct := w
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space3), s.Align(s.Center)).Children(func() {
					skeletonBar(s.Px(22), 10, 4)
					skeletonBar(s.Percent(pct), 10, 4)
				})
			}
		})

	case SkeletonDiffCards:
		ui.Column().Role(ui.RoleNone).Style(s.Width(s.Fill), s.Grow(1), s.Padding(theme.Space2, theme.Space3), s.Gap(theme.Space2)).Children(func() {
			for i := 0; i < 3; i++ {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Radius(theme.RadiusMD),
					s.Background(theme.SurfaceCard),
					s.BorderWidth(1),
					s.BorderColor(theme.BorderSubtle),
					s.Padding(theme.Space2, theme.Space3),
					s.Gap(theme.Space2),
				).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Align(s.Center)).Children(func() {
						skeletonBar(s.Px(14), 14, 4)
						skeletonBar(s.Percent(38), 12, 5)
						ui.Spacer()
						skeletonBar(s.Px(34), 11, 4)
					})
					skeletonBar(s.Percent(84), 10, 4)
					skeletonBar(s.Percent(68), 10, 4)
				})
			}
		})

	case SkeletonSettings:
		ui.Column().Role(ui.RoleNone).Style(s.Width(s.Fill), s.Grow(1), s.Padding(theme.Space4, theme.Space6), s.Gap(theme.Space4)).Children(func() {
			for g := 0; g < 2; g++ {
				ui.Column().Style(s.Width(s.Fill), s.Gap(theme.Space2)).Children(func() {
					skeletonBar(s.Px(96), 12, 5)
					ui.Column().Style(
						s.Width(s.Fill),
						s.Radius(theme.RadiusLG),
						s.Background(theme.SurfaceCard),
						s.BorderWidth(1),
						s.BorderColor(theme.BorderSubtle),
						s.Padding(theme.Space3, theme.Space4),
						s.Gap(theme.Space3),
					).Children(func() {
						for r := 0; r < 3; r++ {
							ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space3)).Children(func() {
								ui.Column().Style(s.Grow(1), s.Gap(theme.Space2)).Children(func() {
									skeletonBar(s.Percent(34), 12, 5)
									skeletonBar(s.Percent(58), 10, 4)
								})
								skeletonBar(s.Px(44), 22, 11)
							})
						}
					})
				})
			}
		})

	case SkeletonPills:
		ui.Row().Role(ui.RoleNone).Style(s.Width(s.Fill), s.Gap(theme.Space2), s.Wrap(true)).Children(func() {
			for _, w := range []float32{96, 84, 88, 92, 78} {
				skeletonBar(s.Px(w), 34, 10)
			}
		})

	case SkeletonCompactCard:
		ui.Column().Role(ui.RoleNone).Style(s.Width(s.Fill), s.Padding(theme.Space3, theme.Space4), s.Gap(theme.Space2)).Children(func() {
			skeletonBar(s.Percent(68), 10, 4)
			skeletonBar(s.Percent(84), 10, 4)
			skeletonBar(s.Percent(52), 10, 4)
		})

	case SkeletonUsage:
		ui.Column().Role(ui.RoleNone).Style(s.Width(s.Fill), s.Grow(1), s.Padding(theme.Space4, theme.Space5, theme.Space6, theme.Space5), s.Gap(theme.Space4)).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(4, s.Fr(1))), s.Gap(theme.Space3), s.Align(s.Stretch)).Children(func() {
				ui.Box().Style(
					s.ColumnSpan(-1),
					s.Width(s.Fill),
					s.Columns(s.Repeat(4, s.Fr(1))),
					s.Radius(theme.RadiusLG),
					s.Background(theme.SurfaceCard),
					s.BorderWidth(1),
					s.BorderColor(theme.BorderSubtle),
					s.Overflow(s.Clip),
				).Children(func() {
					for i := 0; i < 4; i++ {
						attrs := []s.Attr{
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Padding(theme.Space4),
							s.Gap(theme.Space2),
						}
						if i > 0 {
							attrs = append(attrs, s.BorderWidth(0, 0, 0, 1), s.BorderColor(theme.BorderSubtle))
						}
						ui.Column().Style(attrs...).Children(func() {
							skeletonBar(s.Px(64), 11, 4)
							skeletonBar(s.Px(96), 24, 6)
							skeletonBar(s.Percent(72), 10, 4)
						})
					}
				})
				ui.Column().Style(
					s.ColumnSpan(3),
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Padding(theme.Space4),
					s.Gap(theme.Space3),
					s.Radius(theme.RadiusLG),
					s.Background(theme.SurfaceCard),
					s.BorderWidth(1),
					s.BorderColor(theme.BorderSubtle),
				).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						skeletonBar(s.Px(56), 14, 5)
						ui.Spacer()
						skeletonBar(s.Px(160), 26, 6)
					})
					skeletonBar(s.Percent(100), 220, 8)
				})
				ui.Column().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Padding(theme.Space4),
					s.Gap(theme.Space3),
					s.Radius(theme.RadiusLG),
					s.Background(theme.SurfaceCard),
					s.BorderWidth(1),
					s.BorderColor(theme.BorderSubtle),
				).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						skeletonBar(s.Px(88), 14, 5)
						ui.Spacer()
						skeletonBar(s.Px(56), 18, 4)
					})
					skeletonBar(s.Percent(100), 150, 8)
					skeletonBar(s.Percent(66), 10, 4)
					ui.Spacer()
				})
			})
			ui.Column().Style(
				s.Width(s.Fill),
				s.Radius(theme.RadiusLG),
				s.Background(theme.SurfaceCard),
				s.BorderWidth(1),
				s.BorderColor(theme.BorderSubtle),
				s.Padding(theme.Space4),
				s.Gap(theme.Space3),
			).Children(func() {
				skeletonBar(s.Px(240), 26, 6)
				for i := 0; i < 4; i++ {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(theme.Space3)).Children(func() {
						skeletonBar(s.Px(16), 16, 4)
						skeletonBar(s.Percent(28), 13, 4)
						ui.Spacer()
						skeletonBar(s.Px(64), 12, 4)
						skeletonBar(s.Px(88), 6, 3)
						skeletonBar(s.Px(56), 13, 4)
					})
				}
			})
		})

	default:
		ui.Column().Role(ui.RoleNone).Style(s.Width(s.Fill), s.Grow(1), s.Padding(theme.Space2, theme.Space3), s.Gap(theme.Space2)).Children(func() {
			widths := []float32{74, 58, 82, 64, 70, 52}
			for _, w := range widths {
				pct := w
				ui.Column().Style(s.Width(s.Fill), s.Padding(theme.Space2, theme.Space2), s.Gap(theme.Space2)).Children(func() {
					skeletonBar(s.Percent(pct), 12, 5)
					skeletonBar(s.Percent(pct*0.62), 9, 4)
				})
			}
		})
	}
}
