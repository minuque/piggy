package extensions

import (
	"os"
	"testing"

	"github.com/egoist/mygo/i18n"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
	"github.com/minuque/piggy/apps/desktop/nativeui/settings/shared"
)

func TestMain(m *testing.M) {
	i18n.SetLocaleFunc(func() string { return "zh-Hans" })
	os.Exit(m.Run())
}

func newTestState() *State {
	st := NewState()
	st.Host = shared.NewHost(session.DefaultPreferences())
	return st
}
