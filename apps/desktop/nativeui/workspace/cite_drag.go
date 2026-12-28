package workspace

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (a Actions) fileDrag(relPath string, dir bool) *kit.CiteDrag {
	if a.CiteFile == nil {
		return nil
	}
	icon, hint := "file-code", locales.ComposerDropFile()
	if dir {
		icon, hint = "folder", locales.ComposerDropFolder()
	}
	return &kit.CiteDrag{Icon: icon, Hint: hint, Cite: func(kit.CiteDest) { a.CiteFile(relPath, dir) }}
}

func (a Actions) dragFile(el ui.Element, relPath string, dir bool) ui.Element {
	return a.Drags.Source(el, theme.RadiusSM, func() *kit.CiteDrag { return a.fileDrag(relPath, dir) })
}

func (a Actions) dragCommit(el ui.Element, commit gateway.GitCommit) ui.Element {
	if a.CiteCommit == nil {
		return el
	}
	return a.Drags.Source(el, theme.RadiusSM, func() *kit.CiteDrag {
		return &kit.CiteDrag{Icon: "git-compare", Hint: locales.ComposerDropCommit(), Cite: func(kit.CiteDest) { a.CiteCommit(commit) }}
	}).ContextMenu(func(m *ui.Menu) {
		kit.StyleMenu(m)
		kit.MenuItem(m, locales.TerminalCite(), "message-square", func() { a.CiteCommit(commit) })
	})
}
