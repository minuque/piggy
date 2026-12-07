package settings

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/pig-agent/pig/apps/desktop/nativeui/gateway"
	"github.com/pig-agent/pig/apps/desktop/nativeui/session"
	"github.com/pig-agent/pig/apps/desktop/nativeui/theme"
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
	Open         bool
	Tab          int
	ScopeIdx     int
	Loading      bool
	loadSeq      int
	StatusMsg     string
	StatusError   bool
	Prefs         gateway.UserPreferences
	UIFontInput   string
	CodeFontInput string
	Providers     []gateway.ProviderItem
	DefaultModel *gateway.DefaultModelView
	ProviderTest map[string]string
	Pi           gateway.PiSettingsPayload
	Mcp          gateway.McpScopePayload
	McpProbes    map[string]gateway.McpProbeItem
	Extensions   gateway.ExtensionScopePayload
	Skills       gateway.SkillScopePayload
	Prompts      gateway.PromptScopePayload
}

func NewState(prefs gateway.UserPreferences) *State {
	return &State{
		Prefs:         prefs,
		UIFontInput:   prefs.UIFont,
		CodeFontInput: prefs.CodeFont,
		ProviderTest:  make(map[string]string),
		McpProbes:     make(map[string]gateway.McpProbeItem),
	}
}

func (s *State) SyncPrefs(p gateway.UserPreferences) {
	s.Prefs = p
	s.UIFontInput = p.UIFont
	s.CodeFontInput = p.CodeFont
}

func (s *State) Scope(hub *session.Hub) string {
	if s.ScopeIdx == 1 {
		if cwd := hub.ActiveCwd(); cwd != "" {
			return cwd
		}
	}
	return "global"
}

func (s *State) OpenPage(hub *session.Hub) {
	s.Open = true
	if s.ProviderTest == nil {
		s.ProviderTest = make(map[string]string)
	}
	if s.McpProbes == nil {
		s.McpProbes = make(map[string]gateway.McpProbeItem)
	}
	s.LoadTab(hub, s.Tab)
}

func (s *State) LoadTab(hub *session.Hub, tab int) {
	s.Tab = tab
	s.StatusMsg = ""
	s.StatusError = false
	if tab == 1 {
		theme.EnsureSystemFontsLoaded(func() {
			hub.RunUI(func() {})
		})
	}
	if tab == 7 {
		s.Loading = false
		return
	}
	if hub.Client == nil {
		return
	}
	s.Loading = true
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
				s.Loading = false
				if err != nil {
					s.StatusMsg = err.Error()
					s.StatusError = true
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
				s.Loading = false
				if err != nil {
					s.StatusMsg = err.Error()
					s.StatusError = true
					return
				}
				s.Providers = resp.Providers
				s.DefaultModel = resp.DefaultModel
			})
		case 3:
			var resp gateway.PiSettingsPayload
			err = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/pi-settings", nil, &resp)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading = false
				if err != nil {
					s.StatusMsg = err.Error()
					s.StatusError = true
					return
				}
				s.Pi = resp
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
				s.Loading = false
				if err != nil {
					s.StatusMsg = err.Error()
					s.StatusError = true
					return
				}
				s.Mcp = resp
				if probes.Probes != nil {
					s.McpProbes = probes.Probes
				}
			})
		case 5:
			var resp gateway.ExtensionScopePayload
			err = hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/extensions?scope="+url.QueryEscape(scope), nil, &resp)
			hub.RunUI(func() {
				if s.loadSeq != seq {
					return
				}
				s.Loading = false
				if err != nil {
					s.StatusMsg = err.Error()
					s.StatusError = true
					return
				}
				s.Extensions = resp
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
				s.Loading = false
				if err1 != nil {
					s.StatusMsg = err1.Error()
					s.StatusError = true
					return
				}
				if err2 != nil {
					s.StatusMsg = err2.Error()
					s.StatusError = true
					return
				}
				s.Skills = sk
				s.Prompts = pr
			})
		}
	}()
}

func (s *State) PatchPreferences(hub *session.Hub, patch map[string]any) {
	hub.PatchPreferences(patch, func(err error) {
		if err != nil {
			s.StatusMsg = "保存偏好失败：" + err.Error()
			s.StatusError = true
			return
		}
		s.StatusMsg = "已保存"
		s.StatusError = false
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
				s.StatusMsg = "保存 Pi 设置失败：" + err.Error()
				s.StatusError = true
			})
			return
		}
		hub.RunUI(func() {
			s.Pi = resp
			s.StatusMsg = "已写入 " + resp.File
			s.StatusError = false
		})
	}()
}
