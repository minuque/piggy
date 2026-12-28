package kit

import (
	"path"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	FileCardHeight = float32(56)
	fileCardMaxW   = float32(220)
	fileCardIcon   = float32(36)
)

type FileCardSpec struct {
	Name   string
	Detail string
	Busy   bool
	Failed bool
}

func FileCardStyle(failed bool) s.Attr {
	border := s.Transparent
	if failed {
		border = theme.Line(s.Palette.Danger)
	}
	return s.Of(
		s.Height(FileCardHeight),
		s.Radius(theme.Radius2XL),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(border),
		s.Align(s.Center),
	)
}

func FileCard(el ui.Element, spec FileCardSpec) ui.Element {
	return el.Style(
		FileCardStyle(spec.Failed),
		s.MaxWidth(fileCardMaxW),
		s.Padding(0, theme.Space4, 0, theme.Space2),
		s.Gap(theme.Space3),
	).Children(func() {
		ui.Box().Style(
			s.Width(fileCardIcon),
			s.Height(fileCardIcon),
			s.Radius(theme.RadiusMD),
			s.Background(s.Palette.Background.Alpha(0.6)),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.NoShrink(true),
		).Children(func() {
			switch {
			case spec.Busy:
				theme.StaticIcon("circle-dashed", theme.IconLG, theme.Cyan)
			case spec.Failed:
				theme.StaticIcon("circle-alert", theme.IconLG, s.Palette.Danger)
			default:
				theme.FileIcon(spec.Name, false, theme.IconLG)
			}
		})
		ui.Column().Style(s.MinWidth(0), s.Shrink(1)).Children(func() {
			ui.Text(spec.Name).Style(theme.Text(theme.TextSM), s.TextColor(s.Palette.Text), s.SingleLine(true))
			if spec.Detail != "" {
				col := s.Palette.TextMuted
				if spec.Failed {
					col = s.Palette.Danger
				}
				ui.Text(spec.Detail).Style(theme.Text(theme.TextXS), s.TextColor(col), s.SingleLine(true))
			}
		})
	})
}

func FileDetail(name string, size int64) string {
	kind := FileKind(name)
	if size <= 0 {
		return kind
	}
	if kind == "" {
		return FormatSize(size)
	}
	return kind + " · " + FormatSize(size)
}

func FileKind(name string) string {
	return strings.ToUpper(strings.TrimPrefix(path.Ext(name), "."))
}
