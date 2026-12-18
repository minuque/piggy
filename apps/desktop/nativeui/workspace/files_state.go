package workspace

import (
	"context"
	"errors"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (s *State) EnsureDirLoaded(hub *session.Hub, dirPath string) {
	s.loadDir(hub, dirPath, false)
}

func (s *State) loadDir(hub *session.Hub, dirPath string, force bool) {
	if hub == nil || hub.Client == nil {
		return
	}
	cwd := s.Cwd.Peek()
	if cwd == "" {
		return
	}
	if dirPath == "" {
		dirPath = "."
	}
	s.mu.Lock()
	if _, ok := s.dirCache[dirPath]; ok && !force || s.dirLoading[dirPath] {
		s.mu.Unlock()
		return
	}
	s.dirLoading[dirPath] = true
	s.mu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		entries, err := hub.Client.ListDirectory(ctx, cwd, dirPath)
		hub.RunUI(func() {
			s.mu.Lock()
			if cwd != s.Cwd.Peek() {
				s.mu.Unlock()
				return
			}
			delete(s.dirLoading, dirPath)
			if err == nil {
				s.dirCache[dirPath] = entries
			}
			s.mu.Unlock()
			s.FileTreeRev.Set(s.FileTreeRev.Peek() + 1)
		})
	}()
}

func (s *State) OpenFile(hub *session.Hub, relPath string, line int) {
	relPath = strings.TrimPrefix(strings.ReplaceAll(strings.TrimSpace(relPath), "\\", "/"), "./")
	if root := strings.TrimSuffix(strings.ReplaceAll(s.Cwd.Peek(), "\\", "/"), "/") + "/"; len(root) > 1 &&
		len(relPath) > len(root) && strings.EqualFold(relPath[:len(root)], root) {
		relPath = relPath[len(root):]
	}
	if relPath == "" {
		return
	}
	s.ActiveTab.Set(TabFiles)
	s.Open.Set(true)
	if open := s.OpenFiles.Peek(); !slices.Contains(open, relPath) {
		s.OpenFiles.Set(append(slices.Clone(open), relPath))
	}
	s.selectFile(relPath)
	s.FileHighlightLine.Set(line)
	s.FileMdSource.Set(line > 0)
	s.FileError.Set("")
	s.EnsureDirLoaded(hub, ".")

	if hub == nil || hub.Client == nil {
		return
	}
	cwd := s.Cwd.Peek()
	if cwd == "" {
		return
	}
	s.mu.Lock()
	s.fileSeq++
	seq := s.fileSeq
	s.fileEd = nil
	s.fileEdSig = ""
	s.mu.Unlock()
	s.FileLoading.Set(true)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		resp, err := hub.Client.ReadFileText(ctx, cwd, relPath)
		resolved := ""
		if httpErr := (*gateway.HTTPError)(nil); errors.As(err, &httpErr) && httpErr.Status == http.StatusNotFound {
			if entries, searchErr := hub.Client.SearchFiles(ctx, cwd, relPath); searchErr == nil {
				resolved = uniqueSuffixMatch(entries, relPath)
			}
		}
		hub.RunUI(func() {
			s.mu.Lock()
			stale := seq != s.fileSeq || cwd != s.Cwd.Peek()
			s.mu.Unlock()
			if stale {
				return
			}
			if resolved != "" {
				s.retargetFileTab(relPath, resolved)
				s.OpenFile(hub, resolved, line)
				return
			}
			s.FileLoading.Set(false)
			if err != nil {
				s.FileContent.Set(nil)
				s.FileError.Set(err.Error())
				return
			}
			s.FileContent.Set(resp)
		})
	}()
}

func uniqueSuffixMatch(entries []gateway.FileSearchEntry, relPath string) string {
	suffix := "/" + strings.ToLower(relPath)
	match := ""
	for _, e := range entries {
		if e.Kind != "file" || !strings.HasSuffix(strings.ToLower(e.Path), suffix) {
			continue
		}
		if match != "" {
			return ""
		}
		match = e.Path
	}
	return match
}

func (s *State) retargetFileTab(from, to string) {
	open := slices.Clone(s.OpenFiles.Peek())
	i := slices.Index(open, from)
	switch {
	case i < 0:
	case slices.Contains(open, to):
		open = slices.Delete(open, i, i+1)
	default:
		open[i] = to
	}
	s.OpenFiles.Set(open)
}

func (s *State) SelectFileTab(hub *session.Hub, relPath string) {
	if relPath != s.FileSelectedPath.Peek() {
		s.OpenFile(hub, relPath, 0)
	}
}

func (s *State) MoveFileTab(from, to int) {
	s.OpenFiles.Set(ui.MoveItems(s.OpenFiles.Peek(), []int{from}, to))
}

func (s *State) CloseFileTab(hub *session.Hub, relPath string) {
	open := s.OpenFiles.Peek()
	i := slices.Index(open, relPath)
	if i < 0 {
		return
	}
	rest := slices.Delete(slices.Clone(open), i, i+1)
	s.OpenFiles.Set(rest)
	if relPath != s.FileSelectedPath.Peek() {
		return
	}
	if len(rest) == 0 {
		s.CloseOpenFile()
		return
	}
	s.OpenFile(hub, rest[min(i, len(rest)-1)], 0)
}

func (s *State) CloseOpenFile() {
	s.selectFile("")
	s.FileContent.Set(nil)
	s.FileError.Set("")
	s.FileHighlightLine.Set(0)
	s.mu.Lock()
	s.fileEd = nil
	s.fileEdSig = ""
	s.mu.Unlock()
}

func (s *State) ScheduleFileQuery(hub *session.Hub, raw string) {
	s.mu.Lock()
	if s.searchTimer != nil {
		s.searchTimer.Stop()
	}
	s.searchSeq++
	seq := s.searchSeq
	s.mu.Unlock()

	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		s.FileFilterEntries.Set(nil)
		s.SearchMatches.Set(nil)
		s.SearchTruncated.Set(false)
		s.SearchLoading.Set(false)
		return
	}

	if hub == nil || hub.Client == nil || s.Cwd.Peek() == "" {
		return
	}

	if strings.HasPrefix(trimmed, "?") {
		term := strings.TrimSpace(strings.TrimPrefix(trimmed, "?"))
		if term == "" {
			s.SearchMatches.Set(nil)
			s.SearchTruncated.Set(false)
			s.SearchLoading.Set(false)
			return
		}
		s.SearchLoading.Set(true)
		cwd := s.Cwd.Peek()
		s.mu.Lock()
		s.searchTimer = time.AfterFunc(180*time.Millisecond, func() {
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			resp, err := hub.Client.SearchContent(ctx, cwd, term)
			hub.RunUI(func() {
				s.mu.Lock()
				stale := seq != s.searchSeq || cwd != s.Cwd.Peek()
				s.mu.Unlock()
				if stale {
					return
				}
				s.SearchLoading.Set(false)
				if err != nil || resp == nil {
					s.SearchMatches.Set(nil)
					s.SearchTruncated.Set(false)
					return
				}
				s.SearchMatches.Set(resp.Matches)
				s.SearchTruncated.Set(resp.Truncated)
			})
		})
		s.mu.Unlock()
		return
	}

	cwd := s.Cwd.Peek()
	s.SearchLoading.Set(true)
	s.mu.Lock()
	s.searchTimer = time.AfterFunc(120*time.Millisecond, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		entries, err := hub.Client.SearchFiles(ctx, cwd, trimmed)
		hub.RunUI(func() {
			s.mu.Lock()
			stale := seq != s.searchSeq || cwd != s.Cwd.Peek()
			s.mu.Unlock()
			if stale {
				return
			}
			s.SearchLoading.Set(false)
			if err != nil {
				s.FileFilterEntries.Set(nil)
				return
			}
			s.FileFilterEntries.Set(entries)
		})
	})
	s.mu.Unlock()
}

func (s *State) fileEditorState(relPath, content string, line int, font editor.Font, edTheme *editor.Theme, dark bool) *editor.State {
	darkKey := "0"
	if dark {
		darkKey = "1"
	}
	sig := relPath + "\x00" + darkKey + "\x00" + font.Family + "\x00" + content
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fileEd != nil && s.fileEdSig == sig {
		s.fileEd.Font = font
		s.fileEd.Theme = edTheme
		return s.fileEd
	}
	buf := editor.NewBuffer(content)
	if lang := editor.LanguageForText(relPath, content); lang != nil {
		buf.SetLanguage(lang)
	}
	ed := &editor.State{
		Buffer:          buf,
		Font:            font,
		LineHeight:      theme.CodeLineHeight,
		TabSize:         2,
		LineNumbers:     editor.LineNumbersOn,
		GutterDigits:    3,
		ReadOnly:        true,
		NoScrollPastEnd: true,
		Theme:           edTheme,
	}
	if line > 0 {
		ed.GoTo(editor.Pos{Line: line - 1, Col: 0})
	}
	s.fileEd = ed
	s.fileEdSig = sig
	return ed
}

func isMarkdownPath(p string) bool {
	ext := strings.ToLower(path.Ext(p))
	return ext == ".md" || ext == ".markdown" || ext == ".mdx"
}
