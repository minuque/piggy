package app

import (
	"context"
	"net/http"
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

type piStore struct {
	scope  string
	Data   gateway.PiSettingsPayload
	drafts map[string]*piDraft
	queue  serialQueue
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

func (p *piStore) apply(scope string, data gateway.PiSettingsPayload) {
	reset := scope != p.scope
	p.scope, p.Data = scope, data
	for key, d := range p.drafts {
		d.load(p.read(key), reset)
	}
}

func (s *State) patchPi(hub *session.Hub, p *piStore, patch map[string]any, done func(ok bool)) {
	if hub.Client == nil {
		return
	}
	scope := p.scope
	body := make(map[string]any, len(patch)+1)
	for k, v := range patch {
		body[k] = v
	}
	if scope != globalScope {
		body["scope"] = scope
	}
	p.queue.push(func(next func()) {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			var resp gateway.PiSettingsPayload
			err := hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/pi-settings", body, &resp)
			hub.RunUI(func() {
				if err != nil {
					s.Toast("settings-pi", "error", locales.SettingsSavePiFailed(err.Error()), "")
				} else if p.scope == scope {
					p.apply(scope, resp)
					if scope == globalScope {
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
	s.patchPi(hub, s.globalPi, patch, nil)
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
	s.patchPi(hub, p, patch, func(ok bool) {
		if d.done(value, ok) {
			flashSaved(hub, d)
		}
	})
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
	s.skillQueue.push(func(next func()) {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			err := hub.Client.DoJSON(ctx, http.MethodPatch, "/api/v1/platform/skill-settings/config",
				map[string]any{"scope": globalScope, "enableSkillCommands": enabled}, nil)
			hub.RunUI(func() {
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
