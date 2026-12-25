package sessiontree

import (
	"fmt"
	"strings"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func benchTree(n int) gateway.SessionTreeView {
	kinds := []string{"user", "assistant", "tool", "tool", "assistant", "model"}
	text := strings.Repeat("Inspect the resolver and update the watcher. ", 4)
	nodes := make([]gateway.SessionTreeNode, n)
	parent := ""
	for i := range nodes {
		id := fmt.Sprintf("entry-%06d", i)
		if i%50 == 49 {
			parent = fmt.Sprintf("entry-%06d", i-20)
		}
		nodes[i] = gateway.SessionTreeNode{ID: id, ParentID: parent, Kind: kinds[i%len(kinds)], Text: fmt.Sprintf("%d %s", i, text)}
		parent = id
	}
	return gateway.SessionTreeView{LeafID: parent, Nodes: nodes}
}

func BenchmarkRowsKeystroke(b *testing.B) {
	for _, n := range []int{1000, 10000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			index := newTreeIndex(benchTree(n))
			queries := []string{"w", "wa", "watch", "99"}
			i := 0
			b.ReportAllocs()
			for b.Loop() {
				index.rows(FilterDefault, queries[i%len(queries)])
				i++
			}
		})
	}
}

func BenchmarkTreeLoaded(b *testing.B) {
	view := benchTree(10000)
	b.ReportAllocs()
	for b.Loop() {
		newTreeIndex(view).rows(FilterDefault, "")
	}
}
