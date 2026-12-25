//go:build e2e && !bench

package composer

import (
	"os"

	"github.com/egoist/mygo/transfer"
)

type e2eClipboard struct{}

func (e2eClipboard) Text() string {
	return os.Getenv("PIGGY_E2E_CLIPBOARD")
}

func (e2eClipboard) Formats() []transfer.Format {
	if os.Getenv("PIGGY_E2E_CLIPBOARD") != "" {
		return []transfer.Format{transfer.Text}
	}
	return nil
}

func currentClipboard() Clipboard {
	return e2eClipboard{}
}

func readClipboardImage() []byte {
	png, _ := os.ReadFile(os.Getenv("PIGGY_E2E_CLIPBOARD_IMAGE"))
	return png
}
