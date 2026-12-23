package terminalpanel

import (
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

type frame struct {
	at  time.Duration
	obs observation
}

func playback(frames ...frame) func() observation {
	start := time.Now()
	return func() observation {
		var cur observation
		for _, f := range frames {
			if time.Since(start) >= f.at {
				cur = f.obs
			}
		}
		return cur
	}
}

func TestWaitRun(t *testing.T) {
	text := func(s string) observation { return observation{text: s} }
	cases := []struct {
		name     string
		call     gateway.HostCall
		from     string
		frames   []frame
		waited   string
		text     string
		min, max time.Duration
	}{
		{
			name:   "输出停下后返回",
			frames: []frame{{600 * time.Millisecond, text("a")}, {900 * time.Millisecond, text("ab")}},
			waited: waitQuiet, text: "ab", min: 1300 * time.Millisecond, max: 1500 * time.Millisecond,
		},
		{
			name:   "一直没有输出时等满宽限",
			waited: waitQuiet, min: openGrace, max: openGrace + 100*time.Millisecond,
		},
		{
			name:   "等退出",
			call:   gateway.HostCall{Wait: waitExit},
			frames: []frame{{0, text("a")}, {2 * time.Second, observation{text: "done", exited: true}}},
			waited: waitExit, text: "done", min: 2 * time.Second, max: 2100 * time.Millisecond,
		},
		{
			name:   "静默等待遇到退出立即返回",
			frames: []frame{{100 * time.Millisecond, observation{text: "x", exited: true}}},
			waited: waitExit, text: "x", max: 200 * time.Millisecond,
		},
		{
			name:   "只匹配起点之后的输出",
			call:   gateway.HostCall{Match: "^READY$", IgnoreCase: true},
			from:   "ready",
			frames: []frame{{0, text("ready")}, {time.Second, text("ready\nready")}},
			waited: waitMatch, text: "ready\nready", min: time.Second, max: 1100 * time.Millisecond,
		},
		{
			name:   "等匹配时进程先退出",
			call:   gateway.HostCall{Match: "ready"},
			frames: []frame{{0, observation{text: "boom", exited: true}}},
			waited: waitExit, text: "boom", max: time.Millisecond,
		},
		{
			name:   "超时返回当前输出",
			call:   gateway.HostCall{Match: "never", TimeoutMs: 1500},
			frames: []frame{{0, text("busy")}},
			waited: waitTimeout, text: "busy", min: 1500 * time.Millisecond, max: 1600 * time.Millisecond,
		},
		{
			name:   "不等待",
			call:   gateway.HostCall{Wait: waitNone},
			frames: []frame{{0, text("now")}},
			waited: waitNone, text: "now", max: time.Millisecond,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				spec, err := parseWait(c.call, waitQuiet, openTimeout, openGrace)
				if err != nil {
					t.Fatal(err)
				}
				start := time.Now()
				seen, waited := spec.run(observation{}, cursorAt(c.from), playback(c.frames...))
				took := time.Since(start)
				if waited != c.waited || seen.text != c.text || took < c.min || took > c.max {
					t.Fatalf("got %s %q after %s", waited, seen.text, took)
				}
			})
		})
	}
}

func TestWaitEndsWhenTerminalCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		spec := waitSpec{mode: waitExit, timeout: time.Minute}
		seen, _ := spec.run(observation{}, readCursor{}, playback(frame{time.Second, observation{closed: true}}))
		if !seen.closed {
			t.Fatal("expected the wait to stop at close")
		}
	})
}

func TestParseWait(t *testing.T) {
	spec, err := parseWait(gateway.HostCall{TimeoutMs: 600_000}, waitNone, readTimeout, quietWindow)
	if err != nil || spec.timeout != maxTimeout || spec.mode != waitNone {
		t.Fatalf("got %+v, %v", spec, err)
	}
	for _, call := range []gateway.HostCall{{Match: "("}, {Wait: "forever"}} {
		if _, err := parseWait(call, waitQuiet, openTimeout, 0); err == nil {
			t.Fatalf("expected an error for %+v", call)
		}
	}
}

func TestAgentPaneLimit(t *testing.T) {
	st := NewState()
	for range agentPaneMax {
		st.panes["s"] = append(st.panes["s"], &Pane{ByAgent: true, Status: "running"})
	}
	open := gateway.HostRequest{ID: "1", Call: gateway.HostCall{Op: "terminal.open", SessionID: "s"}}
	resp := st.HandleHostRequest(open)
	if resp.OK || resp.Error.Code != "invalid_request" || !strings.Contains(resp.Error.Message, "8 running") {
		t.Fatalf("got %+v", resp)
	}
	st.panes["s"][0].Status = "exited"
	st.panes["s"][1].ByAgent = false
	if n := st.agentRunning("s"); n != agentPaneMax-2 {
		t.Fatalf("counted %d", n)
	}
}

func TestExitEventSkipsClosedPane(t *testing.T) {
	st := NewState()
	var events []gateway.HostEvent
	st.Actions.OnHostEvent = func(ev gateway.HostEvent) { events = append(events, ev) }
	for _, closed := range []bool{false, true} {
		pane := &Pane{ID: "t", ByAgent: true, closed: closed, stopScan: make(chan struct{})}
		st.handlePaneExit(pane, 1)
		if pane.Status != "exited" || *pane.ExitCode != 1 {
			t.Fatalf("got %+v", pane)
		}
	}
	if len(events) != 1 {
		t.Fatalf("got %d events", len(events))
	}
}
