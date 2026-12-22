package nativeui

import (
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/sidebar"
)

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
	w.runUI(func() {
		if toast, ok := w.changelog.InstalledToast(info.Version, info.UpdatedFrom); ok {
			w.notices.Show(toast)
		}
	})
}

func (w *Workbench) sidebarUpdate() sidebar.UpdateInfo {
	return sidebar.UpdateInfo{Latest: w.updateInfo.Get().Latest}
}

func (w *Workbench) applyUpdate() {
	if w.updater != nil {
		w.updater.Check()
	}
}

func initialPiUpdateInfo(port PiUpdaterPort) PiUpdateInfo {
	if port == nil {
		return PiUpdateInfo{}
	}
	return port.State()
}

func (w *Workbench) SetPiUpdateInfo(info PiUpdateInfo) {
	w.runUI(func() {
		w.piUpdateInfo.Set(info)
	})
}

func (w *Workbench) ShowPiCoreUpdated(version string) {
	w.runUI(func() {
		w.notices.Show(ui.Toast{ID: "pi-core-updated", Type: "success", Title: locales.PiCoreUpdated(version)})
	})
}
