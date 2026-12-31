package composer

import (
	"slices"
	"testing"
)

func TestSlashSearchRanksNamesAndKeepsDescriptionsAsFallback(t *testing.T) {
	groups := func() []slashGroup {
		return []slashGroup{
			{"hdr:commands", "命令", []MenuItem{
				{Kind: "builtin", Name: "compact", Detail: "clear context 压缩上下文"},
				{Kind: "extension", Name: "cached-compaction", Detail: "cache"},
			}},
			{"hdr:skills", "技能", []MenuItem{
				{Kind: "skill", Name: "skill:clear", Detail: "wipe"},
				{Kind: "skill", Name: "skill:verify-ui", Detail: "screenshots"},
			}},
		}
	}
	for q, want := range map[string][]string{
		"clear":    {"hdr:skills", "skill:clear"},
		"compact":  {"hdr:commands", "compact", "cached-compaction"},
		"cc":       {"hdr:commands", "cached-compaction"},
		"vu":       {"hdr:skills", "skill:verify-ui"},
		"skill:ve": {"hdr:skills", "skill:verify-ui"},
		"sk":       {"hdr:skills", "skill:clear", "skill:verify-ui"},
		"context":  {"hdr:commands", "compact"},
		"ontext":   nil,
		"压缩":       {"hdr:commands", "compact"},
	} {
		var got []string
		for _, it := range rankSlashGroups(groups(), q) {
			if it.Header {
				got = append(got, it.Key)
				continue
			}
			got = append(got, it.Name)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q: got %v, want %v", q, got, want)
		}
	}
}
