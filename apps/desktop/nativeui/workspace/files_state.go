package workspace

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/internal/benchprobe"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

func (s *State) EnsureDirLoaded(hub *session.Hub, dirPath string) {
	s.loadDir(hub, dirPath, false)
}

type dirState int

const (
	dirPending dirState = iota
	dirListed
	dirEmpty
	dirFailed
)

const dirFailedNodePrefix = "\x00dir-failed:"

func (s *State) fileTreeChildren(dirPath string) []*FileTreeNode {
	if s.dirStateOf(dirPath) == dirFailed {
		return []*FileTreeNode{{Path: dirFailedNodePrefix + dirPath, Name: dirPath}}
	}
	return s.nodesIn(dirPath)
}

func failedDirOf(node *FileTreeNode) (string, bool) {
	return strings.CutPrefix(node.Path, dirFailedNodePrefix)
}

func (s *State) dirStateOf(dirPath string) dirState {
	s.mu.Lock()
	defer s.mu.Unlock()
	nodes, loaded := s.dirNodes[dirPath]
	switch {
	case len(nodes) > 0:
		return dirListed
	case s.dirFailures[dirPath]:
		return dirFailed
	case loaded:
		return dirEmpty
	}
	return dirPending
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
	if _, ok := s.dirNodes[dirPath]; ok && !force || s.dirLoading[dirPath] {
		s.mu.Unlock()
		if dirPath == "." {
			benchprobe.End("panel.files")
		}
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
				delete(s.dirFailures, dirPath)
				s.setDir(dirPath, entries)
			} else {
				s.dirFailures[dirPath] = true
			}
			s.mu.Unlock()
			s.FileTreeRev.Set(s.FileTreeRev.Peek() + 1)
			if dirPath == "." {
				benchprobe.End("panel.files")
			}
		})
	}()
}

func (s *State) OpenFile(hub *session.Hub, relPath string, line int) {
	s.OpenFileWithMode(hub, relPath, line, 0, line > 0)
}

func (s *State) OpenFileWithMode(hub *session.Hub, relPath string, line, endLine int, sourceMode bool) {
	resolved := resolveFileTarget(s.Cwd.Peek(), relPath)
	tabPath := resolved.target
	if tabPath == "" {
		tabPath = resolved.display
	}
	if tabPath == "" {
		return
	}
	s.ActiveTab.Set(TabFiles)
	s.Open.Set(true)
	if open := s.OpenFiles.Peek(); !slices.Contains(open, tabPath) {
		s.OpenFiles.Set(append(slices.Clone(open), tabPath))
	}
	s.selectFile(tabPath)
	if !resolved.isOutside {
		s.EnsureDirLoaded(hub, ".")
	}
	s.File.openWithResolvedMode(hub, s.Cwd.Peek(), relPath, line, endLine, sourceMode, false, func(from, to string) {
		s.retargetFileTab(from, to)
		s.OpenFileWithMode(hub, to, line, endLine, sourceMode)
	})
}

func (s *State) OpenDir(hub *session.Hub, rawPath string) bool {
	cwd := strings.TrimSpace(s.Cwd.Peek())
	trimmed := strings.TrimSpace(rawPath)
	if cwd == "" || trimmed == "" || kit.IsBlockedLocalPath(trimmed) {
		return false
	}
	resolved := resolveFileTarget(cwd, trimmed)
	if resolved.blocked || resolved.isOutside {
		return false
	}
	rel := strings.Trim(strings.ReplaceAll(resolved.target, "\\", "/"), "/")
	s.ActiveTab.Set(TabFiles)
	s.Open.Set(true)
	s.EnsureDirLoaded(hub, ".")
	if rel == "" || rel == "." {
		s.FileTreeChosen.Set("")
		s.FileTreeRev.Set(s.FileTreeRev.Peek() + 1)
		return true
	}
	parts := strings.Split(rel, "/")
	exp := s.FileTreeExpanded.Peek()
	cur := ""
	for _, seg := range parts {
		if seg == "" || seg == "." {
			continue
		}
		if cur == "" {
			cur = seg
		} else {
			cur = cur + "/" + seg
		}
		exp.Add(cur)
		s.EnsureDirLoaded(hub, cur)
	}
	s.FileTreeExpanded.Set(exp)
	s.FileTreeChosen.Set(cur)
	s.FileTreeRev.Set(s.FileTreeRev.Peek() + 1)
	return true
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
	s.File.Clear()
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
