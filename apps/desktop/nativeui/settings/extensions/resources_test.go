package extensions

import (
	"strings"
	"testing"

	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func TestPromptNameIsCheckedBeforeCreating(t *testing.T) {
	existing := []resourceRow{{Name: "Review"}}
	for name, want := range map[string]string{
		"release":               "",
		"发版-说明_2.0":             "",
		"":                      locales.PromptNameEmpty(),
		"review":                locales.PromptNameExists(),
		"..":                    locales.PromptNameInvalid(),
		"../auth":               locales.PromptNameInvalid(),
		`a\b`:                   locales.PromptNameInvalid(),
		"C:x":                   locales.PromptNameInvalid(),
		"a b":                   locales.PromptNameInvalid(),
		".env":                  locales.PromptNameInvalid(),
		"nul":                   locales.PromptNameInvalid(),
		strings.Repeat("长", 65): locales.PromptNameTooLong(promptNameLimit),
		strings.Repeat("𠮷", 63): "",
		strings.Repeat("𠮷", 64): locales.PromptNameTooManyBytes(),
	} {
		if got := promptNameError(name, existing); got != want {
			t.Errorf("%q → %q, want %q", name, got, want)
		}
	}
}

func rowStates(rows []resourceRow) map[string]resourceStatus {
	out := map[string]resourceStatus{}
	for _, row := range rows {
		out[row.FilePath] = row.Status
	}
	return out
}

func TestDiagnosticsLandOnTheirRows(t *testing.T) {
	own, inherited := resourceRows(
		[]resourceRow{{Name: "show", FilePath: "project/show", Enabled: true}, {Name: "off", FilePath: "project/off"}},
		[]resourceRow{{Name: "show", FilePath: "global/show", Enabled: true}, {Name: "off", FilePath: "global/off", Enabled: true}},
		[]gateway.DiagnosticItem{
			{Kind: "collision", Name: "show", Path: "global/show", Message: "taken"},
			{Kind: "broken", Name: "bad", Path: "project/bad", Message: "yaml"},
			{Kind: "broken", Name: "twin", Path: "project/twin"},
			{Kind: "collision", Name: "twin", Path: "project/twin", Message: "taken"},
		},
	)
	want := map[string]resourceStatus{"project/show": resourceWins, "project/off": resourcePlain, "project/bad": resourceBroken, "project/twin": resourceUnused}
	got := rowStates(own)
	if len(got) != len(want) || len(own) != len(want) {
		t.Fatalf("own rows %+v", own)
	}
	for path, status := range want {
		if got[path] != status {
			t.Errorf("%s: status %v, want %v", path, got[path], status)
		}
	}
	states := rowStates(inherited)
	if states["global/show"] != resourceCovered || states["global/off"] != resourcePlain {
		t.Errorf("inherited %+v", inherited)
	}
}
