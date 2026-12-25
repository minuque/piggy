package theme

import "testing"

func TestInlineIconSizeFollowsTextInTiers(t *testing.T) {
	for _, tc := range []struct{ ui, text, want float32 }{
		{12, TextMD, 14}, {14, TextXS, 12}, {14, TextSM, 14}, {14, TextMD, 14},
		{14, TextLG, 16}, {14, TextXL, 18}, {16, TextMD, 16}, {16, TextLG, 18},
	} {
		if got := InlineIconSize(ScalePx(tc.ui, tc.text)); got != tc.want {
			t.Errorf("UI size %v, text %v: icon = %v, want %v", tc.ui, tc.text, got, tc.want)
		}
	}
}
