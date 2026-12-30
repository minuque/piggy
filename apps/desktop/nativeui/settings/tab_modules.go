package settings

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/app"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/archive"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/extensions"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/mcp"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/providers"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

func buildTabModules(s *State) []shared.TabModule {
	return []shared.TabModule{
		app.GeneralModule(s.Host, s.State),
		app.AppearanceModule(s.Host, s.State),
		app.NotificationsModule(s.Host, s.State),
		app.KeybindingsModule(s.Host, s.State),
		providers.Module(s.Host, s.providers),
		app.CoreModule(s.Host, s.State),
		extensions.ExtensionsModule(s.Host, s.extensions),
		mcp.Module(s.Host, s.mcp),
		extensions.SkillsModule(s.Host, s.extensions),
		extensions.PromptsModule(s.Host, s.extensions),
		app.ProjectsModule(s.Host, s.State),
		archive.Module(s.Host, s.archive),
	}
}
