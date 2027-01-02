package sidebar

import (
	"cmp"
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
	UnsentDraft    bool
	IsFork         bool
	HasChildren    bool
	ChildKind      string
	ChildID        string
	ParentID       string
	Indent         int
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
			return r.ChildID
		}
		return r.ChildKind + ":" + r.ChildID
	default:
		return r.Session.ID
	}
}

func (s *State) sections(hub *session.Hub) (pinned, active, working, settled []gateway.SessionMetadata) {
	pins := make(map[string]gateway.SessionMetadata, len(s.PinnedIDs))
	for _, id := range s.PinnedIDs {
		if !session.IsDraftSessionID(id) {
			pins[id] = gateway.SessionMetadata{}
		}
	}
	useWorkingShelf := s.workingShelfActive(hub)
	for _, sess := range hub.AllSessions() {
		if !s.MatchesScopeFilter(sess.ProjectDir()) {
			continue
		}
		if _, isArchived := hub.Archives[sess.ID]; isArchived {
			settled = append(settled, sess)
			continue
		}
		if _, isPinned := pins[sess.ID]; isPinned {
			pins[sess.ID] = sess
			continue
		}
		if useWorkingShelf && hub.IsSessionRunning(sess.ID) && !awaitingAnswer(hub, sess) {
			working = append(working, sess)
			continue
		}
		active = append(active, sess)
	}
	for _, id := range s.PinnedIDs {
		if sess := pins[id]; sess.ID != "" {
			pinned = append(pinned, sess)
		}
	}
	slices.SortStableFunc(settled, func(a, b gateway.SessionMetadata) int {
		return cmp.Compare(hub.Archives[b.ID], hub.Archives[a.ID])
	})
	return pinned, active, working, settled
}

func awaitingAnswer(hub *session.Hub, sess gateway.SessionMetadata) bool {
	if sess.AwaitingAnswer {
		return true
	}
	untracked := hub.PeekBucket(sess.ID) == nil && len(hub.ExtDialogs) == 0
	return !untracked && hub.IsSessionAwaitingAnswer(sess.ID)
}

func makeSessionRow(hub *session.Hub, sess gateway.SessionMetadata, isPinned bool) RowItem {
	awaiting := awaitingAnswer(hub, sess)
	r := RowItem{
		Kind:        "session",
		ProjectName: session.ProjectName(sess.ProjectDir()),
		Pinned:      isPinned,
		Running:     hub.IsSessionRunning(sess.ID) && !awaiting,
		Awaiting:    awaiting,
		Draft:       session.IsDraftSessionID(sess.ID),
		UnsentDraft: hub.SessionHasDraft(sess.ID),
		IsFork:      sess.ParentSessionID != "",
		StartedAt:   hub.RunningSince(sess.ID),
	}
	switch {
	case awaiting:
		r.State = "waiting"
	case r.Running:
		r.State = "running"
	case r.Draft || r.UnsentDraft || hub.Finished[sess.ID] != "":
		r.State = hub.SessionState(sess.ID)
	}
	if r.Draft {
		r.Title = hub.SessionTitle(sess)
	} else {
		sess.SessionName = ""
	}
	if r.Running {
		sess.UpdatedAt = 0
	}
	r.Session = sess
	return r
}

type folderBuilder struct {
	hub        *session.Hub
	subagents  map[string][]gateway.SessionMetadata
	activePath []string
	treeTails  map[string]bool
}

func newFolderBuilder(hub *session.Hub) folderBuilder {
	b := folderBuilder{hub: hub, activePath: activePath(hub), subagents: make(map[string][]gateway.SessionMetadata), treeTails: make(map[string]bool)}
	for _, sub := range hub.Subagents {
		b.subagents[sub.ParentSessionID] = append(b.subagents[sub.ParentSessionID], sub)
	}
	return b
}

func topAncestor(parents map[string]string, id string) string {
	seen := []string{id}
	for {
		parent := parents[id]
		if _, inFolder := parents[parent]; !inFolder || slices.Contains(seen, parent) {
			return id
		}
		id = parent
		seen = append(seen, id)
	}
}

func splitPinnedForks(pinned, active []gateway.SessionMetadata) (tree, rest []gateway.SessionMetadata) {
	parents := make(map[string]string, len(active))
	for _, sess := range active {
		parents[sess.ID] = sess.ParentSessionID
	}
	roots := make(map[string]bool, len(pinned))
	for _, sess := range pinned {
		roots[sess.ID] = true
		parents[sess.ID] = ""
	}
	tree = slices.Clone(pinned)
	for _, sess := range active {
		if roots[topAncestor(parents, sess.ID)] {
			tree = append(tree, sess)
		} else {
			rest = append(rest, sess)
		}
	}
	return tree, rest
}

func (s *State) orderFolderWithForks(b folderBuilder, group []gateway.SessionMetadata, pinned map[string]bool) []RowItem {
	parents := make(map[string]string, len(group))
	for _, sess := range group {
		parents[sess.ID] = sess.ParentSessionID
		if pinned[sess.ID] {
			parents[sess.ID] = ""
		}
	}
	var roots []gateway.SessionMetadata
	childrenByRoot := make(map[string][]gateway.SessionMetadata)
	for _, sess := range group {
		top := topAncestor(parents, sess.ID)
		if top == sess.ID {
			roots = append(roots, sess)
		} else {
			childrenByRoot[top] = append(childrenByRoot[top], sess)
		}
	}
	out := make([]RowItem, 0, len(group))
	for _, root := range roots {
		kids := childrenByRoot[root.ID]
		extra := s.childRows(b, root.ID)
		r := makeSessionRow(b.hub, root, pinned[root.ID])
		r.HasChildren = len(kids)+len(extra) > 0
		out = append(out, r)
		if !r.HasChildren || s.foldedOutside(b.activePath, root.ID) {
			continue
		}
		last := len(extra) + len(kids) - 1
		for i, c := range extra {
			if i == last {
				b.treeTails[c.Key()] = true
			}
			out = append(out, c)
		}
		for i, ch := range kids {
			r := makeSessionRow(b.hub, ch, false)
			r.Indent = 1
			r.IsFork = true
			if len(extra)+i == last {
				b.treeTails[r.Key()] = true
			}
			out = append(out, r)
		}
	}
	return out
}

func highestState(rows []RowItem) string {
	best := ""
	bestRank := 0
	for i := range rows {
		if rank := session.StatePriority(rows[i].State); rank > bestRank {
			bestRank = rank
			best = rows[i].State
		}
	}
	return best
}

func (s *State) Rebuild(hub *session.Hub) {
	s.syncTitleFlash(hub)
	s.ModeSig.Set(hub.Prefs.SidebarMode)
	s.WorkingEnabledSig.Set(hub.Prefs.SidebarWorkingShelf)
	pinned, active, working, settled := s.sections(hub)
	s.FirstID = ""
	for _, list := range [][]gateway.SessionMetadata{pinned, active, working} {
		if len(list) > 0 {
			s.FirstID = list[0].ID
			break
		}
	}
	running := func(sess gateway.SessionMetadata) bool { return hub.IsSessionRunning(sess.ID) }
	s.syncClock(hub, len(working) > 0 || slices.ContainsFunc(active, running) || slices.ContainsFunc(pinned, running))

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
	s.RootCountSig.Set(len(hub.Sessions))
	s.ActiveID.Set(hub.ActiveSessionID)
	s.SyncSelection(hub)
	s.SessionsRev.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) buildFolderRows(hub *session.Hub, pinned, active []gateway.SessionMetadata) []RowItem {
	nextRows := make([]RowItem, 0, len(pinned)+len(active)+8)
	builder := newFolderBuilder(hub)
	if len(pinned) > 0 {
		isPinned := make(map[string]bool, len(pinned))
		for _, sess := range pinned {
			isPinned[sess.ID] = true
		}
		var tree []gateway.SessionMetadata
		tree, active = splitPinnedForks(pinned, active)
		nextRows = append(nextRows, RowItem{Kind: "header", Count: len(pinned)})
		nextRows = append(nextRows, s.orderFolderWithForks(builder, tree, isPinned)...)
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
		name := session.ProjectName(sess.ProjectDir())
		addProject(name, sess.ProjectDir())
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
		ordered := s.orderFolderWithForks(builder, byProject[name], nil)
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
			if !isTreeChild(r) {
				hiddenCount++
			}
		}
		for i, r := range tail {
			if r.Kind == "session" && r.Session.ID == hub.ActiveSessionID {
				end := i + 1
				for end < len(tail) && isTreeChild(tail[end]) {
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
	s.treeTails.Set(builder.treeTails)
	return nextRows
}

func isTreeChild(r RowItem) bool {
	return r.Kind == "child" || r.Indent > 0
}

func previewCut(rows []RowItem) int {
	n := 0
	for i := range rows {
		if isTreeChild(rows[i]) {
			continue
		}
		if n == folderPreviewLimit {
			return i
		}
		n++
	}
	return len(rows)
}

func (s *State) OpenFromSearch(id string, hub *session.Hub) {
	if _, isArchived := hub.Archives[id]; isArchived {
		s.SettledExpanded.Set(true)
	} else if s.workingShelfActive(hub) && hub.IsSessionRunning(id) && !s.IsPinned(id) {
		s.WorkingExpanded.Set(true)
	}
	hub.SelectSession(id)
}
