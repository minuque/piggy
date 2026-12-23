package boardpanel

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type drawing struct {
	Elements json.RawMessage `json:"elements"`
	Files    json.RawMessage `json:"files"`
}

type picture struct {
	PNG      string              `json:"png"`
	Width    int                 `json:"width"`
	Height   int                 `json:"height"`
	GridStep int                 `json:"gridStep"`
	Bounds   gateway.BoardBounds `json:"bounds"`
}

func (s *State) HandleHostRequest(req gateway.HostRequest) gateway.HostResponse {
	call := req.Call
	switch call.Op {
	case "board.selection":
		return gateway.HostResultOK(req.ID, gateway.HostCallResult{Op: call.Op, SelectedIDs: s.selectedIDs(call.SessionID)})
	case "board.view":
		return s.handleView(req)
	case "board.mermaid":
		if strings.TrimSpace(call.Code) == "" {
			return gateway.HostResultErr(req.ID, "invalid_request", "code is required")
		}
		var out drawing
		err := s.background(func(ctx context.Context) error { return s.convert(ctx, call.Code, &out) })
		if err != nil {
			return gateway.HostResultErr(req.ID, "invalid_request", "Mermaid could not be converted: "+err.Error())
		}
		return gateway.HostResultOK(req.ID, gateway.HostCallResult{Op: call.Op, Elements: out.Elements, Files: out.Files})
	default:
		return gateway.HostResultErr(req.ID, "unsupported", "Unsupported board operation: "+call.Op)
	}
}

func (s *State) handleView(req gateway.HostRequest) gateway.HostResponse {
	call := req.Call
	client, err := s.port()
	if err != nil {
		return gateway.HostResultErr(req.ID, "unavailable", err.Error())
	}
	s.flush(call.SessionID)
	var out picture
	empty := false
	err = s.background(func(ctx context.Context) error {
		board, err := gateway.BoardRead(ctx, client, call.SessionID)
		if err != nil {
			return err
		}
		if empty = board.Empty(); empty {
			return nil
		}
		args := []any{call.SessionID, s.theme()}
		if call.GridStep > 0 {
			args = append(args, call.GridStep)
		}
		return s.with(ctx, func(p *page) error { return p.call(ctx, &out, "exportViewPng", args...) })
	})
	if err != nil {
		return gateway.HostResultErr(req.ID, "internal_error", "The board could not be drawn: "+err.Error())
	}
	if empty {
		return gateway.HostResultErr(req.ID, "invalid_request", "The board is empty; draw something first")
	}
	return gateway.HostResultOK(req.ID, gateway.HostCallResult{
		Op: call.Op, PNGBase64: out.PNG, Width: out.Width, Height: out.Height, GridStep: out.GridStep, Bounds: &out.Bounds,
	})
}

func (s *State) convert(ctx context.Context, code string, out *drawing) error {
	return s.with(ctx, func(p *page) error { return p.call(ctx, out, "convertMermaid", code) })
}
