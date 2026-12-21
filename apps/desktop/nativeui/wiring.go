package nativeui

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/nativeui/transcript"
)

func (w *Workbench) buildHubHooks(opts WorkbenchOptions) session.HubHooks {
	return session.HubHooks{
		RunUI: w.runUI,
		OnCloseGuard: func(guarded bool) {
			w.closeGuarded.Set(guarded)
			if opts.OnCloseGuard != nil {
				opts.OnCloseGuard(guarded)
			}
		},
		OnSessionsChange: func() {
			w.sidebar.Rebuild(w.hub)
			w.syncHeader()
		},
		OnActiveChange: func(id string, promoted bool) {
			if w.transcript != nil {
				if promoted {
					w.transcript.PromoteSession(id)
				} else {
					w.transcript.ActivateSession(w.hub, id)
				}
			}
			if cwd := w.hub.ActiveCwd(); cwd != "" && id != "" {
				if w.sidebar.EnsureProjectExpanded(session.ProjectName(cwd)) {
					w.sidebar.Rebuild(w.hub)
				}
			}
			w.sessionTree.SyncActive(w.hub)
			w.syncHeader()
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
			w.showMetrics.Set(p.ShowMetrics)
			w.syncThemePrefs()
			w.sidebar.SyncStatus(w.hub)
			w.sidebar.BumpIcons()
			w.sidebar.Rebuild(w.hub)
			w.composer.SyncHub(w.themeState, w.hub)
		},
		OnNotice:       w.handleHubNotice,
		OnActionNotice: w.handleActionNotice,
		OnSessionEvent: w.handleSessionEvent,
		SaveFile:       w.saveFile,
		OnOpenTree:     func() { w.sessionTree.Show(w.hub) },
	}
}

func (w *Workbench) refreshAboutRuntime() {
	info := settings.AboutRuntimeInfo{Connected: w.hub.Connected}
	if a, ok := w.hub.Client.(interface{ Address() string }); ok {
		info.GatewayAddress = a.Address()
	}
	if w.runtimeSetup != nil {
		info.NodeVersion = w.runtimeSetup.Snapshot().NodeVersion
	}
	pi := w.piUpdateInfo.Peek()
	if info.NodeVersion == "" {
		info.NodeVersion = pi.NodeVersion
	}
	info.PiVersion = pi.CurrentVersion
	w.aboutRuntime.Set(info)
}

func (w *Workbench) syncThemePrefs() {
	p := w.hub.Prefs
	w.themeState.Sync(w.hub.ThemeOverride, theme.FontPrefs{
		UIFont:             p.UIFont,
		UISize:             p.UISize,
		MarkdownFont:       p.MarkdownFont,
		MarkdownSize:       p.MarkdownSize,
		MarkdownLineHeight: p.MarkdownLineHeight,
		CodeFont:           p.CodeFont,
		CodeSize:           p.CodeSize,
	}, float32(session.NormalizeChatMaxWidth(p.ChatMaxWidth)))
	w.themeState.Glass.Set(p.Glass)
}

func (w *Workbench) syncHeader() {
	title := locales.NoSessionSelected()
	if session.IsDraftSessionID(w.hub.ActiveSessionID) {
		if s, ok := w.hub.SessionByID(w.hub.ActiveSessionID); ok {
			title = w.hub.SessionTitle(s)
		}
	} else if w.hub.Transcript != nil && w.hub.Transcript.Snapshot.Name != "" {
		title = w.hub.Transcript.Snapshot.Name
	} else if s, ok := w.hub.SessionByID(w.hub.ActiveSessionID); ok {
		title = w.hub.SessionTitle(s)
	}
	w.syncHeaderTitle(title)
	w.activeSessionID.Set(w.hub.ActiveSessionID)
	cwd := w.hub.ActiveCwd()
	w.headerCwdPath.Set(cwd)
	w.headerCwd.Set(session.ProjectName(cwd))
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
}

func (w *Workbench) syncBoardAndComposer() {
	w.board.SyncHub(w.hub)
	w.composer.GuardRequests(w.now(), w.board.PendingRequestIDs(w.hub))
	w.composer.SyncHub(w.themeState, w.hub)
	w.contextView.Sync(w.hub)
}

func (w *Workbench) now() time.Time {
	if w.uiCtx != nil {
		return w.uiCtx.Now()
	}
	return time.Now()
}

func (w *Workbench) syncHubState() {
	w.connError.Set(w.hub.ConnError)
	w.refreshAboutRuntime()
	w.sidebar.SyncStatus(w.hub)
	if w.transcript != nil {
		w.transcript.SyncStatus(w.hub)
	}
	w.syncBoardAndComposer()
	w.syncHeader()
	w.syncSplash()
	w.syncOnboarding()
}

func (w *Workbench) runUI(fn func()) {
	if w.win != nil {
		w.win.Update(fn)
		return
	}
	if w.uiCtx != nil {
		w.uiCtx.Post(fn)
		return
	}
	fn()
}

func (w *Workbench) pickAndStageFiles() {
	if w.pickFiles == nil {
		return
	}
	go func() {
		paths, err := w.pickFiles()
		if err != nil || len(paths) == 0 {
			return
		}
		w.hub.StageFilePaths(paths)
	}()
}

func (w *Workbench) deleteSession(id string) {
	w.hub.DeleteSession(id, func(deletedID string) {
		w.sidebar.RemovePinned(deletedID)
		w.sidebar.Rebuild(w.hub)
		if w.hub.ActiveSessionID == "" && len(w.sidebar.Filtered) > 0 {
			w.hub.SelectSession(w.sidebar.Filtered[0].ID)
		}
	})
}

func (w *Workbench) previewImages(srcs []ui.ImageSource, names []string, index int) {
	images := make([]transcript.LightboxImage, len(srcs))
	for i, src := range srcs {
		images[i] = transcript.LightboxImage{Source: src, Title: names[i]}
	}
	w.transcript.OpenLightbox(images, index)
}
