package extensions

import (
	"context"
	"net/http"
	"net/url"
	"path/filepath"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

type SkillsUIState struct {
	SelectedPath  *ui.Signal[string]
	listEnter     bool
	DetailLoading *ui.Signal[bool]
	DetailError   *ui.Signal[string]
	DetailRev     *ui.Signal[uint64]
	Detail        *gateway.SkillFilePayload

	SelectedFile *ui.Signal[string]
	FileLoading  *ui.Signal[bool]
	FileError    *ui.Signal[string]
	FileContent  *gateway.FileTextResponse
	FileRev      *ui.Signal[uint64]
	MdSource     *ui.Signal[bool]

	mu        sync.Mutex
	detailSeq int
	fileSeq   int
	ed        shared.DocEditorCache
}

func newSkillsUIState() *SkillsUIState {
	return &SkillsUIState{
		SelectedPath:  ui.NewSignal(""),
		DetailLoading: ui.NewSignal(false),
		DetailError:   ui.NewSignal(""),
		DetailRev:     ui.NewSignal(uint64(0)),
		SelectedFile:  ui.NewSignal(""),
		FileLoading:   ui.NewSignal(false),
		FileError:     ui.NewSignal(""),
		FileRev:       ui.NewSignal(uint64(0)),
		MdSource:      ui.NewSignal(false),
	}
}

func (s *SkillsUIState) resetDetail() { s.clearDetail(false) }

func (s *SkillsUIState) backToList() { s.clearDetail(true) }

func (s *SkillsUIState) clearDetail(animateList bool) {
	s.listEnter = animateList
	s.SelectedPath.Set("")
	s.DetailLoading.Set(false)
	s.DetailError.Set("")
	s.Detail = nil
	s.SelectedFile.Set("")
	s.FileLoading.Set(false)
	s.FileError.Set("")
	s.FileContent = nil
	s.MdSource.Set(false)
	s.mu.Lock()
	s.detailSeq++
	s.fileSeq++
	s.mu.Unlock()
	s.ed.Reset()
	s.DetailRev.Update(func(v uint64) uint64 { return v + 1 })
	s.FileRev.Update(func(v uint64) uint64 { return v + 1 })
}

func findSkillItem(view gateway.SkillScopePayload, filePath string) (gateway.SkillItem, bool, bool) {
	for _, item := range view.Skills {
		if item.FilePath == filePath {
			return item, true, true
		}
	}
	for _, item := range view.Inherited {
		if item.FilePath == filePath {
			return item, true, false
		}
	}
	return gateway.SkillItem{}, false, false
}

func openSkillDetail(st *State, hub *session.Hub, item gateway.SkillItem) {
	sui := st.SkillsUI
	if sui == nil {
		return
	}
	sui.SelectedPath.Set(item.FilePath)
	sui.DetailLoading.Set(true)
	sui.DetailError.Set("")
	sui.Detail = nil
	sui.SelectedFile.Set("")
	sui.FileLoading.Set(false)
	sui.FileError.Set("")
	sui.FileContent = nil
	sui.MdSource.Set(false)
	sui.mu.Lock()
	sui.detailSeq++
	seq := sui.detailSeq
	sui.fileSeq++
	sui.mu.Unlock()
	sui.ed.Reset()
	sui.DetailRev.Update(func(v uint64) uint64 { return v + 1 })
	sui.FileRev.Update(func(v uint64) uint64 { return v + 1 })
	if hub.Client == nil {
		sui.DetailLoading.Set(false)
		return
	}
	q := url.Values{"scope": {st.Scope(hub)}, "path": {item.FilePath}}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		var resp gateway.SkillFilePayload
		err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/skill-settings/file?"+q.Encode(), nil, &resp)
		hub.RunUI(func() {
			sui.mu.Lock()
			stale := seq != sui.detailSeq || sui.SelectedPath.Peek() != item.FilePath
			sui.mu.Unlock()
			if stale {
				return
			}
			sui.DetailLoading.Set(false)
			if err != nil {
				sui.DetailError.Set(err.Error())
				sui.DetailRev.Update(func(v uint64) uint64 { return v + 1 })
				return
			}
			sui.Detail = &resp
			sui.DetailRev.Update(func(v uint64) uint64 { return v + 1 })
		})
	}()
}

func selectSkillFile(st *State, hub *session.Hub, item gateway.SkillItem, file string) {
	sui := st.SkillsUI
	if sui == nil {
		return
	}
	sui.SelectedFile.Set(file)
	sui.MdSource.Set(false)
	sui.FileError.Set("")
	sui.mu.Lock()
	sui.fileSeq++
	seq := sui.fileSeq
	sui.mu.Unlock()
	if file == "" {
		sui.FileLoading.Set(false)
		sui.FileContent = nil
		sui.FileRev.Update(func(v uint64) uint64 { return v + 1 })
		return
	}
	sui.FileLoading.Set(true)
	sui.FileContent = nil
	sui.ed.Reset()
	sui.FileRev.Update(func(v uint64) uint64 { return v + 1 })
	if hub.Client == nil {
		sui.FileLoading.Set(false)
		return
	}
	q := url.Values{"scope": {st.Scope(hub)}, "path": {item.FilePath}, "file": {file}}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		var resp gateway.FileTextResponse
		err := hub.Client.DoJSON(ctx, http.MethodGet, "/api/v1/platform/skill-settings/asset?"+q.Encode(), nil, &resp)
		hub.RunUI(func() {
			sui.mu.Lock()
			stale := seq != sui.fileSeq || sui.SelectedPath.Peek() != item.FilePath || sui.SelectedFile.Peek() != file
			sui.mu.Unlock()
			if stale {
				return
			}
			sui.FileLoading.Set(false)
			if err != nil {
				sui.FileContent = nil
				sui.FileError.Set(err.Error())
				sui.FileRev.Update(func(v uint64) uint64 { return v + 1 })
				return
			}
			sui.FileContent = &resp
			sui.FileRev.Update(func(v uint64) uint64 { return v + 1 })
		})
	}()
}

func skillMainFileLabel(item gateway.SkillItem) string {
	return filepath.Base(item.FilePath)
}
