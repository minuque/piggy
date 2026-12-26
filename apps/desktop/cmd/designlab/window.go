package main

import "github.com/egoist/mygo"

var (
	labWidth    int
	labHeight   int
	labNoState  bool
	labHeadless bool
	labHidden   bool
)

func labWindow(key string, width, height, minWidth, minHeight int) mygo.WindowOptions {
	if labWidth > 0 {
		width = labWidth
	}
	if labHeight > 0 {
		height = labHeight
	}
	opts := mygo.WindowOptions{
		Width:     width,
		Height:    height,
		MinWidth:  min(minWidth, width),
		MinHeight: min(minHeight, height),
		Hidden:    labHidden,
	}
	if !labNoState {
		opts.StateKey = "designlab-" + key
	}
	return opts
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
