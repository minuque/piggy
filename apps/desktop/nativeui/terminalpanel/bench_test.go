package terminalpanel

import (
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/egoist/mygo/plugins/terminal"
)

type idleConn struct{ stop chan struct{} }

func (c idleConn) Read([]byte) (int, error) {
	<-c.stop
	return 0, io.EOF
}

func (c idleConn) Write(p []byte) (int, error) { return len(p), nil }

func (c idleConn) Close() error { return nil }

func benchPane(b *testing.B, lines int) (*State, *Pane) {
	b.Helper()
	conn := idleConn{make(chan struct{})}
	term, err := terminal.New(terminal.Options{Conn: conn})
	if err != nil {
		b.Skip(err)
	}
	b.Cleanup(func() {
		close(conn.stop)
		_ = term.Close()
	})
	var out strings.Builder
	for i := range lines {
		fmt.Fprintf(&out, "[12:%02d:%02d] GET /assets/chunk-%d.js 200 in %dms\r\n", i/60%60, i%60, i, i%90)
	}
	term.Feed([]byte(out.String()))
	st := NewState()
	pane := &Pane{ID: "t1", SessionID: "s1", Status: "running", Term: term, stopScan: make(chan struct{})}
	st.panes["s1"] = []*Pane{pane}
	return st, pane
}

func BenchmarkPortScanIdle(b *testing.B) {
	st, pane := benchPane(b, 50000)
	b.ReportAllocs()
	for b.Loop() {
		st.refreshPorts(pane, extractCandidatePorts(pane.Term.Text()))
	}
}

func BenchmarkPortScanBusy(b *testing.B) {
	st, pane := benchPane(b, 50000)
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		pane.Term.Feed(fmt.Appendf(nil, "tick %d\r\n", i))
		st.refreshPorts(pane, extractCandidatePorts(pane.Term.Text()))
		i++
	}
}

func BenchmarkTerminalText(b *testing.B) {
	_, pane := benchPane(b, 50000)
	b.ReportAllocs()
	for b.Loop() {
		pane.Term.Text()
	}
}

func BenchmarkSnapshotOf(b *testing.B) {
	st, _ := benchPane(b, 50000)
	b.ReportAllocs()
	for b.Loop() {
		st.SnapshotOf("s1", "t1")
	}
}

func BenchmarkObserveIdle(b *testing.B) {
	st, pane := benchPane(b, 50000)
	b.ReportAllocs()
	for b.Loop() {
		st.observe(pane)
	}
}

func BenchmarkExtractPorts(b *testing.B) {
	text := strings.Repeat("[12:00:01] GET /assets/chunk.js 200 in 12ms\n", 20000) + "Local: http://localhost:5173/\n"
	b.SetBytes(int64(len(text)))
	b.ReportAllocs()
	for b.Loop() {
		extractCandidatePorts(text)
	}
}
