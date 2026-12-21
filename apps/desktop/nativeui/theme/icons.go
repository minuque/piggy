package theme

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
)

const (
	IconButtonPad      = 5
	smallIconButtonPad = 4
)

func ghostIconStyle(pad float32) s.Attr {
	return s.Of(
		s.Padding(pad),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(HoverBg)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
}

func iconButton(icon, label string, size, pad float32, tint ...s.Color) ui.Element {
	b := ui.Button("").Label(label).Tooltip(label).Style(ghostIconStyle(pad))
	if len(tint) > 0 {
		return b.Children(func() { GlyphFor(b, icon, size, tint[0]) })
	}
	return b.Children(func() { MutedGlyphFor(b, icon, size) })
}

func IconButtonLabel(icon string, label func() string, tint ...s.Color) ui.Element {
	b := ui.Button("").Label(label).Tooltip(label).Style(ghostIconStyle(IconButtonPad))
	if len(tint) > 0 {
		return b.Children(func() { GlyphFor(b, icon, 18, tint[0]) })
	}
	return b.Children(func() { MutedGlyphFor(b, icon, 18) })
}

func IconButton(icon, label string, tint ...s.Color) ui.Element {
	return iconButton(icon, label, 18, IconButtonPad, tint...)
}

func SmallIconButton(icon, label string, tint ...s.Color) ui.Element {
	return iconButton(icon, label, 14, smallIconButtonPad, tint...)
}

func AsCloseButton(b ui.Element, glyph float32) ui.Element {
	b.Style(
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(DangerSolid)),
		s.Pressed(s.Background(DangerSolid)),
	)
	return b.Children(func() { StillGlyphFor(b, "x", glyph, s.Palette.TextMuted, s.Hex("#FFFFFF")) })
}

func CloseButton(label string) ui.Element {
	return AsCloseButton(ui.Button("").Label(label).Tooltip(label).Style(s.Padding(IconButtonPad)), 18)
}

func SmallCloseButton(label string) ui.Element {
	return AsCloseButton(ui.Button("").Label(label).Tooltip(label).Style(s.Padding(smallIconButtonPad)), 14)
}

func IconButtonFunc(iconFn, labelFn func() string, accentFn func() bool) ui.Element {
	if accentFn == nil {
		accentFn = func() bool { return false }
	}
	b := ui.Button("").Label(labelFn).Tooltip(labelFn).Style(ghostIconStyle(IconButtonPad))
	return b.Children(func() {
		GlyphDynamic(iconFn, 18, func() s.Color {
			if accentFn() {
				return s.Palette.Accent
			}
			return s.Palette.TextMuted
		}, func() s.Color {
			if accentFn() {
				return s.Palette.Accent
			}
			return s.Palette.Text
		}, &b)
	})
}

func PrimaryIconButton(icon, label string) ui.Element {
	b := ui.PrimaryButton("").Label(label).Tooltip(label)
	return b.Children(func() { GlyphFor(b, icon, 18, s.Palette.AccentText) })
}

func CopyIconButtonSized(size, pad float32, onCopy func()) ui.Element {
	c := ui.Current()
	copied := ui.NewSignal(false)
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	labelFn := func() string {
		if copied.Get() {
			return locales.Copied()
		}
		return locales.CommonCopy()
	}
	b := ui.Button("").
		Label(labelFn).
		Tooltip(labelFn).
		Style(ghostIconStyle(pad)).
		OnClick(func() {
			if onCopy != nil {
				onCopy()
			}
			copied.Set(true)
			if cancel != nil {
				cancel()
			}
			cancel = c.After(1500*time.Millisecond, func() {
				copied.Set(false)
			})
		})
	return b.Children(func() {
		GlyphDynamic(
			func() string {
				if copied.Get() {
					return "check"
				}
				return "copy"
			},
			size,
			func() s.Color {
				if copied.Get() {
					return s.Palette.Success
				}
				return s.Palette.TextMuted
			},
			func() s.Color {
				if copied.Get() {
					return s.Palette.Success
				}
				return s.Palette.Text
			},
			&b,
		)
	})
}

func CopyIconButton(onCopy func()) ui.Element {
	return CopyIconButtonSized(18, IconButtonPad, onCopy)
}

func SmallCopyIconButton(onCopy func()) ui.Element {
	return CopyIconButtonSized(14, smallIconButtonPad, onCopy)
}

var iconTiers = [...]float32{12, 14, 16, 18, 24}

func IconTier(px float32) float32 {
	best := iconTiers[0]
	for _, t := range iconTiers[1:] {
		if abs32(px-t) < abs32(px-best) {
			best = t
		}
	}
	return best
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
