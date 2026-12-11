package main

import (
	"fmt"
	"os"

	"github.com/minuque/piggy/apps/desktop/resources"
)

func main() {
	pngData := resources.AppIconPNG()
	if len(pngData) == 0 {
		panic("app icon svg failed to render")
	}
	if err := os.WriteFile("resources/icon.png", pngData, 0o644); err != nil {
		panic(err)
	}
	fmt.Println("wrote resources/icon.png")
}
