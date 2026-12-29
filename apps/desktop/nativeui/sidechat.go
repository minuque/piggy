package nativeui

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/composer"
	"github.com/minuque/piggy/apps/desktop/nativeui/contextview"
	"github.com/minuque/piggy/apps/desktop/nativeui/header"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
	"github.com/minuque/piggy/apps/desktop/nativeui/transcript"
	"github.com/minuque/piggy/apps/desktop/nativeui/workspace"
)

type sideChatState struct {
	open        *ui.Signal[bool]
	title       *ui.Signal[string]
	saved       *ui.Signal[bool]
	hub         *session.Hub
	transcript  *transcript.State
	composer    *composer.State
	contextView *contextview.State
	area        ui.Element
	focus       bool
}

func (w *Workbench) initSideChat(opts WorkbenchOptions) {
	side := &sideChatState{
		open:        ui.NewSignal(false),
		title:       ui.NewSignal(""),
		saved:       ui.NewSignal(false),
		composer:    composer.NewState(),
		contextView: contextview.NewState(),
	}
	side.contextView.OnOpenUsage = w.usage.OpenDialog
	w.side = side
	side.hub = session.NewSideHub(w.hub, w.sideHubHooks())
	side.transcript = transcript.NewState(side.hub, opts.OpenExternal)

	main, view := w.transcript, side.transcript
	view.Side = true
	view.Images = main.Images
	view.OnOpenFile = main.OnOpenFile
	view.OnOpenFileRange = main.OnOpenFileRange
	view.OnOpenFilePanel = main.OnOpenFilePanel
	view.OnOpenDiffPreview = main.OnOpenDiffPreview
	view.OnOpenGitPanel = main.OnOpenGitPanel
	view.IsGitRepo = main.IsGitRepo
	view.OnOpenDir = main.OnOpenDir
	view.OnOpenAttachment = func(p string) { w.workspace.OpenAttachmentPreview(w.hub, side.hub, p) }
	view.OnAttachFile = func(p string) {
		workspace.AttachLocalFile(side.hub, p, view.CanAttach, w.notifyToast)
	}
	view.OnCiteFile = func(relPath string, dir bool) {
		w.citeInto(kit.CiteDest{Side: true}, func(c *composer.State, hub *session.Hub) { c.AppendReference(hub, relPath, dir) })
	}
	view.OpenPath = main.OpenPath
	view.RevealPath = main.RevealPath
	view.CanAttach = func() bool {
		return side.hub != nil && side.hub.ActiveSessionID != ""
	}
	view.OnOpenTerminal = main.OnOpenTerminal
	view.HasTerminal = main.HasTerminal
	view.ReadTerminalMeta = main.ReadTerminalMeta
	view.ReadTerminal = main.ReadTerminal
	view.OpenURL = main.OpenURL
	view.OnOpenSession = main.OnOpenSession
	view.OnOpenDaily = main.OnOpenDaily
	view.OnOpenBoard = main.OnOpenBoard
	view.OnEditMermaid = main.OnEditMermaid
	view.FindSubagent = main.FindSubagent
	view.FindPeer = main.FindPeer
	view.FindDispatch = main.FindDispatch
	view.HasSessions = main.HasSessions
	view.OnAddToChat = w.addSideReplyToMain
	view.OnOpenQuote = w.openQuote
	view.OnOpenCode = w.openCode

	main.OnAskSide = w.askSide
	main.SideTargets = w.SideChatTargets
	main.OnOpenQuote = w.openQuote
	main.OnOpenCode = w.openCode

	side.composer.Side = true
	side.composer.Theme = w.themeState
	side.composer.Images = main.Images
	side.composer.OnOpenBoard = w.openBoard
	side.composer.OnOpenQuote = w.composer.OnOpenQuote
	side.composer.OnOpenCode = w.openCode
	side.composer.OnOpenFile = main.OnOpenFile
	side.composer.OnOpenDir = main.OnOpenDir
	w.composer.OnOpenFile = main.OnOpenFile
	w.composer.OnOpenDir = main.OnOpenDir
	w.composer.OnOpenCode = w.openCode
}

func (w *Workbench) sideHubHooks() session.HubHooks {
	sync := func() {
		side := w.side
		if side == nil || side.transcript == nil {
			return
		}
		side.composer.SyncHub(w.themeState, side.hub)
		side.contextView.Sync(side.hub)
		side.transcript.SyncSideContext(side.hub)
		side.transcript.BumpTasks()
		w.syncSideTitle()
	}
	return session.HubHooks{
		RunUI: w.runUI,
		OnActiveChange: func(id string, promoted bool) {
			if promoted {
				w.side.transcript.PromoteSession(id)
			} else {
				w.side.transcript.ActivateSession(w.side.hub, id)
			}
			w.sessionTree.SyncActive(w.side.hub)
			w.side.contextView.Sync(w.side.hub)
			w.syncSideTitle()
		},
		OnTimelineChange: func() {
			w.side.transcript.SyncRows(w.side.hub)
			sync()
		},
		OnStreamDelta: func() { w.side.transcript.SyncStream(w.side.hub) },
		OnStateChange: func() {
			if w.side != nil && w.side.transcript != nil {
				w.side.transcript.SyncStatus(w.side.hub)
				sync()
			}
		},
		OnSessionsChange: sync,
		OnComposerReset:  func() { w.side.composer.Reset(w.side.hub.Draft) },
		OnScrollToEnd:    func() { w.side.transcript.ScrollToEnd() },
		OnOpenTree:       func() { w.sessionTree.Show(w.side.hub) },
		ReadDraft:        func() string { return w.side.composer.Draft() },
		OnNotice:         w.notices.FromHub,
		ConfirmStop:      w.stopConfirm.ask,
		PreviewWork:      func(item session.WorkItem) { w.side.transcript.PreviewWork(w.side.hub, item) },
	}
}

func (w *Workbench) syncSideTitle() {
	hub := w.side.hub
	id := hub.ActiveSessionID
	saved := id != "" && !session.IsDraftSessionID(id)
	title := locales.SideChatNew()
	if saved {
		if s, ok := hub.SessionByID(id); ok {
			title = hub.SessionTitle(s)
		}
	}
	w.side.saved.Set(saved)
	w.side.title.Set(title)
}

func (w *Workbench) showSideChat(parentID, target string) {
	w.side.hub.ShowSideChat(w.hub.ResolveSideChat(parentID, target))
	w.syncSideTitle()
	w.side.composer.SyncHub(w.themeState, w.side.hub)
	w.side.contextView.Sync(w.side.hub)
}

func (w *Workbench) openSideChat(target string) bool {
	parentID := w.hub.ActiveSessionID
	if !w.hub.CanSideChat(parentID) {
		return false
	}
	w.closeOtherPanels(dockSideChat)
	w.showSideChat(parentID, target)
	w.side.open.Set(true)
	w.side.focus = true
	return true
}

func (w *Workbench) followSideChat(parentID string) {
	if !w.side.open.Peek() {
		return
	}
	if !w.hub.CanSideChat(parentID) {
		w.side.contextView.Close()
		w.side.open.Set(false)
		return
	}
	w.showSideChat(parentID, "")
}

func (w *Workbench) CiteCodeToMain(ref session.CodeQuote) {
	w.citeInto(kit.CiteDest{}, func(c *composer.State, hub *session.Hub) { c.AppendChip(hub, ref) })
}

func (w *Workbench) CiteToSideChat(ref session.DraftChip, targetSideID string) bool {
	if !w.openSideChat(targetSideID) {
		return false
	}
	w.side.composer.AppendChip(w.side.hub, ref)
	return true
}

func (w *Workbench) citeInto(dest kit.CiteDest, add func(*composer.State, *session.Hub)) {
	if dest.Side {
		if w.openSideChat(dest.Target) {
			add(w.side.composer, w.side.hub)
		}
		return
	}
	if w.composer == nil {
		return
	}
	add(w.composer, w.hub)
	if w.dockFull() {
		w.notices.FromHub("success", locales.CiteAdded())
	}
}

func (w *Workbench) citeCode(ref session.CodeQuote, dest kit.CiteDest) {
	if dest.Side {
		w.CiteToSideChat(ref, dest.Target)
		return
	}
	w.CiteCodeToMain(ref)
}

func (w *Workbench) sideCite() kit.SideCite {
	return kit.SideCite{
		Available: func() bool {
			w.sidebar.SessionsRev.Get()
			return w.hub.CanSideChat(w.activeSessionID.Get())
		},
		Targets:   w.SideChatTargets,
		NewTarget: session.NewSideChatTarget,
	}
}

func (w *Workbench) SideChatTargets() []transcript.SideTarget {
	var out []transcript.SideTarget
	for _, s := range w.hub.SideChatsOf(w.hub.ActiveSessionID) {
		out = append(out, transcript.SideTarget{ID: s.ID, Title: w.hub.SessionTitle(s)})
	}
	return out
}

func replyRef(sessionID, entryID, text string) (session.ReplyQuote, bool) {
	return session.NewReplyQuote(sessionID, entryID, text, richtext.ParseMarkdown(text).PlainText(), "")
}

func (w *Workbench) askSide(entryID, quote, target string) {
	if ref, ok := replyRef(w.hub.ActiveSessionID, entryID, quote); ok {
		w.CiteToSideChat(ref, target)
	}
}

func (w *Workbench) addSideReplyToMain(entryID, text string) {
	if ref, ok := replyRef(w.side.hub.ActiveSessionID, entryID, text); ok {
		w.revealComposer()
		w.composer.AppendChip(w.hub, ref)
	}
}

func (w *Workbench) addSideSessionToMain() {
	id := w.side.hub.ActiveSessionID
	if s, ok := w.hub.SessionByID(id); ok {
		w.revealComposer()
		w.composer.AppendSessionReference(w.hub, id, w.hub.SessionTitle(s))
	}
}

func (w *Workbench) openQuote(sessionID, entryID, quote string) {
	if w.hub.IsSideChat(sessionID) {
		if parentID := w.hub.SideParentID(sessionID); parentID != w.hub.ActiveSessionID {
			w.hub.SelectSession(parentID)
		}
		if w.openSideChat(sessionID) {
			w.side.transcript.QueueQuote(sessionID, entryID, quote)
		}
		return
	}
	if sessionID != w.hub.ActiveSessionID {
		w.hub.SelectSession(sessionID)
	}
	w.showChat()
	w.transcript.QueueQuote(sessionID, entryID, quote)
}

func (w *Workbench) openCode(ref session.CodeQuote) {
	if w.workspace == nil || w.header.CwdPath.Peek() == "" {
		return
	}
	if ref.DiffSide != "" && w.workspace.GitRepo.Peek() {
		w.workspace.OpenDiffPreview(w.hub, ref.Path)
		return
	}
	w.workspace.OpenFilePreview(w.hub, ref.Path, ref.StartLine, ref.EndLine)
}

func (w *Workbench) viewSideChatActions() {
	add := kit.SmallGhostButton("").Key("side-add-to-chat").Label(locales.SideChatAddToChat()).Disabled(func() bool { return !w.side.saved.Get() })
	add.Children(func() {
		theme.StaticIconFor(add, "message-square-plus", theme.IconMD, style.Palette.TextMuted, style.Palette.Text).Style(theme.TextIcon(theme.TextSM))
		ui.Text(locales.SideChatAddToChat())
	})
	add.OnClick(w.addSideSessionToMain)
	fresh := kit.SmallGhostButton("").Key("side-new").Label(locales.SideChatNew())
	fresh.Children(func() {
		theme.StaticIconFor(fresh, "plus", theme.IconMD, style.Palette.TextMuted, style.Palette.Text).Style(theme.TextIcon(theme.TextSM))
		ui.Text(locales.SideChatNew())
	})
	fresh.OnClick(func() { w.openSideChat(session.NewSideChatTarget) })
}

func (w *Workbench) viewSideChat() {
	side := w.side
	side.area = ui.Column().Key("side-chat").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
	filesOver := w.takeDroppedFiles(side.area, side.composer, side.hub)
	side.area.Children(func() {
		size := side.area.Size()
		height := ui.NewSignal(float32(0))
		transcript.View(w.themeState, side.transcript, side.hub, height.Get)
		dock := ui.Column().Key("side-dock").Style(
			style.Position(style.Absolute),
			style.Left(theme.ScrollTrack),
			style.Right(theme.ScrollTrack),
			style.Bottom(0),
		)
		dock.Children(func() {
			ui.Box().Style(
				style.Width(style.Fill),
				style.Height(dockFade),
				style.Justify(style.Center),
				style.Align(style.Center),
				ui.GradientFill(ui.LinearGradient{
					Angle: 180,
					From:  style.Palette.Background.Alpha(0),
					To:    style.Palette.Background,
				}),
			).PassThrough(true).Children(func() {
				transcript.ScrollToEndButton(w.themeState, side.transcript, side.hub)
			})
			ui.Column().Style(style.Width(style.Fill), style.Background(style.Palette.Background)).Children(func() {
				composer.View(w.themeState, side.composer, side.hub, composer.Actions{
					HasPickFiles:      w.pickFiles != nil,
					PickFiles:         w.pickAndStageSideFiles,
					RenderContextRing: func() { contextview.Ring(w.themeState, side.contextView, side.hub) },
					PreviewImages: func(items []composer.PreviewImage, index int, origin ui.Rect) {
						w.previewComposerImages(side.hub, items, index, origin)
					},
					OpenProviders: func() { w.settings.OpenPage(w.hub) },
					QuotaWarning:  w.usage.LowQuotaWarning,
					TrayMaxHeight: func() float32 { return size.Get().Height * 0.5 },
				})
				contextview.PreviewDialog(w.themeState, side.contextView, side.hub)
			})
		})
		dockSize := dock.Size()
		ui.Watch(func() float32 { return dockSize.Get().Height }, func(h, _ float32) {
			if h > 0 {
				height.Set(h)
			}
		})
		ui.AfterFrame(func() {
			if side.focus && side.composer.Input.Valid() {
				side.focus = false
				side.composer.FocusEnd()
			}
		})
		w.viewDropTarget(side.composer, side.hub, kit.CiteDest{Side: true}, filesOver)
	})
}

func (w *Workbench) pickAndStageSideFiles() {
	if w.pickFiles == nil {
		return
	}
	go func() {
		paths, err := w.pickFiles()
		if err != nil || len(paths) == 0 {
			return
		}
		w.side.hub.StageFilePaths(paths)
	}()
}

func (w *Workbench) viewSideChatDot() {
	ui.Dynamic(func() {
		w.sidebar.SessionsRev.Get()
		id := w.activeSessionID.Get()
		if w.hub.SideChatRunning(id) || w.hub.HasRememberedSideChat(id) {
			header.SwitchDot()
		}
	})
}
