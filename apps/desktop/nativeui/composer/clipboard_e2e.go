//go:build e2e && !bench

package composer

import (
	"os"

	"github.com/egoist/mygo/transfer"
)

type e2eClipboard struct{}

func (e2eClipboard) Text() string { return "" }

func (e2eClipboard) Formats() []transfer.Format { return nil }

func currentClipboard() Clipboard {
	return e2eClipboard{}
}

func readClipboardImage() []byte {
	png, _ := os.ReadFile(os.Getenv("PIGGY_E2E_CLIPBOARD_IMAGE"))
	return png
}
