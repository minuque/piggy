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
		return b.Children(func() { GlyphFor(b, icon, IconXL, tint[0]) })
	}
	return b.Children(func() { MutedGlyphFor(b, icon, IconXL) })
}

func IconButton(icon, label string, tint ...s.Color) ui.Element {
	return iconButton(icon, label, IconXL, IconButtonPad, tint...)
}

func SmallIconButton(icon, label string, tint ...s.Color) ui.Element {
	return iconButton(icon, label, IconLG, smallIconButtonPad, tint...)
}

func SmallToneButton(icon, label string, tone, fill s.Color) ui.Element {
	b := ui.Button("").Label(label).Tooltip(label).Style(
		ghostIconStyle(smallIconButtonPad),
		s.Hover(s.Background(fill)),
		s.Pressed(s.Background(fill)),
	)
	return b.Children(func() { ToneGlyphFor(b, icon, IconLG, tone) })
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
	return AsCloseButton(ui.Button("").Label(label).Tooltip(label).Style(s.Padding(IconButtonPad)), IconXL)
}

func SmallCloseButton(label string) ui.Element {
	return AsCloseButton(ui.Button("").Label(label).Tooltip(label).Style(s.Padding(smallIconButtonPad)), IconLG)
}

func IconButtonFunc(iconFn, labelFn func() string, accentFn func() bool) ui.Element {
	return iconButtonFunc(iconFn, labelFn, accentFn, IconXL, IconButtonPad)
}

func SmallIconButtonFunc(iconFn, labelFn func() string, accentFn func() bool) ui.Element {
	return iconButtonFunc(iconFn, labelFn, accentFn, IconLG, smallIconButtonPad)
}

func iconButtonFunc(iconFn, labelFn func() string, accentFn func() bool, size, pad float32) ui.Element {
	if accentFn == nil {
		accentFn = func() bool { return false }
	}
	b := ui.Button("").Label(labelFn).Tooltip(labelFn).Style(ghostIconStyle(pad))
	return b.Children(func() {
		GlyphDynamic(iconFn, size, func() s.Color {
			if accentFn() {
				return AccentInk
			}
			return s.Palette.TextMuted
		}, func() s.Color {
			if accentFn() {
				return AccentInk
			}
			return s.Palette.Text
		}, &b)
	})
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
	return CopyIconButtonSized(IconXL, IconButtonPad, onCopy)
}

func SmallCopyIconButton(onCopy func()) ui.Element {
	return CopyIconButtonSized(IconLG, smallIconButtonPad, onCopy)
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

func InlineIconSize(text float32) float32 {
	return IconTier(text + 2)
}

func ListIconSize(text float32) float32 {
	return IconTier(text + 3)
}

func ListIcon() s.Attr {
	c := ui.Current()
	size := func() float32 { return ListIconSize(ScalePx(c.Theme().FontSize, TextMD)) }
	return s.Of(s.Width(size), s.Height(size))
}

func GlyphInlineIconSize(text float32) float32 {
	return IconTier(text + 4)
}

func InlineIcon(text func() float32) s.Attr {
	size := func() float32 { return InlineIconSize(text()) }
	return s.Of(s.Width(size), s.Height(size))
}

func GlyphInlineIcon(text func() float32) s.Attr {
	size := func() float32 { return GlyphInlineIconSize(text()) }
	return s.Of(s.Width(size), s.Height(size))
}

func shownSide(box ui.Element, initial float32) func() float32 {
	shown := box.Size()
	return func() float32 {
		if w := shown.Get().Width; w > 0 {
			return w
		}
		return initial
	}
}

func TextIcon(size float32) s.Attr {
	c := ui.Current()
	return InlineIcon(func() float32 { return ScalePx(c.Theme().FontSize, size) })
}

func GlyphTextIcon(size float32) s.Attr {
	c := ui.Current()
	return GlyphInlineIcon(func() float32 { return ScalePx(c.Theme().FontSize, size) })
}

const textMiddle = 0.36

func OnTextLine(icon ui.Element, size float32) ui.Element {
	c := ui.Current()
	iconSize := func() float32 { return IconTier(ScalePx(c.Theme().FontSize, size) + 3) }
	icon.Style(s.Width(iconSize), s.Height(iconSize))
	ui.Effect(func() {
		text := ScalePx(c.Theme().FontSize, size)
		icon.Baseline(IconTier(text+3)/2 + text*textMiddle)
	})
	return icon
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
