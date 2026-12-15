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
