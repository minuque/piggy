package kit

import "testing"

func TestClassifyError(t *testing.T) {
	cases := []struct {
		raw  string
		want ErrorCategory
	}{
		{"EACCES: permission denied, open '/etc/shadow'", ErrPermission},
		{"HTTP 403 Forbidden", ErrPermission},
		{"ENOENT: no such file or directory", ErrNotFound},
		{"context deadline exceeded", ErrTimeout},
		{"dial tcp 127.0.0.1:4242: connect: connection refused", ErrNetwork},
		{"read tcp: ECONNRESET", ErrNetwork},
		{"500 Internal Server Error", ErrServer},
		{"something unexpected", ErrUnknown},
	}
	for _, tc := range cases {
		if got := ClassifyError(tc.raw); got != tc.want {
			t.Errorf("ClassifyError(%q) = %v, want %v", tc.raw, got, tc.want)
		}
	}
}
