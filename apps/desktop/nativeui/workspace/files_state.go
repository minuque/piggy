package workspace

import (
	"context"
	"path"
	"strings"
	"time"

	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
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
	if relPath == "" {
		return
	}
	s.ActiveTab.Set(TabFiles)
	s.Open.Set(true)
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
		hub.RunUI(func() {
			s.mu.Lock()
			stale := seq != s.fileSeq || cwd != s.Cwd.Peek()
			s.mu.Unlock()
			if stale {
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
		LineHeight:      1.48,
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

func (s *State) entryIsDir(p string) bool {
	parent, name := path.Dir(p), path.Base(p)
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range s.dirCache[parent] {
		if e.Name == name {
			return e.Kind == "directory"
		}
	}
	return false
}

func (s *State) StartCreateEntry(kind string) {
	dir := "."
	if chosen := s.FileTreeChosen.Peek(); chosen != "" {
		if s.entryIsDir(chosen) {
			dir = chosen
		} else {
			dir = path.Dir(chosen)
		}
	}
	if dir != "." {
		s.FileTreeExpanded.Peek().Add(dir)
	}
	s.FileFilter.Set("")
	s.FileCreateDir.Set(dir)
	s.FileCreateDraft.Set("")
	s.FileCreateError.Set("")
	s.FileCreateKind.Set(kind)
}

func (s *State) CancelCreateEntry() {
	s.FileCreateKind.Set("")
	s.FileCreateError.Set("")
}

func (s *State) CommitCreateEntry(hub *session.Hub) {
	kind, dir := s.FileCreateKind.Peek(), s.FileCreateDir.Peek()
	name := strings.Trim(strings.ReplaceAll(strings.TrimSpace(s.FileCreateDraft.Peek()), "\\", "/"), "/")
	if kind == "" || name == "" || hub == nil || hub.Client == nil {
		s.CancelCreateEntry()
		return
	}
	rel := path.Join(dir, name)
	s.mu.Lock()
	for _, e := range s.dirCache[path.Dir(rel)] {
		if e.Name == path.Base(rel) {
			s.mu.Unlock()
			s.FileCreateError.Set(locales.WorkspaceEntryExists())
			return
		}
	}
	s.mu.Unlock()
	cwd := s.Cwd.Peek()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := hub.Client.CreateEntry(ctx, cwd, rel, kind)
		hub.RunUI(func() {
			if cwd != s.Cwd.Peek() {
				return
			}
			if err != nil {
				s.FileCreateError.Set(err.Error())
				return
			}
			s.CancelCreateEntry()
			s.loadDir(hub, path.Dir(rel), true)
			s.FileTreeChosen.Set(rel)
			if kind == "file" {
				s.OpenFile(hub, rel, 0)
			}
		})
	}()
}

func (s *State) CollapseFileTree() {
	s.FileTreeExpanded.Peek().Clear()
}
