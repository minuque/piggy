package nativeui

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/onboarding"
)

func (w *Workbench) ShowOnboarding(status RuntimeStatus) {
	w.runUI(func() {
		w.splash.finish(true)
		w.onboarding.Show(status)
		w.syncOnboarding()
	})
}

func (w *Workbench) UpdateRuntimeStatus(status RuntimeStatus) {
	w.runUI(func() {
		w.onboarding.UpdateStatus(status)
		w.refreshAboutRuntime()
	})
}

func (w *Workbench) openGuide() {
	w.onboarding.ShowGuide()
	w.syncOnboarding()
}

func (w *Workbench) maybeShowFirstRun(p gateway.UserPreferences) {
	if p.Onboarded {
		return
	}
	if w.runtimeSetup != nil {
		w.onboarding.UpdateStatus(w.runtimeSetup.Snapshot())
	}
	if w.onboarding.ShowFirstRun() {
		w.syncOnboarding()
	}
}

func (w *Workbench) syncOnboarding() {
	w.onboarding.SyncHub(w.hub, w.sidebar.Workspaces, w.piUpdateInfo.Peek().CurrentVersion)
}

func (w *Workbench) onboardingActions() onboarding.Actions {
	return onboarding.Actions{
		Port:          w.runtimeSetup,
		Hub:           w.hub,
		ThemeState:    w.themeState,
		RunUI:         w.runUI,
		UpdateStatus:  w.UpdateRuntimeStatus,
		Window:        w.window,
		OnThemePref:   w.syncThemePrefs,
		OnSidebarPref: func() { w.sidebar.BumpIcons(); w.sidebar.Rebuild(w.hub) },
		PickDirectory: w.pickDirectory,
		OpenProject:   w.openProject,
		OpenExternal:  w.openExternal,
		CopyText:      func(text string) { mygo.Clipboard.WriteText(text) },
	}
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
