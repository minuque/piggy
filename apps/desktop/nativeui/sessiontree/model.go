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

func passes(n *gateway.SessionTreeNode, filter Filter, leafID string) bool {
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

type indexedNode struct {
	node   gateway.SessionTreeNode
	parent int
	text   string
}

type treeIndex struct {
	leafID   string
	nodes    []indexedNode
	readable bool
}

func newTreeIndex(view gateway.SessionTreeView) *treeIndex {
	byID := make(map[string]int, len(view.Nodes))
	children := make(map[string][]int, len(view.Nodes))
	for i := range view.Nodes {
		byID[view.Nodes[i].ID] = i
		children[view.Nodes[i].ParentID] = append(children[view.Nodes[i].ParentID], i)
	}
	holdsLeaf := make([]bool, len(view.Nodes))
	for id := view.LeafID; id != ""; {
		i, ok := byID[id]
		if !ok || holdsLeaf[i] {
			break
		}
		holdsLeaf[i] = true
		id = view.Nodes[i].ParentID
	}

	type pending struct{ node, parent int }
	x := &treeIndex{leafID: view.LeafID, nodes: make([]indexedNode, 0, len(view.Nodes))}
	var stack []pending
	push := func(id string, parent int) {
		kids := children[id]
		leaf := slices.IndexFunc(kids, func(i int) bool { return holdsLeaf[i] })
		for k, i := range slices.Backward(kids) {
			if k != leaf {
				stack = append(stack, pending{i, parent})
			}
		}
		if leaf >= 0 {
			stack = append(stack, pending{kids[leaf], parent})
		}
	}
	push("", -1)
	for len(stack) > 0 {
		next := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		x.nodes = append(x.nodes, indexedNode{node: view.Nodes[next.node], parent: next.parent})
		push(view.Nodes[next.node].ID, len(x.nodes)-1)
	}
	return x
}

func (x *treeIndex) readText() {
	if x.readable {
		return
	}
	x.readable = true
	for i := range x.nodes {
		n := &x.nodes[i].node
		x.nodes[i].text = strings.ToLower(strings.Join([]string{n.Label, n.Kind, KindLabel(n.Kind), n.Text}, " "))
	}
}

func (x *treeIndex) rows(filter Filter, query string) []Row {
	tokens := strings.Fields(strings.ToLower(query))
	if len(tokens) > 0 {
		x.readText()
	}
	type place struct {
		parent, kids, depth int
		visible             bool
	}
	places := make([]place, len(x.nodes)+1)
	root := len(x.nodes)
	shown := 0
	for i := range x.nodes {
		n := &x.nodes[i]
		p := &places[i]
		switch {
		case n.parent < 0:
			p.parent = root
		case places[n.parent].visible:
			p.parent = n.parent
		default:
			p.parent = places[n.parent].parent
		}
		p.visible = passes(&n.node, filter, x.leafID) && !slices.ContainsFunc(tokens, func(t string) bool { return !strings.Contains(n.text, t) })
		if p.visible {
			places[p.parent].kids++
			shown++
		}
	}
	rows := make([]Row, 0, shown)
	for i := range x.nodes {
		p := &places[i]
		if !p.visible {
			continue
		}
		p.depth = places[p.parent].depth
		if places[p.parent].kids > 1 {
			p.depth++
		}
		rows = append(rows, Row{Node: x.nodes[i].node, Depth: p.depth, Current: x.nodes[i].node.ID == x.leafID})
	}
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
