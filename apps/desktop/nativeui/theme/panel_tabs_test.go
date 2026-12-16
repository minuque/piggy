package theme

import (
	"slices"
	"testing"
)

func TestCloseTabs(t *testing.T) {
	cases := []struct {
		name, keep, active string
		drop               func(i, at int) bool
		want               []string
		closed             []string
		selected           string
	}{
		{"others", "b", "c", func(i, at int) bool { return i != at }, []string{"b"}, []string{"a", "d", "c"}, "b"},
		{"right", "b", "a", func(i, at int) bool { return i > at }, []string{"a", "b"}, []string{"c", "d"}, ""},
		{"all", "b", "b", func(int, int) bool { return true }, nil, []string{"a", "c", "d", "b"}, ""},
	}
	for _, c := range cases {
		items := []string{"a", "b", "c", "d"}
		var closed []string
		selected := ""
		sp := PanelTabsSpec[string]{
			Items:  func() []string { return items },
			ID:     func(s string) string { return s },
			Active: func() string { return c.active },
			OnClose: func(s string) {
				closed = append(closed, s)
				items = slices.DeleteFunc(slices.Clone(items), func(x string) bool { return x == s })
			},
			OnSelect: func(s string) { selected = s },
		}
		closeTabs(sp, c.keep, c.drop)
		if !slices.Equal(items, c.want) || !slices.Equal(closed, c.closed) || selected != c.selected {
			t.Errorf("%s: items=%v closed=%v selected=%q", c.name, items, closed, selected)
		}
	}
}
