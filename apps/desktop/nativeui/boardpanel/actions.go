package boardpanel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boarddraw"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

const (
	citeMax      = 200
	clearTries   = 3
	annotateSide = 2560
)

func (s *State) report(err error, message func(string) string) {
	if err != nil && s.Actions.Notify != nil {
		s.runUI(func() { s.Actions.Notify("error", message(session.ErrorText(err.Error()))) })
	}
}

func describe(e gateway.BoardElement) string {
	parts := []string{fmt.Sprintf("- %s %s at %.0f,%.0f size %.0fx%.0f", e.ID, e.Type, e.X, e.Y, e.Width, e.Height)}
	if e.Text != "" {
		raw, _ := json.Marshal(e.Text)
		parts = append(parts, string(raw))
	}
	if e.FromID != "" || e.ToID != "" {
		end := func(id string) string {
			if id == "" {
				return "(free)"
			}
			return id
		}
		parts = append(parts, end(e.FromID)+" -> "+end(e.ToID))
	}
	if e.StrokeColor != "" {
		parts = append(parts, "stroke "+e.StrokeColor)
	}
	if e.BackgroundColor != "" {
		parts = append(parts, "fill "+e.BackgroundColor)
	}
	return strings.Join(parts, " · ")
}

func citation(elements []gateway.BoardElement) (label, text string) {
	lines := make([]string, len(elements))
	for i, e := range elements {
		lines[i] = describe(e)
	}
	label = locales.BoardElements(len(elements))
	if len(elements) == 1 && elements[0].Text != "" {
		label = elements[0].Text
	}
	return label, strings.Join(lines, "\n")
}

func (s *State) CiteSelection(dest kit.CiteDest) {
	sessionID := s.Session.Peek()
	ids := s.selectedIDs(sessionID)
	client, err := s.port()
	if len(ids) == 0 || err != nil {
		return
	}
	go func() {
		_ = s.flush(sessionID)
		var elements []gateway.BoardElement
		err := s.background(func(ctx context.Context) error {
			var err error
			elements, err = gateway.BoardElements(ctx, client, sessionID, ids[:min(len(ids), citeMax)])
			return err
		})
		if err != nil {
			s.report(err, func(e string) string { return locales.ErrBoardCite(e) })
			return
		}
		s.runUI(func() {
			if len(elements) > 0 && s.Session.Peek() == sessionID && s.Actions.Cite != nil {
				label, text := citation(elements)
				s.Actions.Cite(sessionID, label, text, dest)
			}
		})
	}()
}

func (s *State) Clear() {
	sessionID := s.Session.Peek()
	client, err := s.port()
	if err != nil {
		return
	}
	go func() {
		_ = s.flush(sessionID)
		err := s.background(func(ctx context.Context) error {
			board, err := gateway.BoardRead(ctx, client, sessionID)
			for range clearTries {
				if err != nil {
					return err
				}
				var res gateway.BoardSaveResult
				res, err = gateway.BoardSave(ctx, client, sessionID, gateway.BoardScene{
					Elements: json.RawMessage("[]"), AppState: board.AppState, ExpectedRev: board.Rev,
				})
				if err == nil && !res.Conflict() {
					return nil
				}
				board = res.Board
			}
			return errors.Join(err, errors.New("the board keeps changing"))
		})
		s.report(err, func(e string) string { return locales.ErrBoardClear(e) })
	}()
}

func (s *State) export(ext, filter string, produce func(ctx context.Context, client gateway.JSONPort, sessionID string) ([]byte, error)) {
	sessionID := s.Session.Peek()
	client, err := s.port()
	if err != nil || s.Actions.SaveFile == nil {
		return
	}
	name := "board"
	if s.Actions.FileName != nil {
		name = s.Actions.FileName(sessionID)
	}
	go func() {
		_ = s.flush(sessionID)
		var data []byte
		err := s.background(func(ctx context.Context) error {
			var err error
			data, err = produce(ctx, client, sessionID)
			return err
		})
		if err == nil {
			err = s.Actions.SaveFile(name+"."+ext, filter, ext, data)
		}
		if err != nil && err.Error() != "cancelled" {
			s.report(err, func(e string) string { return locales.ErrBoardExport(e) })
		}
	}()
}

func (s *State) ExportFile() {
	s.export("excalidraw", "Excalidraw", func(ctx context.Context, client gateway.JSONPort, sessionID string) ([]byte, error) {
		board, err := gateway.BoardRead(ctx, client, sessionID)
		if err != nil {
			return nil, err
		}
		return json.MarshalIndent(struct {
			Type     string          `json:"type"`
			Version  int             `json:"version"`
			Source   string          `json:"source"`
			Elements json.RawMessage `json:"elements"`
			AppState json.RawMessage `json:"appState,omitempty"`
			Files    json.RawMessage `json:"files,omitempty"`
		}{"excalidraw", 2, "piggy", board.Elements, board.AppState, board.Files}, "", "  ")
	})
}

func (s *State) ExportPNG() {
	s.export("png", "PNG", func(ctx context.Context, client gateway.JSONPort, sessionID string) ([]byte, error) {
		board, err := s.drawing(ctx, client, sessionID)
		if err != nil {
			return nil, err
		}
		return board.PNG(s.dark())
	})
}

func (s *State) Annotate() {
	sessionID := s.Session.Peek()
	client, err := s.port()
	if err != nil || s.Actions.Annotate == nil {
		return
	}
	go func() {
		_ = s.flush(sessionID)
		var picture *ui.Bitmap
		err := s.background(func(ctx context.Context) error {
			board, err := s.drawing(ctx, client, sessionID)
			if err != nil {
				return err
			}
			picture = ui.NewBitmap(board.Image(s.dark(), annotateSide))
			return nil
		})
		if err != nil {
			s.report(err, func(e string) string { return locales.LightboxAttachFailed(e) })
			return
		}
		s.runUI(func() {
			if s.Session.Peek() == sessionID {
				s.Actions.Annotate(picture)
			}
		})
	}()
}

func (s *State) drawing(ctx context.Context, client gateway.JSONPort, sessionID string) (*boarddraw.Board, error) {
	board, err := gateway.BoardRead(ctx, client, sessionID)
	if err != nil {
		return nil, err
	}
	return boarddraw.Open(boarddraw.Source{Elements: board.Elements, AppState: board.AppState, Files: board.Files}, fonts())
}
