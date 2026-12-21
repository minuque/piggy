package sessiontree

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/minuque/piggy/apps/desktop/locales"
	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
	"github.com/minuque/piggy/apps/desktop/nativeui/theme"
)

type Filter int

const (
	FilterDefault Filter = iota
	FilterNoTools
	FilterUser
	FilterLabeled
	FilterAll
)

type Row struct {
	Node    gateway.SessionTreeNode
	Depth   int
	Current bool
}

func bookkeeping(kind string) bool {
	switch kind {
	case "model", "thinking", "title", "label", "custom", "context_edit":
		return true
	}
	return false
}

func passes(n gateway.SessionTreeNode, filter Filter, leafID string) bool {
	if n.Kind == "other" {
		return false
	}
	if n.Kind == "assistant" && n.Text == "" && n.ID != leafID {
		return false
	}
	switch filter {
	case FilterUser:
		return n.Kind == "user"
	case FilterNoTools:
		return !bookkeeping(n.Kind) && n.Kind != "tool"
	case FilterLabeled:
		return n.Label != ""
	case FilterAll:
		return true
	}
	return !bookkeeping(n.Kind)
}

func matches(n gateway.SessionTreeNode, tokens []string) bool {
	if len(tokens) == 0 {
		return true
	}
	text := strings.ToLower(strings.Join([]string{n.Label, n.Kind, KindLabel(n.Kind), n.Text}, " "))
	for _, t := range tokens {
		if !strings.Contains(text, t) {
			return false
		}
	}
	return true
}

func Rows(view gateway.SessionTreeView, filter Filter, query string) []Row {
	tokens := strings.Fields(strings.ToLower(query))
	byID := make(map[string]gateway.SessionTreeNode, len(view.Nodes))
	children := make(map[string][]string, len(view.Nodes))
	for _, n := range view.Nodes {
		byID[n.ID] = n
		children[n.ParentID] = append(children[n.ParentID], n.ID)
	}

	holdsLeaf := make(map[string]bool, len(view.Nodes))
	for id := view.LeafID; id != ""; id = byID[id].ParentID {
		if _, ok := byID[id]; !ok || holdsLeaf[id] {
			break
		}
		holdsLeaf[id] = true
	}

	visible := make(map[string]bool, len(view.Nodes))
	for _, n := range view.Nodes {
		visible[n.ID] = passes(n, filter, view.LeafID) && matches(n, tokens)
	}

	visChildren := make(map[string][]string)
	var collect func(parent, visParent string)
	collect = func(parent, visParent string) {
		ids := slices.Clone(children[parent])
		slices.SortStableFunc(ids, func(a, b string) int {
			switch {
			case holdsLeaf[a] && !holdsLeaf[b]:
				return -1
			case holdsLeaf[b] && !holdsLeaf[a]:
				return 1
			}
			return 0
		})
		for _, id := range ids {
			next := visParent
			if visible[id] {
				visChildren[visParent] = append(visChildren[visParent], id)
				next = id
			}
			collect(id, next)
		}
	}
	collect("", "")

	rows := make([]Row, 0, len(visible))
	var walk func(parent string, depth int)
	walk = func(parent string, depth int) {
		kids := visChildren[parent]
		childDepth := depth
		if len(kids) > 1 {
			childDepth = depth + 1
		}
		for _, id := range kids {
			rows = append(rows, Row{Node: byID[id], Depth: childDepth, Current: id == view.LeafID})
			walk(id, childDepth)
		}
	}
	walk("", 0)
	return rows
}

func KindColors(kind string) (style.Color, style.Color) {
	var fg style.Color
	switch kind {
	case "user":
		fg = theme.ContextMessages
	case "assistant":
		fg = theme.ContextPrompt
	case "tool":
		fg = theme.ContextTools
	case "bash":
		fg = theme.ContextMcp
	case "compaction", "branch_summary":
		fg = theme.ContextMemory
	case "custom":
		fg = theme.ContextSkills
	default:
		return style.Palette.TextMuted, theme.HoverBg
	}
	return fg, fg.Alpha(0.14)
}

func KindLabel(kind string) string {
	switch kind {
	case "user":
		return locales.TreeKindUser()
	case "assistant":
		return locales.TreeKindAssistant()
	case "tool":
		return locales.TreeKindTool()
	case "bash":
		return locales.TreeKindBash()
	case "custom":
		return locales.TreeKindCustom()
	case "compaction":
		return locales.TreeKindCompaction()
	case "branch_summary":
		return locales.TreeKindBranchSummary()
	case "model":
		return locales.TreeKindModel()
	case "thinking":
		return locales.TreeKindThinking()
	case "title":
		return locales.TreeKindTitle()
	case "label":
		return locales.TreeKindLabel()
	case "context_edit":
		return locales.TreeKindContextEdit()
	}
	return kind
}
