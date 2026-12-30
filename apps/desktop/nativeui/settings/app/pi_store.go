package app

import (
	"context"
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

const (
	globalScope     = "global"
	savedMarkPeriod = 2 * time.Second
)

type serialQueue struct {
	jobs []func(done func())
	busy bool
}

func (q *serialQueue) push(job func(done func())) {
	q.jobs = append(q.jobs, job)
	if !q.busy {
		q.next()
	}
}

func (q *serialQueue) next() {
	if len(q.jobs) == 0 {
		q.busy = false
		return
	}
	job := q.jobs[0]
	q.jobs = q.jobs[1:]
	q.busy = true
	job(q.next)
}

type writeGate struct {
	revision int
	pending  int
}

func (g *writeGate) start() {
	g.pending++
	g.revision++
}

func (g *writeGate) finish() {
	g.pending--
	g.revision++
}

func (g *writeGate) mark() func() bool {
	revision := g.revision
	return func() bool { return g.pending == 0 && g.revision == revision }
}

type piStore struct {
	scope  string
	Data   gateway.PiSettingsPayload
	drafts map[string]*piDraft
	queue  serialQueue
	writes writeGate
}

func newPiStore(scope string) *piStore {
	return &piStore{scope: scope, drafts: map[string]*piDraft{}}
}

func (p *piStore) read(key string) string {
	return piFields[key].read(p.Data, p.scope != globalScope)
}

func (p *piStore) draft(key string) *piDraft {
	d, ok := p.drafts[key]
	if !ok {
		d = newPiDraft(p.read(key))
		p.drafts[key] = d
	}
	return d
}

func (p *piStore) apply(data gateway.PiSettingsPayload) {
	p.Data = data
	for key, d := range p.drafts {
		d.load(p.read(key))
	}
}

func (p *piStore) beginLoad() func(gateway.PiSettingsPayload) {
	fresh := p.writes.mark()
	return func(data gateway.PiSettingsPayload) {
		if fresh() {
			p.apply(data)
		}
	}
}

func (s *State) projectStore(scope string) *piStore {
	p, ok := s.projectStores[scope]
	if !ok {
		p = newPiStore(scope)
		s.projectStores[scope] = p
	}
	return p
}

type patchBuilder func(gateway.PiSettingsPayload) map[string]any

func fixedPatch(patch map[string]any) patchBuilder {
	return func(gateway.PiSettingsPayload) map[string]any { return patch }
}

func (s *State) patchPi(hub *session.Hub, p *piStore, build patchBuilder, done func(ok bool)) {
	if hub.Client == nil {
		if done != nil {
			done(false)
		}
		return
	}
	p.writes.start()
	p.queue.push(func(next func()) {
		body := map[string]any{}
		maps.Copy(body, build(p.Data))
		if p.scope != globalScope {
			body["scope"] = p.scope
		}
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			var resp gateway.PiSettingsPayload
			err := hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/pi-settings", body, &resp)
			hub.RunUI(func() {
				p.writes.finish()
				if err != nil {
					s.Toast("settings-pi", "error", locales.SettingsSavePiFailed(err.Error()), "")
				} else {
					p.apply(resp)
					if p.scope == globalScope {
						hub.SetHideThinkingBlock(resp.HideThinkingBlock)
					}
				}
				if done != nil {
					done(err == nil)
				}
				s.BumpData()
				next()
			})
		}()
	})
}

func (s *State) PatchPiSettings(hub *session.Hub, patch map[string]any) {
	s.patchPi(hub, s.globalPi, fixedPatch(patch), nil)
}

func (s *State) commitPiField(hub *session.Hub, p *piStore, key string) {
	d := p.draft(key)
	value, changed := d.submit()
	if !changed {
		return
	}
	patch, valid := piFields[key].patch(value)
	if !valid {
		d.done(value, false)
		s.Toast("settings-pi", "error", locales.PiInvalidNumber(), "")
		return
	}
	s.patchPi(hub, p, fixedPatch(patch), func(ok bool) {
		if d.done(value, ok) {
			flashSaved(hub, d)
		}
	})
}

func (s *State) flushPiDrafts(hub *session.Hub, p *piStore) {
	for _, key := range slices.Sorted(maps.Keys(p.drafts)) {
		s.commitPiField(hub, p, key)
	}
}

func flashSaved(hub *session.Hub, d *piDraft) {
	d.savedSeq++
	seq := d.savedSeq
	d.Saved.Set(true)
	time.AfterFunc(savedMarkPeriod, func() {
		hub.RunUI(func() {
			if d.savedSeq == seq {
				d.Saved.Set(false)
			}
		})
	})
}

func (s *State) SetSkillCommands(hub *session.Hub, enabled bool) {
	if hub.Client == nil {
		return
	}
	s.skillWrites.start()
	s.skillQueue.push(func(next func()) {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			err := hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/skill-settings/config",
				map[string]any{"scope": globalScope, "enableSkillCommands": enabled}, nil)
			hub.RunUI(func() {
				s.skillWrites.finish()
				if err != nil {
					s.Toast("settings-pi", "error", locales.SettingsSavePiFailed(err.Error()), "")
				} else {
					s.SkillCommands = enabled
				}
				s.BumpData()
				next()
			})
		}()
	})
}
