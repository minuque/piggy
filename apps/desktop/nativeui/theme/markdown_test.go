package theme

import (
	"testing"

	"github.com/egoist/mygo/style"
)

func TestMarkdownAndUserThemes(t *testing.T) {
	ts := NewThemeState()
	ts.MarkdownLineHeight.Set(1.7)
	ts.MarkdownSize.Set(14)
	ts.CodeSize.Set(13)
	uiTheme := BuildTheme(SchemeFor(true, ""))

	mt := ts.MarkdownTheme(uiTheme)
	ut := ts.UserMarkdownTheme(uiTheme)
	if mt == ut {
		t.Fatalf("expected user and assistant markdown themes to be distinct objects")
	}
	if mt.LineHeight != 1.7 {
		t.Fatalf("assistant line height = %v, want 1.7", mt.LineHeight)
	}
	if ut.LineHeight != 1.6 {
		t.Fatalf("user line height = %v, want 1.6", ut.LineHeight)
	}
	if mt.CodeLineHeight != 1.4 || CodeLineHeight != 1.4 {
		t.Fatalf("code line height = %v (const %v), want 1.4", mt.CodeLineHeight, CodeLineHeight)
	}
	if mt.LinkUnderline {
		t.Fatalf("expected LinkUnderline=false")
	}
	if mt.Link != AccentInk || mt.Strong != style.Palette.Text || mt.QuoteBarWidth != 2 || mt.TableBorder != BorderSubtle || mt.CodeBlockBorder != BorderSubtle || mt.CodeBlockRadius != RadiusMD {
		t.Fatalf("unexpected theme token binding: %+v", mt)
	}
	wantHeadings := [][3]float32{
		{18, 24, 8},
		{16, 20, 8},
		{14, 16, 8},
		{14, 16, 8},
		{13, 12, 4},
		{12, 12, 4},
	}
	for i, w := range wantHeadings {
		h := mt.Headings[i]
		if h.Size*mt.FontSize != w[0] || h.Top*mt.FontSize != w[1] || h.Bottom*mt.FontSize != w[2] {
			t.Errorf("H%d metrics = (%v, %v, %v), want (%v, %v, %v)", i+1, h.Size*mt.FontSize, h.Top*mt.FontSize, h.Bottom*mt.FontSize, w[0], w[1], w[2])
		}
		if h.Color != style.Palette.Text || h.Rule || h.Weight != style.Semibold {
			t.Errorf("H%d style = %+v, want Text/Semibold/no-rule", i+1, h)
		}
	}
	if mt.BlockSpacing*mt.FontSize != 12 || mt.ItemSpacing*mt.FontSize != 2 || mt.ListIndent*mt.FontSize != 24 {
		t.Errorf("unexpected block/list metrics: block=%v item=%v indent=%v", mt.BlockSpacing*mt.FontSize, mt.ItemSpacing*mt.FontSize, mt.ListIndent*mt.FontSize)
	}
	if mt.CodeFont != mt.Font {
		t.Fatalf("inline code font = %q, want markdown font %q", mt.CodeFont, mt.Font)
	}
	if mt.InlineCodeSize != 1 || mt.InlineCodePadding*mt.FontSize != 4 || mt.InlineCodeMargin*mt.FontSize != 2 {
		t.Errorf("unexpected inline code metrics: size=%v pad=%v margin=%v", mt.InlineCodeSize*mt.FontSize, mt.InlineCodePadding*mt.FontSize, mt.InlineCodeMargin*mt.FontSize)
	}
	if mt.TableCellPadding[0]*mt.FontSize != 12 || mt.TableCellPadding[1]*mt.FontSize != 4 {
		t.Errorf("unexpected table cell padding: %v", mt.TableCellPadding)
	}
}

func TestMermaidPaletteSeparatedFromBoardDiagram(t *testing.T) {
	light, dark := SchemeFor(false, ""), SchemeFor(true, "")
	if got := DiagramBackground(dark); got != "#181818" {
		t.Fatalf("dark board background = %q, want the popup surface", got)
	}
	for name, sc := range map[string]Scheme{"light": light, "dark": dark} {
		p := Mermaid(sc)
		if p.Bg != colorHex(sc.Background) || p.Surface != p.Bg {
			t.Fatalf("%s mermaid background and node surface must be the page background: %+v", name, p)
		}
		if p.Line != colorHex(sc.TextMuted) {
			t.Fatalf("%s mermaid line color should match TextMuted", name)
		}
		if p.Border != MixHexSRGB(colorHex(sc.AccentInk), colorHex(sc.TextMuted), 0.5) {
			t.Fatalf("%s mermaid border = %q, want mixed AccentInk/TextMuted", name, p.Border)
		}
	}
}
