package workspace

import (
	"context"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (s *State) gitFileCacheKey(cwd, base, commit, relPath string) string {
	return cwd + "\x00" + base + "\x00" + commit + "\x00" + relPath
}

func (s *State) ToggleGitFile(hub *session.Hub, relPath string) {
	s.selectGitFile(relPath)
	exp := s.GitExpanded.Peek()
	if exp.PeekHas(relPath) {
		exp.Delete(relPath)
		s.releaseGitDiffState(relPath)
		return
	}
	exp.Add(relPath)
	s.LoadGitFileDiff(hub, relPath)
}

func (s *State) FocusAndExpandGitFile(hub *session.Hub, relPath string) {
	s.ActiveTab.Set(TabGit)
	s.Open.Set(true)
	s.selectGitFile(relPath)
	s.GitExpanded.Peek().Add(relPath)
	s.LoadGitFileDiff(hub, relPath)
	s.revealGitFile(relPath)
}

func (s *State) revealGitFile(relPath string) {
	diff := s.GitDiff.Peek()
	if s.gitFeedEl == nil || diff == nil {
		s.pendingReveal = relPath
		return
	}
	s.pendingReveal = ""
	files := s.gitIndexOf(diff).files(s.GitSearchQuery.Peek())
	if i := slices.IndexFunc(files, func(f gateway.GitDiffFile) bool { return f.Path == relPath }); i >= 0 {
		s.gitFeedEl.ScrollTo(i, style.Start, ui.Smooth)
	}
}

const expandAllLimit = 30

func (s *State) expandableGitFiles(diff *gateway.GitDiff, query string) []gateway.GitDiffFile {
	files := s.gitIndexOf(diff).files(query)
	return files[:min(len(files), expandAllLimit)]
}

func (s *State) allGitFilesExpanded() bool {
	files := s.expandableGitFiles(s.GitDiff.Get(), s.GitSearchQuery.Get())
	exp := s.GitExpanded.Get()
	return len(files) > 0 && !slices.ContainsFunc(files, func(f gateway.GitDiffFile) bool { return !exp.Has(f.Path) })
}

func (s *State) ToggleAllGitFiles(hub *session.Hub) {
	exp := s.GitExpanded.Peek()
	files := s.expandableGitFiles(s.GitDiff.Peek(), s.GitSearchQuery.Peek())
	if !slices.ContainsFunc(files, func(f gateway.GitDiffFile) bool { return !exp.PeekHas(f.Path) }) {
		if len(files) > 0 {
			s.CollapseAllGitFiles()
		}
		return
	}
	for _, f := range files {
		exp.Add(f.Path)
		s.LoadGitFileDiff(hub, f.Path)
	}
}

func searchShown(open *ui.Signal[bool], query *ui.Signal[string]) bool {
	opened := open.Get()
	return query.Get() != "" || opened
}

func (s *State) toggleSearch(open *ui.Signal[bool], query *ui.Signal[string]) {
	if (open.Peek() || query.Peek() != "") && s.TreeOpen.Peek() {
		closeSearch(open, query)
		return
	}
	open.Set(true)
	if !s.TreeOpen.Peek() {
		s.toggleTree()
	}
}

func closeSearch(open *ui.Signal[bool], query *ui.Signal[string]) {
	query.Set("")
	open.Set(false)
}

func (s *State) gitSearchShown() bool { return searchShown(s.GitSearchOpen, s.GitSearchQuery) }

func (s *State) closeGitSearch() { closeSearch(s.GitSearchOpen, s.GitSearchQuery) }

func (s *State) toggleGitSearch() { s.toggleSearch(s.GitSearchOpen, s.GitSearchQuery) }

func (s *State) fileSearchShown() bool { return searchShown(s.FileSearchOpen, s.FileFilter) }

func (s *State) closeFileSearch() { closeSearch(s.FileSearchOpen, s.FileFilter) }

func (s *State) toggleFileSearch() { s.toggleSearch(s.FileSearchOpen, s.FileFilter) }

func (s *State) CollapseAllGitFiles() {
	s.GitExpanded.Set(ui.NewSet[string]())
	s.mu.Lock()
	for _, e := range s.gitFiles {
		e.diff = nil
		e.diffSig = ""
	}
	s.mu.Unlock()
}

func (s *State) releaseGitDiffState(relPath string) {
	key := s.gitFileCacheKey(s.Cwd.Peek(), s.GitBase.Peek(), s.GitCommit.Peek(), relPath)
	s.mu.Lock()
	if e := s.gitFiles[key]; e != nil {
		e.diff = nil
		e.diffSig = ""
	}
	s.mu.Unlock()
}

func (s *State) LoadGitFileDiff(hub *session.Hub, relPath string) {
	if hub == nil || hub.Client == nil || relPath == "" {
		return
	}
	cwd := s.Cwd.Peek()
	if cwd == "" {
		return
	}
	base := s.GitBase.Peek()
	commit := s.GitCommit.Peek()
	key := s.gitFileCacheKey(cwd, base, commit, relPath)

	s.mu.Lock()
	if cur, ok := s.gitFiles[key]; ok && (cur.loading || cur.resp != nil) {
		s.mu.Unlock()
		return
	}
	s.gitFiles[key] = &gitFileEntry{loading: true}
	s.mu.Unlock()
	s.GitFileCacheRev.Set(s.GitFileCacheRev.Peek() + 1)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		resp, err := hub.Client.GitFileDiff(ctx, cwd, relPath, base, commit)
		hub.RunUI(func() {
			s.mu.Lock()
			entry, ok := s.gitFiles[key]
			if ok {
				entry.loading = false
				if err != nil {
					entry.errText = err.Error()
				} else {
					entry.resp = resp
				}
			}
			s.mu.Unlock()
			s.GitFileCacheRev.Set(s.GitFileCacheRev.Peek() + 1)
		})
	}()
}

func (s *State) cachedGitDiffEntry(relPath string) *gitFileEntry {
	key := s.gitFileCacheKey(s.Cwd.Peek(), s.GitBase.Peek(), s.GitCommit.Peek(), relPath)
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.gitFiles[key]
}

func (s *State) diffStateFor(entry *gitFileEntry, relPath string, split bool, font editor.Font, edTheme *editor.Theme, dark bool) *editor.DiffState {
	if entry == nil || entry.resp == nil || entry.resp.Binary || entry.resp.TooLarge {
		return nil
	}
	layout := editor.DiffUnified
	layoutKey := "U"
	if split {
		layout = editor.DiffSplit
		layoutKey = "S"
	}
	darkKey := "0"
	if dark {
		darkKey = "1"
	}
	sig := relPath + "\x00" + layoutKey + "\x00" + darkKey + "\x00" + font.Family
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry.diff != nil && entry.diffSig == sig {
		entry.diff.Font = font
		entry.diff.Theme = edTheme
		return entry.diff
	}
	oldBuf := editor.NewBuffer(entry.resp.OldContent)
	newBuf := editor.NewBuffer(entry.resp.NewContent)
	if lang := editor.LanguageFor(relPath); lang != nil {
		oldBuf.SetLanguage(lang)
		newBuf.SetLanguage(lang)
	}
	d := &editor.DiffState{
		Old:        oldBuf,
		New:        newBuf,
		Layout:     layout,
		Indicators: editor.DiffClassic,
		FitContent: true,
		Font:       font,
		LineHeight: theme.CodeLineHeight,
		TabSize:    2,
		Theme:      edTheme,
	}
	entry.diff = d
	entry.diffSig = sig
	return d
}
