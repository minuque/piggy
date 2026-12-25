package nativeui

import "sync"

type uiQueue struct {
	mu      sync.Mutex
	post    func(func())
	pending []func()
}

func (q *uiQueue) run(fn func()) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.post == nil {
		q.pending = append(q.pending, fn)
		return
	}
	q.post(fn)
}

func (q *uiQueue) attach(post func(func())) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.post = post
	for _, fn := range q.pending {
		post(fn)
	}
	q.pending = nil
}
