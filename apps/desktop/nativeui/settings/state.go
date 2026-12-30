package settings

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/app"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/archive"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/extensions"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/mcp"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/providers"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

type State struct {
	*shared.Host
	*app.State
	providers  *providers.State
	mcp        *mcp.State
	extensions *extensions.State
	archive    *archive.State
	modules    []shared.TabModule
	navPick    *ui.Signal[string]
}

func NewState(prefs gateway.UserPreferences) *State {
	host := shared.NewHost(prefs)
	s := &State{
		Host:       host,
		State:      app.NewState(host, prefs),
		providers:  providers.NewState(),
		mcp:        mcp.NewState(),
		extensions: extensions.NewState(),
		archive:    archive.NewState(),
		navPick:    ui.NewSignal(""),
	}
	host.ReloadTab = func(hub *session.Hub, quiet bool) {
		s.loadTab(hub, s.Tab.Peek(), quiet)
	}
	host.SelectScope = s.SelectScope
	host.PatchPreferences = func(hub *session.Hub, patch map[string]any) {
		hub.PatchPreferences(patch, func(err error) {
			if err != nil {
				s.Toast("settings-save", "error", locales.SettingsSavePrefsFailed(err.Error()), "")
				return
			}
			s.Toast("settings-save", "success", locales.SettingsSaved(), "")
		})
	}
	host.NotifyProjectChanged = func(msg string, isErr bool) {
		s.BumpData()
		kind := "success"
		if isErr {
			kind = "error"
		}
		s.Toast("settings-project", kind, msg, "")
	}
	s.modules = buildTabModules(s)
	return s
}

func (s *State) PatchPreferences(hub *session.Hub, patch map[string]any) {
	if s.Host.PatchPreferences != nil {
		s.Host.PatchPreferences(hub, patch)
	}
}

func (s *State) NotifyProjectChanged(msg string, isErr bool) {
	if s.Host.NotifyProjectChanged != nil {
		s.Host.NotifyProjectChanged(msg, isErr)
	}
}

func (s *State) SyncPrefs(p gateway.UserPreferences) {
	s.State.SyncPrefs(p)
}

func (s *State) resetModules(hub *session.Hub) {
	for _, m := range s.modules {
		if m.OnReset != nil {
			m.OnReset(hub)
		}
	}
}

func (s *State) OpenPage(hub *session.Hub) {
	s.ScopeCwd.Set("")
	s.ScopeMenuOpen.Set(false)
	s.ScopeSearch.Set("")
	s.Open.Set(true)
	s.resetModules(hub)
	tab := s.Tab.Peek()
	if tab == tabProjects {
		tab = tabGeneral
	}
	s.LoadTab(hub, tab)
}

func (s *State) OpenProjectPage(hub *session.Hub, cwd string) {
	s.ScopeCwd.Set(strings.TrimSpace(cwd))
	s.ScopeMenuOpen.Set(false)
	s.ScopeSearch.Set("")
	s.Open.Set(true)
	s.resetModules(hub)
	s.LoadTab(hub, tabProjects)
}

func (s *State) OpenArchivePage(hub *session.Hub, projectDir string) {
	s.resetModules(hub)
	s.archive.Show(projectDir)
	s.LoadTab(hub, tabArchive)
	s.Open.Set(true)
}

func (s *State) SyncSessions(hub *session.Hub) {
	if s.Open.Peek() && s.Tab.Peek() == tabArchive {
		s.archive.Sync(hub)
	}
}

func (s *State) SelectScope(hub *session.Hub, cwd string) {
	s.ScopeCwd.Set(strings.TrimSpace(cwd))
	s.ScopeMenuOpen.Set(false)
	s.ScopeSearch.Set("")
	s.resetModules(hub)
	s.LoadTab(hub, s.Tab.Peek())
}

func (s *State) LoadTab(hub *session.Hub, tab int) {
	s.loadTab(hub, tab, false)
}

func (s *State) loadTab(hub *session.Hub, tab int, quiet bool) {
	s.Tab.Set(tab)
	s.ScopeMenuOpen.Set(false)
	if !quiet {
		shared.ClearReveal()
		s.LoadError.Set("")
	}
	for _, m := range s.modules {
		if m.OnLeave != nil {
			m.OnLeave(hub, quiet)
		}
	}
	if !quiet {
		s.CancelLoad()
	}
	mod := tabModuleAt(s.modules, tab)
	if mod == nil {
		return
	}
	if mod.OnEnter != nil {
		mod.OnEnter(hub, quiet)
	}
	if mod.Load != nil {
		mod.Load(hub, s.Scope(hub), quiet)
	}
}
