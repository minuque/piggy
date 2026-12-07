//go:build !windows

package theme

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func listInstalledFontNames() []string {
	if out, err := exec.Command("fc-list", ":", "family").Output(); err == nil {
		var names []string
		for _, line := range strings.Split(string(out), "\n") {
			for _, part := range strings.Split(line, ",") {
				if trimmed := strings.TrimSpace(part); trimmed != "" {
					names = append(names, trimmed)
				}
			}
		}
		if len(names) > 0 {
			return names
		}
	}
	home, _ := os.UserHomeDir()
	dirs := []string{
		"/System/Library/Fonts",
		"/Library/Fonts",
		filepath.Join(home, "Library", "Fonts"),
		"/usr/share/fonts",
		filepath.Join(home, ".local", "share", "fonts"),
	}
	var names []string
	for _, dir := range dirs {
		_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(d.Name()))
			if ext == ".ttf" || ext == ".otf" || ext == ".ttc" {
				base := strings.TrimSuffix(d.Name(), filepath.Ext(d.Name()))
				names = append(names, strings.ReplaceAll(base, "-", " "))
			}
			return nil
		})
	}
	return names
}
