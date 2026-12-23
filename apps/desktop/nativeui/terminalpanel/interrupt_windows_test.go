package terminalpanel

import (
	"os"
	"strings"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestCtrlCInterruptsTheForegroundProgram(t *testing.T) {
	if err := ignoreInterrupts(true); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ignoreInterrupts(false) })
	cwd := os.TempDir()
	st := NewState()
	st.Actions.RunUI = func(func()) {}
	t.Cleanup(st.CloseAll)
	call := func(call gateway.HostCall) *gateway.HostCallResult {
		t.Helper()
		call.SessionID = "s"
		call.TimeoutMs = 20_000
		res := st.HandleHostRequest(gateway.HostRequest{ID: "r", Call: call})
		if !res.OK {
			t.Fatalf("%s failed: %+v", call.Op, res.Error)
		}
		return res.Result
	}
	for _, key := range []string{"C-c", "ctrl+c"} {
		opened := call(gateway.HostCall{Op: "terminal.open", Cwd: cwd, Command: "ping.exe -t 127.0.0.1", Match: "TTL="})
		ended := call(gateway.HostCall{Op: "terminal.send", TerminalID: opened.Terminal.ID, Keys: []string{key}, Wait: waitExit})
		if ended.Terminal.Status != "exited" {
			t.Fatalf("%s left the program running: %+v", key, ended.Terminal)
		}
	}
	shell := call(gateway.HostCall{Op: "terminal.open", Cwd: cwd, Match: `>\s*$`}).Terminal.ID
	call(gateway.HostCall{Op: "terminal.send", TerminalID: shell, Data: "ping.exe -t 127.0.0.1", Enter: true, Match: "TTL="})
	call(gateway.HostCall{Op: "terminal.send", TerminalID: shell, Keys: []string{"C-c"}, Match: `>\s*$`})
	back := call(gateway.HostCall{Op: "terminal.send", TerminalID: shell, Data: "echo ('still ' + 'here')", Enter: true, Match: "still here"})
	if back.Terminal.Status != "running" || !strings.Contains(*back.Output, "still here") {
		t.Fatalf("the shell did not survive the interrupt: %+v", back.Terminal)
	}
}
