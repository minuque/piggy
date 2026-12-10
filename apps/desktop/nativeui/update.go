package nativeui

import (
	"context"
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/sidebar"
)

const appUpdateToastID = "app-update"

func initialUpdateInfo(port UpdaterPort) AppUpdateInfo {
	if port == nil {
		return AppUpdateInfo{}
	}
	return port.State()
}

func (w *Workbench) SetUpdateInfo(info AppUpdateInfo) {
	w.runUI(func() {
		prev := w.updateInfo.Peek()
		w.updateInfo.Set(info)
		w.syncUpdateToast(prev, info)
	})
}

func (w *Workbench) syncInitialUpdateToasts() {
	if w.updateToastSynced {
		return
	}
	w.updateToastSynced = true
	info := w.updateInfo.Peek()
	w.syncUpdateToast(AppUpdateInfo{}, info)
	w.runUI(func() { w.showUpdateInstalledToast(info) })
}

func (w *Workbench) syncUpdateToast(prev, next AppUpdateInfo) {
	if w.uiCtx == nil || !next.Supported {
		return
	}
	switch next.Phase {
	case "available":
		if prev.Phase == "available" && prev.Latest == next.Latest {
			return
		}
		w.lastUpdateToastPct = -1
		w.showToast(ui.Toast{
			ID:          appUpdateToastID,
			Type:        "update",
			Timeout:     -1,
			Title:       locales.AboutUpdateAvailable(next.Latest),
			Description: locales.AboutVersionValue(next.Version),
			Action:      locales.AboutDownload(),
			OnAction: func() {
				if w.updater != nil {
					go w.updater.Download(context.Background())
				}
			},
		})
	case "downloading":
		pct := int(next.Progress * 100)
		bucket := (pct / 5) * 5
		if prev.Phase == "downloading" && bucket == w.lastUpdateToastPct {
			return
		}
		w.lastUpdateToastPct = bucket
		w.showToast(ui.Toast{
			ID:          appUpdateToastID,
			Type:        "info",
			Timeout:     -1,
			Title:       locales.AboutUpdateDownloading(next.Latest),
			Description: fmt.Sprintf("%d%%", pct),
		})
	case "ready":
		if prev.Phase == "ready" && prev.Latest == next.Latest {
			return
		}
		w.lastUpdateToastPct = 100
		w.showToast(ui.Toast{
			ID:      appUpdateToastID,
			Type:    "update-ready",
			Timeout: -1,
			Title:   locales.AboutUpdateReady(next.Latest),
			Action:  locales.AboutInstallNow(),
			OnAction: func() {
				if w.updater != nil {
					w.updater.Install()
				}
			},
		})
	case "error":
		if prev.Phase == "error" && prev.Failure == next.Failure {
			return
		}
		title := locales.AboutUpdateCheckFailed()
		retryFn := func() {
			if w.updater != nil {
				go w.updater.Check(context.Background())
			}
		}
		if next.Failure == "download" {
			title = locales.AboutUpdateDownloadFailed()
			retryFn = func() {
				if w.updater != nil {
					go w.updater.Download(context.Background())
				}
			}
		}
		w.showToast(ui.Toast{
			ID:       appUpdateToastID,
			Type:     "error",
			Timeout:  8 * time.Second,
			Title:    title,
			Action:   locales.CommonRetry(),
			OnAction: retryFn,
		})
	case "latest":
		w.closeToast(appUpdateToastID)
		if prev.Phase == "checking" && next.ManualCheck {
			w.showToast(ui.Toast{
				ID:    "app-update-latest",
				Type:  "success",
				Title: locales.AboutUpdateLatest(),
			})
		}
	case "idle":
		w.closeToast(appUpdateToastID)
	}
}

func (w *Workbench) sidebarUpdate() sidebar.UpdateInfo {
	up := w.updateInfo.Get()
	return sidebar.UpdateInfo{Phase: up.Phase, Latest: up.Latest, Progress: up.Progress}
}

func (w *Workbench) applyUpdate() {
	if w.updater == nil {
		return
	}
	switch w.updateInfo.Peek().Phase {
	case "available":
		go w.updater.Download(context.Background())
	case "ready":
		w.updater.Install()
	}
}
