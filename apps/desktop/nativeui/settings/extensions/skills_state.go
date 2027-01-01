package extensions

import (
	"context"
	"net/url"
	"path/filepath"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

type SkillsUIState struct {
	Query        *ui.Signal[string]
	SelectedPath *ui.Signal[string]
	listEnter    bool
	SelectedFile *ui.Signal[string]
	MdSource     *ui.Signal[bool]
	ed           shared.DocEditorCache
}

type skillAsset struct {
	file    string
	content gateway.FileTextResponse
	err     string
}

func newSkillsUIState() *SkillsUIState {
	return &SkillsUIState{
		Query:        ui.NewSignal(""),
		SelectedPath: ui.NewSignal(""),
		SelectedFile: ui.NewSignal(""),
		MdSource:     ui.NewSignal(false),
	}
}

func (s *SkillsUIState) resetDetail() { s.clearDetail(false) }

func (s *SkillsUIState) backToList() { s.clearDetail(true) }

func (s *SkillsUIState) clearDetail(animateList bool) {
	s.listEnter = animateList
	s.openDetail("")
}

func (s *SkillsUIState) openDetail(path string) {
	s.selectFile("")
	s.SelectedPath.Set(path)
}

func (s *SkillsUIState) selectFile(file string) {
	s.MdSource.Set(false)
	s.ed.Reset()
	s.SelectedFile.Set(file)
}

func loadSkillFile(st *State, hub *session.Hub, path string) *ui.Async[gateway.SkillFilePayload] {
	client := hub.Client
	q := url.Values{"scope": {st.Scope(hub)}, "path": {path}}
	return ui.NewAsync(nil, func(ctx context.Context, _ struct{}) (gateway.SkillFilePayload, error) {
		return fetchDetail[gateway.SkillFilePayload](ctx, client, "/api/v1/platform/skill-settings/file?"+q.Encode())
	})
}

func loadSkillAsset(st *State, hub *session.Hub, path string) *ui.Async[skillAsset] {
	client := hub.Client
	scope := st.Scope(hub)
	return ui.NewAsync(st.SkillsUI.SelectedFile.Get, func(ctx context.Context, file string) (skillAsset, error) {
		if file == "" {
			return skillAsset{}, nil
		}
		q := url.Values{"scope": {scope}, "path": {path}, "file": {file}}
		content, err := fetchDetail[gateway.FileTextResponse](ctx, client, "/api/v1/platform/skill-settings/asset?"+q.Encode())
		if err != nil {
			return skillAsset{file: file, err: err.Error()}, nil
		}
		return skillAsset{file: file, content: content}, nil
	})
}

func skillMainFileLabel(path string) string {
	return filepath.Base(path)
}
