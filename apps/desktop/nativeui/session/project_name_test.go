package session

import "testing"

func TestProjectNameReadsBothSeparators(t *testing.T) {
	for cwd, want := range map[string]string{
		`G:\AICode\piggy`:  "piggy",
		`G:\AICode\piggy\`: "piggy",
		"/w/piggy":         "piggy",
		`G:\`:              `G:\`,
		"/":                "/",
	} {
		if got := ProjectName(cwd); got != want {
			t.Errorf("ProjectName(%q) = %q, want %q", cwd, got, want)
		}
	}
}
