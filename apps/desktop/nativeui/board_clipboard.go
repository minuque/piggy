//go:build !e2e || bench

package nativeui

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func readBoardText() string { return ui.Current().Clipboard().Text() }

func readBoardImage() []byte { return mygo.Clipboard.ReadImage() }

func writeBoardText(text string) { ui.Current().Clipboard().SetText(text) }
