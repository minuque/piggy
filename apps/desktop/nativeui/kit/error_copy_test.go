package kit

import (
	"strings"
	"testing"

	"github.com/minuque/piggy/apps/desktop/locales"
)

func TestUnrecognizedReadErrorsDoNotBlameTheConnection(t *testing.T) {
	for _, fallback := range []string{
		locales.EmptyHistoryFailedDesc(),
		locales.EmptyFileReadFailedDesc(),
		locales.EmptyContextFailedDesc(),
		locales.EmptySettingsLoadFailedDesc(),
	} {
		if strings.Contains(fallback, "网关") || strings.Contains(strings.ToLower(fallback), "gateway") {
			t.Errorf("认不出的错误不能归因于网关: %q", fallback)
		}
	}
}

func TestClassifyErrorMatchesWholeTokens(t *testing.T) {
	for raw, want := range map[string]ErrorCategory{
		"Unexpected token at position 1500": ErrUnknown,
		"session file 4043 is corrupt":      ErrUnknown,
		"invalid sizeof header":             ErrUnknown,
		"gateway http 503 on /api/v1/x: {}": ErrServer,
		"gateway http 404 on /api/v1/x: {}": ErrNotFound,
		"gateway http 403 on /api/v1/x: {}": ErrPermission,
		"read tcp: unexpected EOF":          ErrNetwork,
	} {
		if got := ClassifyError(raw); got != want {
			t.Errorf("ClassifyError(%q) = %v, want %v", raw, got, want)
		}
	}
}
