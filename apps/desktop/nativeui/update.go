package nativeui

import "github.com/minuque/piggy/apps/desktop/nativeui/sidebar"

func initialUpdateInfo(port UpdaterPort) AppUpdateInfo {
	if port == nil {
		return AppUpdateInfo{}
	}
	return port.State()
}

func (w *Workbench) SetUpdateInfo(info AppUpdateInfo) {
	w.runUI(func() { w.updateInfo.Set(info) })
}

func (w *Workbench) syncInitialUpdateToasts() {
	if w.updateToastSynced {
		return
	}
	w.updateToastSynced = true
	info := w.updateInfo.Peek()
	w.runUI(func() { w.showUpdateInstalledToast(info) })
}

func (w *Workbench) sidebarUpdate() sidebar.UpdateInfo {
	return sidebar.UpdateInfo{Latest: w.updateInfo.Get().Latest}
}

func (w *Workbench) applyUpdate() {
	if w.updater != nil {
		w.updater.Check()
	}
}
