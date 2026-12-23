package transcript

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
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
	}
	return out
}

func (s *State) thumbSource(spec ToolThumbSpec) (src ui.ImageSource, loading bool) {
	if spec.File != "" {
		if src := s.Images.LoadFile(spec.File); src != nil {
			return src, false
		}
		if s.Images.Loading(spec.File) {
			return nil, true
		}
	}
	if src := s.DecodeInlineImage(spec.Key, spec.Data, spec.MimeType); src != nil {
		return src, false
	}
	return nil, s.IsImageLoading(spec.Key, spec.Data)
}
