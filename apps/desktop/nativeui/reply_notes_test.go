package nativeui

import (
	"image/png"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/session"
)

const notesReply = "先写盘再广播，见 `src/store/session.ts:12`。\n\n1. **写盘**成功\n2. 再广播\n"

func settle(tt *ui.Tester) {
	for range 40 {
		tt.Advance(16 * time.Millisecond)
	}
}

func noteShot(t *testing.T, tt *ui.Tester, name string) {
	dir := os.Getenv("NOTE_SHOTS")
	if dir == "" {
		return
	}
	f, err := os.Create(dir + "/" + name + ".png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	_ = png.Encode(f, tt.Image())
}

func annotateLine(t *testing.T, tt *ui.Tester, prefix string) {
	t.Helper()
	for _, text := range tt.Texts() {
		if !strings.HasPrefix(text, prefix) {
			continue
		}
		r, _ := tt.Find(text)
		tt.Drag(ui.Point{X: r.X + 1, Y: r.Y + r.H/2}, ui.Point{X: r.X + r.W - 2, Y: r.Y + r.H/2})
		settle(tt)
		noteShot(t, tt, "bar")
		if err := tt.Click("批注"); err != nil {
			t.Fatal(err)
		}
		settle(tt)
		return
	}
	t.Fatalf("no text starts with %q", prefix)
}

func notesWorkbench(t *testing.T) (*Workbench, *ui.Tester) {
	wb := chatRedirectWorkbench(t)
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1", Name: "主会话", Cwd: `G:\AICode\piggy`, Phase: "idle", Attached: true,
		Model: gateway.ModelRef{Provider: "faux", ID: "faux-1"}, Revision: 2,
		Transcript: []gateway.TranscriptItem{
			{ID: "a1", Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "text", Text: notesReply}}},
		},
	})
	tt := ui.NewTester(wb.View, 1100, 720)
	settle(tt)
	return wb, tt
}

func draftQuotes(wb *Workbench) (string, []session.ReplyQuote) {
	body, chips := session.SplitDraftChips(wb.composer.Draft())
	var quotes []session.ReplyQuote
	for _, chip := range chips {
		if quote, ok := chip.(session.ReplyQuote); ok {
			quotes = append(quotes, quote)
		}
	}
	return body, quotes
}

func TestNotesBecomeEditableChips(t *testing.T) {
	wb, tt := notesWorkbench(t)

	annotateLine(t, tt, "先写盘")
	tt.Compose("wei", 3)
	tt.Key(0, ui.KeyEnter)
	if got := wb.composer.Draft(); got != "" {
		t.Fatalf("enter while composing inserted %q", got)
	}
	tt.Compose("", 0)
	tt.Type("为什么 *要* [先] `写")
	settle(tt)
	noteShot(t, tt, "editor")
	tt.Key(0, ui.KeyEnter)
	settle(tt)
	tt.Type("接着写")
	settle(tt)
	noteShot(t, tt, "chip")
	body, quotes := draftQuotes(wb)
	if len(quotes) != 1 || quotes[0].EntryID != "a1" || quotes[0].SessionID != "s1" ||
		quotes[0].Quote != "先写盘再广播，见 `src/store/session.ts:12`。" || quotes[0].Comment != "为什么 *要* [先] `写" {
		t.Fatalf("quotes = %+v", quotes)
	}
	if body != session.DraftChipMark+" 接着写" {
		t.Fatalf("body = %q", body)
	}

	draft := wb.composer.Draft()
	wb.composer.Reset(draft)
	if got := wb.composer.Draft(); got != draft {
		t.Fatalf("draft changed on reload: %q, want %q", got, draft)
	}
	settle(tt)

	annotateLine(t, tt, "再广播")
	tt.Key(0, ui.KeyEscape)
	settle(tt)
	if got := wb.composer.Draft(); got != draft {
		t.Fatalf("escape changed the draft: %q", got)
	}

	input := wb.composer.Input.Bounds()
	chip := input.X
	for _, run := range wb.composer.Doc.Text().Runs(0, 1) {
		chip += run.Attributes.Attachment.Width
	}
	pencil := ui.Point{X: chip - 6, Y: input.Y + 11}
	tt.ClickAt(pencil)
	settle(tt)
	noteShot(t, tt, "edit")
	if !wb.composer.Input.Valid() || wb.composer.Draft() != draft {
		t.Fatal("opening the note changed the draft")
	}
	tt.Type("？")
	tt.Key(0, ui.KeyEnter)
	settle(tt)
	if _, quotes := draftQuotes(wb); len(quotes) != 1 || quotes[0].Comment != "为什么 *要* [先] `写？" {
		t.Fatalf("edited quotes = %+v", quotes)
	}

	tt.ClickAt(ui.Point{X: input.X + 30, Y: input.Y + 11})
	for range 30 {
		tt.Advance(16 * time.Millisecond)
	}
	noteShot(t, tt, "jump")

	href := quotes[0]
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1", Name: "主会话", Cwd: `G:\AICode\piggy`, Phase: "idle", Attached: true,
		Model: gateway.ModelRef{Provider: "faux", ID: "faux-1"}, Revision: 3,
		Transcript: []gateway.TranscriptItem{
			{ID: "u9", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: session.JoinDraftChips(
				session.DraftChipMark+" "+session.DraftChipMark, []session.DraftChip{href, session.ReplyQuote{SessionID: "s1", EntryID: "a1", Quote: strings.Repeat("再广播一长段文字", 20), Comment: "第二条", Label: "x"}})}}},
		},
	})
	settle(tt)
	noteShot(t, tt, "card")
	tt.SetDark(true)
	settle(tt)
	noteShot(t, tt, "card-dark")
}

func TestPastedChipCopiesEditSeparately(t *testing.T) {
	wb, tt := notesWorkbench(t)
	if !wb.composer.AppendQuote(wb.hub, "a1", "再广播", "") {
		t.Fatal("quote refused")
	}
	settle(tt)
	doc := wb.composer.Doc
	doc.Insert(doc.Text().Slice(0, 1))
	tt.Type("完")
	settle(tt)
	seen := map[any]bool{}
	for _, run := range doc.Text().Runs(0, doc.Text().Len()) {
		if a := run.Attributes.Attachment; a != nil {
			seen[a.Data] = true
		}
	}
	if _, quotes := draftQuotes(wb); len(seen) != 2 || len(quotes) != 2 {
		t.Fatalf("chips = %d, quotes = %d", len(seen), len(quotes))
	}
}

func TestSelectReplyWithUnmountedAssistantSlot(t *testing.T) {
	wb := chatRedirectWorkbench(t)
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1", Name: "主会话", Cwd: `G:\AICode\piggy`, Phase: "idle", Attached: true,
		Model: gateway.ModelRef{Provider: "faux", ID: "faux-1"}, Revision: 2,
		Transcript: []gateway.TranscriptItem{
			{ID: "a1", Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "text", Text: "历史回答"}}},
			{ID: "a2", Role: "assistant", Status: "aborted"},
			{ID: "a3", Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "text", Text: notesReply}}},
		},
	})
	tt := ui.NewTester(wb.View, 1100, 720)
	settle(tt)

	annotateLine(t, tt, "先写盘")
	tt.Type("批注")
	settle(tt)
	tt.Key(0, ui.KeyEnter)
	settle(tt)
	_, quotes := draftQuotes(wb)
	if len(quotes) != 1 || quotes[0].EntryID != "a3" || quotes[0].Comment != "批注" {
		t.Fatalf("quotes = %+v", quotes)
	}
}

func TestOpenQuoteScrollsInsideLongReply(t *testing.T) {
	wb, tt := notesWorkbench(t)
	long := strings.Repeat("这一段只是把回复撑长。\n\n", 80) + "要找的 **这句话** 在这里。\n\n" + strings.Repeat("后面还有很多内容。\n\n", 80)
	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1", Name: "主会话", Cwd: `G:\AICode\piggy`, Phase: "idle", Attached: true,
		Model: gateway.ModelRef{Provider: "faux", ID: "faux-1"}, Revision: 3,
		Transcript: []gateway.TranscriptItem{
			{ID: "a2", Role: "assistant", Status: "complete", Content: []gateway.ContentPart{{Type: "text", Text: long}}},
		},
	})
	settle(tt)
	wb.transcript.OpenQuote("s1", "a2", "要找的 **这句话**")
	settle(tt)
	noteShot(t, tt, "long")
	r, ok := tt.Find("要找的 这句话 在这里。")
	if !ok || r.Y < 40 || r.Y > 600 {
		t.Fatalf("quoted text at %+v, found %v", r, ok)
	}
}

func TestBoardReferencesAreChips(t *testing.T) {
	wb, tt := notesWorkbench(t)
	one := "- a rectangle · \"甲\""
	many := one + "\n- b text · \"第一行\"\n- c arrow · a -> b"
	wb.composer.AppendBoardReference(wb.hub, "s1", "画板上的 1 个元素", one)
	wb.composer.AppendBoardReference(wb.hub, "s1", "画板上的 3 个元素", many)
	settle(tt)
	tt.Type("改一下")
	settle(tt)
	doc := wb.composer.Doc
	if got := wb.composer.PlainDraft(); got != "\uFFFC \uFFFC 改一下" {
		t.Fatalf("shows %q", got)
	}
	body, chips := session.SplitDraftChips(wb.composer.Draft())
	want := []session.DraftChip{
		session.BoardQuote{SessionID: "s1", Label: "画板上的 1 个元素", Text: one},
		session.BoardQuote{SessionID: "s1", Label: "画板上的 3 个元素", Text: many},
	}
	if body != session.DraftChipMark+" "+session.DraftChipMark+" 改一下" || !slices.Equal(chips, want) {
		t.Fatalf("draft = %q %+v", body, chips)
	}
	draft := wb.composer.Draft()
	wb.composer.Reset(draft)
	if got := wb.composer.Draft(); got != draft {
		t.Fatalf("reload changed the draft: %q", got)
	}
	settle(tt)
	doc.SetSelection(3, 3)
	settle(tt)
	tt.Key(0, ui.KeyBackspace)
	settle(tt)
	if _, chips := session.SplitDraftChips(wb.composer.Draft()); !slices.Equal(chips, want[:1]) || wb.composer.PlainDraft() != "\uFFFC  改一下" {
		t.Fatalf("backspace left %q", wb.composer.Draft())
	}

	wb.hub.ApplySessionSnapshot(gateway.SessionSnapshot{
		ID: "s1", Name: "主会话", Cwd: `G:\AICode\piggy`, Phase: "idle", Attached: true,
		Model: gateway.ModelRef{Provider: "faux", ID: "faux-1"}, Revision: 3,
		Transcript: []gateway.TranscriptItem{
			{ID: "u9", Role: "user", Content: []gateway.ContentPart{{Type: "text", Text: draft}}},
		},
	})
	settle(tt)
	noteShot(t, tt, "board-chips")
	shown := strings.Join(tt.Texts(), "\n")
	if strings.Contains(shown, "piggy-part") || strings.Contains(shown, "piggy-context") || strings.Contains(shown, "](") {
		t.Fatalf("raw links leaked: %q", shown)
	}
	for _, label := range []string{"画板上的 1 个元素", "画板上的 3 个元素"} {
		if !strings.Contains(shown, label) {
			t.Fatalf("bubble misses %q: %q", label, shown)
		}
	}
}
