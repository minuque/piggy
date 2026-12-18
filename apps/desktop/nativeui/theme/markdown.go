package theme

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

func (ts *ThemeState) MarkdownTheme(t *ui.Theme) *markdown.Theme {
	mt := markdown.DefaultTheme(t)
	mt.Font = ts.BodyFont()
	mt.FontSize = ts.MarkdownSize.Get()
	mt.LineHeight = ts.MarkdownLineHeight.Get()
	mt.CodeFont = ts.MonoFont()
	mt.InlineCodeMargin = 0.25
	if mt.FontSize > 0 {
		ratio := ts.CodeSize.Get() / mt.FontSize
		mt.CodeSize = ratio
		mt.InlineCodeSize = ratio
	}
	return mt
}
