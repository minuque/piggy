package archive

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

const (
	allProjects = "*"
	oldAfter    = 30 * 24 * time.Hour
)

type sortOrder int

const (
	sortRecent sortOrder = iota
	sortOldest
	sortLargest
)

func sortLabels() []string {
	return []string{locales.ArchiveSortRecent(), locales.ArchiveSortOldest(), locales.ArchiveSortLargest()}
}

type entry struct {
	id          string
	title       string
	project     string
	projectName string
	projectDir  string
	running     bool
	archivedAt  int64
	bytes       int64
}

type projectGroup struct {
	key   string
	name  string
	dir   string
	count int
}

type State struct {
	*shared.Host
	project     *ui.Signal[string]
	query       *ui.Signal[string]
	sort        *ui.Signal[sortOrder]
	selected    *ui.Set[string]
	entries     *ui.Signal[[]entry]
	pending     *ui.Signal[[]entry]
	removal     *ui.Signal[gateway.SessionRemoval]
	running     *ui.Signal[int]
	confirmOpen *ui.Signal[bool]
	deleting    *ui.Signal[bool]
}

func NewState() *State {
	return &State{
		project:     ui.NewSignal(allProjects),
		query:       ui.NewSignal(""),
		sort:        ui.NewSignal(sortRecent),
		selected:    ui.NewSet[string](),
		entries:     ui.NewSignalFunc([]entry(nil), slices.Equal[[]entry]),
		pending:     ui.NewSignalFunc([]entry(nil), slices.Equal[[]entry]),
		removal:     ui.NewSignal(gateway.SessionRemoval{}),
		running:     ui.NewSignal(0),
		confirmOpen: ui.NewSignal(false),
		deleting:    ui.NewSignal(false),
	}
}

func (st *State) Sync(hub *session.Hub) {
	childBytes := make(map[string]int64)
	for _, sub := range hub.Subagents {
		childBytes[sub.ParentSessionID] += hub.Cards[sub.ID].Bytes
	}
	for _, side := range hub.SideChats {
		childBytes[side.SideChatParentID] += hub.Cards[side.ID].Bytes
	}
	var next []entry
	for _, s := range hub.Sessions {
		at, archived := hub.Archives[s.ID]
		if !archived {
			continue
		}
		dir := s.ProjectDir()
		next = append(next, entry{
			id:          s.ID,
			title:       hub.SessionTitle(s),
			project:     session.CanonicalProjectKey(dir),
			projectName: session.ProjectName(dir),
			projectDir:  dir,
			running:     !hub.CanDeleteSession(s.ID),
			archivedAt:  at,
			bytes:       hub.Cards[s.ID].Bytes + childBytes[s.ID],
		})
	}
	st.entries.Set(next)
	if project := st.project.Peek(); project != allProjects && !slices.ContainsFunc(next, func(e entry) bool { return e.project == project }) {
		st.project.Set(allProjects)
	}
}

func (st *State) Show(projectDir string) {
	st.query.Set("")
	st.selected.Clear()
	st.project.Set(allProjects)
	if projectDir != "" {
		st.project.Set(session.CanonicalProjectKey(projectDir))
	}
}

func (st *State) pickProject(key string) {
	st.project.Set(key)
	st.selected.Clear()
}

func (st *State) visible() []entry {
	project := st.project.Get()
	query := strings.ToLower(strings.TrimSpace(st.query.Get()))
	var out []entry
	for _, e := range st.entries.Get() {
		if project != allProjects && e.project != project {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(e.title), query) && !strings.Contains(strings.ToLower(e.projectName), query) {
			continue
		}
		out = append(out, e)
	}
	order := st.sort.Get()
	slices.SortFunc(out, func(a, b entry) int {
		first := cmp.Compare(b.archivedAt, a.archivedAt)
		switch order {
		case sortOldest:
			first = cmp.Compare(a.archivedAt, b.archivedAt)
		case sortLargest:
			first = cmp.Compare(b.bytes, a.bytes)
		}
		return cmp.Or(first, cmp.Compare(a.id, b.id))
	})
	return out
}

func (st *State) keepSelected(rows []entry) {
	shown := make(map[string]struct{}, len(rows))
	for _, e := range rows {
		shown[e.id] = struct{}{}
	}
	keep := slices.DeleteFunc(st.selected.PeekKeys(), func(id string) bool {
		_, ok := shown[id]
		return !ok
	})
	if len(keep) != st.selected.PeekLen() {
		st.selected.Replace(keep...)
	}
}

func (st *State) picked() []entry {
	var out []entry
	for _, e := range st.entries.Get() {
		if st.selected.Has(e.id) {
			out = append(out, e)
		}
	}
	return out
}

func (st *State) requestDelete(hub *session.Hub, list []entry) {
	idle := deletable(list)
	if len(idle) == 0 || st.deleting.Peek() {
		return
	}
	st.running.Set(len(list) - len(idle))
	list = idle
	st.pending.Set(list)
	st.removal.Set(gateway.SessionRemoval{})
	st.confirmOpen.Set(true)
	hub.SessionRemoval(idsOf(list), func(removal gateway.SessionRemoval) {
		if slices.Equal(st.pending.Peek(), list) {
			st.removal.Set(removal)
		}
	})
}

func (st *State) confirmDelete(hub *session.Hub, act shared.Actions) {
	list := st.pending.Peek()
	if len(list) == 0 || act.DeleteSessions == nil {
		return
	}
	st.deleting.Set(true)
	act.DeleteSessions(idsOf(list), st.removal.Peek().Files > 0, func(out session.DeleteOutcome) {
		st.deleting.Set(false)
		st.Sync(hub)
		if out.FilesRefused {
			st.requestDelete(hub, list)
			return
		}
		if out.Failed > 0 {
			st.Toast("settings-archive", "error", locales.ArchiveDeleteFailed(out.Failed), session.ErrorText(out.Reason))
			return
		}
		st.Toast("settings-archive", "success", locales.ArchiveDeleted(len(list)), "")
	})
}

func groupProjects(entries []entry) []projectGroup {
	index := make(map[string]int)
	var out []projectGroup
	for _, e := range entries {
		at, ok := index[e.project]
		if !ok {
			at = len(out)
			index[e.project] = at
			out = append(out, projectGroup{key: e.project, name: e.projectName, dir: e.projectDir})
		}
		out[at].count++
	}
	slices.SortFunc(out, func(a, b projectGroup) int {
		return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(a.name, b.name), cmp.Compare(a.key, b.key))
	})
	return out
}

func olderThan(entries []entry, now time.Time) []string {
	limit := now.Add(-oldAfter).UnixMilli()
	var ids []string
	for _, e := range entries {
		if e.archivedAt <= limit {
			ids = append(ids, e.id)
		}
	}
	return ids
}

func deletable(entries []entry) []entry {
	return slices.DeleteFunc(slices.Clone(entries), func(e entry) bool { return e.running })
}

func idsOf(entries []entry) []string {
	ids := make([]string, len(entries))
	for i, e := range entries {
		ids[i] = e.id
	}
	return ids
}

func bytesOf(entries []entry) int64 {
	var total int64
	for _, e := range entries {
		total += e.bytes
	}
	return total
}
