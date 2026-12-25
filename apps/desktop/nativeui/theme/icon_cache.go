package theme

import "sync"

type iconCache[T any] struct {
	mu    sync.Mutex
	icons map[string]T
}

func (c *iconCache[T]) get(name string, load func() T) T {
	c.mu.Lock()
	defer c.mu.Unlock()
	if icon, ok := c.icons[name]; ok {
		return icon
	}
	icon := load()
	if c.icons == nil {
		c.icons = map[string]T{}
	}
	c.icons[name] = icon
	return icon
}
