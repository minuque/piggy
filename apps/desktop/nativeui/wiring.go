package nativeui

import (
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/header"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/sidebar"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func (w *Workbench) buildHubHooks(opts WorkbenchOptions) session.HubHooks {
	return session.HubHooks{
		RunUI:        w.runUI,
		OnCloseGuard: opts.OnCloseGuard,
		Reconnect:    opts.Reconnect,
		OnSessionsChange: func() {
			w.sidebar.Rebuild(w.hub)
			w.syncBoardAndComposer()
			w.syncHeader()
			w.settings.SyncSessions(w.hub)
			if w.daily != nil {
				w.daily.SyncHub()
			}
		},
		OnActiveChange: func(id string, promoted bool) {
			w.notices.SessionOpened(id)
			if !promoted && w.daily != nil {
				w.daily.Close()
			}
			if w.transcript != nil {
				if promoted {
					w.transcript.PromoteSession(id)
				} else {
					w.transcript.ActivateSession(w.hub, id)
				}
			}
			if w.sidebar.RevealSession(w.hub, id) {
				w.sidebar.Rebuild(w.hub)
			}
			if id == "" || session.IsDraftSessionID(id) {
				w.homeGreetingSeed.Update(func(v int) int { return v + 1 })
			}
			if w.side != nil {
				w.followSideChat(id)
			}
			w.sessionTree.SyncActive(w.hub)
			w.syncHeader()
			w.usage.SchedulePreloadQuotas(w.hub, 2*time.Second)
		},
		OnTimelineChange: func() {
			if w.transcript != nil {
				w.transcript.SyncRows(w.hub)
			}
			w.syncBoardAndComposer()
			w.syncHeader()
		},
		OnStreamDelta: func() {
			if w.transcript != nil {
				w.transcript.SyncStream(w.hub)
			}
		},
		OnStateChange: func() {
			w.syncHubState()
		},
		OnComposerReset: func() {
			w.composer.Reset(w.hub.Draft)
			if w.hub.EditingQueue() {
				w.composer.FocusEnd()
			}
		},
		OnScrollToEnd: func() {
			if w.transcript != nil {
				w.transcript.ScrollToEnd()
			}
		},
		ReadDraft: w.readDraft,
		Answering: func() bool {
			return w.board != nil && w.board.Active.Peek().Board != nil
		},
		AttachmentOwner: func() string {
			if a := w.composer.AnswerSig.Peek(); a.AllowAttachments {
				return a.Key
			}
			return ""
		},
		OnPrefsChange: func(p gateway.UserPreferences) {
			w.maybeShowFirstRun(p)
			w.settings.SyncPrefs(p)
			w.notices.SyncPrefs(p)
			w.showMetrics.Set(p.ShowMetrics)
			w.usage.RestoreView(p.UsageView)
			w.syncThemePrefs()
			w.sidebar.SyncStatus(w.hub)
			w.sidebar.BumpIcons()
			w.sidebar.Rebuild(w.hub)
			w.composer.SyncHub(w.themeState, w.hub)
		},
		OnNotice:       w.notices.FromHub,
		OnActionNotice: w.notices.WithAction,
		OnSessionEvent: w.notices.SessionEvent,
		SaveFile:       w.saveFile,
		OnOpenTree:     func() { w.sessionTree.Show(w.hub) },
		OnBoard:        func(summary gateway.BoardSummary) { w.boardPanel.OnBoard(summary) },
		OnDailyNote:    func(note gateway.DailyNote) { w.daily.OnNote(note) },
		OnDailyComments: func(date string, comments []gateway.DailyComment) {
			w.daily.OnComments(date, comments)
		},
		ListTerminals: func(sessionID string) []session.TerminalSnapshot {
			if w.terminal == nil {
				return nil
			}
			recs := w.terminal.MetasOf(sessionID)
			out := make([]session.TerminalSnapshot, len(recs))
			for i, rec := range recs {
				out[i] = session.TerminalSnapshot{
					ID: rec.ID, SessionID: rec.SessionID, Title: rec.Title, Command: rec.Command,
					Status: rec.Status, ExitCode: rec.ExitCode, Ports: rec.Ports, Closed: rec.Closed,
				}
			}
			return out
		},
		OpenTerminal: func(sessionID, termID string) {
			w.openSessionChild(sessionID, sidebar.ChildTerminal, termID)
		},
		StopTerminal: func(sessionID, termID string) {
			if w.terminal != nil {
				w.terminal.CloseTab(sessionID, termID)
			}
		},
		OpenSideChat: func(parentID, sideID string) {
			w.hub.SelectSession(parentID)
			w.openSideChat(sideID)
		},
		ConfirmStop: w.stopConfirm.ask,
		PreviewWork: func(item session.WorkItem) { w.transcript.PreviewWork(w.hub, item) },
	}
}

func (w *Workbench) syncThemePrefs() {
	p := w.hub.Prefs
	w.themeState.SetSchemes(theme.SchemeIDs{Light: p.LightTheme, Dark: p.DarkTheme})
	w.themeState.Sync(w.hub.ThemeOverride, theme.FontPrefs{
		UIFont:       p.UIFont,
		UISize:       p.UISize,
		MarkdownFont: p.MarkdownFont,
		MarkdownSize: p.MarkdownSize,
		CodeFont:     p.CodeFont,
		CodeSize:     p.CodeSize,
	}, float32(session.NormalizeChatMaxWidth(p.ChatMaxWidth)))
	w.themeState.Glass.Set(p.Glass)
}

func (w *Workbench) syncHeader() {
	title := locales.NewSession()
	if session.IsDraftSessionID(w.hub.ActiveSessionID) || w.hub.IsDispatcher(w.hub.ActiveSessionID) {
		if s, ok := w.hub.SessionByID(w.hub.ActiveSessionID); ok {
			title = w.hub.SessionTitle(s)
		}
	} else if w.hub.Transcript != nil && w.hub.Transcript.Snapshot.Name != "" {
		title = w.hub.Transcript.Snapshot.Name
	} else if s, ok := w.hub.SessionByID(w.hub.ActiveSessionID); ok {
		title = w.hub.SessionTitle(s)
	}
	w.header.SyncTitle(w.hub, title, w.runUI)
	parent := header.Parent{}
	if p, ok := w.hub.ParentOf(w.hub.ActiveSessionID); ok {
		parent = header.Parent{ID: p.ID, Title: w.hub.SessionTitle(p), Back: locales.SidebarOpenParent()}
		if p.Dispatcher {
			parent.Back = locales.DispatcherBack()
		}
	}
	w.header.Parent.Set(parent)
	w.header.SyncAccess(w.hub)
	w.activeSessionID.Set(w.hub.ActiveSessionID)
	cwd := w.hub.ActiveCwd()
	w.header.CwdPath.Set(cwd)
	w.header.NoProject.Set(w.hub.ActiveNoProject())
	project := session.ProjectName(cwd)
	if s, ok := w.hub.SessionByID(w.hub.ActiveSessionID); ok && s.Dispatcher {
		project = ""
	} else if ok && s.Ephemeral {
		project = session.ProjectName(s.ProjectDir())
	}
	w.header.Cwd.Set(project)
	prevPhase := w.phase.Peek()
	nextPhase := w.hub.CurrentPhase()
	w.phase.Set(nextPhase)
	w.syncWorkspaceState(cwd, prevPhase, nextPhase)
	if w.terminal != nil {
		w.terminal.SyncSession(w.hub.ActiveSessionID, cwd)
	}
	if w.browser != nil {
		w.browser.SyncSession(w.hub.ActiveSessionID)
	}
	if w.boardPanel != nil {
		w.boardPanel.SyncSession(w.boardSession())
	}
}

func (w *Workbench) syncBoardAndComposer() {
	w.composer.GuardRequests(w.now(), w.board.PendingRequestIDs(w.hub))
	w.board.SyncHub(w.hub)
	w.composer.SyncHub(w.themeState, w.hub)
	w.contextView.Sync(w.hub)
	if w.transcript != nil {
		w.transcript.BumpTasks()
	}
	w.stopConfirm.sync(w.hub)
}

func (w *Workbench) now() time.Time {
	if w.uiCtx != nil {
		return w.uiCtx.Now()
	}
	return time.Now()
}

func (w *Workbench) syncHubState() {
	w.connError.Set(w.hub.ConnError)
	w.sidebar.SyncStatus(w.hub)
	if w.transcript != nil {
		w.transcript.SyncStatus(w.hub)
	}
	w.syncBoardAndComposer()
	w.syncHeader()
	if w.daily != nil {
		w.daily.SyncHub()
	}
	w.splash.Sync(w.hub, w.runUI)
	w.syncOnboarding()
	if w.hub.ConnError == "" && w.hub.Client != nil {
		w.usage.SchedulePreloadQuotas(w.hub, 2*time.Second)
	}
}

func (w *Workbench) runUI(fn func()) {
	w.uiTasks.run(fn)
}

func (w *Workbench) syncWorkspaceState(cwd, prevPhase, nextPhase string) {
	if w.workspace == nil {
		return
	}
	w.workspace.SyncWorkspace(w.hub, cwd)
	if prevPhase == "turn" && nextPhase != "turn" {
		w.workspace.RefreshGitSummary(w.hub)
	}
}
