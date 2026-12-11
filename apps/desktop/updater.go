package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/minuque/piggy/apps/desktop/nativeui"
)

func updaterPlugin() mygo.Plugin {
	return updater.New(updater.Options{OfferRelaunch: true, Icon: appIconPNG})
}

type persistedUpdatePrefs struct {
	LastVersion string `json:"lastVersion,omitempty"`
}

type updateTracker struct {
	mu          sync.Mutex
	path        string
	version     string
	saved       persistedUpdatePrefs
	updatedFrom string
}

func newUpdateTracker(version string) *updateTracker {
	t := &updateTracker{version: version}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil || dir == "" {
		return t
	}
	t.path = filepath.Join(dir, "update.json")
	if raw, err := os.ReadFile(t.path); err == nil {
		_ = json.Unmarshal(raw, &t.saved)
	}
	if t.saved.LastVersion != "" && t.saved.LastVersion != version {
		t.updatedFrom = t.saved.LastVersion
	}
	if t.saved.LastVersion != version {
		t.saved.LastVersion = version
		t.saveLocked()
	}
	return t
}

func (t *updateTracker) saveLocked() {
	if t.path == "" {
		return
	}
	payload, err := json.Marshal(t.saved)
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(t.path), 0o755)
	_ = os.WriteFile(t.path, payload, 0o600)
}

func (t *updateTracker) Watch(onChange func(nativeui.AppUpdateInfo)) (off func()) {
	return updater.OnChange(func() {
		onChange(t.State())
	})
}

func (t *updateTracker) State() nativeui.AppUpdateInfo {
	t.mu.Lock()
	defer t.mu.Unlock()
	return nativeui.AppUpdateInfo{
		Supported:   mygo.Updater.Enabled(),
		Auto:        updater.AutomaticDownloads(),
		Checked:     !updater.LastCheck().IsZero(),
		Version:     t.version,
		Latest:      updater.AvailableVersion(),
		UpdatedFrom: t.updatedFrom,
	}
}

func (t *updateTracker) SetAuto(auto bool) { updater.SetAutomaticDownloads(auto) }

func (t *updateTracker) Check() { updater.CheckForUpdates() }
