package session

import "testing"

func TestParseShellLine(t *testing.T) {
	cases := []struct {
		in      string
		line    string
		exclude bool
		ok      bool
	}{
		{"!ls", "ls", false, true},
		{"!!ls -la", "ls -la", true, true},
		{"！ls", "ls", false, true},
		{"！！ls", "ls", true, true},
		{"!！ls", "ls", true, true},
		{"  ! git status ", "git status", false, true},
		{"hello !", "", false, false},
	}
	for _, c := range cases {
		line, exclude, ok := ParseShellLine(c.in)
		if line != c.line || exclude != c.exclude || ok != c.ok {
			t.Errorf("ParseShellLine(%q) = %q, %v, %v", c.in, line, exclude, ok)
		}
	}
}
