package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

const boardPath = "/api/v1/platform/boards/"

type Board struct {
	SessionID string          `json:"sessionId"`
	Exists    bool            `json:"exists"`
	Rev       string          `json:"rev"`
	Elements  json.RawMessage `json:"elements"`
	AppState  json.RawMessage `json:"appState,omitempty"`
	Files     json.RawMessage `json:"files,omitempty"`
	UpdatedAt int64           `json:"updatedAt,omitempty"`
}

func (b Board) Empty() bool {
	var elements []json.RawMessage
	_ = json.Unmarshal(b.Elements, &elements)
	return len(elements) == 0
}

type BoardSummary struct {
	SessionID    string `json:"sessionId"`
	Exists       bool   `json:"exists"`
	Rev          string `json:"rev"`
	ElementCount int    `json:"elementCount"`
	UpdatedAt    int64  `json:"updatedAt,omitempty"`
}

type BoardElement struct {
	ID              string  `json:"id"`
	Type            string  `json:"type"`
	X               float64 `json:"x"`
	Y               float64 `json:"y"`
	Width           float64 `json:"width"`
	Height          float64 `json:"height"`
	Text            string  `json:"text,omitempty"`
	FromID          string  `json:"fromId,omitempty"`
	ToID            string  `json:"toId,omitempty"`
	StrokeColor     string  `json:"strokeColor,omitempty"`
	BackgroundColor string  `json:"backgroundColor,omitempty"`
}

type BoardScene struct {
	Elements    json.RawMessage `json:"elements"`
	AppState    json.RawMessage `json:"appState,omitempty"`
	Files       json.RawMessage `json:"files,omitempty"`
	ExpectedRev string          `json:"expectedRev"`
}

type BoardSaveResult struct {
	Status string `json:"status"`
	Board  Board  `json:"board"`
}

func (r BoardSaveResult) Conflict() bool { return r.Status == "conflict" }

type BoardApplied struct {
	Rev          string   `json:"rev"`
	ElementCount int      `json:"elementCount"`
	IDs          []string `json:"ids"`
}

type BoardBounds struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

func (e ServerEvent) Board() BoardSummary {
	return BoardSummary{SessionID: e.SessionID, Exists: e.Exists, Rev: e.Rev, ElementCount: e.ElementCount, UpdatedAt: e.UpdatedAt}
}

func BoardRead(ctx context.Context, c JSONPort, sessionID string) (Board, error) {
	var out struct {
		Board Board `json:"board"`
	}
	err := c.DoJSON(ctx, http.MethodGet, boardPath+url.PathEscape(sessionID), nil, &out)
	return out.Board, err
}

func BoardSummaryOf(ctx context.Context, c JSONPort, sessionID string) (BoardSummary, error) {
	var out struct {
		Summary BoardSummary `json:"summary"`
	}
	err := c.DoJSON(ctx, http.MethodGet, boardPath+url.PathEscape(sessionID)+"/summary", nil, &out)
	return out.Summary, err
}

func BoardElements(ctx context.Context, c JSONPort, sessionID string, ids []string) ([]BoardElement, error) {
	var out struct {
		Elements []BoardElement `json:"elements"`
	}
	err := c.DoJSON(ctx, http.MethodGet, boardPath+url.PathEscape(sessionID)+"/elements?ids="+url.QueryEscape(strings.Join(ids, ",")), nil, &out)
	return out.Elements, err
}

func BoardSave(ctx context.Context, c JSONPort, sessionID string, scene BoardScene) (BoardSaveResult, error) {
	var out BoardSaveResult
	err := c.DoJSON(ctx, http.MethodPut, boardPath+url.PathEscape(sessionID), scene, &out)
	return out, err
}

func BoardApply(ctx context.Context, c JSONPort, sessionID string, elements, files json.RawMessage) (BoardApplied, error) {
	var out BoardApplied
	err := c.DoJSON(ctx, http.MethodPost, boardPath+url.PathEscape(sessionID)+"/elements", map[string]json.RawMessage{"elements": elements, "files": files}, &out)
	return out, err
}
