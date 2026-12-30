package kit

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/hairline"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type NoResultsSpec struct {
	Key         string
	Title       string
	Description string
	ClearKey    string
	OnClear     func()
	Secondary   *EmptyAction
	Compact     bool
}

func NoResults(spec NoResultsSpec) {
	if spec.Compact {
		var primary *EmptyAction
		if spec.OnClear != nil {
			primary = &EmptyAction{
				Label:   locales.CommonClearSearch(),
				Key:     spec.ClearKey,
				OnClick: spec.OnClear,
			}
		}
		EmptyState(EmptyStateSpec{
			Key:     spec.Key,
			Size:    EmptyRow,
			Kind:    EmptyNoResults,
			Title:   spec.Title,
			Primary: primary,
		})
		return
	}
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
		Figure(FigureSpec{Name: hairline.Loupe, Width: FigureMD})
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
