package settings

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type AppUpdateInfo struct {
	Supported bool
	Auto      bool
	Phase     string
	Failure   string
	Version   string
	Latest    string
	Progress  float64
}

type UpdaterPort interface {
	State() AppUpdateInfo
	SetAuto(auto bool)
	Check(ctx context.Context)
	Download(ctx context.Context)
	Install()
}

type State struct {
	Open              *ui.Signal[bool]
	Tab               *ui.Signal[int]
	ScopeIdx          *ui.Signal[int]
	Loading           *ui.Signal[bool]
	loadSeq           int
	StatusMsg         *ui.Signal[string]
	StatusError       *ui.Signal[bool]
	Prefs             gateway.UserPreferences
	PrefsSig          *ui.Signal[gateway.UserPreferences]
	PrefsRev          *ui.Signal[uint64]
	UIFontInput       *ui.Signal[string]
	MarkdownFontInput *ui.Signal[string]
	CodeFontInput     *ui.Signal[string]
	PiProxySig        *ui.Signal[string]
	FontsRev          *ui.Signal[uint64]
	DataRev           *ui.Signal[uint64]
	Providers         []gateway.ProviderItem
	DefaultModel      *gateway.DefaultModelView
	ProviderTest      map[string]string
	Pi                gateway.PiSettingsPayload
	Mcp               gateway.McpScopePayload
	McpProbes         map[string]gateway.McpProbeItem
	Extensions        gateway.ExtensionScopePayload
	Skills            gateway.SkillScopePayload
	Prompts           gateway.PromptScopePayload
}

func NewState(prefs gateway.UserPreferences) *State {
	return &State{
		Open:              ui.NewSignal(false),
		Tab:               ui.NewSignal(0),
		ScopeIdx:          ui.NewSignal(0),
		Loading:           ui.NewSignal(false),
		StatusMsg:         ui.NewSignal(""),
		StatusError:       ui.NewSignal(false),
		Prefs:             prefs,
		PrefsSig:          ui.NewSignalFunc(prefs, nil),
		PrefsRev:          ui.NewSignal(uint64(0)),
		UIFontInput:       ui.NewSignal(prefs.UIFont),
		MarkdownFontInput: ui.NewSignal(prefs.MarkdownFont),
		CodeFontInput:     ui.NewSignal(prefs.CodeFont),
		PiProxySig:        ui.NewSignal(""),
		FontsRev:          ui.NewSignal(uint64(0)),
		DataRev:           ui.NewSignal(uint64(0)),
		ProviderTest:      make(map[string]string),
		McpProbes:         make(map[string]gateway.McpProbeItem),
	}
}

func (s *State) bumpData() {
	s.DataRev.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) SyncPrefs(p gateway.UserPreferences) {
	s.Prefs = p
	s.PrefsSig.Set(p)
	s.PrefsRev.Update(func(v uint64) uint64 { return v + 1 })
	s.UIFontInput.Set(p.UIFont)
	s.MarkdownFontInput.Set(p.MarkdownFont)
	s.CodeFontInput.Set(p.CodeFont)
}

func (s *State) Scope(hub *session.Hub) string {
	if s.ScopeIdx.Peek() == 1 {
		if cwd := hub.ActiveCwd(); cwd != "" {
			return cwd
		}
	}
	return "global"
}

func (s *State) OpenPage(hub *session.Hub) {
	s.Open.Set(true)
	if s.ProviderTest == nil {
		s.ProviderTest = make(map[string]string)
	}
	if s.McpProbes == nil {
		s.McpProbes = make(map[string]gateway.McpProbeItem)
	}
	s.LoadTab(hub, s.Tab.Peek())
}

func (s *State) LoadTab(hub *session.Hub, tab int) {
	s.Tab.Set(tab)
	s.StatusMsg.Set("")
	s.StatusError.Set(false)
	if tab == 1 {
		theme.EnsureSystemFontsLoaded(func() {
			hub.RunUI(func() {
				s.FontsRev.Update(func(v uint64) uint64 { return v + 1 })
			})
		})
	}
	if tab == 7 {
		s.Loading.Set(false)
		return
	}
	if hub.Client == nil {
		return
	}
	s.Loading.Set(true)
	s.loadSeq++
	seq := s.loadSeq
	scope := s.Scope(hub)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var err error
		switch tab {
		case 0, 1:
			var resp struct {
				Preferences gateway.UserPreferences `json:"preferences"`
			}
			err = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/preferences", nil, &resp)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading.Set(false)
				if err != nil {
					s.StatusMsg.Set(err.Error())
					s.StatusError.Set(true)
					return
				}
				hub.ApplyPreferences(resp.Preferences)
			})
		case 2:
			var resp gateway.ProviderListPayload
			err = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/providers", nil, &resp)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading.Set(false)
				if err != nil {
					s.StatusMsg.Set(err.Error())
					s.StatusError.Set(true)
					return
				}
				s.Providers = resp.Providers
				s.DefaultModel = resp.DefaultModel
				s.bumpData()
			})
		case 3:
			var resp gateway.PiSettingsPayload
			err = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/pi-settings", nil, &resp)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading.Set(false)
				if err != nil {
					s.StatusMsg.Set(err.Error())
					s.StatusError.Set(true)
					return
				}
				s.Pi = resp
				s.PiProxySig.Set(resp.HTTPProxy)
				s.bumpData()
			})
		case 4:
			var resp gateway.McpScopePayload
			err = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/mcp?scope="+url.QueryEscape(scope), nil, &resp)
			var probes gateway.McpProbePayload
			_ = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/mcp/probes?scope="+url.QueryEscape(scope), nil, &probes)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading.Set(false)
				if err != nil {
					s.StatusMsg.Set(err.Error())
					s.StatusError.Set(true)
					return
				}
				s.Mcp = resp
				if probes.Probes != nil {
					s.McpProbes = probes.Probes
				}
				s.bumpData()
			})
		case 5:
			var resp gateway.ExtensionScopePayload
			err = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/extensions?scope="+url.QueryEscape(scope), nil, &resp)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading.Set(false)
				if err != nil {
					s.StatusMsg.Set(err.Error())
					s.StatusError.Set(true)
					return
				}
				s.Extensions = resp
				s.bumpData()
			})
		case 6:
			var sk gateway.SkillScopePayload
			var pr gateway.PromptScopePayload
			err1 := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/skill-settings?scope="+url.QueryEscape(scope), nil, &sk)
			err2 := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/prompt-settings?scope="+url.QueryEscape(scope), nil, &pr)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading.Set(false)
				if err1 != nil {
					s.StatusMsg.Set(err1.Error())
					s.StatusError.Set(true)
					return
				}
				if err2 != nil {
					s.StatusMsg.Set(err2.Error())
					s.StatusError.Set(true)
					return
				}
				s.Skills = sk
				s.Prompts = pr
				s.bumpData()
			})
		}
	}()
}

func (s *State) PatchPreferences(hub *session.Hub, patch map[string]any) {
	hub.PatchPreferences(patch, func(err error) {
		if err != nil {
			s.StatusMsg.Set(locales.SettingsSavePrefsFailed(err.Error()))
			s.StatusError.Set(true)
			return
		}
		s.StatusMsg.Set(locales.SettingsSaved())
		s.StatusError.Set(false)
	})
}

func (s *State) PatchPiSettings(hub *session.Hub, patch map[string]any) {
	if hub.Client == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var resp gateway.PiSettingsPayload
		if err := hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/pi-settings", patch, &resp); err != nil {
			hub.RunUI(func() {
				s.StatusMsg.Set(locales.SettingsSavePiFailed(err.Error()))
				s.StatusError.Set(true)
			})
			return
		}
		hub.RunUI(func() {
			s.Pi = resp
			s.PiProxySig.Set(resp.HTTPProxy)
			s.StatusMsg.Set(locales.SettingsWrote(resp.File))
			s.StatusError.Set(false)
			s.bumpData()
		})
	}()
}
