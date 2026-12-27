package helpers

import (
	"strconv"
	"sync/atomic"
)

// AtomicCounter provides unique string segments in a thread-safe way.
// The zero value is an initialized instance.
type AtomicCounter struct {
	// value counts the currently executed scenario.
	value atomic.Uint32
}

// NextAsString provides a globally unique text each time it is called.
func (self *AtomicCounter) NextAsString() string {
	return strconv.FormatUint(uint64(self.value.Add(1)), 10)
}
