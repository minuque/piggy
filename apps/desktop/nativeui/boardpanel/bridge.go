package boardpanel

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/protocol"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boarddraw"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

const (
	scheme = "piggy-board"
	origin = scheme + "://localhost"
)

//go:embed assets
var assets embed.FS

var fonts = sync.OnceValue(func() *boarddraw.Fonts {
	files, err := fs.Sub(assets, "assets/fonts")
	if err != nil {
		panic(err)
	}
	return boarddraw.NewFonts(files)
})

var (
	register sync.Once
	served   atomic.Pointer[State]
)

func serve(s *State) {
	served.Store(s)
	register.Do(func() {
		root, err := fs.Sub(assets, "assets")
		if err != nil {
			panic(err)
		}
		files := protocol.FileServer(root)
		if err := protocol.HandleFunc(scheme, func(w http.ResponseWriter, r *http.Request) {
			route, bridged := strings.CutPrefix(r.URL.Path, "/bridge/")
			if !bridged {
				files.ServeHTTP(w, r)
				return
			}
			st := served.Load()
			p := st.callerPage(r)
			if p == nil {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			st.bridge(p, route, w, r)
		}); err != nil {
			panic(err)
		}
	})
}

func (s *State) callerPage(r *http.Request) *page {
	caller := mygo.CallerPage(r.Context())
	s.createMu.Lock()
	defer s.createMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	if caller == nil || s.page == nil || s.page.engine != engine(caller) {
		return nil
	}
	return s.page
}

type changeRequest struct {
	SessionID string          `json:"sessionId"`
	Rev       string          `json:"rev"`
	Elements  json.RawMessage `json:"elements"`
	AppState  json.RawMessage `json:"appState"`
	Files     json.RawMessage `json:"files"`
}

func (s *State) bridge(p *page, route string, w http.ResponseWriter, r *http.Request) {
	reply := func(value any, err error) {
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(value)
	}
	if route == "scene" && r.Method == http.MethodGet {
		client, err := s.port()
		if err != nil {
			reply(nil, err)
			return
		}
		reply(gateway.BoardRead(r.Context(), client, r.URL.Query().Get("session")))
		return
	}
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	switch route {
	case "ready":
		p.markReady()
		reply(struct{}{}, nil)
	case "change":
		var in changeRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		client, err := s.port()
		if err != nil {
			reply(nil, err)
			return
		}
		res, err := gateway.BoardSave(r.Context(), client, in.SessionID, gateway.BoardScene{
			Elements: in.Elements, AppState: in.AppState, Files: in.Files, ExpectedRev: in.Rev,
		})
		if res.Conflict() {
			reply(map[string]any{"status": "conflict", "scene": res.Board}, err)
			return
		}
		reply(map[string]string{"status": "saved", "rev": res.Board.Rev}, err)
	case "select":
		var in struct {
			SessionID   string   `json:"sessionId"`
			SelectedIDs []string `json:"selectedIds"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if s.editingNow() {
			s.setSelection(in.SessionID, in.SelectedIDs)
		}
		reply(struct{}{}, nil)
	case "link":
		var in struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if web := strings.HasPrefix(in.URL, "https://") || strings.HasPrefix(in.URL, "http://"); web && s.Actions.OpenExternal != nil {
			s.Actions.OpenExternal(in.URL)
		}
		reply(struct{}{}, nil)
	default:
		http.NotFound(w, r)
	}
}
