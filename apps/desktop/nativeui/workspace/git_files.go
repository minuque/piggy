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

func (s *State) ExpandAllGitFiles(hub *session.Hub) {
	diff := s.GitDiff.Peek()
	if diff == nil {
		return
	}
	exp := s.GitExpanded.Peek()
	limit := min(len(diff.Files), 30)
	for i := 0; i < limit; i++ {
		p := diff.Files[i].Path
		exp.Add(p)
		s.LoadGitFileDiff(hub, p)
	}
}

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

func (s *State) diffStateFor(entry *gitFileEntry, relPath string, split, ignoreWS bool, font editor.Font, edTheme *editor.Theme, dark bool) *editor.DiffState {
	if entry == nil || entry.resp == nil || entry.resp.Binary || entry.resp.TooLarge {
		return nil
	}
	layout := editor.DiffUnified
	layoutKey := "U"
	if split {
		layout = editor.DiffSplit
		layoutKey = "S"
	}
	if ignoreWS {
		layoutKey += "W"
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
		Old:              oldBuf,
		New:              newBuf,
		Layout:           layout,
		Indicators:       editor.DiffClassic,
		IgnoreWhitespace: ignoreWS,
		FitContent:       true,
		Font:             font,
		LineHeight:       theme.CodeLineHeight,
		TabSize:          2,
		Theme:            edTheme,
	}
	entry.diff = d
	entry.diffSig = sig
	return d
}
