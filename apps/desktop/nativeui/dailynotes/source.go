package dailynotes

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui/richtext"
)

func parse(source string) richtext.Text {
	return richtext.ParseMarkdown(source)
}

func splitLines(s string) []string {
	return strings.Split(strings.TrimRight(s, "\n"), "\n")
}

func writtenKeys(t richtext.Text) []paragraphKey {
	list := slices.DeleteFunc(paragraphs(t), isBlank)
	return keysOf(list)
}

func compose(source string, doc richtext.Text) string {
	text := strings.TrimRight(doc.Markdown(), "\n")
	if strings.TrimSpace(text) == "" && strings.TrimSpace(source) == "" {
		return source
	}
	canon := strings.TrimRight(parse(source).Markdown(), "\n")
	if text == canon {
		return source
	}
	if text == "" {
		return ""
	}
	raw := splitLines(source)
	out := splitLines(text)
	for _, c := range slices.Backward(rebase(splitLines(canon), out, raw)) {
		if !c.conflict {
			out = slices.Replace(out, c.at, c.end, raw[c.from:c.to]...)
		}
	}
	kept := strings.Join(out, "\n") + "\n"
	if slices.Equal(writtenKeys(parse(kept)), writtenKeys(parse(text))) {
		return kept
	}
	return text + "\n"
}
