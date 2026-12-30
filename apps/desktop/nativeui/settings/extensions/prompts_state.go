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
	Query         *ui.Signal[string]
	SelectedPath  *ui.Signal[string]
	NewOpen       *ui.Signal[bool]
	NewName       *ui.Signal[string]
	NewError      *ui.Signal[string]
	Creating      *ui.Signal[bool]
	createSeq     int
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
		Query:         ui.NewSignal(""),
		SelectedPath:  ui.NewSignal(""),
		NewOpen:       ui.NewSignal(false),
		NewName:       ui.NewSignal(""),
		NewError:      ui.NewSignal(""),
		Creating:      ui.NewSignal(false),
		DetailLoading: ui.NewSignal(false),
		DetailError:   ui.NewSignal(""),
		DetailRev:     ui.NewSignal(uint64(0)),
		MdSource:      ui.NewSignal(false),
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

func openPromptDetail(st *State, hub *session.Hub, path string) {
	pui := st.PromptsUI
	if pui == nil {
		return
	}
	pui.SelectedPath.Set(path)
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
	q := url.Values{"scope": {st.Scope(hub)}, "path": {path}}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		var resp gateway.PromptFilePayload
		err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/prompt-settings/file?"+q.Encode(), nil, &resp)
		hub.RunUI(func() {
			pui.mu.Lock()
			stale := seq != pui.detailSeq || pui.SelectedPath.Peek() != path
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
