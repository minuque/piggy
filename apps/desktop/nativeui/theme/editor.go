package theme

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func CodeEditorTheme(t *ui.Theme) *editor.Theme {
	ct := editor.DefaultTheme(t)
	ct.Background = t.Resolve(CodeSurfaceBg)
	ct.Added, ct.Deleted = t.Success, t.Danger
	ct.Tokens[editor.TokenInserted].Color = t.Success
	ct.Tokens[editor.TokenDeleted].Color = t.Danger
	return ct
}
