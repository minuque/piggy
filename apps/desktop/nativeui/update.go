package nativeui

import (
	"context"

	"github.com/minuque/piggy/apps/desktop/nativeui/sidebar"
)

func initialUpdateInfo(port UpdaterPort) AppUpdateInfo {
	if port == nil {
		return AppUpdateInfo{}
	}
	return port.State()
}

func (w *Workbench) SetUpdateInfo(info AppUpdateInfo) {
	w.runUI(func() {
		w.updateInfo.Set(info)
	})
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
