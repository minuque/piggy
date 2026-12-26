package theme

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

func TestMarkdownAndUserThemes(t *testing.T) {
	ts := NewThemeState()
	ts.MarkdownLineHeight.Set(1.7)
	ts.MarkdownSize.Set(14)
	ts.CodeSize.Set(13)
	uiTheme := BuildTheme(true)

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
	if DiagramDark.Bg != SurfaceCardHex.Dark {
		t.Fatalf("DiagramDark.Bg = %q, want board background %q", DiagramDark.Bg, SurfaceCardHex.Dark)
	}
	if MermaidDark.Bg != BackgroundHex.Dark || MermaidLight.Bg != BackgroundHex.Light {
		t.Fatalf("mermaid background mismatch: light=%q dark=%q", MermaidLight.Bg, MermaidDark.Bg)
	}
	if MermaidDark.Surface != MermaidDark.Bg || MermaidLight.Surface != MermaidLight.Bg {
		t.Fatalf("mermaid node surface should match page bg")
	}
	if MermaidDark.Line != TextMutedHex.Dark || MermaidLight.Line != TextMutedHex.Light {
		t.Fatalf("mermaid line color should match TextMuted")
	}
	if MermaidDark.Border != MixHexSRGB(AccentInkHex.Dark, TextMutedHex.Dark, 0.5) {
		t.Fatalf("mermaid dark border = %q, want mixed AccentInk/TextMuted", MermaidDark.Border)
	}
	if MermaidLight.Border != MixHexSRGB(AccentInkHex.Light, TextMutedHex.Light, 0.5) {
		t.Fatalf("mermaid light border = %q, want mixed AccentInk/TextMuted", MermaidLight.Border)
	}
	if DiagramDark.Bg == MermaidDark.Bg {
		t.Fatalf("expected board DiagramDark.Bg and MermaidDark.Bg to remain distinct")
	}
}

func TestInlineCodeFollowsMarkdownFontAndBlockUsesCodeFont(t *testing.T) {
	ts := NewThemeState()
	ts.UIFont.Set(DefaultUIFont)
	ts.MarkdownFont.Set(DefaultUIFont)
	ts.CodeFont.Set(DefaultCodeFont)
	ts.MarkdownSize.Set(14)
	ts.CodeSize.Set(14)

	const sample = "iiiiiiii"
	src := "```\n" + sample + "\n```\n"
	var mt *markdown.Theme
	tt := ui.NewTester(func() {
		mt = ts.MarkdownTheme(ui.Current().Theme())
		opts := markdown.Options{
			CodeBlock: ts.MarkdownCodeBlock,
			Theme:     mt,
		}
		markdown.View(src, &opts)
	}, 400, 200)
	tt.Frame()

	inlineW := ui.ShapeText(sample, style.Of(style.Font(mt.CodeFont), style.FontSize(14)), 0).Width
	monoW := ui.ShapeText(sample, style.Of(style.Font(ts.MonoFont()), style.FontSize(14)), 0).Width
	var blockW float32
	for _, n := range tt.AccessAll() {
		if n.Name == sample {
			blockW = n.Bounds.W
			break
		}
	}
	if blockW == 0 {
		t.Fatalf("expected code block text %q in access tree", sample)
	}
	if mt.CodeFont != DefaultUIFont {
		t.Fatalf("inline code font = %q, want %q", mt.CodeFont, DefaultUIFont)
	}
	if blockW <= inlineW*1.3 || blockW < monoW-1 || blockW > monoW+1 {
		t.Fatalf("code block font did not stay monospace: inlineW=%v monoW=%v blockW=%v", inlineW, monoW, blockW)
	}
}
