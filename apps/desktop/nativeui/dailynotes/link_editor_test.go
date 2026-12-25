package dailynotes

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/minuque/piggy/apps/desktop/locales"
)

func TestTypedMarkdownLinkBecomesALink(t *testing.T) {
	cases := []struct{ name, source, typed, want string }{
		{"行内链接", "", "看 [文档](https://example.com/a_b?x=1)", "看 [文档](https://example.com/a_b?x=1)"},
		{"网址带括号", "", "[维基](https://e.org/A_(b))", "[维基](<https://e.org/A_(b)>)"},
		{"没写协议补上", "", "[站点](www.example.com)", "[站点](https://www.example.com)"},
		{"列表里照样能写", "- 第一项", "[甲](https://a.cn)", "- 第一项[甲](https://a.cn)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc := richtext.NewDocument(parse(c.source))
			end := doc.Text().Len()
			doc.Edit(func(e *richtext.Edit) {
				e.ReplaceString(end, end, c.typed, richtext.Attributes{})
			})
			doc.SetSelection(doc.Text().Len(), doc.Text().Len())
			if !convertTypedLink(doc) {
				t.Fatal("not converted")
			}
			saved := compose(c.source, doc.Text())
			if saved != c.want+"\n" {
				t.Fatalf("saved %q", saved)
			}
			if again := compose(saved, parse(saved)); again != saved {
				t.Fatalf("reopened as %q", again)
			}
		})
	}
	for _, plain := range []string{"![图](https://a.cn/x.png)", "[ ](x y)", "[甲](javascript:alert(1))", "函数(a)", "[甲](./本地.md)"} {
		doc := richtext.NewDocument(richtext.NewText(plain))
		doc.SetSelection(doc.Text().Len(), doc.Text().Len())
		if convertTypedLink(doc) {
			t.Fatalf("%q must stay as typed", plain)
		}
	}
	code := richtext.NewDocument(parse("```\n[a](https://a.cn)\n```"))
	code.SetSelection(code.Text().Len(), code.Text().Len())
	if convertTypedLink(code) {
		t.Fatal("code must stay as typed")
	}
}

func TestTypingALinkInTheEditorSavesItAndUndoes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t, "开头\n")
		b.n.doc.SetSelection(2, 2)
		b.tt.Type("[文档](https://example.com)")
		b.tt.Advance(100 * time.Millisecond)
		b.tt.Type("后文")
		b.until("the link", func() bool { return b.stored() == "开头[文档](https://example.com)后文" })
		if n := b.n; n.doc.Text().AttributesAt(3).Link != "https://example.com" || n.doc.Text().AttributesAt(5).Link != "" {
			t.Fatalf("text = %q", b.text())
		}
		b.tt.Key(ui.Cmd, ui.KeyZ)
		b.tt.Key(ui.Cmd, ui.KeyZ)
		b.tt.Advance(50 * time.Millisecond)
		if got := b.n.doc.Text().PlainText(); got != "开头[文档](https://example.com)" {
			t.Fatalf("undo gives back %q", got)
		}
	})
}

func TestLinkEditorLinksTheSelection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t, "这里有文档\n")
		b.n.doc.SetSelection(3, 5)
		b.tt.Key(ui.Cmd, ui.KeyK)
		b.tt.Advance(300 * time.Millisecond)
		if !b.s.link.open.Peek() {
			t.Fatal("the shortcut must ask for the URL")
		}
		b.tt.Type("not a url")
		b.tt.Advance(50 * time.Millisecond)
		if !b.tt.HasText(locales.DailyLinkInvalid()) {
			t.Fatal("an unusable URL must be explained")
		}
		b.s.link.text.Set("example.com/x")
		b.tt.Advance(50 * time.Millisecond)
		b.s.saveLink()
		b.until("the link", func() bool { return b.stored() == "这里有[文档](https://example.com/x)" })
		b.s.startLink()
		if got := b.s.link.text.Peek(); got != "https://example.com/x" {
			t.Fatalf("editing starts from %q", got)
		}
		b.s.link.text.Set("")
		b.s.saveLink()
		b.until("the link to go", func() bool { return b.stored() == "这里有文档" })
	})
}

func TestDeletedCommentCanComeBack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := open(t, "这句要改\n")
		var undo func()
		b.s.hub.Hooks.OnActionNotice = func(_, text, _ string, action func()) {
			if text == locales.DailyCommentRemoved() {
				undo = action
			}
		}
		b.remark("口语一点")
		b.tt.Key(0, ui.KeyEnter)
		b.until("the comment", func() bool { return b.commented() == 1 && len(b.n.comments.Peek()) == 1 })
		kept := b.n.comments.Peek()[0]
		b.s.removeComment(kept)
		b.until("the undo offer", func() bool { return undo != nil })
		if b.commented() != 0 {
			t.Fatal("the comment must be gone")
		}
		undo()
		b.until("the comment to return", func() bool { return b.commented() == 1 })
		if b.g.comments[0] != kept {
			t.Fatalf("restored %+v", b.g.comments[0])
		}
	})
}
