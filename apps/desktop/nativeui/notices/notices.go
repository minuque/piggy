package notices

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/resources"
)

type Host struct {
	Context func() *ui.Context
	Window  func() *mygo.Window
	Hub     func() *session.Hub
	RunUI   func(func())
	Desktop bool
}

type State struct {
	host       Host
	list       *ui.Signal[[]ui.Toast]
	sessionPos *ui.Signal[string]
	toastPos   *ui.Signal[string]
}

func NewState(host Host) *State {
	def := session.DefaultPreferences()
	return &State{
		host:       host,
		list:       ui.NewSignalFunc[[]ui.Toast](nil, nil),
		sessionPos: ui.NewSignal(def.NotifySessionPosition),
		toastPos:   ui.NewSignal(def.NotifyToastPosition),
	}
}

func (st *State) SyncPrefs(p gateway.UserPreferences) {
	sp, tp := session.ResolveNotifyPositions(p.NotifySessionPosition, p.NotifyToastPosition)
	st.sessionPos.Set(sp)
	st.toastPos.Set(tp)
}

func (st *State) ToastPosition() *ui.Signal[string] {
	return st.toastPos
}

func (st *State) PreviewSound(soundID string, volume int) {
	PlaySound(soundID, volume)
}

func (st *State) Show(t ui.Toast) {
	if st.host.Context() == nil || strings.TrimSpace(t.Title) == "" {
		return
	}
	if t.Timeout < 0 {
		st.add(t)
		return
	}
	st.host.Context().AddToast(t)
}

func (st *State) add(t ui.Toast) {
	if t.ID == "" {
		t.ID = "notice-" + t.Title
	}
	say := t.Title
	if t.Description != "" {
		say += ". " + t.Description
	}
	st.host.Context().Announce(say)
	st.list.Update(func(list []ui.Toast) []ui.Toast {
		next := append([]ui.Toast(nil), list...)
		for i := range next {
			if next[i].ID == t.ID {
				next[i] = t
				return next
			}
		}
		return append(next, t)
	})
}

func (st *State) close(id string) {
	if st.host.Context() != nil {
		st.host.Context().CloseToast(id)
	}
	st.list.Update(func(list []ui.Toast) []ui.Toast {
		next := make([]ui.Toast, 0, len(list))
		for _, t := range list {
			if t.ID != id {
				next = append(next, t)
			}
		}
		return next
	})
}

func (st *State) SessionOpened(sessionID string) {
	for _, t := range st.list.Peek() {
		for _, kind := range sessionEventKinds {
			if t.ID == sessionNoticeID(sessionID, kind) {
				st.close(t.ID)
			}
		}
	}
}

func (st *State) View(ts *theme.ThemeState, topInset, lead func() float32) {
	kit.NoticeStack(ts, st.list, st.sessionPos, topInset, lead, locales.CommonClose, st.close)
}

func Connection(connError *ui.Signal[string], hub *session.Hub) kit.NoticeSource {
	return func() (kit.DockNotice, bool) {
		msg := connError.Get()
		if msg == "" {
			return kit.DockNotice{}, false
		}
		display := msg
		if kit.ClassifyError(msg) != kit.ErrUnknown {
			display = locales.EmptyGatewayOfflineDesc()
		}
		return kit.DockNotice{
			Tone:        kit.NoticeDanger,
			Icon:        "circle-alert",
			Message:     display,
			ActionLabel: locales.EmptyReconnect(),
			ActionKey:   "banner-retry",
			OnAction:    hub.Reconnect,
		}, true
	}
}

func (st *State) FromHub(kind, text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	toastType := ""
	base := 3 * time.Second
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "error":
		toastType = "error"
		base = 6 * time.Second
	case "warning":
		toastType = "warning"
		base = 5 * time.Second
	case "success":
		toastType = "success"
	case "info":
		toastType = "info"
	}
	st.Show(ui.Toast{
		Type:    toastType,
		Title:   text,
		Timeout: kit.ToastTimeout(base, text, ""),
	})
}

func sessionEventEnabled(prefs gateway.UserPreferences, kind string) bool {
	if !prefs.SessionNotify {
		return false
	}
	switch kind {
	case "complete":
		return prefs.NotifyComplete
	case "input":
		return prefs.NotifyInput
	case "error":
		return prefs.NotifyError
	default:
		return false
	}
}

func osNotifyEnabled(prefs gateway.UserPreferences, kind string) bool {
	return prefs.Notify && sessionEventEnabled(prefs, kind)
}

var sessionEventKinds = []string{"complete", "input", "error"}

func sessionNoticeID(sessionID, kind string) string {
	return "sess:" + sessionID + ":" + kind
}

func sessionEventNotice(kind, sessionID, title, body string) (ui.Toast, bool) {
	if !slices.Contains(sessionEventKinds, kind) {
		return ui.Toast{}, false
	}
	toastType := "success"
	action := locales.NotifyOpen()
	switch kind {
	case "input":
		toastType = "waiting"
		action = locales.NotifyView()
	case "error":
		toastType = "error"
		action = locales.NotifyView()
	}
	return ui.Toast{
		ID:          sessionNoticeID(sessionID, kind),
		Type:        toastType,
		Title:       title,
		Description: body,
		Timeout:     -1,
		Action:      action,
	}, true
}

func sessionEventSound(prefs gateway.UserPreferences, kind string) string {
	if !prefs.NotifySound || prefs.NotifyVolume <= 0 {
		return ""
	}
	def := session.DefaultPreferences()
	var id string
	switch kind {
	case "complete":
		id = session.NormalizeNotifySound(prefs.NotifyCompleteSound, def.NotifyCompleteSound)
	case "input":
		id = session.NormalizeNotifySound(prefs.NotifyInputSound, def.NotifyInputSound)
	case "error":
		id = session.NormalizeNotifySound(prefs.NotifyErrorSound, def.NotifyErrorSound)
	default:
		return ""
	}
	if id == "none" {
		return ""
	}
	return id
}

func (st *State) SessionEvent(kind, sessionID, title, body string) {
	toast, ok := sessionEventNotice(kind, sessionID, title, body)
	if !ok {
		return
	}

	title = strings.TrimSpace(title)
	if title == "" {
		title = "piggy"
	}
	body = strings.TrimSpace(body)

	prefs := st.host.Hub().Prefs
	if !sessionEventEnabled(prefs, kind) {
		return
	}
	win := st.host.Window()
	focused := win != nil && win.IsFocused()
	if !focused {
		if osNotifyEnabled(prefs, kind) {
			st.sendDesktop(sessionID, title, body)
		}
		return
	}
	if sessionID == "" || sessionID == st.host.Hub().ActiveSessionID {
		return
	}

	toast.Title = title
	toast.Description = body
	sid := sessionID
	toast.OnAction = func() {
		st.host.Hub().SelectSession(sid)
	}
	st.Show(toast)
	if snd := sessionEventSound(prefs, kind); snd != "" {
		PlaySound(snd, prefs.NotifyVolume)
	}
}

func (st *State) WithAction(kind, text, actionLabel string, action func()) {
	st.Show(ui.Toast{
		ID:       "action-notice",
		Type:     kind,
		Title:    text,
		Timeout:  8 * time.Second,
		Action:   actionLabel,
		OnAction: action,
	})
}

func (st *State) sendDesktop(sessionID, title, body string) {
	prefs := st.host.Hub().Prefs
	if !st.host.Desktop || !prefs.SessionNotify || !prefs.Notify {
		return
	}
	id := ""
	if sessionID != "" {
		id = "sess:" + sessionID
	}
	go func() {
		n := mygo.NewNotification(mygo.NotificationOptions{
			ID:    id,
			Title: title,
			Body:  body,
			Image: resources.AppIconPNG(),
		})
		n.OnClick(func() {
			st.host.RunUI(func() { st.openFromDesktop(sessionID) })
		})
		_ = n.Show()
	}()
}

func (st *State) openFromDesktop(sessionID string) {
	if win := st.host.Window(); win != nil && !win.IsDestroyed() {
		if win.IsMinimized() {
			win.Restore()
		}
		win.Show()
		win.Focus()
	}
	if sessionID != "" {
		st.host.Hub().SelectSession(sessionID)
	}
}

func (st *State) SendTest() {
	title := locales.NotifyTestTitle()
	body := locales.NotifyTestBody()
	st.sendDesktop("", title, body)
	if st.host.Hub() != nil && !st.host.Hub().Prefs.SessionNotify {
		return
	}
	st.Show(ui.Toast{
		ID:          "notify-test",
		Type:        "success",
		Title:       title,
		Description: body,
	})
	st.Show(ui.Toast{
		ID:          "notify-test-session",
		Type:        "success",
		Title:       title,
		Description: body,
		Timeout:     -1,
	})
	if st.host.Hub() != nil {
		prefs := st.host.Hub().Prefs
		if snd := sessionEventSound(prefs, "complete"); snd != "" {
			PlaySound(snd, prefs.NotifyVolume)
		}
	}
}
