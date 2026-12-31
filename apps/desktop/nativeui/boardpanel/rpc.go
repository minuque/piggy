package boardpanel

import (
	"context"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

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
