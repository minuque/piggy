package theme

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

const CodeLineHeight float32 = 1.6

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
	mt.InlineCodeMargin = 0.25
	mt.Mark = GlassSelectedBg
	if mt.FontSize > 0 {
		ratio := ts.CodeSize.Get() / mt.FontSize
		mt.CodeSize = ratio
		mt.InlineCodeSize = ratio
	}
	return mt
}
