package nativeui

import (
	"cmp"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/header"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

const fileNameMax = 60

func (w *Workbench) initBoardPanel() {
	w.boardPanel = boardpanel.NewState()
	w.boardPanel.Actions = boardpanel.Actions{
		RunUI: w.runUI,
		Client: func() gateway.JSONPort {
			if w.hub.Client == nil {
				return nil
			}
			return w.hub.Client
		},
		OpenExternal: w.openExternal,
		SaveFile:     w.saveFile,
		FileName: func(sessionID string) string {
			s, _ := w.hub.SessionByID(sessionID)
			return safeFileName(w.hub.SessionTitle(s))
		},
		Cite: func(sessionID, label, text string) {
			w.activatePanelView(panelChat)
			w.composer.AppendBoardReference(w.hub, sessionID, label, text)
		},
		Notify: w.notices.FromHub,
	}
}

func safeFileName(name string) string {
	clean := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`<>:"/\|?*`, r) {
			return ' '
		}
		return r
	}, name)
	runes := []rune(strings.Join(strings.Fields(clean), " "))
	return cmp.Or(strings.Trim(string(runes[:min(len(runes), fileNameMax)]), " ."), "board")
}

func (w *Workbench) boardSession() string {
	if id := w.hub.ActiveSessionID; !session.IsDraftSessionID(id) {
		return id
	}
	return ""
}

func (w *Workbench) openBoard() {
	w.activatePanelView(panelBoard)
}

func (w *Workbench) editMermaid(source string) {
	w.openBoard()
	w.boardPanel.ImportMermaid(w.boardSession(), source)
}

func (w *Workbench) viewBoardDot() {
	ui.Dynamic(func() {
		if w.boardPanel.Count.Get() > 0 {
			header.SwitchDot()
		}
	})
}
