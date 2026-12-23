package boardpanel

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/locales"
)

func TestTheBoardSaysItIsOpening(t *testing.T) {
	st, _, _, _ := newBoard(t)
	st.Session.Set("s1")
	st.Phase.Set(Loading)
	tt := ui.NewTester(func() { viewCanvas(st) }, 600, 400)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText(locales.BoardLoading()) {
		t.Fatal("a loading board is blank")
	}
	st.Phase.Set(Ready)
	tt.Frame()
	if tt.HasText(locales.BoardLoading()) {
		t.Fatal("the placeholder outlives the load")
	}
}
