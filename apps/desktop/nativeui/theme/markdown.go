package theme

import (
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

const (
	CodeLineHeight       float32 = 1.4
	markdownBaseFontSize float32 = 14
)

var codeColors = sync.OnceValue(func() *markdown.CodeColors {
	cc := markdown.DefaultCodeColors()
	cc.Text = CodeText
	return cc
})

func mdEm(px float32) float32 {
	return px / markdownBaseFontSize
}

func RenderMarkdownCodeBlock(b *markdown.CodeBlockView, codeFont func() string, fontSize float32) {
	b.TabSize = 2
	if fontSize <= 0 {
		fontSize = markdownBaseFontSize
	}
	label := "Code"
	if b.Language != "" {
		label = "Code, " + b.Language
	}
	c := ui.Current()
	ui.Column().Group().Style(
		style.Padding(Space1, Space7, 0, Space1),
		style.Background(CodeSurfaceBg),
		style.BorderWidth(1),
		style.BorderColor(BorderSubtle),
		style.Radius(RadiusSM),
		style.Overflow(style.Clip),
	).Role(ui.RoleGroup).Label(label).Children(func() {
		body := b.Body()
		body.Style(style.TextColor(CodeText), style.LineHeight(LineCompact))
		if codeFont != nil {
			body.Style(style.Font(codeFont))
		}
		SmallCopyIconButton(func() { c.WriteClipboard(b.Code()) }).Disabled(b.Open).Style(
			style.Position(style.Absolute),
			style.Top(5),
			style.Right(5),
			style.Opacity(0),
			style.GroupHover(style.Opacity(1)),
			style.FocusWithin(style.Opacity(1)),
		)
	})
}

func (ts *ThemeState) MarkdownCodeBlock(b *markdown.CodeBlockView) {
	RenderMarkdownCodeBlock(b, ts.MonoFont, ts.MarkdownSize.Get())
}

func (ts *ThemeState) MarkdownTheme(t *ui.Theme) *markdown.Theme {
	mt := markdown.DefaultTheme(t)
	mt.Font = ts.BodyFont()
	mt.FontSize = ts.MarkdownSize.Get()
	mt.LineHeight = ts.BodyLineHeight()
	mt.CodeLineHeight = CodeLineHeight
	mt.CodeFont = ts.BodyFont()
	mt.Link = AccentInk
	mt.LinkUnderline = false
	mt.Strong = style.Palette.Text
	mt.BlockSpacing = mdEm(12)
	mt.ItemSpacing = mdEm(2)
	mt.ListIndent = mdEm(24)
	mt.InlineCodeSize = 1
	mt.InlineCodePadding = mdEm(4)
	mt.InlineCodeMargin = mdEm(2)
	mt.QuoteBarWidth = 2
	mt.QuoteBar = Marker
	mt.TableBorder = BorderSubtle
	mt.TableCellPadding = [2]float32{mdEm(12), mdEm(4)}
	mt.CodeBlockBorder = BorderSubtle
	mt.CodeBlockRadius = RadiusSM
	mt.CodeBlockPadding = mdEm(Space2)
	mt.CodeBlockBackground = CodeSurfaceBg
	mt.CodeColors = codeColors()
	mt.Mark = AccentSubtle
	mt.Headings = [6]markdown.HeadingStyle{
		{Size: mdEm(20), Weight: WeightSemibold, Color: style.Palette.Text, Top: mdEm(24), Bottom: mdEm(8)},
		{Size: mdEm(18), Weight: WeightSemibold, Color: style.Palette.Text, Top: mdEm(20), Bottom: mdEm(8)},
		{Size: mdEm(16), Weight: WeightSemibold, Color: style.Palette.Text, Top: mdEm(16), Bottom: mdEm(8)},
		{Size: mdEm(15), Weight: WeightSemibold, Color: style.Palette.Text, Top: mdEm(16), Bottom: mdEm(8)},
		{Size: mdEm(14), Weight: WeightSemibold, Color: style.Palette.Text, Top: mdEm(12), Bottom: mdEm(4)},
		{Size: mdEm(14), Weight: WeightSemibold, Color: style.Palette.Text, Top: mdEm(12), Bottom: mdEm(4)},
	}
	if mt.FontSize > 0 {
		mt.CodeSize = ts.CodeSize.Get() / mt.FontSize
	}
	return mt
}

func (ts *ThemeState) MarkdownOptions(t *ui.Theme) *markdown.Options {
	return &markdown.Options{CodeBlock: ts.MarkdownCodeBlock, Theme: ts.MarkdownTheme(t)}
}

func NestedMarkdownOptions(parent *markdown.Options, shareSelection bool) *markdown.Options {
	return &markdown.Options{
		Theme:          parent.Theme,
		ShareSelection: shareSelection,
		OnLink:         parent.OnLink,
		LinkMenu:       parent.LinkMenu,
		LinkColor:      parent.LinkColor,
		LinkIcon:       parent.LinkIcon,
		LoadImage:      parent.LoadImage,
	}
}
