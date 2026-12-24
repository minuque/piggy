package theme

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

const (
	CodeLineHeight         float32 = 1.4
	UserMarkdownLineHeight float32 = 1.6
	markdownBaseFontSize   float32 = 14
)

func mdEm(px float32) float32 {
	return px / markdownBaseFontSize
}

func MarkdownCodeBlock(b *markdown.CodeBlockView) {
	b.TabSize = 2
	markdown.DefaultCodeBlock(b)
}

func (ts *ThemeState) MarkdownTheme(t *ui.Theme) *markdown.Theme {
	mt := markdown.DefaultTheme(t)
	mt.Font = ts.BodyFont()
	mt.FontSize = ts.MarkdownSize.Get()
	mt.LineHeight = ts.MarkdownLineHeight.Get()
	mt.CodeLineHeight = CodeLineHeight
	mt.CodeFont = ts.MonoFont()
	mt.Link = Link
	mt.LinkUnderline = false
	mt.Strong = TextStrong
	mt.BlockSpacing = mdEm(12)
	mt.ItemSpacing = mdEm(2)
	mt.ListIndent = mdEm(24)
	mt.InlineCodeSize = mdEm(12)
	mt.InlineCodePadding = mdEm(4)
	mt.InlineCodeMargin = mdEm(2)
	mt.QuoteBarWidth = 2
	mt.TableBorder = BorderSubtle
	mt.TableCellPadding = [2]float32{mdEm(12), mdEm(4)}
	mt.CodeBlockBorder = BorderSubtle
	mt.CodeBlockRadius = RadiusMD
	mt.Mark = GlassSelectedBg
	mt.Headings = [6]markdown.HeadingStyle{
		{Size: mdEm(18), Weight: style.Semibold, Color: TextStrong, Top: mdEm(24), Bottom: mdEm(8)},
		{Size: mdEm(16), Weight: style.Semibold, Color: TextStrong, Top: mdEm(20), Bottom: mdEm(8)},
		{Size: mdEm(14), Weight: style.Semibold, Color: TextStrong, Top: mdEm(16), Bottom: mdEm(8)},
		{Size: mdEm(14), Weight: style.Semibold, Color: TextStrong, Top: mdEm(16), Bottom: mdEm(8)},
		{Size: mdEm(13), Weight: style.Semibold, Color: TextStrong, Top: mdEm(12), Bottom: mdEm(4)},
		{Size: mdEm(12), Weight: style.Semibold, Color: TextStrong, Top: mdEm(12), Bottom: mdEm(4)},
	}
	if mt.FontSize > 0 {
		mt.CodeSize = ts.CodeSize.Get() / mt.FontSize
	}
	return mt
}

func (ts *ThemeState) UserMarkdownTheme(t *ui.Theme) *markdown.Theme {
	mt := ts.MarkdownTheme(t)
	mt.LineHeight = UserMarkdownLineHeight
	return mt
}
