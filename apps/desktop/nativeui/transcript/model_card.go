package transcript

import (
	"cmp"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func collectToolStepThumbs(key string, entry *session.ToolCallEntry) []ToolThumbSpec {
	if entry == nil || entry.ImageTotal() == 0 {
		return nil
	}
	title := cmp.Or(strings.TrimSpace(entry.Target), strings.TrimSpace(entry.ToolName), locales.ImageLabel())
	out := imageThumbs(key+":toolimg", title, entry.Images)
	if len(entry.ImageFiles) == 0 {
		return out
	}
	if len(out) != len(entry.ImageFiles) {
		out = make([]ToolThumbSpec, len(entry.ImageFiles))
	}
	for i, file := range entry.ImageFiles {
		out[i].Key = fmt.Sprintf("%s:toolimg:%d", key, i)
		out[i].Title = title
		out[i].File = file
		out[i].FileName = filepath.Base(file)
		out[i].SourceKey = lightboxSourceKey(file)
	}
	return out
}
