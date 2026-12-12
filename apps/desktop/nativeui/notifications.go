package nativeui

import (
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/resources"
)

func (w *Workbench) showToast(t ui.Toast) {
	if w.uiCtx == nil || strings.TrimSpace(t.Title) == "" {
		return
	}
	w.uiCtx.AddToast(t)
}

func (w *Workbench) closeToast(id string) {
	if w.uiCtx == nil {
		return
	}
	w.uiCtx.CloseToast(id)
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

func (w *Workbench) handleSessionEvent(kind, sessionID, title, body string) {
	if !w.hub.Prefs.Notify {
		return
	}
	switch kind {
	case "complete":
		if !w.hub.Prefs.NotifyComplete {
			return
		}
	case "input":
		if !w.hub.Prefs.NotifyInput {
			return
		}
	case "error":
		if !w.hub.Prefs.NotifyError {
			return
		}
	default:
		return
	}

	title = strings.TrimSpace(title)
	if title == "" {
		title = "piggy"
	}
	body = strings.TrimSpace(body)

	focused := w.win != nil && w.win.IsFocused()
	if !focused {
		w.sendDesktopNotification(sessionID, title, body)
		return
	}
	if sessionID == "" || sessionID == w.hub.ActiveSessionID {
		return
	}

	toastType := "success"
	action := locales.NotifyOpen()
	timeout := time.Duration(0)
	switch kind {
	case "input":
		toastType = "warning"
		action = locales.NotifyView()
		timeout = -1
	case "error":
		toastType = "error"
		action = locales.NotifyView()
		timeout = -1
	}
	sid := sessionID
	w.showToast(ui.Toast{
		ID:          "sess:" + sid + ":" + kind,
		Type:        toastType,
		Title:       title,
		Description: body,
		Timeout:     timeout,
		Action:      action,
		OnAction: func() {
			w.hub.SelectSession(sid)
		},
	})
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
	if !w.notifications {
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
