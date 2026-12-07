package sidebar

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
)

type RowItem struct {
	Kind       string
	Label      string
	Count      int
	Cwd        string
	Project    bool
	Collapsed  bool
	Session    gateway.SessionMetadata
	Title      string
	Pinned     bool
	Running    bool
	Awaiting   bool
	ChildCount int
}

func (r RowItem) Key() string {
	if r.Kind == "header" {
		return "hdr:" + r.Cwd + ":" + r.Label
	}
	return r.Session.ID
}

const (
	MinWidth     float32 = 220
	MaxWidth     float32 = 420
	DefaultWidth float32 = 272
)

type persistedState struct {
	PinnedIDs []string `json:"pinnedIds"`
	Width     float32  `json:"width,omitempty"`
	Collapsed []string `json:"collapsed,omitempty"`
}

type State struct {
	Open              *ui.Signal[bool]
	Width             *ui.Signal[float32]
	ToggleWidth       *ui.Signal[float32]
	ResizingSig       *ui.Signal[bool]
	resizeRaw         float32
	SearchQuery       string
	ProjectFilter     string
	ShowArchived      bool
	PinnedIDs         []string
	Collapsed         []string
	ScopeFilter       map[string]bool
	ScopeFilterCount  *ui.Signal[int]
	ScopeRev          *ui.Signal[uint64]
	ScopeMenuOpen     *ui.Signal[bool]
	SearchModalOpen   *ui.Signal[bool]
	SearchModalQuery  *ui.Signal[string]
	SearchSelectedIdx *ui.Signal[int]
	WorkingExpanded   *ui.Signal[bool]
	SettledExpanded   *ui.Signal[bool]
	PendingDeleteID   *ui.Signal[string]
	ProfileMenuOpen   *ui.Signal[bool]
	RenamingSessionID *ui.Signal[string]
	RenameDraft       *ui.Signal[string]
	SelectedKey       *ui.Signal[string]
	ActiveID          *ui.Signal[string]
	ActiveSel         *ui.Selector[string]
	RowsSig           *ui.Signal[[]RowItem]
	WorkingSig        *ui.Signal[[]gateway.SessionMetadata]
	SettledSig        *ui.Signal[[]gateway.SessionMetadata]
	RootCountSig      *ui.Signal[int]
	ConnectedSig      *ui.Signal[bool]
	ConnectingSig     *ui.Signal[bool]
	ConnErrorSig      *ui.Signal[string]
	UserNameSig       *ui.Signal[string]
	SessionsRev       *ui.Signal[uint64]
	Rows              []RowItem
	Filtered          []gateway.SessionMetadata
	WorkingSessions   []gateway.SessionMetadata
	SettledSessions   []gateway.SessionMetadata
	RootSessionCount  int
}

func NewState() *State {
	activeID := ui.NewSignal("")
	st := &State{
		Open:              ui.NewSignal(true),
		Width:             ui.NewSignal(DefaultWidth),
		ToggleWidth:       ui.NewSignal(float32(0)),
		ResizingSig:       ui.NewSignal(false),
		ScopeFilter:       make(map[string]bool),
		ScopeFilterCount:  ui.NewSignal(0),
		ScopeRev:          ui.NewSignal(uint64(0)),
		ScopeMenuOpen:     ui.NewSignal(false),
		SearchModalOpen:   ui.NewSignal(false),
		SearchModalQuery:  ui.NewSignal(""),
		SearchSelectedIdx: ui.NewSignal(0),
		WorkingExpanded:   ui.NewSignal(false),
		SettledExpanded:   ui.NewSignal(false),
		PendingDeleteID:   ui.NewSignal(""),
		ProfileMenuOpen:   ui.NewSignal(false),
		RenamingSessionID: ui.NewSignal(""),
		RenameDraft:       ui.NewSignal(""),
		SelectedKey:       ui.NewSignal(""),
		ActiveID:          activeID,
		ActiveSel:         ui.NewSelector(activeID),
		RowsSig:           ui.NewSignalFunc([]RowItem(nil), nil),
		WorkingSig:        ui.NewSignalFunc([]gateway.SessionMetadata(nil), nil),
		SettledSig:        ui.NewSignalFunc([]gateway.SessionMetadata(nil), nil),
		RootCountSig:      ui.NewSignal(0),
		ConnectedSig:      ui.NewSignal(false),
		ConnectingSig:     ui.NewSignal(false),
		ConnErrorSig:      ui.NewSignal(""),
		UserNameSig:       ui.NewSignal(""),
		SessionsRev:       ui.NewSignal(uint64(0)),
	}
	st.LoadPersisted()
	return st
}

func stateFilePath() string {
	base := strings.TrimSpace(os.Getenv("PIG_HOME"))
	if base == "" {
		dir, err := os.UserConfigDir()
		if err != nil || dir == "" {
			return ""
		}
		base = filepath.Join(dir, "pig")
	}
	return filepath.Join(base, "native-sidebar.json")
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
	raw, err := json.Marshal(persistedState{PinnedIDs: s.PinnedIDs, Width: s.Width.Peek(), Collapsed: s.Collapsed})
	if err != nil {
		return
	}
	_ = os.WriteFile(p, raw, 0o644)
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
	s.Rebuild(hub)
}

func (s *State) EnsureProjectExpanded(project string) bool {
	if project == "" {
		return false
	}
	if idx := slices.Index(s.Collapsed, project); idx >= 0 {
		s.Collapsed = slices.Delete(s.Collapsed, idx, idx+1)
		s.SavePersisted()
		return true
	}
	return false
}

func (s *State) IsPinned(id string) bool {
	return slices.Contains(s.PinnedIDs, id)
}

func (s *State) TogglePinned(id string, hub *session.Hub) {
	if id == "" {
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

func (s *State) ToggleScope(name string, hub *session.Hub) {
	if s.ScopeFilter[name] {
		delete(s.ScopeFilter, name)
	} else {
		s.ScopeFilter[name] = true
	}
	s.ScopeFilterCount.Set(len(s.ScopeFilter))
	s.ScopeRev.Update(func(v uint64) uint64 { return v + 1 })
	s.Rebuild(hub)
}

func (s *State) ClearScope(hub *session.Hub) {
	clear(s.ScopeFilter)
	s.ScopeFilterCount.Set(0)
	s.ScopeRev.Update(func(v uint64) uint64 { return v + 1 })
	s.Rebuild(hub)
}

func (s *State) MatchesScopeFilter(cwd string) bool {
	if len(s.ScopeFilter) == 0 {
		if s.ProjectFilter == "" || s.ProjectFilter == "全部项目" {
			return true
		}
		return session.ProjectName(cwd) == s.ProjectFilter
	}
	return s.ScopeFilter[session.ProjectName(cwd)]
}

func (s *State) Sections(hub *session.Hub) (pinned, active, working, settled []gateway.SessionMetadata) {
	byID := make(map[string]gateway.SessionMetadata, len(hub.Sessions))
	pinnedSet := make(map[string]bool, len(s.PinnedIDs))
	q := strings.ToLower(strings.TrimSpace(s.SearchQuery))

	matches := func(sess gateway.SessionMetadata) bool {
		if sess.ParentSessionID != "" {
			return false
		}
		if !s.MatchesScopeFilter(sess.Cwd) {
			return false
		}
		if q != "" {
			title := strings.ToLower(hub.SessionTitle(sess))
			cwd := strings.ToLower(sess.Cwd)
			if !strings.Contains(title, q) && !strings.Contains(cwd, q) {
				return false
			}
		}
		return true
	}

	for _, sess := range hub.Sessions {
		if !matches(sess) {
			continue
		}
		byID[sess.ID] = sess
	}

	for _, id := range s.PinnedIDs {
		sess, ok := byID[id]
		if !ok {
			continue
		}
		if _, isArchived := hub.Archives[id]; isArchived {
			continue
		}
		pinned = append(pinned, sess)
		pinnedSet[id] = true
	}

	for _, sess := range hub.Sessions {
		if !matches(sess) || pinnedSet[sess.ID] {
			continue
		}
		if _, isArchived := hub.Archives[sess.ID]; isArchived {
			settled = append(settled, sess)
			continue
		}
		if hub.IsSessionRunning(sess.ID) {
			working = append(working, sess)
			continue
		}
		active = append(active, sess)
	}
	return pinned, active, working, settled
}

func (s *State) SyncStatus(hub *session.Hub) {
	s.ConnectedSig.Set(hub.Connected)
	s.ConnectingSig.Set(hub.Connecting)
	s.ConnErrorSig.Set(hub.ConnError)
	s.UserNameSig.Set(hub.Prefs.UserName)
	s.ActiveID.Set(hub.ActiveSessionID)
	s.SelectedKey.Set(hub.ActiveSessionID)
}

func (s *State) Rebuild(hub *session.Hub) {
	pinned, active, working, settled := s.Sections(hub)
	s.WorkingSessions = working
	s.SettledSessions = settled
	rootCount := 0
	for _, sess := range hub.Sessions {
		if sess.ParentSessionID == "" {
			rootCount++
		}
	}
	s.RootSessionCount = rootCount

	s.Filtered = s.Filtered[:0]
	s.Filtered = append(s.Filtered, pinned...)
	s.Filtered = append(s.Filtered, active...)
	s.Filtered = append(s.Filtered, working...)
	if s.ShowArchived {
		s.Filtered = append(s.Filtered[:0], settled...)
	}

	childCounts := make(map[string]int)
	for _, sess := range hub.Sessions {
		if sess.ParentSessionID != "" {
			childCounts[sess.ParentSessionID]++
		}
	}

	makeRow := func(sess gateway.SessionMetadata, isPinned bool) RowItem {
		return RowItem{
			Kind:       "session",
			Session:    sess,
			Title:      hub.SessionTitle(sess),
			Pinned:     isPinned,
			Running:    hub.IsSessionRunning(sess.ID),
			Awaiting:   hub.IsSessionAwaitingAnswer(sess.ID),
			ChildCount: childCounts[sess.ID],
		}
	}

	nextRows := make([]RowItem, 0, len(pinned)+len(active)+2)
	if len(pinned) > 0 {
		nextRows = append(nextRows, RowItem{Kind: "header", Label: "置顶", Count: len(pinned)})
		for _, sess := range pinned {
			nextRows = append(nextRows, makeRow(sess, true))
		}
	}
	projectRank := make(map[string]int64)
	updateRank := func(sess gateway.SessionMetadata) {
		name := session.ProjectName(sess.Cwd)
		ts := sess.UpdatedAt
		if ts == 0 {
			ts = sess.CreatedAt
		}
		if ts > projectRank[name] {
			projectRank[name] = ts
		}
	}
	for _, sess := range active {
		updateRank(sess)
	}
	for _, sess := range working {
		updateRank(sess)
	}
	for _, sess := range pinned {
		updateRank(sess)
	}

	var projects []string
	byProject := make(map[string][]gateway.SessionMetadata)
	for _, sess := range active {
		name := session.ProjectName(sess.Cwd)
		if _, seen := byProject[name]; !seen {
			projects = append(projects, name)
		}
		byProject[name] = append(byProject[name], sess)
	}
	slices.SortFunc(projects, func(a, b string) int {
		if projectRank[b] > projectRank[a] {
			return 1
		}
		if projectRank[b] < projectRank[a] {
			return -1
		}
		return strings.Compare(a, b)
	})
	for _, name := range projects {
		group := byProject[name]
		collapsed := s.IsCollapsed(name)
		nextRows = append(nextRows, RowItem{Kind: "header", Label: name, Count: len(group), Cwd: group[0].Cwd, Project: true, Collapsed: collapsed})
		if collapsed {
			continue
		}
		for _, sess := range group {
			nextRows = append(nextRows, makeRow(sess, false))
		}
	}
	s.Rows = nextRows

	s.RowsSig.Set(nextRows)
	s.WorkingSig.Set(working)
	s.SettledSig.Set(settled)
	s.RootCountSig.Set(rootCount)
	s.ActiveID.Set(hub.ActiveSessionID)
	s.SelectedKey.Set(hub.ActiveSessionID)
	s.SessionsRev.Update(func(v uint64) uint64 { return v + 1 })
}

func ProjectFilterOptions(hub *session.Hub) []string {
	seen := make(map[string]struct{})
	opts := []string{"全部项目"}
	for _, sess := range hub.Sessions {
		if sess.ParentSessionID != "" || sess.Cwd == "" {
			continue
		}
		name := session.ProjectName(sess.Cwd)
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		opts = append(opts, name)
	}
	return opts
}

func ProjectMonogram(name string) string {
	cleaned := strings.TrimSpace(name)
	if cleaned == "" {
		return "PG"
	}
	parts := strings.FieldsFunc(cleaned, func(r rune) bool {
		return r == '-' || r == '_' || r == ' ' || r == '.'
	})
	if len(parts) >= 2 {
		r1 := []rune(parts[0])
		r2 := []rune(parts[1])
		if len(r1) > 0 && len(r2) > 0 {
			return strings.ToUpper(string(r1[0]) + string(r2[0]))
		}
	}
	runes := []rune(cleaned)
	out := make([]rune, 0, 2)
	for _, r := range runes {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			out = append(out, unicode.ToUpper(r))
			if len(out) == 2 {
				break
			}
		}
	}
	if len(out) == 0 {
		return "PG"
	}
	return string(out)
}

func SearchableSessions(hub *session.Hub, query string) []gateway.SessionMetadata {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]gateway.SessionMetadata, 0, len(hub.Sessions))
	for _, sess := range hub.Sessions {
		if sess.ParentSessionID != "" {
			continue
		}
		if q != "" {
			title := strings.ToLower(hub.SessionTitle(sess))
			proj := strings.ToLower(session.ProjectName(sess.Cwd))
			cwd := strings.ToLower(sess.Cwd)
			if !strings.Contains(title, q) && !strings.Contains(proj, q) && !strings.Contains(cwd, q) {
				continue
			}
		}
		out = append(out, sess)
	}
	return out
}

func (s *State) OpenFromSearch(id string, hub *session.Hub) {
	s.SearchModalOpen.Set(false)
	s.SearchModalQuery.Set("")
	s.SearchSelectedIdx.Set(0)
	if _, isArchived := hub.Archives[id]; isArchived {
		s.SettledExpanded.Set(true)
	} else if hub.IsSessionRunning(id) && !s.IsPinned(id) {
		s.WorkingExpanded.Set(true)
	}
	hub.SelectSession(id)
}
