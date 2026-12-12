package magma

import (
	"sync"
	"time"
)

// Cell menyimpan satu nilai beserta waktu pengambilannya, aman dipakai
// bersamaan oleh pembaca (handler) dan penulis (loop refresh).
type Cell[T any] struct {
	mu  sync.RWMutex
	val T
	at  time.Time
	set bool
}

func (c *Cell[T]) Set(v T, at time.Time) {
	c.mu.Lock()
	c.val, c.at, c.set = v, at, true
	c.mu.Unlock()
}

func (c *Cell[T]) Get() (T, time.Time, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.val, c.at, c.set
}
