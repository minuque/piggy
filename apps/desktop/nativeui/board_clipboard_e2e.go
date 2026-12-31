//go:build e2e && !bench

package nativeui

import "os"

var boardText string

func readBoardText() string { return boardText }

func readBoardImage() []byte {
	png, _ := os.ReadFile(os.Getenv("PIGGY_E2E_CLIPBOARD_IMAGE"))
	return png
}

func writeBoardText(text string) { boardText = text }
