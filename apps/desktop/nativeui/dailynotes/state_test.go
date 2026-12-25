package dailynotes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

func TestMain(m *testing.M) {
	i18n.SetLocaleFunc(func() string { return "zh-Hans" })
	home, err := os.MkdirTemp("", "piggy-dailynotes-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv("PIGGY_HOME", home)
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}

type fakeGateway struct {
	gateway.GatewayClient
	mu       sync.Mutex
	notes    map[string]gateway.DailyNote
	comments []gateway.DailyComment
	focus    [][]string
	sent     []string
	saves    int
	clock    int64
	fail     bool
	hold     chan struct{}
}

func (g *fakeGateway) OnEvent(func(gateway.ServerEvent)) {}
func (g *fakeGateway) OnDisconnect(func(error))          {}

func (g *fakeGateway) OpenDispatcher(context.Context) (*gateway.SessionMetadata, error) {
	return &gateway.SessionMetadata{ID: "bot", Dispatcher: true}, nil
}

func (g *fakeGateway) FollowUp(_ context.Context, _, message, _, _ string) (*gateway.SessionSnapshot, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.sent = append(g.sent, message)
	return nil, nil
}

func (g *fakeGateway) put(date, content string) gateway.DailyNote {
	g.clock++
	n := gateway.DailyNote{Date: date, Exists: true, Content: content, Rev: fmt.Sprint("r", g.clock), UpdatedAt: g.clock}
	g.notes[date] = n
	return n
}

func (g *fakeGateway) DoJSON(_ context.Context, method, path string, body, out any) error {
	raw, _ := json.Marshal(body)
	in := map[string]any{}
	_ = json.Unmarshal(raw, &in)
	at, _ := url.Parse(path)
	route := method + " " + strings.TrimPrefix(at.Path, "/api/v1/platform/daily/")
	if route == "PUT note" && g.hold != nil {
		<-g.hold
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.fail {
		return errors.New("offline")
	}
	var res any
	switch {
	case route == "GET note":
		date := at.Query().Get("date")
		n := g.notes[date]
		n.Date = date
		res = map[string]any{"note": n, "comments": g.comments}
	case route == "PUT note":
		g.saves++
		date := in["date"].(string)
		if n := g.notes[date]; n.Rev != in["expectedRev"] {
			res = gateway.DailySaveResult{Status: "conflict", Note: n}
			break
		}
		res = gateway.DailySaveResult{Status: "saved", Note: g.put(date, in["content"].(string))}
	case route == "PUT focus":
		var list []string
		for _, p := range in["paragraphs"].([]any) {
			list = append(list, p.(string))
		}
		g.focus = append(g.focus, list)
	case route == "POST comments":
		c := gateway.DailyComment{ID: fmt.Sprint("c", len(g.comments)+1), Date: in["date"].(string), Quote: in["quote"].(string), Body: in["body"].(string)}
		g.comments = append(g.comments, c)
		res = map[string]any{"comment": c}
	case strings.HasPrefix(route, "DELETE comments/"):
		id := strings.TrimPrefix(route, "DELETE comments/")
		g.comments = slices.DeleteFunc(slices.Clone(g.comments), func(c gateway.DailyComment) bool { return c.ID == id })
	case strings.HasPrefix(route, "PUT comments/"):
		var restored struct{ Comment gateway.DailyComment }
		_ = json.Unmarshal(raw, &restored)
		g.comments = append(g.comments, restored.Comment)
		res = map[string]any{"comment": restored.Comment}
	default:
		return errors.New("unexpected " + route)
	}
	encoded, _ := json.Marshal(res)
	if out == nil {
		return nil
	}
	return json.Unmarshal(encoded, out)
}

type bench struct {
	t      *testing.T
	g      *fakeGateway
	s      *State
	tt     *ui.Tester
	n      *note
	opened []string
}

const day = "2026-03-04"

func open(t *testing.T, content string) *bench {
	t.Helper()
	b := &bench{t: t, g: &fakeGateway{notes: map[string]gateway.DailyNote{}}}
	if content != "" {
		b.g.put(day, content)
	}
	var post func(func())
	run := func(fn func()) { post(fn) }
	hub := session.NewHub(b.g, "", session.HubHooks{RunUI: run})
	hub.Connected = true
	hub.Sessions = []gateway.SessionMetadata{{ID: "s1", SessionName: "会话"}}
	b.s = NewState(hub, Actions{RunUI: run, OpenSession: func(id string) { b.opened = append(b.opened, id) }})
	ts := theme.NewThemeState()
	b.tt = ui.NewTester(func() {
		post = ui.Current().Post
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			frame := Frame{LeftPad: func(ui.TitleBar) float32 { return 0 }, Enter: func() style.Attr { return style.Of() }}
			Header(ts, b.s, frame)
			Body(ts, b.s, frame)
		})
	}, 900, 600)
	b.s.SyncHub()
	b.s.Show(day)
	b.n = b.s.current.Peek()
	b.until("the note to load", func() bool { return b.n.load.Peek() == Ready })
	b.tt.Advance(100 * time.Millisecond)
	return b
}

func (b *bench) until(what string, ok func() bool) {
	b.t.Helper()
	for deadline := time.Now().Add(5 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			b.t.Fatalf("timed out waiting for %s: %q phase %v", what, b.text(), b.n.phase.Peek())
		}
		b.tt.Advance(5 * time.Millisecond)
	}
}

func (b *bench) text() string { return strings.TrimSpace(b.n.doc.Text().Markdown()) }

func (b *bench) stored() string {
	b.g.mu.Lock()
	defer b.g.mu.Unlock()
	return strings.TrimSpace(b.g.notes[day].Content)
}

func (b *bench) agent(content string) {
	b.g.mu.Lock()
	n := b.g.put(day, content)
	b.g.mu.Unlock()
	b.s.OnNote(n)
}

func TestRemoteEditWaitsForTheInputMethod(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t, "第一段\n\n正在写\n")
		b.tt.Compose("pin yin", 7)
		b.tt.Advance(20 * time.Millisecond)
		if !b.n.composing {
			t.Fatal("the composition was not noticed")
		}
		b.agent("第一段改了\n\n正在写\n\n- [ ] 代办\n")
		b.tt.Advance(20 * time.Millisecond)
		if b.n.pending == nil || strings.Contains(b.n.doc.Text().PlainText(), "改了") {
			t.Fatalf("a remote edit must wait: %q", b.n.doc.Text().PlainText())
		}
		b.tt.Type("拼音")
		want := "第一段改了\n\n正在写拼音\n\n- [ ] 代办"
		b.until("the merge", func() bool { return b.text() == want })
		b.tt.Type("继续")
		b.until("the save", func() bool { return b.stored() == "第一段改了\n\n正在写拼音继续\n\n- [ ] 代办" })
	})
}

func TestSaveConflictMergesAndSavesAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t, "甲\n\n乙\n")
		b.g.mu.Lock()
		b.g.put(day, "甲\n\n乙\n\n别处加的\n")
		b.g.mu.Unlock()
		b.tt.Type("续")
		b.until("the retried save", func() bool { return b.stored() == "甲\n\n乙续\n\n别处加的" })
		b.until("quiet", func() bool { return !b.n.dirty && b.n.phase.Peek() == Quiet })
		if b.text() != b.stored() {
			t.Fatalf("shows %q", b.text())
		}
	})
}

func TestSameParagraphConflictKeepsBoth(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t, "甲\n")
		b.tt.Type("我的")
		b.agent("甲它的\n")
		if b.text() != "甲我的\n\n甲它的" || b.n.phase.Peek() != Conflicted {
			t.Fatalf("got %q phase %v", b.text(), b.n.phase.Peek())
		}
	})
}

func TestUndoAfterAnAgentWritesKeepsTheAgentsText(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t, "甲\n\n乙\n")
		b.tt.Type("一")
		b.until("the save", func() bool { return b.stored() == "甲\n\n乙一" })
		b.tt.Type("二")
		b.agent("甲改\n\n乙一\n\n- [ ] 代理加的\n")
		b.until("both", func() bool { return b.stored() == "甲改\n\n乙一二\n\n- [ ] 代理加的" })
		b.tt.Type("三")
		b.until("typing on", func() bool { return b.text() == "甲改\n\n乙一二三\n\n- [ ] 代理加的" })
		for _, want := range []string{"乙一二", "乙一", "乙", "乙"} {
			b.tt.Key(ui.Cmd, ui.KeyZ)
			b.until("undo to "+want, func() bool { return b.stored() == "甲改\n\n"+want+"\n\n- [ ] 代理加的" })
			if b.text() != b.stored() {
				t.Fatalf("shows %q", b.text())
			}
		}
		b.tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		b.until("redo", func() bool { return b.stored() == "甲改\n\n乙一\n\n- [ ] 代理加的" })
	})
}

func TestMergeHoldsTheCaretLineWhereItIs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var lines []string
		for i := range 80 {
			lines = append(lines, fmt.Sprint("第", i, "段"))
		}
		body := strings.Join(lines, "\n\n")
		b := open(t, body+"\n")
		for _, s := range []string{"新", "\n", "写", "\n", "着"} {
			b.tt.Type(s)
			b.tt.Advance(50 * time.Millisecond)
		}
		before, ok := b.n.doc.CaretRect()
		if !ok {
			t.Fatal("the caret is out of view")
		}
		text := b.text()
		b.agent(strings.Replace(body, "第3段", "第3段\n\n代理插的一段", 1) + "\n")
		b.tt.Advance(200 * time.Millisecond)
		after, ok := b.n.doc.CaretRect()
		if !ok || after.Y != before.Y || after.X != before.X {
			t.Fatalf("the caret went from %+v to %+v %v", before, after, ok)
		}
		if want := strings.Replace(text, "第3段", "第3段\n\n代理插的一段", 1); b.text() != want {
			t.Fatalf("got %q", b.text())
		}
		b.tt.Type("！")
		if !strings.HasSuffix(b.text(), "着！") {
			t.Fatalf("typing went elsewhere: %q", b.text())
		}
	})
}

func TestOpeningNeverWrites(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t, "* 星号\n\n---\n")
		b.s.Step(1)
		b.tt.Advance(100 * time.Millisecond)
		b.s.Close()
		time.Sleep(50 * time.Millisecond)
		b.s.FlushSync()
		if b.g.saves != 0 {
			t.Fatalf("saved %d times", b.g.saves)
		}
	})
}

func TestLeavingAndClosingFlushAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t, "甲\n")
		b.tt.Type("一")
		b.s.Step(-1)
		b.until("the save on leaving", func() bool { return b.stored() == "甲一" })
		b.s.Show(day)
		b.until("the note", func() bool { return b.s.current.Peek() == b.n && !b.n.dirty })
		b.n.doc.InsertText("二")
		b.s.edited(b.n)
		b.s.FlushSync()
		if b.stored() != "甲一二" {
			t.Fatalf("stored %q", b.stored())
		}
	})
}

func TestFlushWaitsForTheSaveInFlight(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t, "甲\n")
		b.g.hold = make(chan struct{})
		b.tt.Type("一")
		b.s.save(b.n)
		b.n.doc.InsertText("二")
		b.s.edited(b.n)
		time.AfterFunc(30*time.Millisecond, func() { close(b.g.hold) })
		b.s.FlushSync()
		if b.stored() != "甲一二" || b.n.dirty {
			t.Fatalf("stored %q dirty %v", b.stored(), b.n.dirty)
		}
	})
}

func TestFailedSaveKeepsTheTextAndRetries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t, "甲\n")
		b.g.mu.Lock()
		b.g.fail = true
		b.g.mu.Unlock()
		b.tt.Type("一")
		b.until("the failure", func() bool { return b.n.phase.Peek() == SaveFailed })
		b.g.mu.Lock()
		b.g.fail = false
		b.g.mu.Unlock()
		b.tt.Advance(50 * time.Millisecond)
		if err := b.tt.Click(locales.CommonRetry()); err != nil {
			t.Fatal(err)
		}
		b.until("the retry", func() bool { return b.stored() == "甲一" && b.n.phase.Peek() == Quiet })
	})
}

func TestFocusReportsTheParagraphAndClears(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t, "第一段\n\n第二段\n")
		last := func() []string {
			b.g.mu.Lock()
			defer b.g.mu.Unlock()
			if len(b.g.focus) == 0 {
				return nil
			}
			return b.g.focus[len(b.g.focus)-1]
		}
		b.tt.Type("改")
		b.until("the report", func() bool {
			return slices.ContainsFunc(last(), func(p string) bool { return strings.TrimSpace(p) == "第二段改" })
		})
		if slices.ContainsFunc(last(), func(p string) bool { return strings.Contains(p, "第一段") }) {
			t.Fatalf("reported %q", last())
		}
		b.s.Close()
		b.until("the clearing", func() bool { return len(last()) == 0 })
	})
}

func TestDispatchSendsTheParagraphAndLinksBack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t, "# 今天\n\n- [ ] 升级依赖\n")
		if err := b.tt.Click(locales.DailyDispatch()); err != nil {
			t.Fatal(err)
		}
		b.until("the link", func() bool {
			return b.stored() == "# 今天\n\n- [ ] 升级依赖 [→ Piggy](piggy://session/bot)"
		})
		b.until("the dispatcher to open", func() bool { return slices.Equal(b.opened, []string{"bot"}) })
		if want := locales.DailyDispatchMessage(day, "- [ ] 升级依赖"); !slices.Equal(b.g.sent, []string{want}) {
			t.Fatalf("sent %q", b.g.sent)
		}
		insertSessionLink(b.n.doc, excerptOf(b.n.doc), "bot")
		if strings.Count(b.text(), "piggy://") != 1 {
			t.Fatalf("linked twice: %q", b.text())
		}
	})
}

func TestCommentStaysOutOfTheNote(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t, "这句要改\n\n别的\n")
		b.n.doc.SetSelection(0, 4)
		b.tt.Advance(50 * time.Millisecond)
		if err := b.tt.Click(locales.NoteAdd()); err != nil {
			t.Fatal(err)
		}
		b.tt.Advance(300 * time.Millisecond)
		b.tt.Type("口语一点")
		b.tt.Key(0, ui.KeyEnter)
		b.until("the comment", func() bool { return len(b.n.comments.Peek()) == 1 })
		b.tt.Advance(100 * time.Millisecond)
		if !b.tt.HasText("口语一点") || !b.tt.HasText("这句要改") {
			t.Fatal("the comment list must show the quote and the body")
		}
		if b.stored() != "这句要改\n\n别的" || b.g.saves != 0 {
			t.Fatalf("the note was touched: %q", b.stored())
		}
		b.s.dispatchComment(b.n.comments.Peek()[0])
		b.until("the message", func() bool { b.g.mu.Lock(); defer b.g.mu.Unlock(); return len(b.g.sent) == 1 })
		for _, want := range []string{day, "> 这句要改", "口语一点", "c1"} {
			if !strings.Contains(b.g.sent[0], want) {
				t.Fatalf("%q misses %q", b.g.sent[0], want)
			}
		}
	})
}

func (b *bench) commented() int {
	b.g.mu.Lock()
	defer b.g.mu.Unlock()
	return len(b.g.comments)
}

func (b *bench) remark(body string) {
	b.t.Helper()
	b.n.doc.SetSelection(0, 4)
	b.tt.Advance(50 * time.Millisecond)
	if err := b.tt.Click(locales.NoteAdd()); err != nil {
		b.t.Fatal(err)
	}
	b.tt.Advance(300 * time.Millisecond)
	b.tt.Type(body)
}

func TestReturningNeverRepeatsAComment(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t, "这句要改\n\n别的\n")
		b.remark("口语一点")
		b.tt.Key(0, ui.KeyEnter)
		b.until("the comment", func() bool { return len(b.n.comments.Peek()) == 1 })
		b.remark("写了又取消")
		b.tt.Key(0, ui.KeyEscape)
		for range 3 {
			b.s.Step(1)
			b.tt.Advance(300 * time.Millisecond)
			b.s.Close()
			b.tt.Advance(300 * time.Millisecond)
			b.s.Show(day)
			b.tt.Advance(300 * time.Millisecond)
		}
		time.Sleep(50 * time.Millisecond)
		b.tt.Advance(100 * time.Millisecond)
		if n := b.commented(); n != 1 {
			t.Fatalf("%d comments were written", n)
		}
		b.remark("没提交就走")
		b.s.Step(1)
		b.until("the open comment", func() bool { return b.commented() == 2 })
		b.s.Show(day)
		b.tt.Advance(300 * time.Millisecond)
		time.Sleep(50 * time.Millisecond)
		b.tt.Advance(100 * time.Millisecond)
		if n := b.commented(); n != 2 {
			t.Fatalf("%d comments were written", n)
		}
	})
}

func TestFailedCommentKeepsItsText(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t, "这句要改\n\n别的\n")
		b.remark("口语一点")
		b.g.mu.Lock()
		b.g.fail = true
		b.g.mu.Unlock()
		b.tt.Key(0, ui.KeyEnter)
		b.until("the text to come back", func() bool { return b.s.remark.open.Peek() && b.s.remark.text.Peek() == "口语一点" })
		b.g.mu.Lock()
		b.g.fail = false
		b.g.mu.Unlock()
		b.tt.Advance(300 * time.Millisecond)
		b.tt.Key(0, ui.KeyEnter)
		b.until("the retry", func() bool { return b.commented() == 1 })
	})
}

func TestSessionLinks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for link, want := range map[string]string{
			"piggy://session/abc-1":     "abc-1",
			"piggy://session/abc/":      "abc",
			"piggy://session/a%20b":     "a b",
			"piggy://session/abc?x=1#y": "abc",
			"piggy://session/":          "",
			"piggy://session/a/b":       "",
			"piggy://session/..%2Fx":    "",
			"piggy://other/abc":         "",
			"https://example.com/abc":   "",
		} {
			if got, ok := sessionOf(link); got != want || ok != (want != "") {
				t.Errorf("%q → %q %v, want %q", link, got, ok, want)
			}
		}
		if id, _ := sessionOf(sessionURL("a b")); id != "a b" {
			t.Fatalf("round trip gave %q", id)
		}
		b := open(t, "看 [会话](piggy://session/s1) 和 [没了](piggy://session/gone)\n")
		b.s.openLink("piggy://session/gone")
		b.s.openLink("piggy://session/s1")
		if !slices.Equal(b.opened, []string{"s1"}) {
			t.Fatalf("opened %q", b.opened)
		}
	})
}

func TestPaintSplitsWithoutChangingText(t *testing.T) {
	look := style.TextColor(theme.Cyan)
	out := paint([]ui.Span{{Text: "甲乙"}, {Text: "丙丁"}}, []mark{{1, 3, look}})
	var parts []string
	for _, s := range out {
		parts = append(parts, s.Text)
	}
	if !slices.Equal(parts, []string{"甲", "乙", "丙", "丁"}) {
		t.Fatalf("got %q", parts)
	}
}
