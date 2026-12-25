package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

const labDailyPath = "/api/v1/platform/daily/"

type labDaily struct {
	notes    map[string]gateway.DailyNote
	comments map[string][]gateway.DailyComment
	rev      int
}

func labDayAgo(days int) string {
	return time.Now().AddDate(0, 0, -days).Format(session.DailyDateLayout)
}

func labDailyNotes() *labDaily {
	d := &labDaily{notes: map[string]gateway.DailyNote{}, comments: map[string][]gateway.DailyComment{}}
	today := labDayAgo(0)
	d.save(today, "# 今天\n\n- [x] 登录页改成原生表单 [重写登录页](piggy://session/s-dp-merge)\n- [ ] 升级依赖，先看 changelog [升级依赖](piggy://session/s-dp-run)\n- [ ] 选缓存方案 [→ Piggy](piggy://session/s-ask)\n\n下午和设计对一遍 `ParagraphSpacing`，**结论写回这里**。\n\n> 滚动条不要抢戏。\n\n```go\nfunc main() {\n\tprintln(\"piggy\")\n}\n```\n\n| 模块 | 状态 |\n| --- | --- |\n| 编辑器 | 完成 |\n| 批注 | 进行中 |\n")
	d.save(labDayAgo(1), "- [x] Piggy 合入\n- [ ] 补 e2e\n")
	d.save(labDayAgo(3), "想法：把每日笔记和 Piggy 连起来。\n")
	now := time.Now().UnixMilli()
	d.comments[today] = []gateway.DailyComment{
		{ID: "dc-1", Date: today, Quote: "先看 changelog", Body: "只看破坏性变更，列成清单", CreatedAt: now, UpdatedAt: now},
		{ID: "dc-2", Date: today, Quote: "滚动条不要抢戏。", Body: "换个更具体的说法", SessionID: labDispatcherID, CreatedAt: now, UpdatedAt: now},
		{ID: "dc-3", Date: today, Quote: "结论写回这里", Body: "已确认间距改为 12px", SessionID: labDispatcherID, Resolved: true, CreatedAt: now - 3600_000, UpdatedAt: now - 1800_000},
	}
	return d
}

func (d *labDaily) save(date, content string) gateway.DailyNote {
	d.rev++
	n := gateway.DailyNote{Date: date, Exists: true, Content: content, Rev: fmt.Sprint("lab-", d.rev), UpdatedAt: time.Now().UnixMilli()}
	d.notes[date] = n
	return n
}

func (d *labDaily) summary(date string) gateway.DailySummary {
	n := d.notes[date]
	return gateway.DailySummary{
		Date: date, UpdatedAt: n.UpdatedAt, Preview: strings.Trim(session.FirstLine(n.Content), "# "),
		TodoOpen: strings.Count(n.Content, "- [ ]"), TodoDone: strings.Count(n.Content, "- [x]"),
		CommentOpen: len(session.OpenComments(d.comments[date])),
	}
}

func (d *labDaily) dates() []string {
	var out []string
	for date := range d.notes {
		out = append(out, date)
	}
	slices.Sort(out)
	slices.Reverse(out)
	return out
}

func (c *labClient) dailyRoute(method, path string, body, out any) error {
	at, err := url.Parse(path)
	if err != nil {
		return err
	}
	raw, _ := json.Marshal(body)
	var in struct {
		Date, Content, Quote, Body, SessionID string
		Resolved                              *bool
	}
	_ = json.Unmarshal(raw, &in)
	route, id, _ := strings.Cut(strings.TrimPrefix(at.Path, labDailyPath), "/")
	c.mu.Lock()
	if c.world.daily == nil {
		c.world.daily = &labDaily{notes: map[string]gateway.DailyNote{}, comments: map[string][]gateway.DailyComment{}}
	}
	d, date := c.world.daily, in.Date
	if date == "" {
		date = at.Query().Get("date")
	}
	var res any
	var event *gateway.ServerEvent
	switch method + " " + route {
	case "GET note":
		n := d.notes[date]
		n.Date = date
		res = map[string]any{"note": n, "comments": d.comments[date]}
	case "PUT note":
		n := d.save(date, in.Content)
		res = gateway.DailySaveResult{Status: "saved", Note: n}
		event = &gateway.ServerEvent{Type: "daily_note_updated", DailyEvent: gateway.DailyEvent{Date: date, Exists: true, Content: n.Content, Rev: n.Rev, UpdatedAt: n.UpdatedAt, Source: gateway.DailyUser}}
	case "GET summary":
		res = map[string]any{"summary": d.summary(date)}
	case "GET notes":
		var list []gateway.DailySummary
		for _, day := range d.dates() {
			list = append(list, d.summary(day))
		}
		res = map[string]any{"summaries": list}
	case "GET search":
		var hits []gateway.DailySearchHit
		for _, day := range d.dates() {
			for line := range strings.Lines(d.notes[day].Content) {
				if strings.Contains(line, at.Query().Get("q")) {
					hits = append(hits, gateway.DailySearchHit{Date: day, Snippets: []string{strings.TrimSpace(line)}})
					break
				}
			}
		}
		res = map[string]any{"hits": hits}
	case "POST comments", "PATCH comments", "DELETE comments":
		list := slices.Clone(d.comments[date])
		i := slices.IndexFunc(list, func(item gateway.DailyComment) bool { return item.ID == id })
		switch {
		case method == http.MethodPost:
			d.rev++
			list = append(list, gateway.DailyComment{ID: fmt.Sprint("dc-new-", d.rev), Date: date, Quote: in.Quote, Body: in.Body})
			i = len(list) - 1
		case i < 0:
			c.mu.Unlock()
			return fmt.Errorf("comment %s not found", id)
		case method == http.MethodDelete:
			list = slices.Delete(list, i, i+1)
		default:
			if in.Resolved != nil {
				list[i].Resolved = *in.Resolved
			}
			if in.SessionID != "" {
				list[i].SessionID = in.SessionID
			}
		}
		if method != http.MethodDelete {
			res = map[string]any{"comment": list[i]}
		}
		d.comments[date] = list
		event = &gateway.ServerEvent{Type: "daily_comments_updated", DailyEvent: gateway.DailyEvent{Date: date, Comments: list}}
	}
	c.mu.Unlock()
	if event != nil {
		c.emit(*event)
	}
	if res == nil || out == nil {
		return nil
	}
	return roundTrip(res, out)
}
