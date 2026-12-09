package theme

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
)

func StateFilePath(name string) string {
	base := strings.TrimSpace(os.Getenv("PIGGY_HOME"))
	if base == "" {
		dir, err := mygo.App.Path(mygo.PathUserData)
		if err != nil || dir == "" {
			return ""
		}
		base = dir
	}
	return filepath.Join(base, name)
}
