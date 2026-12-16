package nativeui

import (
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/board"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/resources"
)

func (w *Workbench) showToast(t ui.Toast) {
	if w.uiCtx == nil || strings.TrimSpace(t.Title) == "" {
		return
	}
	if t.Timeout < 0 {
		w.addNotice(t)
		return
	}
	w.uiCtx.AddToast(t)
}

func (w *Workbench) addNotice(t ui.Toast) {
	if t.ID == "" {
		t.ID = "notice-" + t.Title
	}
	say := t.Title
	if t.Description != "" {
		say += ". " + t.Description
	}
	w.uiCtx.Announce(say)
	w.notices.Update(func(list []ui.Toast) []ui.Toast {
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

func (w *Workbench) closeToast(id string) {
	if w.uiCtx != nil {
		w.uiCtx.CloseToast(id)
	}
	w.notices.Update(func(list []ui.Toast) []ui.Toast {
		next := make([]ui.Toast, 0, len(list))
		for _, t := range list {
			if t.ID != id {
				next = append(next, t)
			}
		}
		return next
	})
}

func (w *Workbench) viewNotices() {
	theme.NoticeStack(w.themeState, w.notices, locales.CommonClose, w.closeToast,
		w.viewConnNotice,
		func(register theme.NoticeRegister) {
			board.ViewNotices(w.board, w.hub, register)
		},
	)
}

func (w *Workbench) viewConnNotice(register theme.NoticeRegister) {
	ui.Dynamic(func() {
		msg := w.connError.Get()
		if msg == "" {
			return
		}
		root := ui.Column().Key("notice:conn-error").Role(ui.RoleStatus).Label(msg)
		theme.NoticeCard(root)
		root.Style(s.Width(s.Fill))
		if register != nil {
			register("conn-error", root)
		}
		root.Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				theme.NoticeIcon("error")
				ui.Text(msg).Style(s.FontSize(12.5), s.TextColor(s.Palette.Text), s.Grow(1), s.MinWidth(0))
				theme.SecondaryButton(locales.CommonRetry()).Key("notice-conn-retry").OnClick(func() {
					w.Start()
				})
			})
		})
	})
}

func (w *Workbench) handleHubNotice(kind, text string) {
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
	w.showToast(ui.Toast{
		Type:    toastType,
		Title:   text,
		Timeout: theme.ToastTimeout(base, text, ""),
	})
}

func osNotifyEnabled(prefs gateway.UserPreferences, kind string) bool {
	if !prefs.Notify {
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

func sessionEventNotice(kind, sessionID, title, body string) (ui.Toast, bool) {
	switch kind {
	case "complete", "input", "error":
	default:
		return ui.Toast{}, false
	}
	toastType := "success"
	action := locales.NotifyOpen()
	switch kind {
	case "input":
		toastType = "warning"
		action = locales.NotifyView()
	case "error":
		toastType = "error"
		action = locales.NotifyView()
	}
	return ui.Toast{
		ID:          "sess:" + sessionID + ":" + kind,
		Type:        toastType,
		Title:       title,
		Description: body,
		Timeout:     -1,
		Action:      action,
	}, true
}

func (w *Workbench) handleSessionEvent(kind, sessionID, title, body string) {
	toast, ok := sessionEventNotice(kind, sessionID, title, body)
	if !ok {
		return
	}

	title = strings.TrimSpace(title)
	if title == "" {
		title = "piggy"
	}
	body = strings.TrimSpace(body)

	focused := w.win != nil && w.win.IsFocused()
	if !focused {
		if osNotifyEnabled(w.hub.Prefs, kind) {
			w.sendDesktopNotification(sessionID, title, body)
		}
		return
	}
	if sessionID == "" || sessionID == w.hub.ActiveSessionID {
		return
	}

	toast.Title = title
	toast.Description = body
	sid := sessionID
	toast.OnAction = func() {
		w.hub.SelectSession(sid)
	}
	w.showToast(toast)
}

func (w *Workbench) handleActionNotice(kind, text, actionLabel string, action func()) {
	w.showToast(ui.Toast{
		ID:       "action-notice",
		Type:     kind,
		Title:    text,
		Timeout:  8 * time.Second,
		Action:   actionLabel,
		OnAction: action,
	})
}

func (w *Workbench) sendDesktopNotification(sessionID, title, body string) {
	if !w.notifications || !w.hub.Prefs.Notify {
		return
	}
	opts := mygo.NotificationOptions{
		Title: title,
		Body:  body,
		Image: resources.AppIconPNG(),
	}
	if sessionID != "" {
		opts.ID = "sess:" + sessionID
	}
	n := mygo.NewNotification(opts)
	sid := sessionID
	n.OnClick(func() {
		w.runUI(func() {
			if w.win != nil && !w.win.IsDestroyed() {
				if w.win.IsMinimized() {
					w.win.Restore()
				}
				w.win.Show()
				w.win.Focus()
			}
			if sid != "" {
				w.hub.SelectSession(sid)
			}
		})
	})
	go func() {
		_ = n.Show()
	}()
}

func (w *Workbench) sendTestNotification() {
	title := locales.NotifyTestTitle()
	body := locales.NotifyTestBody()
	w.sendDesktopNotification("", title, body)
	w.showToast(ui.Toast{
		ID:          "notify-test",
		Type:        "success",
		Title:       title,
		Description: body,
	})
}
