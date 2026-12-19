//go:build !e2e || bench

package composer

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func currentClipboard() Clipboard {
	return ui.Current().Clipboard()
}

func readClipboardImage() []byte {
	return mygo.Clipboard.ReadImage()
}
