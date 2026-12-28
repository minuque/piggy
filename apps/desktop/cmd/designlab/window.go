package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

var (
	labWidth      int
	labHeight     int
	labScale      = 1
	labNoState    bool
	labHeadless   bool
	labHidden     bool
	labBare       bool
	labPartFilter string
	labControl    string
)

func labWindow(key string, width, height, minWidth, minHeight int) mygo.WindowOptions {
	if labWidth > 0 {
		width = labWidth
	}
	if labHeight > 0 {
		height = labHeight
	}
	opts := mygo.WindowOptions{
		Width:     width * labScale,
		Height:    height * labScale,
		MinWidth:  min(minWidth, width) * labScale,
		MinHeight: min(minHeight, height) * labScale,
		Hidden:    labHidden,
	}
	if !labNoState {
		opts.StateKey = "designlab-" + key
	}
	return opts
}

func labContent(view func()) *ui.Content {
	return ui.View(func() {
		ui.Current().SetZoom(float32(labScale))
		view()
	})
}

func labThemeMode() int {
	switch labTheme {
	case "light":
		return 1
	case "dark":
		return 2
	default:
		return 0
	}
}
