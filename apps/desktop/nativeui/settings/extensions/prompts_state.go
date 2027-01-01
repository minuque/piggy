package extensions

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

type PromptsUIState struct {
	Query        *ui.Signal[string]
	SelectedPath *ui.Signal[string]
	NewOpen      *ui.Signal[bool]
	NewName      *ui.Signal[string]
	NewError     *ui.Signal[string]
	Creating     *ui.Signal[bool]
	createSeq    int
	listEnter    bool
	MdSource     *ui.Signal[bool]
	ed           shared.DocEditorCache
}

func newPromptsUIState() *PromptsUIState {
	return &PromptsUIState{
		Query:        ui.NewSignal(""),
		SelectedPath: ui.NewSignal(""),
		NewOpen:      ui.NewSignal(false),
		NewName:      ui.NewSignal(""),
		NewError:     ui.NewSignal(""),
		Creating:     ui.NewSignal(false),
		MdSource:     ui.NewSignal(false),
	}
}

func (p *PromptsUIState) resetDetail() { p.clearDetail(false) }

func (p *PromptsUIState) backToList() { p.clearDetail(true) }

func (p *PromptsUIState) openNew() {
	p.resetNew()
	p.NewOpen.Set(true)
}

func (p *PromptsUIState) closeNew() {
	p.resetNew()
	p.NewOpen.Set(false)
}

func (p *PromptsUIState) resetNew() {
	p.createSeq++
	p.Creating.Set(false)
	p.NewName.Set("")
	p.NewError.Set("")
}

func (p *PromptsUIState) clearDetail(animateList bool) {
	p.closeNew()
	p.listEnter = animateList
	p.SelectedPath.Set("")
	p.MdSource.Set(false)
	p.ed.Reset()
}

func (p *PromptsUIState) openDetail(path string) {
	p.MdSource.Set(false)
	p.ed.Reset()
	p.SelectedPath.Set(path)
}

func loadPromptFile(st *State, hub *session.Hub, path string) *ui.Async[gateway.PromptFilePayload] {
	client := hub.Client
	q := url.Values{"scope": {st.Scope(hub)}, "path": {path}}
	return ui.NewAsync(nil, func(ctx context.Context, _ struct{}) (gateway.PromptFilePayload, error) {
		ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
		defer cancel()
		var resp gateway.PromptFilePayload
		err := client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/prompt-settings/file?"+q.Encode(), nil, &resp)
		return resp, err
	})
}
