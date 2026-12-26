package theme

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func CodeEditorTheme(t *ui.Theme) *editor.Theme {
	fixed := BuildTheme(SchemeFor(t.Dark, ""))
	fixed.Font, fixed.FontSize = t.Font, t.FontSize
	ct := editor.DefaultTheme(fixed)
	ct.Background = t.Resolve(CodeSurfaceBg)
	ct.Added, ct.Deleted = fixed.Success, fixed.Danger
	ct.Tokens[editor.TokenInserted].Color = fixed.Success
	ct.Tokens[editor.TokenDeleted].Color = fixed.Danger
	return ct
}
