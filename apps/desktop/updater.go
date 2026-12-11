package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/minuque/piggy/apps/desktop/nativeui"
)

func updaterPlugin() mygo.Plugin {
	return updater.New(updater.Options{OfferRelaunch: true, Icon: appIconPNG})
}

type persistedUpdatePrefs struct {
	LastVersion  string `json:"lastVersion,omitempty"`
	Notes        string `json:"notes,omitempty"`
	NotesVersion string `json:"notesVersion,omitempty"`
}

type updateTracker struct {
	mu          sync.Mutex
	path        string
	version     string
	saved       persistedUpdatePrefs
	updatedFrom string
	notes       string
	fetching    string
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
		if t.saved.NotesVersion == version {
			t.notes = t.saved.Notes
		}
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
		t.fetchNotes(updater.AvailableVersion())
		onChange(t.State())
	})
}

func (t *updateTracker) fetchNotes(version string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if version == "" || version == t.saved.NotesVersion || version == t.fetching {
		return
	}
	t.fetching = version
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		update, err := mygo.Updater.Check(ctx)
		t.mu.Lock()
		defer t.mu.Unlock()
		t.fetching = ""
		if err != nil || update == nil || update.Version != version {
			return
		}
		t.saved.Notes, t.saved.NotesVersion = update.Notes, update.Version
		t.saveLocked()
	}()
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
		Notes:       t.notes,
	}
}

func (t *updateTracker) SetAuto(auto bool) { updater.SetAutomaticDownloads(auto) }

func (t *updateTracker) Check() { updater.CheckForUpdates() }
