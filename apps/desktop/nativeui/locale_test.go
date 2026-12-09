package nativeui

import (
	"os"
	"testing"

	"github.com/egoist/mygo/i18n"
)

func TestMain(m *testing.M) {
	i18n.SetLocaleFunc(func() string { return "zh-Hans" })
	home, err := os.MkdirTemp("", "piggy-nativeui-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv("PIGGY_HOME", home)
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}
