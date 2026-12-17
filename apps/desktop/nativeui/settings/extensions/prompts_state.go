package extensions

import (
	"context"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

type PromptsUIState struct {
	SelectedPath  *ui.Signal[string]
	listEnter     bool
	DetailLoading *ui.Signal[bool]
	DetailError   *ui.Signal[string]
	DetailRev     *ui.Signal[uint64]
	Detail        *gateway.PromptFilePayload
	MdSource      *ui.Signal[bool]

	mu        sync.Mutex
	detailSeq int
	ed        shared.DocEditorCache
}

func newPromptsUIState() *PromptsUIState {
	return &PromptsUIState{
		SelectedPath:  ui.NewSignal(""),
		DetailLoading: ui.NewSignal(false),
		DetailError:   ui.NewSignal(""),
		DetailRev:     ui.NewSignal(uint64(0)),
		MdSource:      ui.NewSignal(false),
	}
}

func (p *PromptsUIState) resetDetail() { p.clearDetail(false) }

func (p *PromptsUIState) backToList() { p.clearDetail(true) }

func (p *PromptsUIState) clearDetail(animateList bool) {
	p.listEnter = animateList
	p.SelectedPath.Set("")
	p.DetailLoading.Set(false)
	p.DetailError.Set("")
	p.Detail = nil
	p.MdSource.Set(false)
	p.mu.Lock()
	p.detailSeq++
	p.mu.Unlock()
	p.ed.Reset()
	p.DetailRev.Update(func(v uint64) uint64 { return v + 1 })
}

func findPromptItem(view gateway.PromptScopePayload, filePath string) (gateway.PromptTemplateItem, bool, bool) {
	for _, item := range view.Prompts {
		if item.FilePath == filePath {
			return item, true, true
		}
	}
	for _, item := range view.Inherited {
		if item.FilePath == filePath {
			return item, true, false
		}
	}
	return gateway.PromptTemplateItem{}, false, false
}

func openPromptDetail(st *State, hub *session.Hub, item gateway.PromptTemplateItem) {
	pui := st.PromptsUI
	if pui == nil {
		return
	}
	pui.SelectedPath.Set(item.FilePath)
	pui.DetailLoading.Set(true)
	pui.DetailError.Set("")
	pui.Detail = nil
	pui.MdSource.Set(false)
	pui.mu.Lock()
	pui.detailSeq++
	seq := pui.detailSeq
	pui.mu.Unlock()
	pui.ed.Reset()
	pui.DetailRev.Update(func(v uint64) uint64 { return v + 1 })
	if hub.Client == nil {
		pui.DetailLoading.Set(false)
		return
	}
	q := url.Values{"scope": {st.Scope(hub)}, "path": {item.FilePath}}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		var resp gateway.PromptFilePayload
		err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/prompt-settings/file?"+q.Encode(), nil, &resp)
		hub.RunUI(func() {
			pui.mu.Lock()
			stale := seq != pui.detailSeq || pui.SelectedPath.Peek() != item.FilePath
			pui.mu.Unlock()
			if stale {
				return
			}
			pui.DetailLoading.Set(false)
			if err != nil {
				pui.DetailError.Set(err.Error())
				pui.DetailRev.Update(func(v uint64) uint64 { return v + 1 })
				return
			}
			pui.Detail = &resp
			pui.DetailRev.Update(func(v uint64) uint64 { return v + 1 })
		})
	}()
}
