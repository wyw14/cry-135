package slurry

import (
	"sync"
	"testing"
)

func TestConcurrentSlurryOperationsRespectReturnLineCapacity(t *testing.T) {
	coordinator := NewCoordinator(NewState(), NewLeaseBook(100))
	start := make(chan struct{})
	results := make(chan error, 2)
	var wait sync.WaitGroup
	for _, owner := range []string{"advance", "flush"} {
		wait.Add(1)
		go func(owner string) {
			defer wait.Done()
			<-start
			_, err := coordinator.ReserveReturnLine(owner, 60)
			results <- err
		}(owner)
	}
	close(start)
	wait.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	used, capacity, _ := coordinator.Capacity()
	if successes != 1 || used > capacity {
		t.Fatalf("capacity overbooked: successes=%d used=%d capacity=%d", successes, used, capacity)
	}
}
