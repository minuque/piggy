package boarddraw

import (
	"errors"
	"fmt"
)

var ErrTooComplex = errors.New("the board is too complex to draw")

const (
	maxGeneratedOps = 4_000_000
	maxWorkSteps    = 1 << 24
	maxFillEdges    = 10_000
)

type workBudget struct {
	ops      int
	steps    int
	exceeded string
}

func newWorkBudget() *workBudget {
	return &workBudget{ops: maxGeneratedOps, steps: maxWorkSteps}
}

func (b *workBudget) spend(n int) bool {
	if b == nil {
		return true
	}
	if b.exceeded != "" {
		return false
	}
	b.ops -= n
	if b.ops < 0 {
		b.exceeded = "generated geometry"
		return false
	}
	return true
}

func (b *workBudget) step(n int) bool {
	if b == nil {
		return true
	}
	if b.exceeded != "" {
		return false
	}
	b.steps -= n
	if b.steps < 0 {
		b.exceeded = "fill and curve work"
		return false
	}
	return true
}

func (b *workBudget) ok() bool { return b == nil || b.exceeded == "" }

func (b *workBudget) fail(reason string) {
	if b != nil && b.exceeded == "" {
		b.exceeded = reason
	}
}

func (b *workBudget) err() error {
	if b == nil || b.exceeded == "" {
		return nil
	}
	return fmt.Errorf("%w: %s exceeds the renderer's work budget", ErrTooComplex, b.exceeded)
}
