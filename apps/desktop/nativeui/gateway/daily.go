package gateway

import (
	"context"
	"net/http"
	"net/url"
)

const (
	DailyAgent    = "agent"
	DailyExternal = "external"
	DailyUser     = "user"

	dailyPath = "/api/v1/platform/daily/"
)

type DailyNote struct {
	Date      string `json:"date"`
	Exists    bool   `json:"exists"`
	Content   string `json:"content"`
	Rev       string `json:"rev"`
	UpdatedAt int64  `json:"updatedAt"`
}

type DailySummary struct {
	Date        string `json:"date"`
	UpdatedAt   int64  `json:"updatedAt"`
	Preview     string `json:"preview"`
	TodoOpen    int    `json:"todoOpen"`
	TodoDone    int    `json:"todoDone"`
	CommentOpen int    `json:"commentOpen"`
}

type DailySearchHit struct {
	Date      string   `json:"date"`
	UpdatedAt int64    `json:"updatedAt"`
	Snippets  []string `json:"snippets"`
}

type DailyComment struct {
	ID        string `json:"id"`
	Date      string `json:"date"`
	Quote     string `json:"quote"`
	Body      string `json:"body"`
	SessionID string `json:"sessionId,omitempty"`
	Resolved  bool   `json:"resolved,omitempty"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

type DailySaveResult struct {
	Status string    `json:"status"`
	Note   DailyNote `json:"note"`
}

func (r DailySaveResult) Conflict() bool { return r.Status == "conflict" }

type DailyEvent struct {
	Date      string         `json:"date,omitempty"`
	Exists    bool           `json:"exists,omitempty"`
	Content   string         `json:"content,omitempty"`
	Rev       string         `json:"rev,omitempty"`
	UpdatedAt int64          `json:"updatedAt,omitempty"`
	Source    string         `json:"source,omitempty"`
	Comments  []DailyComment `json:"comments,omitempty"`
}

func (e DailyEvent) Note() DailyNote {
	return DailyNote{Date: e.Date, Exists: e.Exists, Content: e.Content, Rev: e.Rev, UpdatedAt: e.UpdatedAt}
}

func DailyRead(ctx context.Context, c JSONPort, date string) (DailyNote, []DailyComment, error) {
	var out struct {
		Note     DailyNote      `json:"note"`
		Comments []DailyComment `json:"comments"`
	}
	err := c.DoJSON(ctx, http.MethodGet, dailyPath+"note?date="+url.QueryEscape(date), nil, &out)
	return out.Note, out.Comments, err
}

func DailySave(ctx context.Context, c JSONPort, date, content, expectedRev string) (DailySaveResult, error) {
	var out DailySaveResult
	err := c.DoJSON(ctx, http.MethodPut, dailyPath+"note", map[string]string{
		"date": date, "content": content, "expectedRev": expectedRev,
	}, &out)
	return out, err
}

func DailySummaryOf(ctx context.Context, c JSONPort, date string) (DailySummary, error) {
	var out struct {
		Summary DailySummary `json:"summary"`
	}
	err := c.DoJSON(ctx, http.MethodGet, dailyPath+"summary?date="+url.QueryEscape(date), nil, &out)
	return out.Summary, err
}

func DailyList(ctx context.Context, c JSONPort) ([]DailySummary, error) {
	var out struct {
		Summaries []DailySummary `json:"summaries"`
	}
	err := c.DoJSON(ctx, http.MethodGet, dailyPath+"notes", nil, &out)
	return out.Summaries, err
}

func DailySearch(ctx context.Context, c JSONPort, query string) ([]DailySearchHit, error) {
	var out struct {
		Hits []DailySearchHit `json:"hits"`
	}
	err := c.DoJSON(ctx, http.MethodGet, dailyPath+"search?q="+url.QueryEscape(query), nil, &out)
	return out.Hits, err
}

func DailySetFocus(ctx context.Context, c JSONPort, date string, paragraphs []string) error {
	if paragraphs == nil {
		paragraphs = []string{}
	}
	return c.DoJSON(ctx, http.MethodPut, dailyPath+"focus", map[string]any{"date": date, "paragraphs": paragraphs}, nil)
}

func DailyAddComment(ctx context.Context, c JSONPort, date, quote, body string) (DailyComment, error) {
	return dailyComment(ctx, c, http.MethodPost, "comments", map[string]any{"date": date, "quote": quote, "body": body})
}

func DailyPatchComment(ctx context.Context, c JSONPort, date, id string, patch map[string]any) (DailyComment, error) {
	body := map[string]any{"date": date}
	for k, v := range patch {
		body[k] = v
	}
	return dailyComment(ctx, c, http.MethodPatch, "comments/"+url.PathEscape(id), body)
}

func DailyRestoreComment(ctx context.Context, c JSONPort, comment DailyComment) (DailyComment, error) {
	return dailyComment(ctx, c, http.MethodPut, "comments/"+url.PathEscape(comment.ID), map[string]any{"date": comment.Date, "comment": comment})
}

func dailyComment(ctx context.Context, c JSONPort, method, path string, body map[string]any) (DailyComment, error) {
	var out struct {
		Comment DailyComment `json:"comment"`
	}
	err := c.DoJSON(ctx, method, dailyPath+path, body, &out)
	return out.Comment, err
}

func DailyRemoveComment(ctx context.Context, c JSONPort, date, id string) error {
	return c.DoJSON(ctx, http.MethodDelete, dailyPath+"comments/"+url.PathEscape(id)+"?date="+url.QueryEscape(date), nil, nil)
}
