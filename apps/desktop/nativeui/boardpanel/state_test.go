package boardpanel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/boardpanel/boardedit"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/kit"
)

type fakeClient struct {
	mu       sync.Mutex
	elements string
	files    string
	rev      int
	fail     error
	calls    []string
	hold     chan struct{}
}

func (c *fakeClient) DoJSON(_ context.Context, method, path string, body, out any) error {
	c.mu.Lock()
	hold := c.hold
	c.mu.Unlock()
	if hold != nil && method == http.MethodPut {
		<-hold
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	path = strings.TrimPrefix(path, "/api/v1/platform/boards/")
	c.calls = append(c.calls, method+" "+path)
	if c.fail != nil {
		return c.fail
	}
	sessionID, _, _ := strings.Cut(path, "/")
	board := func() string {
		files := ""
		if c.files != "" {
			files = `,"files":` + c.files
		}
		return fmt.Sprintf(`{"sessionId":%q,"exists":true,"rev":"r%d","elements":%s%s}`, sessionID, c.rev, c.elements, files)
	}
	answer := `{"board":` + board() + `}`
	switch {
	case strings.HasSuffix(path, "/summary"):
		answer = `{"summary":{"sessionId":"s1","elementCount":2}}`
	case strings.Contains(path, "/elements?"):
		answer = `{"elements":[{"id":"a","type":"rectangle","width":160,"height":80,"text":"客户端"},{"id":"e","type":"arrow","fromId":"a"}]}`
	case method == http.MethodPut:
		scene := body.(gateway.BoardScene)
		if scene.ExpectedRev != fmt.Sprint("r", c.rev) {
			answer = `{"status":"conflict","board":` + board() + `}`
			break
		}
		c.elements, c.files = string(scene.Elements), string(scene.Files)
		c.rev++
		answer = `{"status":"saved","board":` + board() + `}`
	}
	return json.Unmarshal([]byte(answer), out)
}

func (c *fakeClient) StreamSSE(context.Context, string, func(string, string)) error { return nil }

func (c *fakeClient) FetchBytes(context.Context, string) ([]byte, string, error) {
	return nil, "", nil
}

func (c *fakeClient) draw(elements string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.elements = elements
	c.rev++
	return fmt.Sprint("r", c.rev)
}

func (c *fakeClient) refuse(err error) {
	c.mu.Lock()
	c.fail = err
	c.mu.Unlock()
}

func (c *fakeClient) saved() *boardedit.Doc {
	c.mu.Lock()
	defer c.mu.Unlock()
	doc, err := boardedit.Parse(json.RawMessage(c.elements), fonts().Fit)
	if err != nil {
		panic(err)
	}
	return doc
}

func (c *fakeClient) count(call string) (n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, it := range c.calls {
		if it == call {
			n++
		}
	}
	return n
}

type fakeUI struct {
	mu    sync.Mutex
	queue []func()
}

func (u *fakeUI) post(fn func()) {
	u.mu.Lock()
	u.queue = append(u.queue, fn)
	u.mu.Unlock()
}

func (u *fakeUI) drain() {
	for {
		u.mu.Lock()
		if len(u.queue) == 0 {
			u.mu.Unlock()
			return
		}
		fn := u.queue[0]
		u.queue = u.queue[1:]
		u.mu.Unlock()
		fn()
	}
}

const twoBoxes = `[{"id":"a","type":"rectangle","x":0,"y":0,"width":160,"height":80,"version":1,"versionNonce":1},{"id":"b","type":"ellipse","x":240,"y":0,"width":160,"height":80,"version":1,"versionNonce":2}]`

var screens sync.Map

func newBoard(t testing.TB) (*State, *fakeClient) {
	t.Helper()
	st, client, screen := NewState(), &fakeClient{elements: twoBoxes, rev: 1}, &fakeUI{}
	st.Actions = Actions{RunUI: screen.post, Client: func() gateway.JSONPort { return client }}
	screens.Store(st, screen)
	t.Cleanup(func() { screens.Delete(st) })
	return st, client
}

func wait(t testing.TB, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); !ok(); time.Sleep(2 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out: %s", what)
		}
	}
}

func eventually(t testing.TB, st *State, what string, ok func() bool) {
	t.Helper()
	screen, _ := screens.Load(st)
	wait(t, what, func() bool {
		screen.(*fakeUI).drain()
		return ok()
	})
}

func openBoard(t testing.TB) (*State, *fakeClient) {
	t.Helper()
	st, client := newBoard(t)
	st.SyncSession("s1")
	st.Show()
	eventually(t, st, "drawn", func() bool { return st.Phase.Peek() == Ready })
	return st, client
}

func host(st *State, call gateway.HostCall) gateway.HostResponse {
	return st.HandleHostRequest(gateway.HostRequest{ID: "q", Call: call})
}

func shift(st *State, id string, dx float64) {
	st.change(func(e *boardedit.Edit) { e.Move([]string{id}, dx, 0) })
}

func TestClosedBoardIsOnlyCounted(t *testing.T) {
	st, client := newBoard(t)
	st.SyncSession("s1")
	st.OnBoard(gateway.BoardSummary{SessionID: "s1", Rev: "r9", ElementCount: 4})
	eventually(t, st, "count", func() bool { return st.Count.Peek() > 0 })
	res := host(st, gateway.HostCall{Op: "board.selection", SessionID: "s1"})
	if raw, _ := json.Marshal(res.Result); !res.OK || !strings.Contains(string(raw), `"selectedIds":[]`) {
		t.Fatalf("selection = %s", raw)
	}
	if client.count("GET s1") != 0 {
		t.Fatal("没打开画板就不该读取整块内容")
	}
}

func TestEditsAreSavedInOneGo(t *testing.T) {
	st, client := openBoard(t)
	st.Edit()
	for range 5 {
		shift(st, "a", 10)
	}
	eventually(t, st, "saved", func() bool { return client.saved().Get("a").Box().X == 50 })
	if n := client.count("PUT s1"); n != 1 {
		t.Fatalf("连续改动只该保存一次，保存了 %d 次", n)
	}
	st.Undo()
	st.ToggleEditing()
	eventually(t, st, "undo saved", func() bool { return client.saved().Get("a").Box().X == 40 })
}

func TestAgentAndHandEditsBothSurvive(t *testing.T) {
	st, client := openBoard(t)
	st.Edit()
	client.mu.Lock()
	client.hold = make(chan struct{})
	client.mu.Unlock()
	shift(st, "a", 10)
	rev := client.draw(`[{"id":"a","type":"rectangle","x":0,"y":0,"width":160,"height":80,"version":1,"versionNonce":1},{"id":"b","type":"ellipse","x":240,"y":99,"width":160,"height":80,"version":2,"versionNonce":9},{"id":"new","type":"diamond","x":0,"y":300,"width":50,"height":50,"version":1,"versionNonce":3}]`)
	close(client.hold)
	st.OnBoard(gateway.BoardSummary{SessionID: "s1", Rev: rev})
	eventually(t, st, "merged", func() bool {
		doc := client.saved()
		return doc.Get("a").Box().X == 10 && doc.Get("b").Box().Y == 99 && doc.Has("new") && st.Count.Peek() == 3
	})
	if _, ok := st.Drawing.Peek().ElementBox("new"); !ok {
		t.Fatal("AI 新画的内容没有显示出来")
	}
}

func TestFailedSaveIsToldOnceAndRetried(t *testing.T) {
	st, client := openBoard(t)
	var told []string
	st.Actions.Notify = func(_, text string) { told = append(told, text) }
	st.Edit()
	client.refuse(errors.New("offline"))
	shift(st, "a", 10)
	b := st.current()
	st.save(b)
	st.save(b)
	client.refuse(nil)
	st.SyncSession("s2")
	eventually(t, st, "retry", func() bool { return client.saved().Get("a").Box().X == 10 && st.book("s1") == nil })
	if len(told) != 1 {
		t.Fatalf("notices = %v", told)
	}
}

func TestSwitchingSessionsStopsEditing(t *testing.T) {
	st, _ := openBoard(t)
	st.Edit()
	st.setSelection("s1", []string{"a"})
	st.SyncSession("s2")
	eventually(t, st, "s2", func() bool { return st.Phase.Peek() == Ready })
	if st.Editing.Peek() || st.Selected.Peek() != 0 {
		t.Fatal("another session opens for viewing")
	}
}

func TestSelectionDropsWhatIsGone(t *testing.T) {
	st, client := openBoard(t)
	st.setSelection("s1", []string{"a", "b"})
	rev := client.draw(`[{"id":"a","type":"rectangle","width":160,"height":80,"version":1,"versionNonce":1}]`)
	st.OnBoard(gateway.BoardSummary{SessionID: "s2", Rev: "other"})
	st.OnBoard(gateway.BoardSummary{SessionID: "s1", Rev: rev})
	eventually(t, st, "refresh", func() bool { return st.Count.Peek() == 1 })
	if got := st.selectedIDs("s1"); !slices.Equal(got, []string{"a"}) || st.Selected.Peek() != 1 {
		t.Fatalf("selected = %v", got)
	}
}

func TestLoadFailureCanBeRetried(t *testing.T) {
	st, client := newBoard(t)
	client.refuse(errors.New("502"))
	st.SyncSession("s1")
	st.Show()
	eventually(t, st, "failure", func() bool { return st.Phase.Peek() == Failed })
	if st.ErrText.Peek() != "502" {
		t.Fatalf("error = %q", st.ErrText.Peek())
	}
	client.refuse(nil)
	st.present()
	eventually(t, st, "retry", func() bool { return st.Phase.Peek() == Ready })
}

func TestHostView(t *testing.T) {
	st, client := newBoard(t)
	client.draw(`[{"id":"a","type":"rectangle","width":160,"height":80}]`)
	res := host(st, gateway.HostCall{Op: "board.view", SessionID: "s1", GridStep: 50})
	if !res.OK || !strings.HasPrefix(res.Result.PNGBase64, "iVBOR") || res.Result.Width != 500 || res.Result.GridStep != 50 || res.Result.Bounds.X != -50 {
		t.Fatalf("view = %+v %+v", res.Result, res.Error)
	}
	client.draw("[]")
	if res := host(st, gateway.HostCall{Op: "board.view", SessionID: "s1"}); res.OK || res.Error.Code != "invalid_request" {
		t.Fatalf("empty board = %+v", res)
	}
}

func TestUnsavedEditsAreInThePicture(t *testing.T) {
	st, client := openBoard(t)
	annotated := make(chan ui.ImageSource, 1)
	st.Actions.Annotate = func(picture ui.ImageSource) { annotated <- picture }
	st.Edit()
	st.change(func(e *boardedit.Edit) { e.Remove([]string{"b"}) })
	st.Annotate()
	eventually(t, st, "picture", func() bool { return len(annotated) == 1 })
	if w, h := ui.ImageSize(<-annotated); w != 400 || h != 240 {
		t.Fatalf("picture = %vx%v", w, h)
	}
	if client.saved().Has("b") {
		t.Fatal("刚改的内容要先保存，截图才不会旧")
	}
}

func TestHostDispatchBounds(t *testing.T) {
	st, _ := newBoard(t)
	if res := host(st, gateway.HostCall{Op: "board.erase", SessionID: "s1"}); res.OK || res.Error.Code != "unsupported" {
		t.Fatalf("unknown op = %+v", res)
	}
	st.Actions.Client = func() gateway.JSONPort { return nil }
	if res := host(st, gateway.HostCall{Op: "board.view", SessionID: "s1"}); res.OK || res.Error.Code != "unavailable" {
		t.Fatalf("offline = %+v", res)
	}
}

func TestSelectionIsCitedWithIDs(t *testing.T) {
	st, _ := newBoard(t)
	st.SyncSession("s1")
	st.setSelection("s1", []string{"a", "e"})
	if got := host(st, gateway.HostCall{Op: "board.selection", SessionID: "s2"}).Result.SelectedIDs; len(got) != 0 {
		t.Fatalf("another session's selection leaked: %v", got)
	}
	cited := ""
	st.Actions.Cite = func(sessionID, _, text string, _ kit.CiteDest) { cited = sessionID + "\n" + text }
	st.CiteSelection(kit.CiteDest{})
	eventually(t, st, "cited", func() bool { return cited != "" })
	if want := "s1\n- a rectangle at 0,0 size 160x80 · \"客户端\"\n- e arrow at 0,0 size 0x0 · a -> (free)"; cited != want {
		t.Fatalf("cited = %q", cited)
	}
	st.SyncSession("s2")
	if st.Selected.Peek() != 0 {
		t.Fatal("switching sessions must drop the selection count")
	}
}

func TestClearCanBeUndone(t *testing.T) {
	st, client := openBoard(t)
	st.Clear()
	eventually(t, st, "clear", func() bool { return client.saved().Len() == 0 })
	st.Undo()
	eventually(t, st, "back", func() bool { return client.saved().Len() == 2 })
}

func TestFlushSyncSavesEveryBoard(t *testing.T) {
	st, client := openBoard(t)
	st.Edit()
	shift(st, "a", 10)
	st.FlushSync()
	if client.saved().Get("a").Box().X != 10 {
		t.Fatal("关窗前的改动丢了")
	}
}
