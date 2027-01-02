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
	"github.com/minuque/piggy/apps/desktop/internal/benchprobe"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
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
	minimapW           float32 = 84
	minimapMinRowW     float32 = 560
	treeAutoFoldW      float32 = 540
	treeAutoExpandW    float32 = 700
	DefaultCommitsH    float32 = 210
	minCommitsH        float32 = 96
	minRailTreeH       float32 = 120
	largeDiffThreshold         = 8
)

type Actions struct {
	Window        *kit.WindowActions
	HeaderLeftPad func(ui.TitleBar) float32
	ViewSwitch    func()
	CiteFile      func(relPath string, dir bool)
	CiteCommit    func(gateway.GitCommit)
	Drags         *kit.CiteDrags
	CiteCode      func(session.CodeQuote, kit.CiteDest)
	Side          kit.SideCite
	CopyText      func(text string)
	OpenExternal  func(url string)
	OpenPath      func(path string)
	RevealPath    func(path string)
	PaneWidth     func() float32
	PickDirectory func()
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

	ScopeMenuOpen  *ui.Signal[bool]
	ScopeMenuQuery *ui.Signal[string]

	GitDiff           *ui.Signal[*gateway.GitDiff]
	GitLoading        *ui.Signal[bool]
	GitError          *ui.Signal[string]
	GitRepo           *ui.Signal[bool]
	GitUnreadable     *ui.Signal[bool]
	GitBase           *ui.Signal[string]
	GitCommit         *ui.Signal[string]
	GitCommits        *ui.Signal[[]gateway.GitCommit]
	GitCommitsTotal   *ui.Signal[int]
	GitCommitsLoading *ui.Signal[bool]
	GitRefs           *ui.Signal[[]string]
	CommitsOpen       *ui.Signal[bool]
	CommitsHeight     *ui.Signal[float32]
	GitDiffSplit      *ui.Signal[bool]
	GitSearchOpen     *ui.Signal[bool]
	GitSearchQuery    *ui.Signal[string]
	GitSelectedPath   *ui.Signal[string]
	GitExpanded       *ui.Signal[*ui.Set[string]]
	GitTreeExpanded   *ui.Signal[*ui.Set[string]]
	GitTreeChosen     *ui.Signal[string]
	GitFileCacheRev   *ui.Signal[uint64]

	FileFilter        *ui.Signal[string]
	FileSearchOpen    *ui.Signal[bool]
	FileTreeRev       *ui.Signal[uint64]
	FileTreeExpanded  *ui.Signal[*ui.Set[string]]
	FileSelectedPath  *ui.Signal[string]
	OpenFiles         *ui.Signal[[]string]
	FileTreeChosen    *ui.Signal[string]
	File              *FileViewerState
	Preview           *PreviewDialogState
	FileFilterEntries *ui.Signal[[]gateway.FileSearchEntry]
	SearchMatches     *ui.Signal[[]gateway.ContentSearchMatch]
	SearchTruncated   *ui.Signal[bool]
	SearchLoading     *ui.Signal[bool]

	commentStore
	treeAutoHidden   bool
	treePinnedNarrow bool
	paneWidth        float32
	pendingReveal    string
	mu               sync.Mutex
	gitFiles         map[string]*gitFileEntry
	dirNodes         map[string][]*FileTreeNode
	gitIndex         *gitIndex
	dirLoading       map[string]bool
	dirFailures      map[string]bool
	gitNotRepo       bool
	gitSeq           uint64
	commitSeq        uint64
	searchSeq        uint64
	searchTimer      *time.Timer
	gitFeedEl        *ui.ListElement[gateway.GitDiffFile, string]
	treeResizeRaw    float32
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
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	_ = os.WriteFile(p, raw, 0o644)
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

func (s *State) UseMediaStage(stage *kit.MediaStage) {
	s.File.Media = stage
	s.Preview.File.Media = stage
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
		ScopeMenuQuery:    ui.NewSignal(""),
		GitDiff:           ui.NewSignalFunc((*gateway.GitDiff)(nil), nil),
		GitLoading:        ui.NewSignal(false),
		GitError:          ui.NewSignal(""),
		GitRepo:           ui.NewSignal(false),
		GitUnreadable:     ui.NewSignal(false),
		GitBase:           ui.NewSignal(""),
		GitCommit:         ui.NewSignal(""),
		GitCommits:        ui.NewSignalFunc([]gateway.GitCommit(nil), nil),
		GitCommitsTotal:   ui.NewSignal(0),
		GitCommitsLoading: ui.NewSignal(false),
		GitRefs:           ui.NewSignalFunc([]string(nil), nil),
		CommitsOpen:       ui.NewSignal(true),
		CommitsHeight:     ui.NewSignal(DefaultCommitsH),
		GitDiffSplit:      ui.NewSignal(false),
		GitSearchOpen:     ui.NewSignal(false),
		GitSearchQuery:    ui.NewSignal(""),
		GitSelectedPath:   ui.NewSignal(""),
		GitExpanded:       ui.NewSignalFunc(ui.NewSet[string](), nil),
		GitTreeExpanded:   ui.NewSignalFunc(ui.NewSet[string](), nil),
		GitTreeChosen:     ui.NewSignal(""),
		GitFileCacheRev:   ui.NewSignal(uint64(0)),
		FileFilter:        ui.NewSignal(""),
		FileSearchOpen:    ui.NewSignal(false),
		FileTreeRev:       ui.NewSignal(uint64(0)),
		FileTreeExpanded:  ui.NewSignalFunc(ui.NewSet[string](), nil),
		FileSelectedPath:  ui.NewSignal(""),
		OpenFiles:         ui.NewSignalFunc[[]string](nil, nil),
		FileTreeChosen:    ui.NewSignal(""),
		File:              NewFileViewerState(),
		Preview:           NewPreviewDialogState(),
		FileFilterEntries: ui.NewSignalFunc([]gateway.FileSearchEntry(nil), nil),
		SearchMatches:     ui.NewSignalFunc([]gateway.ContentSearchMatch(nil), nil),
		SearchTruncated:   ui.NewSignal(false),
		SearchLoading:     ui.NewSignal(false),
		commentStore:      newCommentStore(),
		gitFiles:          make(map[string]*gitFileEntry),
		dirNodes:          make(map[string][]*FileTreeNode),
		dirLoading:        make(map[string]bool),
		dirFailures:       make(map[string]bool),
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
	s.pendingReveal = ""
	s.closeGitSearch()
	s.closeFileSearch()
	s.GitBase.Set("")
	s.GitCommit.Set("")
	s.selectGitFile("")
	s.GitDiff.Set(nil)
	s.GitError.Set("")
	s.GitRepo.Set(false)
	s.GitUnreadable.Set(false)
	s.gitNotRepo = false
	s.GitCommits.Set(nil)
	s.GitCommitsTotal.Set(0)
	s.GitCommitsLoading.Set(false)
	s.ScopeMenuQuery.Set("")
	s.GitRefs.Set(nil)
	s.GitExpanded.Set(ui.NewSet[string]())
	s.GitTreeExpanded.Set(ui.NewSet[string]())
	s.selectFile("")
	s.OpenFiles.Set(nil)
	s.File.Clear()
	s.FileFilterEntries.Set(nil)
	s.SearchMatches.Set(nil)
	s.SearchTruncated.Set(false)
	s.FileTreeExpanded.Set(ui.NewSet[string]())
	s.mu.Lock()
	clear(s.gitFiles)
	clear(s.dirNodes)
	clear(s.dirLoading)
	clear(s.dirFailures)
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
	if tab == TabGit && !s.GitAvailable() {
		tab = TabFiles
	}
	s.ActiveTab.Set(tab)
	s.Open.Set(true)
	s.ScopeMenuOpen.Set(false)
	if tab == TabGit {
		benchprobe.Start("panel.git")
		s.RefreshGit(hub)
	} else {
		benchprobe.Start("panel.files")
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
	s.refreshGitSummary(hub, true)
}

func (s *State) RefreshGitSummary(hub *session.Hub) {
	s.refreshGitSummary(hub, false)
}

func (s *State) refreshGitSummary(hub *session.Hub, loadCommitsAfter bool) {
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
	s.GitError.Set("")

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		diff, err := hub.Client.GitDiffWithOptions(ctx, cwd, base, commit, false)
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
				s.GitError.Set(err.Error())
				if !s.gitNotRepo {
					s.GitUnreadable.Set(true)
				}
				return
			}
			s.GitError.Set("")
			if base == "" && commit == "" {
				s.syncGitRepo(hub, diff != nil)
			}
			if diff != nil {
				s.seedGitTreeExpansion(diff)
			}
			s.GitDiff.Set(diff)
			s.GitFileCacheRev.Set(s.GitFileCacheRev.Peek() + 1)
			if diff == nil {
				benchprobe.End("panel.git")
				return
			}
			benchprobe.End("panel.git")
			if loadCommitsAfter {
				s.LoadGitCommits(hub)
			}
			exp := s.GitExpanded.Peek()
			for _, f := range diff.Files {
				if exp.PeekHas(f.Path) {
					s.LoadGitFileDiff(hub, f.Path)
				}
			}
		})
	}()
}

func (s *State) GitAvailable() bool {
	repo, unreadable := s.GitRepo.Get(), s.GitUnreadable.Get()
	return repo || unreadable
}

func (s *State) syncGitRepo(hub *session.Hub, repo bool) {
	s.GitRepo.Set(repo)
	s.GitUnreadable.Set(false)
	s.gitNotRepo = !repo
	if repo || s.ActiveTab.Peek() != TabGit {
		return
	}
	s.ActiveTab.Set(TabFiles)
	if s.Open.Peek() {
		s.EnsureDirLoaded(hub, ".")
	}
}

func (s *State) seedGitTreeExpansion(diff *gateway.GitDiff) {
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
	walk(s.gitIndexOf(diff).roots(""))
}

const commitsPageSize = 60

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
	s.GitCommitsLoading.Set(false)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		resp, err := hub.Client.GitCommits(ctx, cwd, commitsPageSize, 0)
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

func (s *State) LoadMoreGitCommits(hub *session.Hub) {
	if hub == nil || hub.Client == nil || s.GitCommitsLoading.Peek() {
		return
	}
	cwd := s.Cwd.Peek()
	if cwd == "" {
		return
	}
	loaded := len(s.GitCommits.Peek())
	if total := s.GitCommitsTotal.Peek(); total > 0 && loaded >= total {
		return
	}
	s.mu.Lock()
	seq := s.commitSeq
	s.mu.Unlock()
	s.GitCommitsLoading.Set(true)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		resp, err := hub.Client.GitCommits(ctx, cwd, commitsPageSize, loaded)
		hub.RunUI(func() {
			s.mu.Lock()
			stale := seq != s.commitSeq || cwd != s.Cwd.Peek()
			s.mu.Unlock()
			if stale {
				return
			}
			s.GitCommitsLoading.Set(false)
			if err != nil || resp == nil || len(resp.Commits) == 0 {
				return
			}
			cur := s.GitCommits.Peek()
			seen := make(map[string]bool, len(cur))
			for _, c := range cur {
				seen[c.Hash] = true
			}
			next := append([]gateway.GitCommit(nil), cur...)
			for _, c := range resp.Commits {
				if !seen[c.Hash] {
					seen[c.Hash] = true
					next = append(next, c)
				}
			}
			s.GitCommits.Set(next)
			if resp.Total > 0 {
				s.GitCommitsTotal.Set(resp.Total)
			}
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
