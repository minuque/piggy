package composer

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

const (
	queueVisibleLimit  = 3
	queueCollapsedHead = 2
	queueListMaxHeight = theme.ControlLG*5.5 + theme.SpaceHalf*5
)

type queueTray struct {
	Items         *ui.Signal[[]gateway.QueuedMessage]
	EditingID     *ui.Signal[string]
	Expanded      *ui.Signal[bool]
	BoardExpanded *ui.Signal[bool]
	Dragging      *ui.Signal[bool]
	dropID        *ui.Signal[string]
	dropAfter     *ui.Signal[bool]
	sessionID     string
}

func newQueueTray() queueTray {
	return queueTray{
		Items:         ui.NewSignalFunc([]gateway.QueuedMessage(nil), sameQueue),
		EditingID:     ui.NewSignal(""),
		Expanded:      ui.NewSignal(false),
		BoardExpanded: ui.NewSignal(false),
		Dragging:      ui.NewSignal(false),
		dropID:        ui.NewSignal(""),
		dropAfter:     ui.NewSignal(false),
	}
}

func sameQueue(a, b []gateway.QueuedMessage) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Kind != b[i].Kind || a[i].Text != b[i].Text || a[i].Held != b[i].Held {
			return false
		}
		if !slices.Equal(a[i].Attachments, b[i].Attachments) {
			return false
		}
	}
	return true
}

func (st *State) syncQueue(hub *session.Hub) {
	if hub.ActiveSessionID != st.Queue.sessionID {
		st.Queue.sessionID = hub.ActiveSessionID
		st.Queue.Expanded.Set(false)
		st.Queue.BoardExpanded.Set(false)
	}
	queue := hub.ActiveQueue()
	st.Queue.Items.Set(slices.Clone(queue))
	st.Queue.EditingID.Set(hub.EditingQueueID())
	followUps := 0
	for _, q := range queue {
		if q.Kind != "steer" {
			followUps++
		}
	}
	if followUps <= queueVisibleLimit && st.Queue.Expanded.Peek() {
		st.Queue.Expanded.Set(false)
	}
}

type queueDrag struct {
	id    string
	index int
}

type queuedEntry struct {
	msg        gateway.QueuedMessage
	followIdx  int
	followCnt  int
	steer      bool
	editing    bool
	sortable   bool
	firstSteer bool
}

func queueDropIndex(from, target int, after bool) (int, bool) {
	pos := target - 1
	if after {
		pos = target
	}
	if pos > from-1 {
		pos--
	}
	return pos, pos != from-1
}

func buildQueuedEntries(queue []gateway.QueuedMessage, editingID string) ([]queuedEntry, int) {
	var steers, follows []gateway.QueuedMessage
	for _, q := range queue {
		if q.Kind == "steer" {
			steers = append(steers, q)
		} else {
			follows = append(follows, q)
		}
	}
	firstSteerID := ""
	for _, q := range follows {
		if strings.TrimSpace(q.Text) != "" {
			firstSteerID = q.ID
			break
		}
	}
	followCnt := len(follows)
	entries := make([]queuedEntry, 0, len(queue))
	for _, q := range steers {
		entries = append(entries, queuedEntry{
			msg:       q,
			followCnt: followCnt,
			steer:     true,
			editing:   editingID != "" && q.ID == editingID,
		})
	}
	for i, q := range follows {
		editing := editingID != "" && q.ID == editingID
		entries = append(entries, queuedEntry{
			msg:        q,
			followIdx:  i + 1,
			followCnt:  followCnt,
			editing:    editing,
			sortable:   !editing && followCnt > 1,
			firstSteer: q.ID == firstSteerID,
		})
	}
	return entries, followCnt
}

func attachmentCounts(atts []gateway.QueuedAttachment) (images, files int) {
	for _, a := range atts {
		if strings.HasPrefix(a.MimeType, "image/") {
			images++
		} else {
			files++
		}
	}
	return images, files
}
