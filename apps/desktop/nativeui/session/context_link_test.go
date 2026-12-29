package session

import "testing"

func TestSessionContextLinkParsesBackAsSessionRef(t *testing.T) {
	label, href, ok := SessionContextLink("sess-a", "修复 [登录] 流程")
	if !ok {
		t.Fatal("valid session id should make a link")
	}
	parsed := ParseUserMessage("看看 ["+label+"]("+href+") 的结论", 0)
	var got *UserPart
	for i := range parsed.Parts {
		if parsed.Parts[i].Kind == UserPartSessionRef {
			got = &parsed.Parts[i]
		}
	}
	if got == nil || got.SessionID != "sess-a" || got.Label != label {
		t.Fatalf("expected session ref sess-a, got %+v", parsed.Parts)
	}
	if _, _, ok := SessionContextLink("bad id/../x", "t"); ok {
		t.Fatal("invalid session id should not make a link")
	}
}

func TestFormatBrowserPageRefSanitizesDraftSessionID(t *testing.T) {
	for _, sid := range []string{"", `draft:G:\AICode\piggy`} {
		link := FormatBrowserPageRef(sid, "bad/tab", "https://example.com", "首页")
		_, chips := SplitDraftChips("参考 " + link)
		if len(chips) != 1 {
			t.Fatalf("sid=%q link=%q failed to parse as chip: %+v", sid, link, chips)
		}
		parts := ParseUserMessage("参考 "+link, 0).Parts
		var found bool
		for _, p := range parts {
			if p.Kind == UserPartBrowserRef && p.SessionID == "draft" && p.EntryID == "tab-1" && p.Label == "首页" {
				found = true
			}
		}
		if !found {
			t.Fatalf("sid=%q link=%q parsed unexpected parts: %+v", sid, link, parts)
		}
	}
}
