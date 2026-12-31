package boardpanel

import (
	"context"
	"encoding/base64"
	"errors"

	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boarddraw"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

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
	_ = s.flush(call.SessionID)
	var out boarddraw.GridPicture
	err = s.background(func(ctx context.Context) error {
		board, err := s.drawing(ctx, client, call.SessionID)
		if err != nil {
			return err
		}
		out, err = board.GridPNG(s.dark(), call.GridStep)
		return err
	})
	if errors.Is(err, boarddraw.ErrEmpty) {
		return gateway.HostResultErr(req.ID, "invalid_request", "The board is empty; draw something first")
	}
	if err != nil {
		return gateway.HostResultErr(req.ID, "internal_error", "The board could not be drawn: "+err.Error())
	}
	region := gateway.BoardBounds(out.Region)
	return gateway.HostResultOK(req.ID, gateway.HostCallResult{
		Op: call.Op, PNGBase64: base64.StdEncoding.EncodeToString(out.PNG), Width: out.Width, Height: out.Height, GridStep: out.Step, Bounds: &region,
	})
}
