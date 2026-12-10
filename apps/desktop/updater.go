package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/egoist/mygo"
)

type UpdateState struct {
	Supported   bool    `json:"supported"`
	Auto        bool    `json:"auto"`
	Phase       string  `json:"phase"`
	Failure     string  `json:"failure,omitempty"`
	Version     string  `json:"version"`
	Latest      string  `json:"latest,omitempty"`
	Progress    float64 `json:"progress"`
	CheckedAt   int64   `json:"checkedAt,omitempty"`
	ManualCheck bool    `json:"-"`
	UpdatedFrom string  `json:"updatedFrom,omitempty"`
	Notes       string  `json:"notes,omitempty"`
}

type persistedUpdatePrefs struct {
	Auto         bool   `json:"auto"`
	LastVersion  string `json:"lastVersion,omitempty"`
	Notes        string `json:"notes,omitempty"`
	NotesVersion string `json:"notesVersion,omitempty"`
}

type UpdaterController struct {
	mu       sync.Mutex
	state    UpdateState
	pending  *mygo.Update
	notes    persistedUpdatePrefs
	prefs    string
	onChange func(UpdateState)
	stopApp  func()
}

func newUpdaterController(version string, stopApp func()) *UpdaterController {
	u := &UpdaterController{
		stopApp: stopApp,
		state: UpdateState{
			Supported: mygo.Updater.Enabled(),
			Auto:      true,
			Phase:     "idle",
			Version:   version,
		},
	}
	if dir, err := mygo.App.Path(mygo.PathUserData); err == nil && dir != "" {
		u.prefs = filepath.Join(dir, "update.json")
		u.loadPrefs(version)
	}
	return u
}

func (u *UpdaterController) loadPrefs(version string) {
	raw, err := os.ReadFile(u.prefs)
	if err != nil {
		return
	}
	var saved persistedUpdatePrefs
	if json.Unmarshal(raw, &saved) != nil {
		return
	}
	u.state.Auto = saved.Auto
	u.notes = persistedUpdatePrefs{Notes: saved.Notes, NotesVersion: saved.NotesVersion}
	if saved.LastVersion != "" && saved.LastVersion != version {
		u.state.UpdatedFrom = saved.LastVersion
		if saved.NotesVersion == version {
			u.state.Notes = saved.Notes
		}
		u.savePrefsLocked()
	}
}

func (u *UpdaterController) savePrefsLocked() {
	if u.prefs == "" {
		return
	}
	payload, err := json.Marshal(persistedUpdatePrefs{
		Auto:         u.state.Auto,
		LastVersion:  u.state.Version,
		Notes:        u.notes.Notes,
		NotesVersion: u.notes.NotesVersion,
	})
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(u.prefs), 0o755)
	_ = os.WriteFile(u.prefs, payload, 0o600)
}

func (u *UpdaterController) SetOnChange(fn func(UpdateState)) {
	u.mu.Lock()
	u.onChange = fn
	u.mu.Unlock()
}

func (u *UpdaterController) emitLocked() {
	if u.onChange != nil {
		u.onChange(u.state)
	}
}

func (u *UpdaterController) AutoUpdate(ctx context.Context) {
	if !u.State().Auto {
		return
	}
	u.check(ctx, false)
	if u.State().Phase == "available" {
		u.Download(ctx)
	}
}

func (u *UpdaterController) State() UpdateState {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.state
}

func (u *UpdaterController) SetAuto(auto bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.state.Auto = auto
	u.savePrefsLocked()
	u.emitLocked()
}

func (u *UpdaterController) Check(ctx context.Context) {
	u.check(ctx, true)
}

func (u *UpdaterController) check(ctx context.Context, manual bool) {
	u.mu.Lock()
	if !u.state.Supported || u.state.Phase == "checking" || u.state.Phase == "downloading" {
		u.mu.Unlock()
		return
	}
	u.state.Phase = "checking"
	u.state.ManualCheck = manual
	u.state.Failure = ""
	u.emitLocked()
	u.mu.Unlock()

	update, err := mygo.Updater.Check(ctx)

	u.mu.Lock()
	defer u.mu.Unlock()
	u.state.CheckedAt = time.Now().UnixMilli()
	if err != nil {
		u.state.Phase = "error"
		u.state.Failure = "check"
		u.emitLocked()
		return
	}
	if update == nil {
		u.pending = nil
		u.state.Phase = "latest"
		u.state.Latest = u.state.Version
		u.emitLocked()
		return
	}
	u.pending = update
	u.state.Phase = "available"
	u.state.Latest = update.Version
	u.state.Progress = 0
	u.emitLocked()
}

func (u *UpdaterController) Download(ctx context.Context) {
	u.mu.Lock()
	pending := u.pending
	if !u.state.Supported || pending == nil || u.state.Phase == "downloading" {
		u.mu.Unlock()
		return
	}
	u.state.Phase = "downloading"
	u.state.ManualCheck = false
	u.state.Failure = ""
	u.state.Progress = 0
	u.emitLocked()
	u.mu.Unlock()

	err := pending.Install(ctx, func(downloaded, total int64) {
		if total <= 0 {
			return
		}
		progress := float64(downloaded) / float64(total)
		u.mu.Lock()
		if int(progress*100) != int(u.state.Progress*100) {
			u.state.Progress = progress
			u.emitLocked()
		}
		u.mu.Unlock()
	})

	u.mu.Lock()
	defer u.mu.Unlock()
	if err != nil {
		u.state.Phase = "error"
		u.state.Failure = "download"
		u.emitLocked()
		return
	}
	u.state.Phase = "ready"
	u.state.Progress = 1
	u.notes = persistedUpdatePrefs{Notes: pending.Notes, NotesVersion: pending.Version}
	u.savePrefsLocked()
	u.emitLocked()
}

func (u *UpdaterController) Install() {
	u.mu.Lock()
	ready := u.state.Phase == "ready"
	u.mu.Unlock()
	if !ready {
		return
	}
	if u.stopApp != nil {
		u.stopApp()
	}
	mygo.App.Relaunch()
}
