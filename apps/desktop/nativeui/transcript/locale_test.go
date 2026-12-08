package transcript

import (
	"os"
	"testing"

	"github.com/egoist/mygo/i18n"
)

func TestMain(m *testing.M) {
	i18n.SetLocaleFunc(func() string { return "zh-Hans" })
	os.Exit(m.Run())
}
