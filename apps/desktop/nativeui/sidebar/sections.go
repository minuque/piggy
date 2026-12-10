package sidebar

import (
	"slices"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type RowItem struct {
	Kind           string
	Label          string
	Count          int
	Cwd            string
	Project        bool
	HiddenState    string
	EmptyWorkspace bool
	Session        gateway.SessionMetadata
	Title          string
	ProjectName    string
	Pinned         bool
	Running        bool
	Awaiting       bool
	State          string
	Draft          bool
	IsFork         bool
	HasChildren    bool
	ChildKind      string
	ChildID        string
	ParentID       string
	TaskID         string
	Indent         int
	HasNextSibling bool
	StartedAt      int64
}

func (r RowItem) Key() string {
	switch r.Kind {
	case "header":
		return "hdr:" + r.Cwd + ":" + r.Label
	case "more":
		return "more:" + r.Cwd + ":" + r.Label
	case "child":
		if r.ChildKind == ChildSubagent {
			return r.Session.ID
		}
		return r.ChildKind + ":" + r.ChildID
	default:
		return r.Session.ID
	}
}

func (s *State) Sections(hub *session.Hub) (pinned, active, working, settled []gateway.SessionMetadata) {
	all := hub.AllSessions()
	byID := make(map[string]gateway.SessionMetadata, len(all))
	pinnedSet := make(map[string]bool, len(s.PinnedIDs))
	q := strings.ToLower(strings.TrimSpace(s.SearchQuery))
	useWorkingShelf := s.workingShelfActive(hub)

	matches := func(sess gateway.SessionMetadata) bool {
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

	for _, sess := range all {
		if !matches(sess) {
			continue
		}
		byID[sess.ID] = sess
	}

	for _, id := range s.PinnedIDs {
		sess, ok := byID[id]
		if !ok || session.IsDraftSessionID(id) {
			continue
		}
		if _, isArchived := hub.Archives[id]; isArchived {
			continue
		}
		pinned = append(pinned, sess)
		pinnedSet[id] = true
	}

	for _, sess := range all {
		if !matches(sess) || pinnedSet[sess.ID] {
			continue
		}
		if _, isArchived := hub.Archives[sess.ID]; isArchived {
			settled = append(settled, sess)
			continue
		}
		if useWorkingShelf && hub.IsSessionRunning(sess.ID) && !hub.IsSessionAwaitingAnswer(sess.ID) {
			working = append(working, sess)
			continue
		}
		active = append(active, sess)
	}
	return pinned, active, working, settled
}

func makeSessionRow(hub *session.Hub, sess gateway.SessionMetadata, isPinned bool) RowItem {
	st := hub.SessionState(sess.ID)
	return RowItem{
		Kind:        "session",
		Session:     sess,
		Title:       hub.SessionTitle(sess),
		ProjectName: session.ProjectName(sess.Cwd),
		Pinned:      isPinned,
		Running:     hub.IsSessionRunning(sess.ID),
		Awaiting:    hub.IsSessionAwaitingAnswer(sess.ID),
		State:       st,
		Draft:       session.IsDraftSessionID(sess.ID),
		IsFork:      sess.ParentSessionID != "",
		StartedAt:   hub.RunningSince(sess.ID),
	}
}

func (s *State) orderFolderWithForks(hub *session.Hub, group []gateway.SessionMetadata) []RowItem {
	inFolder := make(map[string]gateway.SessionMetadata, len(group))
	for _, sess := range group {
		inFolder[sess.ID] = sess
	}
	topAncestor := func(sess gateway.SessionMetadata) string {
		cur := sess.ID
		seen := map[string]bool{cur: true}
		for {
			node, ok := inFolder[cur]
			if !ok || node.ParentSessionID == "" || seen[node.ParentSessionID] {
				return cur
			}
			if _, parentInFolder := inFolder[node.ParentSessionID]; !parentInFolder {
				return cur
			}
			cur = node.ParentSessionID
			seen[cur] = true
		}
	}
	var roots []gateway.SessionMetadata
	childrenByRoot := make(map[string][]gateway.SessionMetadata)
	for _, sess := range group {
		top := topAncestor(sess)
		if top == sess.ID {
			roots = append(roots, sess)
		} else {
			childrenByRoot[top] = append(childrenByRoot[top], sess)
		}
	}
	out := make([]RowItem, 0, len(group))
	for _, root := range roots {
		kids := childrenByRoot[root.ID]
		extra := s.childRows(hub, root.ID)
		r := makeSessionRow(hub, root, false)
		r.HasChildren = len(kids)+len(extra) > 0
		out = append(out, r)
		if !r.HasChildren || s.folded(root.ID, hub) {
			continue
		}
		last := len(extra) + len(kids) - 1
		for i, c := range extra {
			c.HasNextSibling = i < last
			out = append(out, c)
		}
		for i, ch := range kids {
			r := makeSessionRow(hub, ch, false)
			r.Indent = 1
			r.IsFork = true
			r.HasNextSibling = len(extra)+i < last
			out = append(out, r)
		}
	}
	return out
}

func highestState(rows []RowItem) string {
	best := ""
	bestRank := 0
	for _, r := range rows {
		if rank := session.StatePriority(r.State); rank > bestRank {
			bestRank = rank
			best = r.State
		}
	}
	return best
}

func (s *State) Rebuild(hub *session.Hub) {
	s.ModeSig.Set(hub.Prefs.SidebarMode)
	s.WorkingEnabledSig.Set(hub.Prefs.SidebarWorkingShelf)
	pinned, active, working, settled := s.Sections(hub)
	s.WorkingSessions = working
	s.SettledSessions = settled
	s.RootSessionCount = len(hub.Sessions)

	s.Filtered = s.Filtered[:0]
	s.Filtered = append(s.Filtered, pinned...)
	s.Filtered = append(s.Filtered, active...)
	s.Filtered = append(s.Filtered, working...)

	anyRunning := len(working) > 0
	if !anyRunning {
		for _, sess := range active {
			if hub.IsSessionRunning(sess.ID) {
				anyRunning = true
				break
			}
		}
	}
	if !anyRunning {
		for _, sess := range pinned {
			if hub.IsSessionRunning(sess.ID) {
				anyRunning = true
				break
			}
		}
	}
	s.syncClock(hub, anyRunning)

	workingRows := make([]RowItem, 0, len(working))
	for _, sess := range working {
		workingRows = append(workingRows, makeSessionRow(hub, sess, false))
	}

	var nextRows []RowItem
	if s.IsInboxMode(hub) {
		sortedActive := slices.Clone(active)
		slices.SortFunc(sortedActive, func(a, b gateway.SessionMetadata) int {
			ta := hub.InboxSortTime(a)
			tb := hub.InboxSortTime(b)
			if tb > ta {
				return 1
			}
			if tb < ta {
				return -1
			}
			return strings.Compare(a.ID, b.ID)
		})
		nextRows = make([]RowItem, 0, len(pinned)+len(sortedActive))
		for _, sess := range pinned {
			nextRows = append(nextRows, makeSessionRow(hub, sess, true))
		}
		for _, sess := range sortedActive {
			nextRows = append(nextRows, makeSessionRow(hub, sess, false))
		}
	} else {
		nextRows = s.buildFolderRows(hub, pinned, active)
	}

	s.Rows = nextRows
	s.RowsSig.Set(nextRows)
	s.WorkingSig.Set(workingRows)
	s.SettledSig.Set(settled)
	s.RootCountSig.Set(s.RootSessionCount)
	s.ActiveID.Set(hub.ActiveSessionID)
	s.SelectedKey.Set(hub.ActiveSessionID)
	s.SessionsRev.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) buildFolderRows(hub *session.Hub, pinned, active []gateway.SessionMetadata) []RowItem {
	nextRows := make([]RowItem, 0, len(pinned)+len(active)+8)
	if len(pinned) > 0 {
		nextRows = append(nextRows, RowItem{Kind: "header", Count: len(pinned)})
		for _, sess := range pinned {
			nextRows = append(nextRows, makeSessionRow(hub, sess, true))
		}
	}

	projectRank := make(map[string]int64)
	projectCwd := make(map[string]string)
	byProject := make(map[string][]gateway.SessionMetadata)
	var projects []string
	addProject := func(name, cwd string) {
		if _, seen := byProject[name]; !seen {
			projects = append(projects, name)
			byProject[name] = nil
		}
		if projectCwd[name] == "" && cwd != "" {
			projectCwd[name] = cwd
		}
	}

	for _, sess := range active {
		name := session.ProjectName(sess.Cwd)
		addProject(name, sess.Cwd)
		byProject[name] = append(byProject[name], sess)
		ts := sess.UpdatedAt
		if ts == 0 {
			ts = sess.CreatedAt
		}
		if ts > projectRank[name] {
			projectRank[name] = ts
		}
	}
	for _, ws := range s.Workspaces {
		if !s.MatchesScopeFilter(ws) {
			continue
		}
		name := session.ProjectName(ws)
		addProject(name, ws)
	}

	slices.SortFunc(projects, func(a, b string) int {
		pa := session.PinnedProjectIndex(hub.Prefs, projectCwd[a])
		pb := session.PinnedProjectIndex(hub.Prefs, projectCwd[b])
		if pa >= 0 || pb >= 0 {
			if pa < 0 {
				return 1
			}
			if pb < 0 {
				return -1
			}
			return pa - pb
		}
		if projectRank[b] > projectRank[a] {
			return 1
		}
		if projectRank[b] < projectRank[a] {
			return -1
		}
		return strings.Compare(a, b)
	})

	for _, name := range projects {
		ordered := s.orderFolderWithForks(hub, byProject[name])
		collapsed := s.IsCollapsed(name)
		cwd := projectCwd[name]
		nextRows = append(nextRows, RowItem{
			Kind:           "header",
			Label:          name,
			Count:          len(byProject[name]),
			Cwd:            cwd,
			Project:        true,
			Pinned:         session.IsPinnedProject(hub.Prefs, cwd),
			HiddenState:    highestState(ordered),
			EmptyWorkspace: s.HasWorkspace(cwd),
		})
		if collapsed {
			continue
		}
		cut := previewCut(ordered)
		if s.ExpandedFolders[name] || cut == len(ordered) {
			nextRows = append(nextRows, ordered...)
			continue
		}
		visible := ordered[:cut]
		tail := ordered[cut:]
		hiddenCount := 0
		for _, r := range tail {
			if r.Kind != "child" {
				hiddenCount++
			}
		}
		for i, r := range tail {
			if r.Kind == "session" && r.Session.ID == hub.ActiveSessionID {
				end := i + 1
				for end < len(tail) && tail[end].Kind == "child" {
					end++
				}
				visible = append(slices.Clone(visible), tail[i:end]...)
				hiddenCount--
				break
			}
		}
		nextRows = append(nextRows, visible...)
		if hiddenCount > 0 {
			nextRows = append(nextRows, RowItem{
				Kind:  "more",
				Label: name,
				Cwd:   cwd,
				Count: hiddenCount,
			})
		}
	}
	return nextRows
}

func previewCut(rows []RowItem) int {
	n := 0
	for i, r := range rows {
		if r.Kind == "child" {
			continue
		}
		if n == folderPreviewLimit {
			return i
		}
		n++
	}
	return len(rows)
}

func ProjectFilterOptions(hub *session.Hub, workspaces []string) []string {
	seen := make(map[string]struct{})
	var opts []string
	add := func(cwd string) {
		if strings.TrimSpace(cwd) == "" {
			return
		}
		name := session.ProjectName(cwd)
		if _, ok := seen[name]; ok {
			return
		}
		seen[name] = struct{}{}
		opts = append(opts, name)
	}
	for _, sess := range hub.AllSessions() {
		add(sess.Cwd)
	}
	for _, ws := range workspaces {
		add(ws)
	}
	return opts
}

func SearchableSessions(hub *session.Hub, query string) []gateway.SessionMetadata {
	q := strings.ToLower(strings.TrimSpace(query))
	all := hub.AllSessions()
	out := make([]gateway.SessionMetadata, 0, len(all))
	for _, sess := range all {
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
	if _, isArchived := hub.Archives[id]; isArchived {
		s.SettledExpanded.Set(true)
	} else if s.workingShelfActive(hub) && hub.IsSessionRunning(id) && !s.IsPinned(id) {
		s.WorkingExpanded.Set(true)
	}
	hub.SelectSession(id)
}
