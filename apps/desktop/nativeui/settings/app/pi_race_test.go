package app

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

type heldCall struct {
	path  string
	body  map[string]any
	reply chan heldReply
}

type heldReply struct {
	value any
	err   error
}

type heldClient struct {
	gateway.GatewayClient
	calls chan heldCall
}

func (c *heldClient) DoJSON(_ context.Context, _, path string, body, out any) error {
	sent, _ := body.(map[string]any)
	call := heldCall{path: path, body: sent, reply: make(chan heldReply)}
	c.calls <- call
	r := <-call.reply
	if r.err != nil || out == nil {
		return r.err
	}
	raw, err := json.Marshal(r.value)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

type held struct {
	t      *testing.T
	st     *State
	hub    *session.Hub
	client *heldClient
	posted chan func()
}

func newHeld(t *testing.T) *held {
	client := &heldClient{calls: make(chan heldCall, 8)}
	posted := make(chan func(), 8)
	hub := &session.Hub{Client: client, Hooks: session.HubHooks{RunUI: func(fn func()) { posted <- fn }}}
	st := NewState(shared.NewHost(gateway.UserPreferences{}), gateway.UserPreferences{})
	return &held{t: t, st: st, hub: hub, client: client, posted: posted}
}

func (h *held) next() heldCall {
	h.t.Helper()
	select {
	case c := <-h.client.calls:
		return c
	case <-time.After(2 * time.Second):
		h.t.Fatal("没有发出请求")
		return heldCall{}
	}
}

func (h *held) finish(c heldCall, value any, err error) {
	h.t.Helper()
	c.reply <- heldReply{value, err}
	select {
	case fn := <-h.posted:
		fn()
	case <-time.After(2 * time.Second):
		h.t.Fatal("请求没有回到界面线程")
	}
}

func (h *held) quiet() {
	h.t.Helper()
	select {
	case c := <-h.client.calls:
		h.t.Fatalf("不该再发请求: %v %v", c.path, c.body)
	case <-time.After(100 * time.Millisecond):
	}
}

func (h *held) typeAndCommit(p *piStore, key, text string) {
	p.draft(key).Text.Set(text)
	h.st.commitPiField(h.hub, p, key)
}

var errHeld = errors.New("offline")

func TestResubmittingAnEarlierValueKeepsTheLastInput(t *testing.T) {
	h := newHeld(t)
	p := h.st.globalPi
	for _, v := range []string{"http://a", "http://b", "http://a"} {
		h.typeAndCommit(p, fieldProxy, v)
	}
	h.finish(h.next(), gateway.PiSettingsPayload{HTTPProxy: "http://a"}, nil)
	h.finish(h.next(), gateway.PiSettingsPayload{HTTPProxy: "http://b"}, nil)
	if got := p.draft(fieldProxy).Text.Peek(); got != "http://a" {
		t.Fatalf("中间值盖回了输入框: %q", got)
	}
	h.finish(h.next(), nil, errHeld)
	if d := p.draft(fieldProxy); d.Text.Peek() != "http://a" || !d.dirty() {
		t.Fatalf("第三次失败要留住输入: %q", d.Text.Peek())
	}
}

func TestInvalidNumberLeavesInFlightSaveAlone(t *testing.T) {
	h := newHeld(t)
	p := h.st.globalPi
	h.typeAndCommit(p, fieldReserve, "100")
	h.typeAndCommit(p, fieldReserve, "abc")
	h.typeAndCommit(p, fieldReserve, "100")
	sent := gateway.PiSettingsPayload{}
	sent.Compaction.ReserveTokens = 100
	h.finish(h.next(), sent, nil)
	h.quiet()
}

func TestOlderSaveDoesNotShowSavedOverNewInput(t *testing.T) {
	h := newHeld(t)
	p := h.st.globalPi
	h.typeAndCommit(p, fieldProxy, "http://a")
	p.draft(fieldProxy).Text.Set("http://typing")
	h.finish(h.next(), gateway.PiSettingsPayload{HTTPProxy: "http://a"}, nil)
	if p.draft(fieldProxy).Saved.Peek() {
		t.Fatal("输入框里已经是新内容，不能显示已保存")
	}
}

func TestDisconnectWhileQueuedFailsQuietly(t *testing.T) {
	h := newHeld(t)
	p := h.st.globalPi
	h.typeAndCommit(p, fieldProxy, "http://a")
	h.typeAndCommit(p, fieldShellPath, "zsh")
	h.st.SetSkillCommands(h.hub, false)
	h.st.SetSkillCommands(h.hub, true)
	first, second := h.next(), h.next()
	h.st.SaveProjectInstruction(h.hub, "alpha", "agents", "v1")
	third := h.next()
	h.st.SaveProjectInstruction(h.hub, "alpha", "agents", "v2")
	h.hub.Client = nil
	for _, c := range []heldCall{first, second, third} {
		h.finish(c, gateway.PiSettingsPayload{}, nil)
	}
	h.quiet()
	if p.queue.busy || h.st.skillQueue.busy || p.writes.pending != 0 || h.st.skillWrites.pending != 0 || h.st.instructionGate("alpha").pending != 0 {
		t.Fatal("断线后队列要收尾")
	}
	if d := p.draft(fieldShellPath); d.Text.Peek() != "zsh" || !d.dirty() {
		t.Fatal("没发出去的草稿要留着")
	}
}

func TestRestoreAndResetDropStaleDrafts(t *testing.T) {
	cases := map[string]func(h *held) *piStore{
		"恢复单项": func(h *held) *piStore {
			p := h.st.projectStore("alpha")
			p.draft(fieldShellPath).Text.Set("zsh")
			h.st.resetPi(h.hub, p, map[string]any{"shellPath": nil})
			return p
		},
		"全部恢复跟随": func(h *held) *piStore {
			p := h.st.projectStore("alpha")
			p.draft(fieldShellPath).Text.Set("zsh")
			h.st.resetPi(h.hub, p, followAllPatch())
			return p
		},
		"恢复本页默认": func(h *held) *piStore {
			p := h.st.globalPi
			p.draft(fieldShellPath).Text.Set("zsh")
			resetCore(h.st, h.hub)
			return p
		},
	}
	for name, run := range cases {
		t.Run(name, func(t *testing.T) {
			for _, c := range []struct {
				after string
				err   error
				want  string
			}{{"", nil, ""}, {"fish", nil, "fish"}, {"", errHeld, "zsh"}} {
				h := newHeld(t)
				p := run(h)
				d := p.draft(fieldShellPath)
				if c.after != "" {
					d.Text.Set(c.after)
				}
				calls := 1
				if name == "恢复本页默认" {
					calls = 2
				}
				for range calls {
					call := h.next()
					var err error
					if call.path == "/api/v1/platform/pi-settings" {
						err = c.err
					}
					h.finish(call, gateway.PiSettingsPayload{}, err)
				}
				if d.Text.Peek() != c.want {
					t.Fatalf("after=%q err=%v: 草稿 = %q, 应为 %q", c.after, c.err, d.Text.Peek(), c.want)
				}
			}
		})
	}
}

func instructions(content string) []gateway.ProjectInstructionFile {
	return []gateway.ProjectInstructionFile{{ID: "agents", Name: "AGENTS.md", Content: content}}
}

func TestInstructionSavesRunInOrder(t *testing.T) {
	h := newHeld(t)
	h.st.beginInstructionLoad("alpha")(instructions("v0"))
	h.st.SaveProjectInstruction(h.hub, "alpha", "agents", "v1")
	h.st.SaveProjectInstruction(h.hub, "alpha", "agents", "v2")
	first := h.next()
	h.quiet()
	h.finish(first, instructions("v1")[0], nil)
	h.finish(h.next(), instructions("v2")[0], nil)
	if got := h.st.instructionDraft("alpha", instructions("")[0]).Base.Peek(); got != "v2" {
		t.Fatalf("base = %q", got)
	}
}

func TestPendingInstructionSaveDoesNotBlankOtherProjects(t *testing.T) {
	h := newHeld(t)
	h.st.beginInstructionLoad("alpha")(instructions("a0"))
	h.st.SaveProjectInstruction(h.hub, "alpha", "agents", "a1")
	h.st.beginInstructionLoad("beta")(instructions("b0"))
	if h.st.instructionCwd != "beta" || h.st.instructionDraft("beta", instructions("")[0]).Text.Peek() != "b0" {
		t.Fatal("别的项目在保存时，本项目的指令文件也要显示")
	}
	stale := h.st.beginInstructionLoad("alpha")
	stale(instructions("a0"))
	if h.st.instructionCwd != "alpha" {
		t.Fatal("保存中的项目切回来也要显示")
	}
	h.finish(h.next(), instructions("a1")[0], nil)
	stale(instructions("a0"))
	if got := h.st.instructionDraft("alpha", instructions("")[0]).Base.Peek(); got != "a1" {
		t.Fatalf("过期读取回滚了内容: %q", got)
	}
}

func TestFailedHideThinkingRollsBackRuntime(t *testing.T) {
	h := newHeld(t)
	h.st.setHideThinking(h.hub, true)
	if !h.hub.HideThinkingBlock {
		t.Fatal("开关要立即生效")
	}
	h.finish(h.next(), nil, errHeld)
	if h.hub.HideThinkingBlock {
		t.Fatal("保存失败要回滚")
	}
}

func TestIdleTimeoutRejectsNonFiniteNumbers(t *testing.T) {
	for _, v := range []string{"NaN", "Inf", "-Inf", "+Inf"} {
		if _, ok := piFields[fieldIdleTimeout].patch(v); ok {
			t.Fatalf("%s 不能发给网关", v)
		}
	}
}
