package kit

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type EmptySize int

const (
	EmptyPage EmptySize = iota
	EmptyCard
	EmptyRow
	EmptyMenu
)

type EmptyKind int

const (
	EmptyFirstUse EmptyKind = iota
	EmptyNoResults
	EmptyAllDone
	EmptyFailed
	EmptyNoAccess
)

type EmptyAction struct {
	Label   string
	Key     string
	Busy    func() bool
	Retry   bool
	OnClick func()
}

type EmptyStateSpec struct {
	Key          string
	Size         EmptySize
	Kind         EmptyKind
	Icon         string
	Glyph        string
	Wireframe    *theme.WireframeKind
	Figure       hairline.Name
	Plate        func() s.Color
	Title        string
	Description  string
	Steps        []string
	Detail       string
	DetailLabel  string
	Primary      *EmptyAction
	Secondary    *EmptyAction
	CompactPage  bool
	LiveAnnounce bool
}

func emptyToneColor(kind EmptyKind) s.Color {
	if kind == EmptyFailed {
		return s.Palette.Danger
	}
	return s.Palette.TextMuted
}

func emptyMotionAttrs(c *ui.Context) []s.Attr {
	if c.Preferences().ReduceMotion {
		return []s.Attr{
			ui.Animate(RowFadeTx),
			s.Enter(s.Opacity(0)),
		}
	}
	return []s.Attr{
		ui.Animate(RowEnterTx),
		s.Enter(s.Opacity(0), s.Y(6)),
	}
}

func EmptyState(spec EmptyStateSpec) {
	c := ui.Current()
	if spec.LiveAnnounce && strings.TrimSpace(spec.Title) != "" {
		c.Announce(spec.Title)
	}
	switch spec.Size {
	case EmptyCard:
		viewEmptyCard(c, spec)
	case EmptyRow:
		viewEmptyRow(c, spec)
	case EmptyMenu:
		viewEmptyMenu(spec)
	default:
		viewEmptyPage(c, spec)
	}
}

func viewEmptyPage(c *ui.Context, spec EmptyStateSpec) {
	topGrow := float32(2)
	bottomGrow := float32(3)
	if spec.CompactPage {
		topGrow = 1
		bottomGrow = 1
	}
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.Align(s.Center),
		s.Padding(theme.Space5, theme.Space6),
	}
	attrs = append(attrs, emptyMotionAttrs(c)...)
	col := ui.Column().Style(attrs...)
	if spec.Key != "" {
		col.Key(spec.Key)
	}
	col.Children(func() {
		if !spec.CompactPage {
			ui.Box().Style(s.Grow(topGrow))
		}
		ui.Column().Style(
			s.Align(s.Center),
			s.Gap(theme.Space2),
			s.MaxWidth(380),
		).Children(func() {
			if spec.Figure != "" {
				width := float32(theme.FigureMD)
				if spec.CompactPage {
					width = theme.FigureSM
				}
				Figure(FigureSpec{Name: spec.Figure, Width: width, Danger: spec.Kind == EmptyFailed, Plate: spec.Plate})
			} else if spec.Wireframe != nil {
				theme.EmptyWireframe(*spec.Wireframe)
			} else if spec.Glyph != "" {
				theme.Glyph(spec.Glyph, theme.Icon3XL, emptyToneColor(spec.Kind))
			} else if spec.Icon != "" {
				theme.DuotoneIcon(spec.Icon, theme.Icon3XL, emptyToneColor(spec.Kind))
			}

			if strings.TrimSpace(spec.Title) != "" {
				titleEl := ui.Text(spec.Title).Style(
					theme.Text(theme.TextXL),
					s.FontWeight(theme.WeightSemibold),
					s.TextColor(s.Palette.Text),
					s.TextAlign(s.Center),
				)
				if spec.Kind == EmptyNoResults || spec.LiveAnnounce {
					titleEl.Role(ui.RoleStatus)
				}
			}

			if strings.TrimSpace(spec.Description) != "" {
				ui.Text(spec.Description).Style(
					theme.Text(theme.TextMD),
					s.TextColor(s.Palette.TextMuted),
					s.TextAlign(s.Center),
					s.MaxWidth(340),
					s.Balance(true),
				)
			}

			if len(spec.Steps) > 0 {
				ui.Column().Style(s.Gap(theme.Space1), s.Padding(theme.SpaceHalf, 0), s.Align(s.Start), s.MaxWidth(320)).Children(func() {
					limit := min(len(spec.Steps), 3)
					for i := 0; i < limit; i++ {
						ui.Text(fmt.Sprintf("%d. %s", i+1, spec.Steps[i])).Style(
							theme.Text(theme.TextMD),
							s.TextColor(s.Palette.TextMuted),
						)
					}
				})
			}

			if spec.Kind != EmptyAllDone && (spec.Primary != nil || spec.Secondary != nil) {
				ui.Row().Style(s.Gap(theme.Space2), s.Align(s.Center), s.Padding(theme.Space1, 0, 0, 0)).Children(func() {
					if spec.Primary != nil {
						renderPagePrimaryAction(spec.Kind, *spec.Primary)
					}
					if spec.Secondary != nil {
						renderPageSecondaryAction(spec.Kind, *spec.Secondary)
					}
				})
			}

			if spec.Kind == EmptyFailed && strings.TrimSpace(spec.Detail) != "" {
				viewEmptyErrorDetail(spec.DetailLabel, spec.Detail)
			}
		})
		if !spec.CompactPage {
			ui.Box().Style(s.Grow(bottomGrow))
		}
	})
}

func renderPagePrimaryAction(kind EmptyKind, a EmptyAction) {
	var btn ui.Element
	switch {
	case a.Retry:
		btn = RetryButton(a.Label, a.Busy, a.OnClick)
	case kind == EmptyNoResults || kind == EmptyFailed:
		btn = SecondaryButton(a.Label).OnClick(a.OnClick)
	default:
		btn = PrimaryButton(a.Label).OnClick(a.OnClick)
	}
	if a.Key != "" {
		btn.Key(a.Key)
	}
	if a.Busy != nil && !a.Retry {
		btn.Disabled(a.Busy)
	}
}

func renderPageSecondaryAction(kind EmptyKind, a EmptyAction) {
	var btn ui.Element
	switch {
	case kind == EmptyNoResults || kind == EmptyNoAccess:
		btn = GhostButton(a.Label).OnClick(a.OnClick)
	default:
		btn = SecondaryButton(a.Label).OnClick(a.OnClick)
	}
	if a.Key != "" {
		btn.Key(a.Key)
	}
	if a.Busy != nil {
		btn.Disabled(a.Busy)
	}
}

func viewEmptyErrorDetail(label, detail string) {
	open := ui.NewSignal(false)
	if strings.TrimSpace(label) == "" {
		label = "Details"
	}
	ui.Column().Style(s.Align(s.Center), s.Gap(theme.Space2), s.Padding(theme.SpaceHalf, 0, 0, 0), s.Width(s.Fill)).Children(func() {
		SmallGhostButton(label).OnClick(func() {
			open.Set(!open.Peek())
		})
		ui.Show(open, func() {
			ui.Box().Style(
				s.Width(s.Fill),
				s.MaxWidth(360),
				s.Padding(theme.Space2, theme.Space3),
				s.Radius(theme.RadiusMD),
				s.Background(theme.SubtleBg),
				s.BorderWidth(1),
				s.BorderColor(theme.BorderSubtle),
			).Children(func() {
				ui.Text(detail).Selectable().Style(
					s.Font("monospace"),
					theme.Text(theme.TextSM),
					s.TextColor(s.Palette.TextMuted),
					s.MaxLines(4),
				)
			})
		})
	})
}

func viewEmptyCard(c *ui.Context, spec EmptyStateSpec) {
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.Padding(theme.Space2, theme.Space3),
		s.Gap(theme.Space2),
		s.Align(s.Center),
		s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceCard),
		s.BorderWidth(1),
		s.BorderColor(theme.BorderSubtle),
	}
	attrs = append(attrs, emptyMotionAttrs(c)...)
	row := ui.Row().Style(attrs...)
	if spec.Key != "" {
		row.Key(spec.Key)
	}
	row.Children(func() {
		if spec.Icon != "" {
			theme.DuotoneIconTile(spec.Icon, emptyToneColor(spec.Kind))
		}
		titleEl := ui.Text(spec.Title).Style(
			theme.Text(theme.TextMD),
			s.FontWeight(theme.WeightMedium),
			s.TextColor(s.Palette.Text),
			s.Grow(1),
			s.MinWidth(0),
			s.MaxLines(2),
		)
		if spec.Kind == EmptyNoResults || spec.LiveAnnounce {
			titleEl.Role(ui.RoleStatus)
		}
		if spec.Kind != EmptyAllDone && spec.Primary != nil {
			renderMiniAction(*spec.Primary)
		}
	})
}

func viewEmptyRow(c *ui.Context, spec EmptyStateSpec) {
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.MinHeight(theme.ControlXL),
		s.Padding(theme.Space2, theme.Space3),
		s.Gap(theme.Space2),
		s.Align(s.Center),
	}
	attrs = append(attrs, emptyMotionAttrs(c)...)
	row := ui.Row().Style(attrs...)
	if spec.Key != "" {
		row.Key(spec.Key)
	}
	row.Children(func() {
		titleEl := ui.Text(spec.Title).Style(
			theme.Text(theme.TextMD),
			s.TextColor(s.Palette.TextMuted),
			s.Grow(1),
			s.MinWidth(0),
			s.MaxLines(2),
		)
		if spec.Kind == EmptyNoResults || spec.LiveAnnounce {
			titleEl.Role(ui.RoleStatus)
		}
		if spec.Kind != EmptyAllDone && spec.Primary != nil {
			renderMiniAction(*spec.Primary)
		}
	})
}

func viewEmptyMenu(spec EmptyStateSpec) {
	el := ui.Text(spec.Title).Role(ui.RoleStatus).Style(
		theme.Text(theme.TextMD),
		s.TextColor(s.Palette.TextMuted),
		s.Padding(theme.Space2, theme.Space3),
		s.Width(s.Fill),
	)
	if spec.Key != "" {
		el.Key(spec.Key)
	}
}

func renderMiniAction(a EmptyAction) {
	var btn ui.Element
	if a.Retry {
		btn = GhostRetryButton(a.Label, a.Busy, a.OnClick)
	} else {
		btn = SmallGhostButton(a.Label).OnClick(a.OnClick)
		if a.Busy != nil {
			btn.Disabled(a.Busy)
		}
	}
	if a.Key != "" {
		btn.Key(a.Key)
	}
}
