package sidebar

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	MinWidth           float32 = 220
	MaxWidth           float32 = 420
	DefaultWidth       float32 = 272
	folderPreviewLimit         = 5
	archivedShelfLimit         = 10
)

type persistedState struct {
	PinnedIDs  []string `json:"pinnedIds"`
	Width      float32  `json:"width,omitempty"`
	Collapsed  []string `json:"collapsed,omitempty"`
	Folded     []string `json:"foldedSessions,omitempty"`
	Unfolded   []string `json:"unfoldedSessions,omitempty"`
	Workspaces []string `json:"workspaces,omitempty"`
}

type State struct {
	glass             func() bool
	Open              *ui.Signal[bool]
	Width             *ui.Signal[float32]
	ToggleWidth       *ui.Signal[float32]
	ResizingSig       *ui.Signal[bool]
	resizeRaw         float32
	PinnedIDs         []string
	Collapsed         []string
	Folded            []string
	Unfolded          []string
	ChildrenOf        func(sessionID string) []Child
	CurrentChild      func() string
	DailyOpen         func() bool
	BetaEntries       bool
	Workspaces        []string
	ExpandedFolders   map[string]bool
	ScopeFilter       map[string]bool
	ScopeFilterCount  *ui.Signal[int]
	ScopeRev          *ui.Signal[uint64]
	CollapsedRev      *ui.Signal[uint64]
	FoldedRev         *ui.Signal[uint64]
	ScopeMenuOpen     *ui.Signal[bool]
	ScopeSearchQuery  *ui.Signal[string]
	IconsRev          *ui.Signal[uint64]
	Palette           *kit.PaletteState
	PalettePicking    *ui.Signal[bool]
	ModeSig           *ui.Signal[string]
	WorkingEnabledSig *ui.Signal[bool]
	WorkingExpanded   *ui.Signal[bool]
	SettledExpanded   *ui.Signal[bool]
	ClockSig          *ui.Signal[int64]
	PendingDeleteID   *ui.Signal[string]
	PendingRemoval    *ui.Signal[gateway.SessionRemoval]
	DeleteConfirmOpen *ui.Signal[bool]
	RenamingSessionID *ui.Signal[string]
	RenameDraft       *ui.Signal[string]
	SelectedKey       *ui.Signal[string]
	ActiveID          *ui.Signal[string]
	ActiveSel         *ui.Selector[string]
	SelectedSel       *ui.Selector[string]
	RowsSig           *ui.Signal[[]RowItem]
	DragKey           *ui.Signal[string]
	dragKey           string
	switched          rowSwitch
	dragSwitch        rowSwitch
	WorkingSig        *ui.Signal[[]RowItem]
	SettledSig        *ui.Signal[[]gateway.SessionMetadata]
	RootCountSig      *ui.Signal[int]
	ConnectingSig     *ui.Signal[bool]
	ConnErrorSig      *ui.Signal[string]
	SessionsRev       *ui.Signal[uint64]
	DispatcherSig     *ui.Signal[DispatcherEntry]
	DailySig          *ui.Signal[session.DailyBadge]
	Rows              []RowItem
	FirstID           string
	listScroll        *ui.ScrollState
	stuckHeader       *ui.Signal[string]
	treeTails         *ui.Signal[map[string]bool]

	titleRev      *ui.Signal[uint64]
	titleFlashRev *ui.Signal[uint64]
	titleFlash    map[string]bool
	titleTimers   map[string]*time.Timer
	sessionNames  map[string]string
	sessionTitles map[string]string

	clockMu   sync.Mutex
	clockStop chan struct{}
}

func NewState() *State {
	activeID := ui.NewSignal("")
	selectedKey := ui.NewSignal("")
	st := &State{
		glass:             func() bool { return false },
		Open:              ui.NewSignal(true),
		Width:             ui.NewSignal(DefaultWidth),
		ToggleWidth:       ui.NewSignal(float32(0)),
		ResizingSig:       ui.NewSignal(false),
		ExpandedFolders:   make(map[string]bool),
		ScopeFilter:       make(map[string]bool),
		ScopeFilterCount:  ui.NewSignal(0),
		ScopeRev:          ui.NewSignal(uint64(0)),
		CollapsedRev:      ui.NewSignal(uint64(0)),
		FoldedRev:         ui.NewSignal(uint64(0)),
		ScopeMenuOpen:     ui.NewSignal(false),
		DispatcherSig:     ui.NewSignal(DispatcherEntry{}),
		DailySig:          ui.NewSignal(session.DailyBadge{}),
		ScopeSearchQuery:  ui.NewSignal(""),
		IconsRev:          ui.NewSignal(uint64(0)),
		Palette:           kit.NewPaletteState(),
		PalettePicking:    ui.NewSignal(false),
		ModeSig:           ui.NewSignal("folders"),
		WorkingEnabledSig: ui.NewSignal(true),
		WorkingExpanded:   ui.NewSignal(false),
		SettledExpanded:   ui.NewSignal(false),
		ClockSig:          ui.NewSignal(time.Now().UnixMilli()),
		PendingDeleteID:   ui.NewSignal(""),
		PendingRemoval:    ui.NewSignal(gateway.SessionRemoval{}),
		DeleteConfirmOpen: ui.NewSignal(false),
		RenamingSessionID: ui.NewSignal(""),
		RenameDraft:       ui.NewSignal(""),
		SelectedKey:       selectedKey,
		SelectedSel:       ui.NewSelector(selectedKey),
		ActiveID:          activeID,
		ActiveSel:         ui.NewSelector(activeID),
		RowsSig:           ui.NewSignalFunc([]RowItem(nil), nil),
		DragKey:           ui.NewSignal(""),
		WorkingSig:        ui.NewSignalFunc([]RowItem(nil), nil),
		SettledSig:        ui.NewSignalFunc([]gateway.SessionMetadata(nil), nil),
		RootCountSig:      ui.NewSignal(0),
		ConnectingSig:     ui.NewSignal(false),
		ConnErrorSig:      ui.NewSignal(""),
		SessionsRev:       ui.NewSignal(uint64(0)),
		listScroll:        ui.NewScrollState(),
		stuckHeader:       ui.NewSignal(""),
		treeTails:         ui.NewSignalFunc(map[string]bool(nil), maps.Equal),
		titleRev:          ui.NewSignal(uint64(0)),
		titleFlashRev:     ui.NewSignal(uint64(0)),
		titleFlash:        make(map[string]bool),
		titleTimers:       make(map[string]*time.Timer),
		sessionNames:      make(map[string]string),
		sessionTitles:     make(map[string]string),
	}
	st.LoadPersisted()
	return st
}

func stateFilePath() string {
	return theme.StateFilePath("native-sidebar.json")
}

func (s *State) LoadPersisted() {
	p := stateFilePath()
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
	s.PinnedIDs = slices.Clone(st.PinnedIDs)
	s.Collapsed = slices.Clone(st.Collapsed)
	s.Folded = slices.Clone(st.Folded)
	s.Unfolded = slices.Clone(st.Unfolded)
	s.Workspaces = session.UniqueCleanPaths(st.Workspaces)
	if st.Width >= MinWidth && st.Width <= MaxWidth {
		s.Width.Set(st.Width)
	}
}

func (s *State) SavePersisted() {
	p := stateFilePath()
	if p == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	raw, err := json.Marshal(persistedState{
		PinnedIDs:  s.PinnedIDs,
		Width:      s.Width.Peek(),
		Collapsed:  s.Collapsed,
		Folded:     s.Folded,
		Unfolded:   s.Unfolded,
		Workspaces: s.Workspaces,
	})
	if err != nil {
		return
	}
	_ = os.WriteFile(p, raw, 0o644)
}

func (s *State) AddWorkspace(dir string) {
	cleaned := strings.TrimSpace(dir)
	if cleaned == "" {
		return
	}
	cleaned = filepath.Clean(cleaned)
	if !session.ContainsPath(s.Workspaces, cleaned) {
		s.Workspaces = append([]string{cleaned}, s.Workspaces...)
		s.SavePersisted()
	}
	s.EnsureProjectExpanded(session.ProjectName(cleaned))
}

func (s *State) RemoveWorkspace(dir string, hub *session.Hub) {
	key := session.CanonicalProjectKey(dir)
	next := s.Workspaces[:0]
	for _, w := range s.Workspaces {
		if session.CanonicalProjectKey(w) != key {
			next = append(next, w)
		}
	}
	s.Workspaces = next
	if s.removeFromScope(dir) {
		s.persistScopeFilter(hub)
	}
	s.SavePersisted()
	s.Rebuild(hub)
}

func (s *State) ClearProjectState(dir string) {
	key := session.CanonicalProjectKey(dir)
	if key == "" {
		return
	}
	next := s.Workspaces[:0]
	for _, w := range s.Workspaces {
		if session.CanonicalProjectKey(w) != key {
			next = append(next, w)
		}
	}
	s.Workspaces = next
	name := session.ProjectName(dir)
	s.removeFromScope(dir)
	if idx := slices.Index(s.Collapsed, name); idx >= 0 {
		s.Collapsed = slices.Delete(s.Collapsed, idx, idx+1)
		s.CollapsedRev.Update(func(v uint64) uint64 { return v + 1 })
	}
	delete(s.ExpandedFolders, name)
	s.SavePersisted()
}

func (s *State) HasWorkspace(dir string) bool {
	return session.ContainsPath(s.Workspaces, dir)
}

func (s *State) Resizing() bool {
	return s.ResizingSig.Peek()
}

func (s *State) ResizeBy(dx float32) {
	if !s.ResizingSig.Peek() {
		s.ResizingSig.Set(true)
		s.resizeRaw = s.Width.Peek()
	}
	s.resizeRaw += dx
	if s.resizeRaw < MinWidth/2 {
		s.Open.Set(false)
		s.EndResize()
		return
	}
	s.Width.Set(min(max(s.resizeRaw, MinWidth), MaxWidth))
}

func (s *State) EndResize() {
	s.ResizingSig.Set(false)
	s.SavePersisted()
}

func (s *State) ResetWidth() {
	s.ResizingSig.Set(false)
	s.Width.Set(DefaultWidth)
	s.SavePersisted()
}

func (s *State) IsCollapsed(project string) bool {
	return slices.Contains(s.Collapsed, project)
}

func (s *State) ToggleCollapsed(project string, hub *session.Hub) {
	if idx := slices.Index(s.Collapsed, project); idx >= 0 {
		s.Collapsed = slices.Delete(s.Collapsed, idx, idx+1)
	} else {
		s.Collapsed = append(s.Collapsed, project)
	}
	s.SavePersisted()
	s.CollapsedRev.Update(func(v uint64) uint64 { return v + 1 })
	s.Rebuild(hub)
}

func (s *State) ToggleFolded(id string, hub *session.Hub) {
	folded := s.folded(id, hub)
	s.Folded = slices.DeleteFunc(s.Folded, func(v string) bool { return v == id })
	s.Unfolded = slices.DeleteFunc(s.Unfolded, func(v string) bool { return v == id })
	if folded {
		s.Unfolded = append(s.Unfolded, id)
	} else {
		s.Folded = append(s.Folded, id)
	}
	s.SavePersisted()
	s.FoldedRev.Update(func(v uint64) uint64 { return v + 1 })
	s.Rebuild(hub)
}

func (s *State) IsFolded(id string, hub *session.Hub) bool {
	s.FoldedRev.Get()
	s.SessionsRev.Get()
	return s.folded(id, hub)
}

func (s *State) folded(id string, hub *session.Hub) bool {
	return s.foldedOutside(activePath(hub), id)
}

func (s *State) foldedOutside(activePath []string, id string) bool {
	if slices.Contains(s.Folded, id) {
		return true
	}
	return !slices.Contains(s.Unfolded, id) && !slices.Contains(activePath, id)
}

func activePath(hub *session.Hub) []string {
	var path []string
	for cur := hub.ActiveSessionID; cur != "" && len(path) < 16; {
		path = append(path, cur)
		sess, ok := hub.SessionByID(cur)
		if !ok {
			break
		}
		cur = sess.ParentSessionID
	}
	return path
}

func (s *State) ExpandFolder(project string, hub *session.Hub) {
	s.ExpandedFolders[project] = true
	s.Rebuild(hub)
}

func (s *State) EnsureProjectExpanded(project string) bool {
	if project == "" {
		return false
	}
	if idx := slices.Index(s.Collapsed, project); idx >= 0 {
		s.Collapsed = slices.Delete(s.Collapsed, idx, idx+1)
		s.SavePersisted()
		s.CollapsedRev.Update(func(v uint64) uint64 { return v + 1 })
		return true
	}
	return false
}

func (s *State) IsPinned(id string) bool {
	return slices.Contains(s.PinnedIDs, id)
}

func (s *State) TogglePinned(id string, hub *session.Hub) {
	if id == "" || session.IsDraftSessionID(id) {
		return
	}
	if idx := slices.Index(s.PinnedIDs, id); idx >= 0 {
		s.PinnedIDs = append(s.PinnedIDs[:idx], s.PinnedIDs[idx+1:]...)
	} else {
		s.PinnedIDs = append([]string{id}, s.PinnedIDs...)
	}
	s.SavePersisted()
	s.Rebuild(hub)
}

func (s *State) RemovePinned(id string) {
	if idx := slices.Index(s.PinnedIDs, id); idx >= 0 {
		s.PinnedIDs = append(s.PinnedIDs[:idx], s.PinnedIDs[idx+1:]...)
		s.SavePersisted()
	}
}

func (s *State) StartRename(id, title string) {
	s.RenamingSessionID.Set(id)
	s.RenameDraft.Set(title)
}

func (s *State) RequestDeleteSession(hub *session.Hub, id string) {
	s.PendingDeleteID.Set(id)
	s.PendingRemoval.Set(gateway.SessionRemoval{})
	s.DeleteConfirmOpen.Set(true)
	if session.IsDraftSessionID(id) {
		return
	}
	hub.SessionRemoval([]string{id}, func(removal gateway.SessionRemoval) {
		if s.PendingDeleteID.Peek() == id {
			s.PendingRemoval.Set(removal)
		}
	})
}

func (s *State) scopeKey(cwd string) string {
	return session.CanonicalProjectKey(cwd)
}

func (s *State) IsScoped(cwd string) bool {
	key := s.scopeKey(cwd)
	return key != "" && s.ScopeFilter[key]
}

func (s *State) soleScope() string {
	if len(s.ScopeFilter) != 1 {
		return ""
	}
	for key := range s.ScopeFilter {
		return key
	}
	return ""
}

func (s *State) removeFromScope(cwd string) bool {
	key := s.scopeKey(cwd)
	if key == "" || !s.ScopeFilter[key] {
		return false
	}
	delete(s.ScopeFilter, key)
	s.ScopeFilterCount.Set(len(s.ScopeFilter))
	s.ScopeRev.Update(func(v uint64) uint64 { return v + 1 })
	return true
}

func (s *State) scopeFilterList() []string {
	next := make([]string, 0, len(s.ScopeFilter))
	for key := range s.ScopeFilter {
		next = append(next, key)
	}
	slices.Sort(next)
	return next
}

func (s *State) persistScopeFilter(hub *session.Hub) {
	if hub == nil {
		return
	}
	next := s.scopeFilterList()
	hub.Prefs.SidebarProjectFilter = next
	hub.PatchPreferences(map[string]any{"sidebarProjectFilter": next}, nil)
}

func (s *State) ToggleScope(cwd string, hub *session.Hub) {
	key := s.scopeKey(cwd)
	if key == "" {
		return
	}
	if s.ScopeFilter[key] {
		delete(s.ScopeFilter, key)
	} else {
		s.ScopeFilter[key] = true
	}
	s.ScopeFilterCount.Set(len(s.ScopeFilter))
	s.ScopeRev.Update(func(v uint64) uint64 { return v + 1 })
	s.persistScopeFilter(hub)
	s.Rebuild(hub)
}

func (s *State) ClearScope(hub *session.Hub) {
	clear(s.ScopeFilter)
	s.ScopeFilterCount.Set(0)
	s.ScopeRev.Update(func(v uint64) uint64 { return v + 1 })
	s.persistScopeFilter(hub)
	s.Rebuild(hub)
}

func (s *State) MatchesScopeFilter(cwd string) bool {
	return len(s.ScopeFilter) == 0 || s.IsScoped(cwd)
}

func (s *State) IsInboxMode(hub *session.Hub) bool {
	return hub != nil && hub.Prefs.SidebarMode == "inbox"
}

func (s *State) workingShelfActive(hub *session.Hub) bool {
	return s.IsInboxMode(hub) && hub.Prefs.SidebarWorkingShelf
}

func (s *State) syncScopeFilter(prefs gateway.UserPreferences) {
	next := make(map[string]bool, len(prefs.SidebarProjectFilter))
	for _, cwd := range prefs.SidebarProjectFilter {
		if key := s.scopeKey(cwd); key != "" {
			next[key] = true
		}
	}
	if maps.Equal(next, s.ScopeFilter) {
		return
	}
	s.ScopeFilter = next
	s.ScopeFilterCount.Set(len(next))
	s.ScopeRev.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) SyncStatus(hub *session.Hub) {
	s.syncScopeFilter(hub.Prefs)
	s.ConnectingSig.Set(hub.Connecting)
	s.ConnErrorSig.Set(hub.ConnError)
	if s.ModeSig.Peek() != "inbox" && hub.Prefs.SidebarMode == "inbox" && hub.Prefs.SidebarWorkingShelf {
		s.WorkingExpanded.Set(true)
	}
	s.ModeSig.Set(hub.Prefs.SidebarMode)
	s.WorkingEnabledSig.Set(hub.Prefs.SidebarWorkingShelf)
	s.ActiveID.Set(hub.ActiveSessionID)
	s.DispatcherSig.Set(dispatcherEntry(hub))
	s.DailySig.Set(hub.Daily)
	s.SyncSelection(hub)
}

func (s *State) SyncSelection(hub *session.Hub) {
	s.SelectedKey.Set(s.selectionKey(hub))
}

func (s *State) selectionKey(hub *session.Hub) string {
	if s.dailyOpen() {
		return ""
	}
	if s.CurrentChild != nil {
		if k := s.CurrentChild(); k != "" {
			if slices.ContainsFunc(s.Rows, func(r RowItem) bool { return r.Kind == "child" && r.Key() == k }) {
				return k
			}
		}
	}
	return hub.ActiveSessionID
}

func (s *State) BumpIcons() {
	s.IconsRev.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) syncClock(hub *session.Hub, needClock bool) {
	s.clockMu.Lock()
	defer s.clockMu.Unlock()
	if needClock {
		if s.clockStop != nil {
			return
		}
		stop := make(chan struct{})
		s.clockStop = stop
		go func() {
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-stop:
					return
				case now := <-ticker.C:
					hub.RunUI(func() {
						s.ClockSig.Set(now.UnixMilli())
					})
				}
			}
		}()
		return
	}
	if s.clockStop != nil {
		close(s.clockStop)
		s.clockStop = nil
	}
}

func (st *State) selectedBg() style.Color {
	return theme.SidebarSelectedBg(st.glass())
}
