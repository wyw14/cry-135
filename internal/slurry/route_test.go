package slurry

import (
	"sync"
	"testing"
)

// TestLeaseBookAcquireBoundedUnderConcurrency reproduces the return-slurry
// capacity arbitration race: concurrent acquire requests whose total demand
// exceeds the book capacity must not collectively be granted more than the
// capacity. Before the fix the check and the commit in Acquire were split by a
// lock-released sleep, so parallel callers all passed the check against a stale
// used counter and over-committed the return line, which is what stacked the
// pump-group flow and drove the return-slurry pressure over limit.
func TestLeaseBookAcquireBoundedUnderConcurrency(t *testing.T) {
	const capacity = 100
	const workers = 8
	const each = 20 // total demand 160 > capacity 100

	book := NewLeaseBook(capacity)
	var wg sync.WaitGroup
	wg.Add(workers)
	granted := make(chan Lease, workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			lease, err := book.Acquire("advance", each)
			if err == nil {
				granted <- lease
			}
		}()
	}
	wg.Wait()
	close(granted)

	total := 0
	for lease := range granted {
		total += lease.Capacity
	}
	if total > capacity {
		t.Fatalf("granted return-line capacity %d exceeded book capacity %d", total, capacity)
	}
	used, bookCapacity, leases := book.Usage()
	if used > bookCapacity {
		t.Fatalf("used %d exceeded capacity %d (leases=%d)", used, bookCapacity, len(leases))
	}
	if used != total {
		t.Fatalf("used %d != granted total %d", used, total)
	}
}

// TestLeaseBookAcquireRejectsOverCapacity ensures a single request that exceeds
// remaining capacity is denied (route not granted) so the unapproved task cannot
// proceed to start its pump group.
func TestLeaseBookAcquireRejectsOverCapacity(t *testing.T) {
	book := NewLeaseBook(100)
	if _, err := book.Acquire("advance", 60); err != nil {
		t.Fatalf("first acquire failed: %v", err)
	}
	if _, err := book.Acquire("flush", 60); err == nil {
		t.Fatal("second acquire must be rejected when remaining capacity is insufficient")
	}
	used, _, _ := book.Usage()
	if used != 60 {
		t.Fatalf("used = %d, want 60 after one rejected acquire", used)
	}
}

func TestLeaseBookReleaseRestoresCapacity(t *testing.T) {
	book := NewLeaseBook(100)
	lease, err := book.Acquire("advance", 60)
	if err != nil {
		t.Fatalf("acquire failed: %v", err)
	}
	if !book.Release(lease.ID) {
		t.Fatal("release reported failure")
	}
	if _, _, leases := book.Usage(); len(leases) != 0 {
		t.Fatalf("expected no leases after release, got %d", len(leases))
	}
	if _, err := book.Acquire("flush", 100); err != nil {
		t.Fatalf("full capacity must be available after release: %v", err)
	}
}
