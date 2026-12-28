package boardpanel

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

type fakeEngine struct {
	mu      sync.Mutex
	log     []string
	refuse  int
	answers map[string]any
	fail    map[string]error
	block   chan struct{}
}

func (e *fakeEngine) add(line string) {
	e.mu.Lock()
	e.log = append(e.log, line)
	e.mu.Unlock()
}

func (e *fakeEngine) lines() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return slices.Clone(e.log)
}

func (e *fakeEngine) EvalContext(_ context.Context, code string) (any, error) {
	code = strings.TrimPrefix(code, "window.piggyBoard.")
	e.add(code)
	method, _, _ := strings.Cut(code, "(")
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.answers[method], e.fail[method]
}

func (e *fakeEngine) SetMemoryTarget(target mygo.MemoryTarget) {
	if target == mygo.MemoryLow {
		e.add("low")
		return
	}
	e.add("normal")
}

func (e *fakeEngine) Suspend(done func(error)) {
	e.mu.Lock()
	refused := e.refuse > 0
	if refused {
		e.refuse--
	}
	block := e.block
	e.mu.Unlock()
	go func() {
		if block != nil {
			<-block
		}
		if refused {
			done(errors.New("the page shows"))
			return
		}
		e.add("suspend")
		done(nil)
	}()
}

func (e *fakeEngine) Resume() { e.add("resume") }

type fakeClient struct {
	mu       sync.Mutex
	elements string
	rev      string
	conflict bool
	calls    []string
	bodies   []any
}

func (c *fakeClient) DoJSON(_ context.Context, method, path string, body, out any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls = append(c.calls, method+" "+strings.TrimPrefix(path, "/api/v1/platform/boards/"))
	c.bodies = append(c.bodies, body)
	board := `{"sessionId":"s1","exists":true,"rev":"` + c.rev + `","elements":` + c.elements + `}`
	answer := `{"board":` + board + `}`
	switch {
	case strings.HasSuffix(path, "/summary"):
		answer = `{"summary":{"sessionId":"s1","elementCount":2}}`
	case strings.Contains(path, "/elements?"):
		answer = `{"elements":[{"id":"a","type":"rectangle","width":160,"height":80,"text":"客户端"},{"id":"e","type":"arrow","fromId":"a"}]}`
	case method == http.MethodPut && c.conflict:
		c.conflict = false
		answer = `{"status":"conflict","board":` + board + `}`
	case method == http.MethodPut:
		answer = `{"status":"saved","board":{"rev":"r2"}}`
	}
	return json.Unmarshal([]byte(answer), out)
}

func (c *fakeClient) StreamSSE(context.Context, string, func(string, string)) error { return nil }

func (c *fakeClient) FetchBytes(context.Context, string) ([]byte, string, error) {
	return nil, "", nil
}

func newBoard(t *testing.T) (*State, *fakeEngine, *fakeClient, *int) {
	t.Helper()
	st, eng, client, created := NewState(), &fakeEngine{answers: map[string]any{}, fail: map[string]error{}}, &fakeClient{elements: `[{"id":"a"}]`, rev: "r1"}, new(int)
	var ui sync.Mutex
	st.Actions = Actions{
		RunUI:  func(fn func()) { ui.Lock(); defer ui.Unlock(); fn() },
		Client: func() gateway.JSONPort { return client },
	}
	st.newPage = func() (*page, error) {
		*created++
		p := &page{engine: eng, ready: make(chan struct{})}
		p.markReady()
		return p, nil
	}
	return st, eng, client, created
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); !ok(); time.Sleep(2 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out: %s", what)
		}
	}
}

func host(st *State, call gateway.HostCall) gateway.HostResponse {
	return st.HandleHostRequest(gateway.HostRequest{ID: "q", Call: call})
}

func TestNoPageUntilTheBoardIsNeeded(t *testing.T) {
	st, _, _, created := newBoard(t)
	st.SyncSession("s1")
	st.SetAppearance(true, "#000000")
	st.OnBoard(gateway.BoardSummary{SessionID: "s1", Rev: "r9", ElementCount: 4})
	eventually(t, "count", func() bool { return st.Count.Peek() > 0 })
	res := host(st, gateway.HostCall{Op: "board.selection", SessionID: "s1"})
	if !res.OK || res.Result.SelectedIDs == nil || len(res.Result.SelectedIDs) != 0 {
		t.Fatalf("selection = %+v", res)
	}
	if raw, _ := json.Marshal(res.Result); !strings.Contains(string(raw), `"selectedIds":[]`) {
		t.Fatalf("result = %s", raw)
	}
	if *created != 0 {
		t.Fatal("a page was created before anyone needed it")
	}
}

func TestOnePageServesEverySessionAndSleepsWhenClosed(t *testing.T) {
	st, eng, _, created := newBoard(t)
	eng.refuse = 2
	st.SyncSession("s1")
	st.Show()
	eventually(t, "s1", func() bool { return slices.Contains(eng.lines(), `loadScene("s1","light")`) })
	st.SyncSession("s2")
	eventually(t, "s2", func() bool {
		return slices.Contains(eng.lines(), `loadScene("s2","light")`) && st.Phase.Peek() == Ready
	})
	if slices.Contains(eng.lines(), "suspend") {
		t.Fatal("the page must stay awake while the board is open")
	}
	st.Close()
	eventually(t, "sleep", func() bool { return slices.Contains(eng.lines(), "suspend") })
	lines := eng.lines()
	flush, low, suspend := slices.Index(lines, "flush()"), slices.Index(lines, "low"), slices.Index(lines, "suspend")
	if flush < 0 || flush > low || low > suspend {
		t.Fatalf("order = %v", lines)
	}
	st.Show()
	eventually(t, "reload", func() bool {
		tail := eng.lines()[suspend:]
		return slices.Contains(tail, "resume") && slices.Contains(tail, `loadScene("s2","light")`)
	})
	if *created != 1 {
		t.Fatalf("pages = %d, want 1", *created)
	}
}

func TestReopeningWhileFallingAsleepWakesThePage(t *testing.T) {
	st, eng, _, _ := newBoard(t)
	st.SyncSession("s1")
	st.Show()
	eventually(t, "ready", func() bool { return st.Phase.Peek() == Ready })
	eng.mu.Lock()
	eng.block = make(chan struct{})
	eng.mu.Unlock()
	st.Close()
	eventually(t, "low", func() bool { return slices.Contains(eng.lines(), "low") })
	st.Show()
	close(eng.block)
	eventually(t, "awake", func() bool {
		lines := eng.lines()
		at := slices.Index(lines, "suspend")
		return at >= 0 && slices.Contains(lines[at:], "resume")
	})
}

func TestAgentChangesReachTheOpenBoardOnly(t *testing.T) {
	st, eng, _, _ := newBoard(t)
	st.SyncSession("s1")
	st.Show()
	eventually(t, "ready", func() bool { return st.Phase.Peek() == Ready })
	st.OnBoard(gateway.BoardSummary{SessionID: "s2", Rev: "other", ElementCount: 7})
	st.OnBoard(gateway.BoardSummary{SessionID: "s1", Rev: "r5", ElementCount: 3})
	eventually(t, "refresh", func() bool { return slices.Contains(eng.lines(), `refresh("r5")`) })
	if st.Count.Peek() != 3 || slices.Contains(eng.lines(), `refresh("other")`) {
		t.Fatalf("count = %d, log = %v", st.Count.Peek(), eng.lines())
	}
	st.SetAppearance(true, "#000000")
	eventually(t, "theme", func() bool { return slices.Contains(eng.lines(), `setTheme("dark")`) })
}

func TestLoadFailureCanBeRetried(t *testing.T) {
	st, eng, _, _ := newBoard(t)
	eng.fail["loadScene"] = errors.New("bridge scene: 502")
	st.SyncSession("s1")
	st.Show()
	eventually(t, "failure", func() bool { return st.Phase.Peek() == Failed })
	if st.ErrText.Peek() != "bridge scene: 502" {
		t.Fatalf("error = %q", st.ErrText.Peek())
	}
	eng.mu.Lock()
	delete(eng.fail, "loadScene")
	eng.mu.Unlock()
	st.present()
	eventually(t, "retry", func() bool { return st.Phase.Peek() == Ready })
}

func TestHostViewDrawsInTheBackground(t *testing.T) {
	st, eng, client, created := newBoard(t)
	eng.answers["exportViewPng"] = map[string]any{"png": "UE5H", "width": 800.0, "height": 600.0, "gridStep": 50.0, "bounds": map[string]any{"x": -100.0, "width": 400.0}}
	res := host(st, gateway.HostCall{Op: "board.view", SessionID: "s1", GridStep: 50})
	if !res.OK || res.Result.PNGBase64 != "UE5H" || res.Result.Width != 800 || res.Result.GridStep != 50 || res.Result.Bounds.X != -100 {
		t.Fatalf("view = %+v %+v", res.Result, res.Error)
	}
	if st.Open.Peek() || *created != 1 || !slices.Contains(eng.lines(), `exportViewPng("s1","light",50)`) {
		t.Fatalf("log = %v", eng.lines())
	}
	eventually(t, "sleep", func() bool { return slices.Contains(eng.lines(), "suspend") })
	client.mu.Lock()
	client.elements = "[]"
	client.mu.Unlock()
	if res := host(st, gateway.HostCall{Op: "board.view", SessionID: "s1"}); res.OK || res.Error.Code != "invalid_request" {
		t.Fatalf("empty board = %+v", res)
	}
}

func TestHostMermaidAndDispatchBounds(t *testing.T) {
	st, eng, _, created := newBoard(t)
	if res := host(st, gateway.HostCall{Op: "board.mermaid", SessionID: "s1", Code: " "}); res.OK || *created != 0 {
		t.Fatalf("blank code = %+v", res)
	}
	if res := host(st, gateway.HostCall{Op: "board.erase", SessionID: "s1"}); res.OK || res.Error.Code != "unsupported" {
		t.Fatalf("unknown op = %+v", res)
	}
	eng.answers["convertMermaid"] = map[string]any{"elements": []any{map[string]any{"id": "m"}}, "files": map[string]any{}}
	res := host(st, gateway.HostCall{Op: "board.mermaid", SessionID: "s1", Code: "graph TD; A-->B"})
	if !res.OK || string(res.Result.Elements) != `[{"id":"m"}]` {
		t.Fatalf("mermaid = %+v %+v", res.Result, res.Error)
	}
	eng.fail["convertMermaid"] = errors.New("Parse error")
	if res := host(st, gateway.HostCall{Op: "board.mermaid", SessionID: "s1", Code: "?"}); res.OK || !strings.Contains(res.Error.Message, "Parse error") {
		t.Fatalf("broken code = %+v", res)
	}
	st.Actions.Client = func() gateway.JSONPort { return nil }
	if res := host(st, gateway.HostCall{Op: "board.view", SessionID: "s1"}); res.OK || res.Error.Code != "unavailable" {
		t.Fatalf("offline = %+v", res)
	}
}

func TestSelectionIsCitedWithIDs(t *testing.T) {
	st, _, _, _ := newBoard(t)
	st.SyncSession("s1")
	st.setSelection("s1", []string{"a", "e"})
	if st.Selected.Peek() != 2 {
		t.Fatalf("selected = %d", st.Selected.Peek())
	}
	if got := host(st, gateway.HostCall{Op: "board.selection", SessionID: "s2"}).Result.SelectedIDs; len(got) != 0 {
		t.Fatalf("another session's selection leaked: %v", got)
	}
	cited := make(chan string, 1)
	st.Actions.Cite = func(sessionID, _, text string, _ kit.CiteDest) { cited <- sessionID + "\n" + text }
	st.CiteSelection(kit.CiteDest{})
	want := "s1\n- a rectangle at 0,0 size 160x80 · \"客户端\"\n- e arrow at 0,0 size 0x0 · a -> (free)"
	if got := <-cited; got != want {
		t.Fatalf("cited = %q", got)
	}
	st.SyncSession("s2")
	if st.Selected.Peek() != 0 {
		t.Fatal("switching sessions must drop the selection count")
	}
}

func TestClearRetriesAfterAConflict(t *testing.T) {
	st, _, client, _ := newBoard(t)
	st.SyncSession("s1")
	client.mu.Lock()
	client.conflict = true
	client.mu.Unlock()
	st.Clear()
	puts := func() (n int) {
		client.mu.Lock()
		defer client.mu.Unlock()
		for i, call := range client.calls {
			if scene, ok := client.bodies[i].(gateway.BoardScene); ok && call == "PUT s1" && string(scene.Elements) == "[]" && scene.ExpectedRev == "r1" {
				n++
			}
		}
		return n
	}
	eventually(t, "clear", func() bool { return puts() == 2 })
}

func TestBridgeSavesAndReportsConflicts(t *testing.T) {
	st, eng, client, _ := newBoard(t)
	p := &page{engine: eng, ready: make(chan struct{})}
	send := func(method, route, body string) (int, string) {
		path, _, _ := strings.Cut(route, "?")
		w := httptest.NewRecorder()
		st.bridge(p, path, w, httptest.NewRequest(method, "/bridge/"+route, strings.NewReader(body)))
		return w.Code, strings.TrimSpace(w.Body.String())
	}
	if code, body := send("POST", "change", `{"sessionId":"s1","rev":"r1","elements":[]}`); code != 200 || body != `{"rev":"r2","status":"saved"}` {
		t.Fatalf("save = %d %s", code, body)
	}
	client.conflict = true
	if code, body := send("POST", "change", `{"sessionId":"s1","rev":"old","elements":[]}`); code != 200 || !strings.Contains(body, `"status":"conflict"`) || !strings.Contains(body, `"rev":"r1"`) {
		t.Fatalf("conflict = %d %s", code, body)
	}
	if code, body := send("GET", "scene?session=s1", ""); code != 200 || !strings.Contains(body, `"elements":[{"id":"a"}]`) {
		t.Fatalf("scene = %d %s", code, body)
	}
	var opened []string
	st.Actions.OpenExternal = func(url string) { opened = append(opened, url) }
	send("POST", "link", `{"url":"javascript:alert(1)"}`)
	send("POST", "link", `{"url":"https://example.com"}`)
	if !slices.Equal(opened, []string{"https://example.com"}) {
		t.Fatalf("opened = %v", opened)
	}
	send("POST", "ready", "{}")
	send("POST", "ready", "{}")
	select {
	case <-p.ready:
	default:
		t.Fatal("ready was not reported")
	}
	for _, bad := range [][2]string{{"GET", "change"}, {"POST", "nope"}} {
		if code, _ := send(bad[0], bad[1], "{}"); code != 404 {
			t.Fatalf("%v = %d", bad, code)
		}
	}
	if code, _ := send("POST", "change", "{bad"); code != 400 {
		t.Fatalf("bad body = %d", code)
	}
}

func TestStrangersCannotUseTheBridge(t *testing.T) {
	st, _, _, _ := newBoard(t)
	if st.callerPage(httptest.NewRequest("POST", "/bridge/change", nil)) != nil {
		t.Fatal("a request without a page must be refused")
	}
}

func TestAssetsAreEmbedded(t *testing.T) {
	for _, name := range []string{"index.html", "main.js", "main.css", "env.js", "source-hash"} {
		if raw, err := assets.ReadFile("assets/" + name); err != nil || len(raw) == 0 {
			t.Fatalf("%s: %v", name, err)
		}
	}
}
