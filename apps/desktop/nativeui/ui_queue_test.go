package nativeui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRunUIWaitsForTheWindow(t *testing.T) {
	wb := NewWorkbench(WorkbenchOptions{})
	defer wb.Close()
	var ran []int
	for i := range 3 {
		done := make(chan struct{})
		go func() {
			defer close(done)
			wb.hub.RunUI(func() { ran = append(ran, i) })
		}()
		<-done
	}
	if len(ran) != 0 {
		t.Fatalf("ran %v on background goroutines before a window was attached", ran)
	}
	tt := ui.NewTester(wb.View, 1100, 720)
	tt.Frame()
	if !slices.Equal(ran, []int{0, 1, 2}) {
		t.Fatalf("ran %v after the first frame, want 0 1 2 in order", ran)
	}
}
