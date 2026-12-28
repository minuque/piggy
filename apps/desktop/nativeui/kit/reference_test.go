package kit

import "testing"

func TestEveryReferenceKindHasAStaticIcon(t *testing.T) {
	for kind := range refIcons {
		if RefIcon(kind, "") == nil {
			t.Errorf("%s has no icon", kind)
		}
	}
}
