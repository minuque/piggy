package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const labBoardPath = "/api/v1/platform/boards/"

type labBoard struct {
	elements []json.RawMessage
	files    json.RawMessage
	rev      int
}

func labShape(id, kind string, x, y, width, height int, extra string) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(`{"id":%q,"type":%q,"x":%d,"y":%d,"width":%d,"height":%d,"angle":0,"strokeColor":"#1e1e1e","backgroundColor":"transparent","fillStyle":"solid","strokeWidth":2,"strokeStyle":"solid","roughness":1,"opacity":100,"groupIds":[],"frameId":null,"roundness":null,"seed":1,"version":1,"versionNonce":1,"isDeleted":false,"updated":1,"link":null,"locked":false%s}`, id, kind, x, y, width, height, extra))
}

func labBoards() map[string]*labBoard {
	label := func(id, box, text string, x int) json.RawMessage {
		return labShape(id, "text", x, 28, 100, 25, fmt.Sprintf(`,"text":%q,"originalText":%q,"fontSize":20,"fontFamily":5,"textAlign":"center","verticalAlign":"middle","containerId":%q,"lineHeight":1.25,"autoResize":true,"boundElements":[]`, text, text, box))
	}
	return map[string]*labBoard{"s-rich": {rev: 1, elements: []json.RawMessage{
		labShape("wb", "rectangle", 0, 0, 180, 80, `,"boundElements":[{"type":"text","id":"wb-t"},{"type":"arrow","id":"go"}]`),
		label("wb-t", "wb", "Workbench", 40),
		labShape("hub", "rectangle", 320, 0, 180, 80, `,"boundElements":[{"type":"text","id":"hub-t"},{"type":"arrow","id":"go"}]`),
		label("hub-t", "hub", "Hub", 360),
		labShape("go", "arrow", 184, 40, 132, 0, `,"points":[[0,0],[132,0]],"startBinding":{"elementId":"wb","focus":0,"gap":4},"endBinding":{"elementId":"hub","focus":0,"gap":4},"startArrowhead":null,"endArrowhead":"arrow","elbowed":false,"boundElements":[]`),
	}}}
}

func (b *labBoard) board(sessionID string) gateway.Board {
	out := gateway.Board{SessionID: sessionID, Exists: b.rev > 0, Elements: json.RawMessage("[]"), Files: b.files}
	if b.rev > 0 {
		out.Rev = fmt.Sprint("lab-", b.rev)
	}
	if len(b.elements) > 0 {
		out.Elements, _ = json.Marshal(b.elements)
	}
	return out
}

func (b *labBoard) slim(ids string) []gateway.BoardElement {
	type element struct {
		gateway.BoardElement
		ContainerID string `json:"containerId"`
	}
	var out []gateway.BoardElement
	texts := map[string]string{}
	all := make([]element, len(b.elements))
	for i, raw := range b.elements {
		_ = json.Unmarshal(raw, &all[i])
		texts[all[i].ContainerID] = all[i].Text
	}
	for _, e := range all {
		if e.ContainerID != "" || ids != "" && !strings.Contains(","+ids+",", ","+e.ID+",") {
			continue
		}
		if text := texts[e.ID]; text != "" {
			e.Text = text
		}
		out = append(out, e.BoardElement)
	}
	return out
}

func (c *labClient) boardRoute(method, path string, body, out any) error {
	rest, query, _ := strings.Cut(strings.TrimPrefix(path, labBoardPath), "?")
	sessionID, route, _ := strings.Cut(rest, "/")
	raw, _ := json.Marshal(body)
	var in struct {
		Elements []json.RawMessage `json:"elements"`
		Files    json.RawMessage   `json:"files"`
	}
	_ = json.Unmarshal(raw, &in)
	c.mu.Lock()
	if c.world.boards == nil {
		c.world.boards = map[string]*labBoard{}
	}
	b := c.world.boards[sessionID]
	if b == nil {
		b = &labBoard{}
		c.world.boards[sessionID] = b
	}
	changed := method != http.MethodGet
	if changed {
		if method == http.MethodPut {
			b.elements = nil
		}
		b.elements, b.files = append(b.elements, in.Elements...), in.Files
		b.rev++
	}
	board := b.board(sessionID)
	summary := gateway.BoardSummary{SessionID: sessionID, Exists: board.Exists, Rev: board.Rev, ElementCount: len(b.slim(""))}
	var res any
	switch method + " " + route {
	case "GET ":
		res = map[string]any{"board": board}
	case "PUT ":
		res = map[string]any{"status": "saved", "board": summary}
	case "GET summary":
		res = map[string]any{"summary": summary}
	case "GET elements":
		res = map[string]any{"elements": b.slim(strings.ReplaceAll(strings.TrimPrefix(query, "ids="), "%2C", ","))}
	case "POST elements":
		res = gateway.BoardApplied{Rev: board.Rev, ElementCount: summary.ElementCount}
	}
	c.mu.Unlock()
	if changed {
		c.emit(gateway.ServerEvent{Type: "session_board_updated", SessionID: sessionID, ElementCount: summary.ElementCount, DailyEvent: gateway.DailyEvent{Exists: true, Rev: board.Rev, Source: gateway.DailyUser}})
	}
	return roundTrip(res, out)
}

func labBoardTools(at int64) ([]gateway.ContentPart, []gateway.TranscriptItem) {
	drawCall, drawRes := toolPair("c-board-add", "board_add", at, map[string]any{"elements": []map[string]any{
		{"type": "rectangle", "id": "wb", "label": "Workbench"}, {"type": "rectangle", "id": "hub", "label": "Hub"}, {"type": "arrow", "fromId": "wb", "toId": "hub"},
	}}, "Added 3: wb, hub, go\nrev: \"lab-1\"", false)
	drawRes.Details = json.RawMessage(`{"subject":{"count":3,"total":3}}`)
	viewCall, viewRes := toolPair("c-board-view", "board_view", at, map[string]any{}, "Board from -100,-100 to 600,200; grid every 100.", false)
	viewRes.Content = append(viewRes.Content, labCover("#f4f5f8", "#6e79d6"))
	viewRes.Details = json.RawMessage(`{"subject":{"width":1400,"height":600,"gridStep":100}}`)
	return []gateway.ContentPart{drawCall, viewCall}, []gateway.TranscriptItem{drawRes, viewRes}
}
