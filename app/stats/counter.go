package stats

import "sync/atomic"

// Counter is an implementation of stats.Counter.
type counterImpl struct {
	value atomic.Int64
}

// Value implements stats.Counter.
func (c *counterImpl) Value() int64 {
	return c.value.Load()
}

// Set implements stats.Counter.
func (c *counterImpl) Set(newValue int64) int64 {
	return c.value.Swap(newValue)
}

// Add implements stats.Counter.
func (c *counterImpl) Add(delta int64) int64 {
	return c.value.Add(delta)
}
