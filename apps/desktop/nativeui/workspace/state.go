package workspace

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type Tab string

const (
	TabGit   Tab = "git"
	TabFiles Tab = "files"
)

const (
	DefaultTreeWidth   float32 = 260
	minTreeWidth       float32 = 180
	maxTreeWidth       float32 = 480
	paneHeadH          float32 = 40
	DefaultCommitsH    float32 = 210
	minCommitsH        float32 = 96
	minRailTreeH       float32 = 120
	largeDiffThreshold         = 8
)

type Actions struct {
	Window        *theme.WindowActions
	HeaderLeftPad func(ui.TitleBar) float32
	ViewSwitch    func()
	CiteFile      func(relPath string)
	CopyText      func(text string)
	OpenExternal  func(url string)
	Enter         func() style.Attr
}

func (a Actions) enter() style.Attr {
	if a.Enter == nil {
		return style.Of()
	}
	return a.Enter()
}

type gitFileEntry struct {
	loading bool
	errText string
	resp    *gateway.GitFileDiffResponse
	diff    *editor.DiffState
	diffSig string
}

type State struct {
	Open         *ui.Signal[bool]
	ActiveTab    *ui.Signal[Tab]
	TreeWidth    *ui.Signal[float32]
	TreeOpen     *ui.Signal[bool]
	TreeResizing *ui.Signal[bool]
	Cwd          *ui.Signal[string]

	ScopeMenuOpen *ui.Signal[bool]

	GitDiff         *ui.Signal[*gateway.GitDiff]
	GitLoading      *ui.Signal[bool]
	GitRepo         *ui.Signal[bool]
	GitBase         *ui.Signal[string]
	GitCommit       *ui.Signal[string]
	GitCommits      *ui.Signal[[]gateway.GitCommit]
	GitCommitsTotal *ui.Signal[int]
	GitRefs         *ui.Signal[[]string]
	CommitsOpen     *ui.Signal[bool]
	CommitsHeight   *ui.Signal[float32]
	GitDiffSplit    *ui.Signal[bool]
	GitSearchQuery  *ui.Signal[string]
	GitSelectedPath *ui.Signal[string]
	GitExpanded     *ui.Signal[*ui.Set[string]]
	GitTreeExpanded *ui.Signal[*ui.Set[string]]
	GitTreeChosen   *ui.Signal[string]
	GitFileCacheRev *ui.Signal[uint64]

	FileFilter        *ui.Signal[string]
	FileTreeRev       *ui.Signal[uint64]
	FileTreeExpanded  *ui.Signal[*ui.Set[string]]
	FileSelectedPath  *ui.Signal[string]
	OpenFiles         *ui.Signal[[]string]
	FileTreeChosen    *ui.Signal[string]
	FileContent       *ui.Signal[*gateway.FileTextResponse]
	FileLoading       *ui.Signal[bool]
	FileError         *ui.Signal[string]
	FileMdSource      *ui.Signal[bool]
	FileHighlightLine *ui.Signal[int]
	FileFilterEntries *ui.Signal[[]gateway.FileSearchEntry]
	SearchMatches     *ui.Signal[[]gateway.ContentSearchMatch]
	SearchTruncated   *ui.Signal[bool]
	SearchLoading     *ui.Signal[bool]

	mu            sync.Mutex
	gitFiles      map[string]*gitFileEntry
	dirCache      map[string][]gateway.DirectoryEntry
	dirLoading    map[string]bool
	fileEd        *editor.State
	fileEdSig     string
	gitSeq        uint64
	commitSeq     uint64
	fileSeq       uint64
	searchSeq     uint64
	searchTimer   *time.Timer
	saveTimer     *time.Timer
	fileTreeAnim  treeAnim
	gitTreeAnim   treeAnim
	treeResizeRaw float32
}

type persistedState struct {
	CommitsHeight float32 `json:"commitsHeight,omitempty"`
	TreeWidth     float32 `json:"treeWidth,omitempty"`
}

func (s *State) LoadPersisted() {
	p := theme.StateFilePath("native-workspace.json")
	if p == "" {
		return
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var st persistedState
	if json.Unmarshal(raw, &st) != nil {
		return
	}
	if st.CommitsHeight >= minCommitsH {
		s.CommitsHeight.Set(st.CommitsHeight)
	}
	if st.TreeWidth >= minTreeWidth && st.TreeWidth <= maxTreeWidth {
		s.TreeWidth.Set(st.TreeWidth)
	}
}

func (s *State) SavePersisted() {
	p := theme.StateFilePath("native-workspace.json")
	if p == "" {
		return
	}
	raw, err := json.Marshal(persistedState{CommitsHeight: s.CommitsHeight.Peek(), TreeWidth: s.TreeWidth.Peek()})
	if err != nil {
		return
	}
	s.mu.Lock()
	if s.saveTimer != nil {
		s.saveTimer.Stop()
	}
	s.saveTimer = time.AfterFunc(300*time.Millisecond, func() {
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, raw, 0o644)
	})
	s.mu.Unlock()
}

func (s *State) ResizeTreeBy(dx float32) {
	if !s.TreeResizing.Peek() {
		s.TreeResizing.Set(true)
		s.treeResizeRaw = s.TreeWidth.Peek()
	}
	s.treeResizeRaw += dx
	if s.treeResizeRaw < minTreeWidth/2 {
		s.TreeOpen.Set(false)
		s.EndResizeTree()
		return
	}
	s.TreeWidth.Set(min(max(s.treeResizeRaw, minTreeWidth), maxTreeWidth))
}

func (s *State) EndResizeTree() {
	s.TreeResizing.Set(false)
	s.SavePersisted()
}

func (s *State) ResetTreeWidth() {
	s.TreeResizing.Set(false)
	s.TreeWidth.Set(DefaultTreeWidth)
	s.SavePersisted()
}

func NewState() *State {
	st := &State{
		Open:              ui.NewSignal(false),
		ActiveTab:         ui.NewSignal(TabGit),
		TreeWidth:         ui.NewSignal(DefaultTreeWidth),
		TreeOpen:          ui.NewSignal(true),
		TreeResizing:      ui.NewSignal(false),
		Cwd:               ui.NewSignal(""),
		ScopeMenuOpen:     ui.NewSignal(false),
		GitDiff:           ui.NewSignalFunc((*gateway.GitDiff)(nil), nil),
		GitLoading:        ui.NewSignal(false),
		GitRepo:           ui.NewSignal(false),
		GitBase:           ui.NewSignal(""),
		GitCommit:         ui.NewSignal(""),
		GitCommits:        ui.NewSignalFunc([]gateway.GitCommit(nil), nil),
		GitCommitsTotal:   ui.NewSignal(0),
		GitRefs:           ui.NewSignalFunc([]string(nil), nil),
		CommitsOpen:       ui.NewSignal(true),
		CommitsHeight:     ui.NewSignal(DefaultCommitsH),
		GitDiffSplit:      ui.NewSignal(false),
		GitSearchQuery:    ui.NewSignal(""),
		GitSelectedPath:   ui.NewSignal(""),
		GitExpanded:       ui.NewSignalFunc(ui.NewSet[string](), nil),
		GitTreeExpanded:   ui.NewSignalFunc(ui.NewSet[string](), nil),
		GitTreeChosen:     ui.NewSignal(""),
		GitFileCacheRev:   ui.NewSignal(uint64(0)),
		FileFilter:        ui.NewSignal(""),
		FileTreeRev:       ui.NewSignal(uint64(0)),
		FileTreeExpanded:  ui.NewSignalFunc(ui.NewSet[string](), nil),
		FileSelectedPath:  ui.NewSignal(""),
		OpenFiles:         ui.NewSignalFunc[[]string](nil, nil),
		FileTreeChosen:    ui.NewSignal(""),
		FileContent:       ui.NewSignalFunc((*gateway.FileTextResponse)(nil), nil),
		FileLoading:       ui.NewSignal(false),
		FileError:         ui.NewSignal(""),
		FileMdSource:      ui.NewSignal(false),
		FileHighlightLine: ui.NewSignal(0),
		FileFilterEntries: ui.NewSignalFunc([]gateway.FileSearchEntry(nil), nil),
		SearchMatches:     ui.NewSignalFunc([]gateway.ContentSearchMatch(nil), nil),
		SearchTruncated:   ui.NewSignal(false),
		SearchLoading:     ui.NewSignal(false),
		gitFiles:          make(map[string]*gitFileEntry),
		dirCache:          make(map[string][]gateway.DirectoryEntry),
		dirLoading:        make(map[string]bool),
	}
	st.LoadPersisted()
	return st
}

func (s *State) SyncWorkspace(hub *session.Hub, cwd string) {
	cwd = strings.TrimSpace(cwd)
	if cwd == s.Cwd.Peek() {
		return
	}
	s.Cwd.Set(cwd)
	s.GitBase.Set("")
	s.GitCommit.Set("")
	s.selectGitFile("")
	s.GitDiff.Set(nil)
	s.GitRepo.Set(false)
	s.GitCommits.Set(nil)
	s.GitCommitsTotal.Set(0)
	s.GitRefs.Set(nil)
	s.GitExpanded.Set(ui.NewSet[string]())
	s.GitTreeExpanded.Set(ui.NewSet[string]())
	s.selectFile("")
	s.OpenFiles.Set(nil)
	s.FileContent.Set(nil)
	s.FileError.Set("")
	s.FileHighlightLine.Set(0)
	s.FileFilterEntries.Set(nil)
	s.SearchMatches.Set(nil)
	s.SearchTruncated.Set(false)
	s.FileTreeExpanded.Set(ui.NewSet[string]())
	s.mu.Lock()
	clear(s.gitFiles)
	clear(s.dirCache)
	clear(s.dirLoading)
	s.fileEd = nil
	s.fileEdSig = ""
	s.mu.Unlock()
	s.GitFileCacheRev.Set(s.GitFileCacheRev.Peek() + 1)
	s.FileTreeRev.Set(s.FileTreeRev.Peek() + 1)
	if cwd == "" {
		return
	}
	s.RefreshGitSummary(hub)
	if s.Open.Peek() {
		if s.ActiveTab.Peek() == TabGit {
			s.LoadGitCommits(hub)
		} else {
			s.EnsureDirLoaded(hub, ".")
		}
	}
}

func (s *State) ShowTab(hub *session.Hub, tab Tab) {
	if s.Open.Peek() && s.ActiveTab.Peek() == tab {
		return
	}
	if tab == TabGit && !s.GitRepo.Peek() {
		tab = TabFiles
	}
	s.ActiveTab.Set(tab)
	s.Open.Set(true)
	s.ScopeMenuOpen.Set(false)
	if tab == TabGit {
		s.RefreshGit(hub)
	} else {
		s.EnsureDirLoaded(hub, ".")
	}
}

func (s *State) Close() {
	s.Open.Set(false)
	s.ScopeMenuOpen.Set(false)
}

func (s *State) selectFile(path string) {
	s.FileSelectedPath.Set(path)
	s.FileTreeChosen.Set(path)
}

func (s *State) selectGitFile(path string) {
	s.GitSelectedPath.Set(path)
	if path == "" {
		s.GitTreeChosen.Set("")
		return
	}
	s.GitTreeChosen.Set("f:" + path)
}

func (s *State) RefreshGit(hub *session.Hub) {
	s.RefreshGitSummary(hub)
	s.LoadGitCommits(hub)
}

func (s *State) RefreshGitSummary(hub *session.Hub) {
	if hub == nil || hub.Client == nil {
		return
	}
	cwd := s.Cwd.Peek()
	if cwd == "" {
		return
	}
	base := s.GitBase.Peek()
	commit := s.GitCommit.Peek()
	s.mu.Lock()
	s.gitSeq++
	seq := s.gitSeq
	s.mu.Unlock()
	s.GitLoading.Set(true)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		diff, err := hub.Client.GitDiffWithOptions(ctx, cwd, base, commit)
		hub.RunUI(func() {
			s.mu.Lock()
			stale := seq != s.gitSeq || cwd != s.Cwd.Peek()
			if !stale {
				clear(s.gitFiles)
			}
			s.mu.Unlock()
			if stale {
				return
			}
			s.GitLoading.Set(false)
			if err != nil {
				s.GitDiff.Set(nil)
				return
			}
			if base == "" && commit == "" {
				s.syncGitRepo(hub, diff != nil)
			}
			s.GitDiff.Set(diff)
			s.GitFileCacheRev.Set(s.GitFileCacheRev.Peek() + 1)
			if diff == nil {
				return
			}
			s.seedGitTreeExpansion(diff.Files)
			exp := s.GitExpanded.Peek()
			for _, f := range diff.Files {
				if exp.PeekHas(f.Path) {
					s.LoadGitFileDiff(hub, f.Path)
				}
			}
		})
	}()
}

func (s *State) syncGitRepo(hub *session.Hub, repo bool) {
	s.GitRepo.Set(repo)
	if repo || s.ActiveTab.Peek() != TabGit {
		return
	}
	s.ActiveTab.Set(TabFiles)
	if s.Open.Peek() {
		s.EnsureDirLoaded(hub, ".")
	}
}

func (s *State) seedGitTreeExpansion(files []gateway.GitDiffFile) {
	roots := buildGitTree(files, "")
	set := s.GitTreeExpanded.Peek()
	var walk func([]*GitTreeNode)
	walk = func(nodes []*GitTreeNode) {
		for _, n := range nodes {
			if n.IsDir {
				set.Add(n.Key)
				walk(n.Children)
			}
		}
	}
	walk(roots)
}

func (s *State) LoadGitCommits(hub *session.Hub) {
	if hub == nil || hub.Client == nil {
		return
	}
	cwd := s.Cwd.Peek()
	if cwd == "" {
		return
	}
	s.mu.Lock()
	s.commitSeq++
	seq := s.commitSeq
	s.mu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		resp, err := hub.Client.GitCommits(ctx, cwd, 60)
		hub.RunUI(func() {
			s.mu.Lock()
			stale := seq != s.commitSeq || cwd != s.Cwd.Peek()
			s.mu.Unlock()
			if stale || err != nil || resp == nil {
				return
			}
			s.GitCommits.Set(resp.Commits)
			s.GitCommitsTotal.Set(resp.Total)
			s.GitRefs.Set(resp.Refs)
		})
	}()
}

func (s *State) SelectGitBase(hub *session.Hub, ref string) {
	s.GitCommit.Set("")
	s.GitBase.Set(ref)
	s.GitExpanded.Set(ui.NewSet[string]())
	s.selectGitFile("")
	s.ScopeMenuOpen.Set(false)
	s.RefreshGitSummary(hub)
}

func (s *State) SelectGitCommit(hub *session.Hub, hash string) {
	s.GitCommit.Set(hash)
	s.GitExpanded.Set(ui.NewSet[string]())
	s.selectGitFile("")
	s.ScopeMenuOpen.Set(false)
	s.RefreshGitSummary(hub)
}

func (s *State) gitFileCacheKey(cwd, base, commit, relPath string) string {
	return cwd + "\x00" + base + "\x00" + commit + "\x00" + relPath
}

func (s *State) ToggleGitFile(hub *session.Hub, relPath string) {
	s.selectGitFile(relPath)
	exp := s.GitExpanded.Peek()
	if exp.PeekHas(relPath) {
		exp.Delete(relPath)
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
		LineHeight: 1.45,
		Theme:      edTheme,
	}
	entry.diff = d
	entry.diffSig = sig
	return d
}
