package transcript

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
)

type State struct {
	List            ui.ListState
	TimelineRows    []session.TimelineRow
	rowsGen         uint64
	rowsBuiltGen    uint64
	rowsSrcLen      int
	rowsLastID      string
	rowsLastStatus  string
	rowsLastParts   int
	rowsLastTextLen int
	rowsLastPhase   string
	ImageCache      map[string]ui.ImageSource
	MDOpts          markdown.Options
	mdDark          bool
	mdUIFont        string
	mdUISize        float32
	mdCodeFont      string
	mdCodeSize      float32
	mdThemeReady    bool
}

func NewState(hub *session.Hub, openExternal func(string)) *State {
	st := &State{
		ImageCache: make(map[string]ui.ImageSource),
	}
	st.MDOpts = markdown.Options{
		ShareSelection: true,
		Reveal: &markdown.Reveal{
			Unit:    markdown.ByWord,
			CatchUp: 220 * time.Millisecond,
			Fade:    180 * time.Millisecond,
		},
		OnLink: func(raw string) {
			if openExternal != nil {
				openExternal(raw)
			}
		},
		LinkMenu: func(m *ui.Menu, dest string) {
			if m.Item("复制链接").Chosen() {
				mygo.Clipboard.WriteText(dest)
			}
			if openExternal != nil && m.Item("打开链接").Chosen() {
				openExternal(dest)
			}
		},
		LoadImage: func(rawURL string) (ui.ImageSource, error) {
			return loadMarkdownImage(hub, rawURL)
		},
	}
	return st
}

func (s *State) ResetScroll() {
	s.List = ui.ListState{}
}

func (s *State) InvalidateRows() {
	s.rowsGen++
}

func syncMarkdownTheme(pal theme.Palette, st *State) {
	if st.mdThemeReady &&
		st.mdDark == pal.Theme.Dark &&
		st.mdUIFont == pal.UIFont &&
		st.mdUISize == pal.UISize &&
		st.mdCodeFont == pal.CodeFont &&
		st.mdCodeSize == pal.CodeSize {
		return
	}
	mt := markdown.DefaultTheme(pal.Theme)
	mt.Font = pal.UIFont
	mt.FontSize = pal.UISize
	mt.CodeFont = pal.MonoFont()
	if pal.UISize > 0 {
		ratio := pal.CodeSize / pal.UISize
		mt.CodeSize = ratio
		mt.InlineCodeSize = ratio
	}
	st.MDOpts.Theme = mt
	st.mdDark = pal.Theme.Dark
	st.mdUIFont = pal.UIFont
	st.mdUISize = pal.UISize
	st.mdCodeFont = pal.CodeFont
	st.mdCodeSize = pal.CodeSize
	st.mdThemeReady = true
}

func (s *State) EnsureRows(hub *session.Hub) []session.TimelineRow {
	n := len(hub.TranscriptItems)
	lastID := ""
	lastStatus := ""
	lastParts := 0
	lastTextLen := 0
	if n > 0 {
		last := hub.TranscriptItems[n-1]
		lastID = last.ID
		lastStatus = last.Status
		lastParts = len(last.Content)
		for _, p := range last.Content {
			lastTextLen += len(p.Text) + len(p.Thinking) + len(p.Input)
		}
	}
	phase := hub.CurrentPhase()
	if s.rowsBuiltGen == s.rowsGen &&
		s.rowsSrcLen == n &&
		s.rowsLastID == lastID &&
		s.rowsLastStatus == lastStatus &&
		s.rowsLastParts == lastParts &&
		s.rowsLastTextLen == lastTextLen &&
		s.rowsLastPhase == phase {
		return s.TimelineRows
	}
	var toolStarts map[string]int64
	var fullOutputs map[string]gateway.TranscriptItem
	var timings []gateway.TurnTiming
	if b := hub.PeekBucket(hub.ActiveSessionID); b != nil {
		toolStarts = b.ToolStartedAt
		fullOutputs = b.FullToolOutputs
		timings = b.Timings
	}
	s.TimelineRows = session.BuildTimelineRows(hub.TranscriptItems, timings, toolStarts, fullOutputs, phase == "turn")
	s.rowsBuiltGen = s.rowsGen
	s.rowsSrcLen = n
	s.rowsLastID = lastID
	s.rowsLastStatus = lastStatus
	s.rowsLastParts = lastParts
	s.rowsLastTextLen = lastTextLen
	s.rowsLastPhase = phase
	return s.TimelineRows
}

func loadMarkdownImage(hub *session.Hub, rawURL string) (ui.ImageSource, error) {
	if strings.HasPrefix(rawURL, "/api/v1/") && hub != nil && hub.Client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		data, mimeType, err := hub.Client.FetchBytes(ctx, rawURL)
		if err != nil {
			return nil, err
		}
		if strings.Contains(mimeType, "svg") {
			return ui.ParseSVG(data)
		}
		return ui.DecodeBitmap(data)
	}
	if strings.HasPrefix(rawURL, "data:") {
		comma := strings.IndexByte(rawURL, ',')
		if comma > 0 {
			header := rawURL[:comma]
			payload := rawURL[comma+1:]
			var data []byte
			var err error
			if strings.Contains(header, ";base64") {
				data, err = base64.StdEncoding.DecodeString(payload)
			} else {
				data = []byte(payload)
			}
			if err != nil {
				return nil, err
			}
			if strings.Contains(header, "svg") {
				return ui.ParseSVG(data)
			}
			return ui.DecodeBitmap(data)
		}
	}
	if strings.Contains(rawURL, "://") {
		return nil, os.ErrNotExist
	}
	p := strings.TrimPrefix(rawURL, "file:")
	if !filepath.IsAbs(p) && hub != nil {
		if cwd := hub.ActiveCwd(); cwd != "" {
			p = filepath.Join(cwd, filepath.FromSlash(p))
		}
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(filepath.Ext(p), ".svg") {
		return ui.ParseSVG(data)
	}
	return ui.DecodeBitmap(data)
}

func (s *State) DecodeInlineImage(key, b64, mimeType string) ui.ImageSource {
	if src, ok := s.ImageCache[key]; ok {
		return src
	}
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil
	}
	var src ui.ImageSource
	if strings.Contains(mimeType, "svg") {
		src, err = ui.ParseSVG(data)
	} else {
		src, err = ui.DecodeBitmap(data)
	}
	if err != nil {
		return nil
	}
	if len(s.ImageCache) > 48 {
		clear(s.ImageCache)
	}
	s.ImageCache[key] = src
	return src
}
