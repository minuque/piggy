package shared

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

type Host struct {
	Open                 *ui.Signal[bool]
	Tab                  *ui.Signal[int]
	NavQuery             *ui.Signal[string]
	ScopeCwd             *ui.Signal[string]
	ScopeMenuOpen        *ui.Signal[bool]
	ScopeSearch          *ui.Signal[string]
	Loading              *ui.Signal[bool]
	LoadError            *ui.Signal[string]
	DataRev              *ui.Signal[uint64]
	Prefs                gateway.UserPreferences
	PrefsSig             *ui.Signal[gateway.UserPreferences]
	PrefsRev             *ui.Signal[uint64]
	ToastFn              func(ui.Toast)
	ReloadTab            func(hub *session.Hub, quiet bool)
	SelectScope          func(hub *session.Hub, cwd string)
	PatchPreferences     func(hub *session.Hub, patch map[string]any)
	NotifyProjectChanged func(msg string, isErr bool)
	loadSeq              int
}

func NewHost(prefs gateway.UserPreferences) *Host {
	return &Host{
		Open:          ui.NewSignal(false),
		Tab:           ui.NewSignal(0),
		NavQuery:      ui.NewSignal(""),
		ScopeCwd:      ui.NewSignal(""),
		ScopeMenuOpen: ui.NewSignal(false),
		ScopeSearch:   ui.NewSignal(""),
		Loading:       ui.NewSignal(false),
		LoadError:     ui.NewSignal(""),
		DataRev:       ui.NewSignal(uint64(0)),
		Prefs:         prefs,
		PrefsSig:      ui.NewSignalFunc(prefs, nil),
		PrefsRev:      ui.NewSignal(uint64(0)),
	}
}

func (h *Host) BumpData() {
	h.DataRev.Update(func(v uint64) uint64 { return v + 1 })
}

func (h *Host) Toast(id, kind, title, desc string) {
	if h.ToastFn == nil || strings.TrimSpace(title) == "" {
		return
	}
	base := 3 * time.Second
	switch kind {
	case "error":
		base = 6 * time.Second
	case "warning":
		base = 5 * time.Second
	}
	h.ToastFn(ui.Toast{
		ID:          id,
		Type:        kind,
		Title:       title,
		Description: desc,
		Timeout:     kit.ToastTimeout(base, title, desc),
	})
}

func (h *Host) Scope(_ *session.Hub) string {
	if cwd := strings.TrimSpace(h.ScopeCwd.Peek()); cwd != "" {
		return cwd
	}
	return "global"
}

func (h *Host) SyncPrefs(p gateway.UserPreferences) {
	h.Prefs = p
	h.PrefsSig.Set(p)
	h.PrefsRev.Update(func(v uint64) uint64 { return v + 1 })
}

func (h *Host) CancelLoad() {
	h.loadSeq++
	h.Loading.Set(false)
	h.LoadError.Set("")
}

func (h *Host) StartLoad(hub *session.Hub, quiet bool, fetch func(ctx context.Context) (func(), error)) {
	if !quiet {
		h.Loading.Set(true)
		h.LoadError.Set("")
	}
	h.loadSeq++
	seq := h.loadSeq
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		apply, err := fetch(ctx)
		hub.RunUI(func() {
			if h.loadSeq != seq {
				return
			}
			h.Loading.Set(false)
			if err != nil {
				if !quiet {
					h.LoadError.Set(err.Error())
				} else {
					h.Toast("settings-load", "error", kit.FriendlyErrorDesc(err.Error(), ""), "")
				}
				return
			}
			h.LoadError.Set("")
			if apply != nil {
				apply()
			}
		})
	}()
}
