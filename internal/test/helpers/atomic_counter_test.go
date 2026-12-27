package helpers_test

import (
	"sync"
	"testing"

	"github.com/git-town/git-town/v24/internal/test/helpers"
	"github.com/shoenig/test/must"
)

func TestAtomicCounter(t *testing.T) {
	t.Parallel()

	t.Run("concurrent calls provide unique values", func(t *testing.T) {
		t.Parallel()
		counter := helpers.AtomicCounter{}
		goroutineCount := 64
		callsPerGoroutine := 1000
		results := make([][]string, goroutineCount)
		var waitGroup sync.WaitGroup
		for goroutineIndex := range goroutineCount {
			waitGroup.Go(func() {
				for range callsPerGoroutine {
					results[goroutineIndex] = append(results[goroutineIndex], counter.NextAsString())
				}
			})
		}
		waitGroup.Wait()
		uniqueValues := make(map[string]struct{}, goroutineCount*callsPerGoroutine)
		for _, goroutineResults := range results {
			for _, value := range goroutineResults {
				uniqueValues[value] = struct{}{}
			}
		}
		must.EqOp(t, goroutineCount*callsPerGoroutine, len(uniqueValues))
	})

	t.Run("sequential calls", func(t *testing.T) {
		t.Parallel()
		counter := helpers.AtomicCounter{}
		must.EqOp(t, "1", counter.NextAsString())
		must.EqOp(t, "2", counter.NextAsString())
		must.EqOp(t, "3", counter.NextAsString())
	})
}
