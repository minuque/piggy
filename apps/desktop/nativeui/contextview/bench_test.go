package contextview

import (
	"fmt"
	"strings"
	"testing"

	"github.com/minuque/piggy/apps/desktop/nativeui/gateway"
)

func benchPreview(items int) *gateway.ContextUsagePreview {
	kinds := []string{"user", "assistant", "toolCall", "toolResult"}
	p := &gateway.ContextUsagePreview{}
	for i := range items {
		bucket := "conversation"
		if i%4 == 3 {
			bucket = "toolResults"
		}
		p.Items = append(p.Items, gateway.ContextPreviewItem{
			Bucket: bucket, Kind: kinds[i%4], Label: fmt.Sprintf("item %d", i), Tokens: i, Exact: true,
			Content: strings.Repeat("func Handle(ctx context.Context) error { return nil }\n", 40),
		})
	}
	return p
}

func BenchmarkPreviewKeystroke(b *testing.B) {
	p := benchPreview(1000)
	x := newPreviewIndex(p)
	queries := []string{"z", "zq", "zqx", "item 99"}
	i := 0
	b.ReportAllocs()
	for b.Loop() {
		previewRows(x, previewTabAll, previewInOrder, queries[i%len(queries)])
		i++
	}
}

func BenchmarkPreviewTabBar(b *testing.B) {
	p := benchPreview(1000)
	b.ReportAllocs()
	for b.Loop() {
		newPreviewIndex(p)
	}
}
