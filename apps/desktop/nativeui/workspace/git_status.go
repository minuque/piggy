package workspace

import (
	"path"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type gitStatus int

const (
	gitClean gitStatus = iota
	gitUntracked
	gitModified
)

func (s gitStatus) letter() string {
	switch s {
	case gitModified:
		return "M"
	case gitUntracked:
		return "U"
	}
	return ""
}

func (s gitStatus) color() style.Color {
	if s == gitUntracked {
		return style.Palette.Success
	}
	return theme.AccentInk
}

type gitDecoration struct {
	files map[string]gitStatus
	dirs  map[string]gitStatus
}

func decorationOf(diff *gateway.GitDiff) gitDecoration {
	d := gitDecoration{files: map[string]gitStatus{}, dirs: map[string]gitStatus{}}
	if diff == nil {
		return d
	}
	for _, f := range diff.Files {
		status := gitModified
		if f.Untracked {
			status = gitUntracked
		}
		clean := strings.TrimPrefix(strings.ReplaceAll(f.Path, "\\", "/"), "./")
		d.files[clean] = status
		for dir := path.Dir(clean); dir != "."; dir = path.Dir(dir) {
			d.dirs[dir] = max(d.dirs[dir], status)
		}
	}
	return d
}
