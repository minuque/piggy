package providers

import (
	"slices"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

const (
	rowDefaultModel = "models-default"
	rowAPIKey       = "models-api-key"
	rowBaseURL      = "models-base-url"
)

func hasKeyRow(p *UIState, prov gateway.ProviderItem) bool {
	return prov.Kind != "custom" && prov.Capabilities.APIKey && effectiveAuthMethod(p, prov) == "apiKey"
}

func hasRevealRow(p *UIState, prov gateway.ProviderItem, key string) bool {
	if key == rowBaseURL {
		return prov.Kind == "custom"
	}
	return hasKeyRow(p, prov)
}

func routeReveal(st *State, hub *session.Hub, key string) {
	pui := st.UI
	if key == rowDefaultModel {
		if pui.Creating.Peek() {
			pui.DefaultInHeader.Set(true)
		}
		return
	}
	if key != rowAPIKey && key != rowBaseURL || pui.Creating.Peek() {
		return
	}
	current := findProviderByID(st.Providers, pui.SelectedID.Peek())
	if current == nil && len(st.Providers) > 0 {
		current = &st.Providers[0]
	}
	editing := current != nil && current.Kind == "custom" && pui.EditingID.Peek() == current.ID
	visible := editing || current != nil && hasRevealRow(pui, *current, key)
	inParams := pui.ParamsModelID.Peek() != ""
	if visible && !inParams {
		return
	}
	show := func() {
		if visible {
			return
		}
		i := slices.IndexFunc(st.Providers, func(p gateway.ProviderItem) bool { return hasRevealRow(pui, p, key) })
		if i < 0 {
			openCreateForm(st, hub)
			return
		}
		selectProvider(st, hub, st.Providers[i].ID)
	}
	if pui.ParamsDraft != nil && pui.ParamsDraft.dirty() {
		pui.leaveParams(func() {
			show()
			shared.Reveal(key)
		})
		return
	}
	pui.leaveParams(show)
}
