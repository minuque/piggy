package session

import (
	"context"
	"errors"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const DailyDateLayout = "2006-01-02"

type DailyBadge struct {
	Date        string
	TodoOpen    int
	CommentOpen int
}

func Today() string {
	return time.Now().Format(DailyDateLayout)
}

func (h *Hub) RefreshDaily() {
	client := h.Client
	if client == nil {
		return
	}
	date := Today()
	h.watchDayChange()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		summary, err := gateway.DailySummaryOf(ctx, client, date)
		if err != nil {
			return
		}
		h.RunUI(func() {
			if h.Client != client || date != Today() {
				return
			}
			next := DailyBadge{Date: date, TodoOpen: summary.TodoOpen, CommentOpen: summary.CommentOpen}
			if next != h.Daily {
				h.Daily = next
				h.emitSessionsChanged()
			}
		})
	}()
}

func (h *Hub) watchDayChange() {
	if h.dailyTimer != nil {
		h.dailyTimer.Stop()
	}
	y, m, d := time.Now().Date()
	h.dailyTimer = time.AfterFunc(time.Until(time.Date(y, m, d+1, 0, 0, 1, 0, time.Local)), func() {
		h.RunUI(h.RefreshDaily)
	})
}

func (h *Hub) applyDailyNote(ev gateway.ServerEvent) {
	if ev.Date == Today() {
		h.RefreshDaily()
	}
	if h.Hooks.OnDailyNote != nil {
		h.Hooks.OnDailyNote(ev.Note())
	}
}

func (h *Hub) applyDailyComments(ev gateway.ServerEvent) {
	if ev.Date == Today() {
		h.RefreshDaily()
	}
	if h.Hooks.OnDailyComments != nil {
		h.Hooks.OnDailyComments(ev.Date, ev.Comments)
	}
}

func (h *Hub) SendToDispatcher(message string, done func(sessionID string, err error)) {
	client := h.Client
	if client == nil {
		done("", errors.New("gateway is not connected"))
		return
	}
	requestID := newStoreID("send")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		meta, err := client.OpenDispatcher(ctx)
		if err != nil {
			h.RunUI(func() { done("", err) })
			return
		}
		h.RunUI(func() {
			h.Dispatcher = meta
			h.emitSessionsChanged()
		})
		snap, err := h.runAttachedSessionCommand(ctx, meta.ID, func() (*gateway.SessionSnapshot, error) {
			return client.FollowUp(ctx, meta.ID, message, "", requestID)
		})
		h.RunUI(func() {
			if err == nil && snap != nil {
				h.ApplySessionSnapshot(*snap)
			}
			done(meta.ID, err)
		})
	}()
}

func OpenComments(comments []gateway.DailyComment) []gateway.DailyComment {
	var out []gateway.DailyComment
	for _, c := range comments {
		if !c.Resolved {
			out = append(out, c)
		}
	}
	return out
}
