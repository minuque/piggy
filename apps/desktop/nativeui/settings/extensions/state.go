package extensions

import (
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

type Actions = shared.Actions
type ModelPickerBinding = shared.ModelPickerBinding

type State struct {
	*shared.Host
	Extensions   gateway.ExtensionScopePayload
	ExtensionsUI *ExtensionsUIState
	Skills       gateway.SkillScopePayload
	SkillsUI     *SkillsUIState
	Prompts      gateway.PromptScopePayload
	PromptsUI    *PromptsUIState
}

func NewState() *State {
	return &State{
		ExtensionsUI: newExtensionsUIState(),
		SkillsUI:     newSkillsUIState(),
		PromptsUI:    newPromptsUIState(),
	}
}
