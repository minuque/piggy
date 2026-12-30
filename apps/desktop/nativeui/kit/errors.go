package kit

import (
	"regexp"
	"strings"

	"github.com/minuque/piggy/apps/desktop/locales"
)

type ErrorCategory int

const (
	ErrUnknown ErrorCategory = iota
	ErrNetwork
	ErrTimeout
	ErrPermission
	ErrNotFound
	ErrServer
)

var (
	httpStatus = regexp.MustCompile(`\b(?:http|status(?: code)?)[ :]*(\d{3})\b`)
	endOfFile  = regexp.MustCompile(`\beof\b`)
)

func FriendlyErrorDesc(raw, fallback string) string {
	switch ClassifyError(raw) {
	case ErrTimeout:
		return locales.EmptyErrTimeoutDesc()
	case ErrNetwork:
		return locales.EmptyErrNetworkDesc()
	case ErrPermission:
		return locales.EmptyErrPermissionDesc()
	case ErrNotFound:
		return locales.EmptyErrNotFoundDesc()
	case ErrServer:
		return locales.EmptyErrServerDesc()
	default:
		if strings.TrimSpace(fallback) != "" {
			return fallback
		}
		return locales.EmptyErrServerDesc()
	}
}

func ClassifyError(raw string) ErrorCategory {
	lower := strings.ToLower(strings.TrimSpace(raw))
	if lower == "" {
		return ErrUnknown
	}
	status := ""
	if m := httpStatus.FindStringSubmatch(lower); m != nil {
		status = m[1]
	}
	switch {
	case strings.Contains(lower, "eacces"),
		strings.Contains(lower, "eperm"),
		strings.Contains(lower, "permission denied"),
		strings.Contains(lower, "access is denied"),
		strings.Contains(lower, "forbidden"),
		status == "403":
		return ErrPermission
	case strings.Contains(lower, "enoent"),
		strings.Contains(lower, "no such file"),
		strings.Contains(lower, "cannot find the file"),
		strings.Contains(lower, "not found"),
		status == "404":
		return ErrNotFound
	case strings.Contains(lower, "deadline exceeded"),
		strings.Contains(lower, "timed out"),
		strings.Contains(lower, "timeout"),
		strings.Contains(lower, "etimedout"):
		return ErrTimeout
	case strings.Contains(lower, "econnrefused"),
		strings.Contains(lower, "econnreset"),
		strings.Contains(lower, "connection refused"),
		strings.Contains(lower, "connection reset"),
		strings.Contains(lower, "broken pipe"),
		endOfFile.MatchString(lower),
		strings.Contains(lower, "network"),
		strings.Contains(lower, "offline"),
		strings.Contains(lower, "websocket"),
		strings.Contains(lower, "disconnected"),
		strings.Contains(lower, "dial tcp"):
		return ErrNetwork
	case strings.Contains(lower, "internal server error"),
		strings.Contains(lower, "bad gateway"),
		strings.Contains(lower, "service unavailable"),
		status == "500",
		status == "502",
		status == "503",
		status == "504":
		return ErrServer
	default:
		return ErrUnknown
	}
}
