package nativeui

import (
	"cmp"
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/composer"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings"
	"github.com/minuque/piggy/apps/desktop/nativeui/sidebar"
	"github.com/minuque/piggy/apps/desktop/nativeui/transcript"
)

func (w *Workbench) sidebarActions() sidebar.Actions {
	return sidebar.Actions{
		HasPickDirectory:    w.pickDirectory != nil,
		PickAndCreate:       w.pickAndAddWorkspace,
		Reconnect:           w.hub.Reconnect,
		OpenSettings:        func() { w.settings.OpenPage(w.hub) },
		OpenUsage:           w.usage.OpenDialog,
		OpenArchive:         func(projectDir string) { w.settings.OpenArchivePage(w.hub, projectDir) },
		OpenProjectSettings: w.openProjectSettings,
		TogglePinnedProject: w.togglePinnedProject,
		SetPinnedProjects:   w.setPinnedProjects,
		DeleteSession:       w.deleteSession,
		OpenPath:            w.openPath,
		ExportSession:       w.hub.ExportSession,
		Update:              w.sidebarUpdate,
		ApplyUpdate:         w.applyUpdate,
		OpenChild:           w.openSessionChild,
		CloseChild:          w.closeSessionChild,
		ShowChat:            w.showChat,
		OpenDaily:           func() { w.daily.Show("") },
		DragSession:         w.dragSession,
	}
}

func (w *Workbench) settingsActions() settings.Actions {
	return settings.Actions{
		Updater:                  w.updater,
		Update:                   w.updateInfo,
		PiUpdater:                w.piUpdater,
		PiUpdate:                 w.piUpdateInfo,
		Keybindings:              w.keybindingsSig,
		ShowMetrics:              w.showMetrics,
		OpenExternal:             w.openExternal,
		OpenPath:                 w.openPath,
		Toast:                    w.notices.Show,
		SendTestNotification:     w.notices.SendTest,
		PreviewNotificationSound: w.notices.PreviewSound,
		OnNotifyPref:             func() { w.notices.SyncPrefs(w.hub.Prefs) },
		OpenChangelog:            func() { w.changelog.Show(w.updateInfo.Peek().Version) },
		OpenGuide:                w.openGuide,
		OnThemePref:              w.syncThemePrefs,
		OnSidebarPref:            func() { w.sidebar.BumpIcons(); w.sidebar.Rebuild(w.hub) },
		PickDirectory: func() {
			if w.pickDirectory != nil {
				w.pickAndAddWorkspace()
			}
		},
		PickImageFile:  w.pickImageFile,
		ListProjects:   func() []session.ProjectItem { return session.KnownProjects(w.hub, w.sidebar.Workspaces) },
		CopyText:       func(text string) { mygo.Clipboard.WriteText(text) },
		DeleteProject:  w.deleteProject,
		DeleteSessions: w.deleteSessions,
		PreviewSession: w.sessionPreview.Set,
		OpenSession: func(id string) {
			w.settings.Open.Set(false)
			w.hub.SelectSession(id)
		},
		ModelPicker: func(b settings.ModelPickerBinding) {
			composer.ModelPicker(w.themeState, w.hub, composer.ModelPickerSpec{
				KeyPrefix:   b.KeyPrefix,
				Current:     b.Current,
				Thinking:    b.Thinking,
				Levels:      b.Levels,
				Rev:         b.Rev,
				Open:        b.Open,
				Filter:      b.Filter,
				OnPick:      b.OnPick,
				OnThinking:  b.OnThinking,
				OnReset:     b.OnReset,
				OnConfigure: b.OnConfigure,
				IsDefault:   b.IsDefault,
				Placement:   b.Placement,
				Trigger:     b.Trigger,
				TitleSize:   b.TitleSize,
				TitleWeight: b.TitleWeight,
			})
		},
	}
}

func (w *Workbench) pickAndAddWorkspace() {
	if w.pickDirectory == nil {
		w.hub.OpenDraftSession("")
		return
	}
	go func() {
		dir, err := w.pickDirectory()
		if err != nil {
			return
		}
		w.openProject(dir, "")
	}()
}

func (w *Workbench) openProject(cwd, sessionID string) {
	if sessionID != "" {
		w.hub.SelectSession(sessionID)
		return
	}
	dir := strings.TrimSpace(cwd)
	if dir == "" {
		return
	}
	go func() {
		if w.hub.Client != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_ = w.hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/authorize-workspace", map[string]string{"path": dir}, nil)
			cancel()
		}
		w.runUI(func() {
			w.sidebar.AddWorkspace(dir)
			w.hub.OpenDraftSession(dir)
			w.sidebar.Rebuild(w.hub)
		})
	}()
}

func (w *Workbench) openProjectSettings(cwd string) {
	if w.hub.Client != nil && strings.TrimSpace(cwd) != "" {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = w.hub.Client.DoJSON(ctx, http.MethodPost, "/api/v1/platform/authorize-workspace", map[string]string{"path": cwd}, nil)
			w.runUI(func() {
				w.settings.OpenProjectPage(w.hub, cwd)
			})
		}()
		return
	}
	w.settings.OpenProjectPage(w.hub, cwd)
}

func (w *Workbench) togglePinnedProject(cwd string) {
	w.setPinnedProjects(session.WithToggledPinnedProject(w.hub.Prefs, cwd))
}

func (w *Workbench) setPinnedProjects(next []string) {
	w.hub.Prefs.PinnedProjects = next
	w.settings.SyncPrefs(w.hub.Prefs)
	w.sidebar.BumpIcons()
	w.sidebar.Rebuild(w.hub)
	w.settings.PatchPreferences(w.hub, map[string]any{"pinnedProjects": next})
}

func (w *Workbench) deleteProject(cwd string) {
	key := session.CanonicalProjectKey(cwd)
	if key == "" {
		return
	}
	name := session.ProjectName(cwd)
	w.hub.DeleteProjectSessions(cwd, func(deletedIDs []string, failed int) {
		for _, id := range deletedIDs {
			w.sidebar.RemovePinned(id)
		}
		if failed > 0 {
			w.sidebar.Rebuild(w.hub)
			w.settings.NotifyProjectChanged(locales.ProjectDeletePartialError(strconv.Itoa(failed)), true)
			return
		}
		w.sidebar.ClearProjectState(cwd)
		patch := make(map[string]any)
		if _, hasIcon := session.ProjectIconFor(w.hub.Prefs, cwd); hasIcon {
			nextIcons := session.WithProjectIcon(w.hub.Prefs, cwd, nil)
			w.hub.Prefs.ProjectIcons = nextIcons
			patch["projectIcons"] = nextIcons
		}
		if session.IsPinnedProject(w.hub.Prefs, cwd) {
			nextPinned := session.WithoutPinnedProject(w.hub.Prefs, cwd)
			w.hub.Prefs.PinnedProjects = nextPinned
			patch["pinnedProjects"] = nextPinned
		}
		if session.InProjectFilter(w.hub.Prefs, cwd) {
			nextFilter := session.WithoutProjectFilter(w.hub.Prefs, cwd)
			w.hub.Prefs.SidebarProjectFilter = nextFilter
			patch["sidebarProjectFilter"] = nextFilter
		}
		if len(patch) > 0 {
			w.settings.SyncPrefs(w.hub.Prefs)
			w.settings.PatchPreferences(w.hub, patch)
		}
		if session.CanonicalProjectKey(w.settings.ScopeCwd.Peek()) == key {
			w.settings.SelectScope(w.hub, "")
		}
		w.sidebar.BumpIcons()
		w.sidebar.Rebuild(w.hub)
		if w.hub.ActiveSessionID == "" && w.sidebar.FirstID != "" {
			w.hub.SelectSession(w.sidebar.FirstID)
		}
		w.settings.NotifyProjectChanged(locales.ProjectDeleted(name), false)
	})
}

func (w *Workbench) deleteSession(id string, discardFiles bool) {
	w.deleteSessions([]string{id}, discardFiles, func(out session.DeleteOutcome) {
		if out.FilesRefused {
			w.sidebar.RequestDeleteSession(w.hub, id)
			return
		}
		if out.Failed > 0 {
			w.hub.Notify("error", locales.ErrDeleteSession(out.Reason))
		}
	})
}

func (w *Workbench) deleteSessions(ids []string, discardFiles bool, done func(session.DeleteOutcome)) {
	parent, _ := w.hub.ParentOf(ids[0])
	w.hub.DeleteSessions(ids, discardFiles, func(out session.DeleteOutcome) {
		for _, id := range out.Deleted {
			w.sidebar.RemovePinned(id)
		}
		w.sidebar.Rebuild(w.hub)
		if next := cmp.Or(parent.ID, w.sidebar.FirstID); len(out.Deleted) > 0 && w.hub.ActiveSessionID == "" && next != "" {
			w.hub.SelectSession(next)
		}
		if w.hub.ActiveSessionID == "" {
			w.followSideChat("")
		} else if w.side != nil && w.side.open.Peek() && w.side.hub.ActiveSessionID == "" {
			w.followSideChat(w.hub.ActiveSessionID)
		}
		done(out)
	})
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

func (w *Workbench) previewComposerImages(hub *session.Hub, items []composer.PreviewImage, index int, origin ui.Rect) {
	images := make([]transcript.LightboxImage, len(items))
	for i, item := range items {
		img := transcript.LightboxImage{
			Ref:      item.Ref,
			Title:    item.Name,
			FileName: item.Name,
			MimeType: item.MimeType,
		}
		if item.Editable && hub != nil {
			key := item.Key
			name := item.Name
			img.OnSaveEdit = func(mimeType string, data []byte) error {
				if err := hub.ReplaceAttachmentBytes(key, name, mimeType, data); err != nil {
					return err
				}
				if newKey, _, _, ok := hub.LocalImage(key); ok {
					key = newKey
				}
				return nil
			}
		}
		images[i] = img
	}
	w.transcript.OpenLightboxFrom(images, index, origin)
}
