package boardpanel

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"sync"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boarddraw"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boardedit"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const (
	saveDelay  = 500 * time.Millisecond
	retryDelay = 3 * time.Second
	flushLimit = 5 * time.Second
	saveTries  = 5
)

var errKeepsChanging = errors.New("the board keeps changing")

type book struct {
	sessionID string
	saving    sync.Mutex

	mu       sync.Mutex
	sheet    *boardedit.Sheet
	rev      string
	appState json.RawMessage
	files    json.RawMessage
	images   map[string]json.RawMessage
	timer    *time.Timer
	failed   bool
}

func newBook(board gateway.Board) (*book, error) {
	doc, err := boardedit.Parse(board.Elements, fonts().Fit)
	if err != nil {
		return nil, err
	}
	b := &book{sessionID: board.SessionID, sheet: boardedit.NewSheet(doc), rev: board.Rev, appState: board.AppState, images: map[string]json.RawMessage{}}
	b.addFiles(board.Files)
	return b, nil
}

func (b *book) addFiles(files json.RawMessage) {
	var more map[string]json.RawMessage
	if json.Unmarshal(files, &more) != nil || len(more) == 0 {
		return
	}
	fresh := false
	for id, file := range more {
		if b.images[id] == nil {
			b.images[id], fresh = file, true
		}
	}
	if fresh {
		b.files, _ = json.Marshal(b.images)
	}
}

func (b *book) usedFiles(doc *boardedit.Doc) json.RawMessage {
	used, wanted := map[string]json.RawMessage{}, doc.FileIDs()
	for id, file := range b.images {
		if wanted[id] {
			used[id] = file
		}
	}
	if len(used) == len(b.images) {
		return b.files
	}
	raw, _ := json.Marshal(used)
	return raw
}

func (b *book) keepFiles(files map[string]json.RawMessage) {
	raw, _ := json.Marshal(files)
	b.mu.Lock()
	defer b.mu.Unlock()
	b.addFiles(raw)
}

func (b *book) doc() *boardedit.Doc {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.sheet.Doc
}

func contentOf(doc *boardedit.Doc, appState, files json.RawMessage) boarddraw.Content {
	content := boarddraw.Content{AppState: appState, Files: files, Pieces: make([]boarddraw.Piece, 0, doc.Len())}
	for _, el := range doc.Elements() {
		content.Pieces = append(content.Pieces, boarddraw.Piece{Stamp: el.Stamp, JSON: el.JSON()})
	}
	return content
}

func (b *book) content(doc *boardedit.Doc) boarddraw.Content {
	b.mu.Lock()
	defer b.mu.Unlock()
	return contentOf(doc, b.appState, b.files)
}

func (b *book) adopt(board gateway.Board) error {
	remote, err := boardedit.Parse(board.Elements, fonts().Fit)
	if err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.sheet.Merge(remote)
	b.rev, b.appState = board.Rev, board.AppState
	b.addFiles(board.Files)
	return nil
}

func (b *book) dirty() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.sheet.Dirty()
}

func (b *book) save(ctx context.Context, client gateway.JSONPort) (merged bool, err error) {
	b.saving.Lock()
	defer b.saving.Unlock()
	for range saveTries {
		b.mu.Lock()
		if !b.sheet.Dirty() {
			b.mu.Unlock()
			return merged, nil
		}
		doc := b.sheet.Doc
		scene := gateway.BoardScene{AppState: b.appState, Files: b.usedFiles(doc), ExpectedRev: b.rev}
		b.mu.Unlock()
		if scene.Elements, err = json.Marshal(doc); err != nil {
			return merged, err
		}
		res, err := gateway.BoardSave(ctx, client, b.sessionID, scene)
		if err != nil {
			return merged, err
		}
		if res.Conflict() {
			if err := b.adopt(res.Board); err != nil {
				return merged, err
			}
			merged = true
			continue
		}
		b.mu.Lock()
		b.rev = res.Board.Rev
		b.sheet.Saved(boardedit.Revisions(doc))
		b.mu.Unlock()
	}
	return merged, errKeepsChanging
}

func (b *book) pull(ctx context.Context, client gateway.JSONPort) (changed bool, err error) {
	b.saving.Lock()
	defer b.saving.Unlock()
	board, err := gateway.BoardRead(ctx, client, b.sessionID)
	if err != nil {
		return false, err
	}
	b.mu.Lock()
	known := b.rev == board.Rev
	b.mu.Unlock()
	if known {
		return false, nil
	}
	return true, b.adopt(board)
}

func (b *book) later(delay time.Duration, run func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.timer != nil {
		b.timer.Stop()
	}
	b.timer = time.AfterFunc(delay, run)
}

func (b *book) pictures() map[string]json.RawMessage {
	b.mu.Lock()
	defer b.mu.Unlock()
	return maps.Clone(b.images)
}
