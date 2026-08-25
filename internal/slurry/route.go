package slurry

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Lease struct {
	ID       string    `json:"id"`
	Owner    string    `json:"owner"`
	Capacity int       `json:"capacity"`
	Acquired time.Time `json:"acquired"`
}

type LeaseBook struct {
	mu       sync.Mutex
	capacity int
	used     int
	leases   map[string]Lease
}

func NewLeaseBook(capacity int) *LeaseBook {
	return &LeaseBook{capacity: capacity, leases: map[string]Lease{}}
}

// Acquire arbitrates return-slurry line capacity. The capacity check and the
// commitment of the lease must be a single atomic critical section: if the lock
// is released between them, two concurrent callers (e.g. normal advance and
// line flush) each observe a stale used counter, both pass the check, and both
// commit, which over-commits the return line and stacks pump-group flow until
// the return-slurry pressure trips over limit. The check, the commitment and
// the bookkeeping all happen under one hold of b.mu.
func (b *LeaseBook) Acquire(owner string, capacity int) (Lease, error) {
	if owner == "" || capacity <= 0 {
		return Lease{}, errors.New("invalid return line lease request")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.used+capacity > b.capacity {
		return Lease{}, errors.New("return slurry line capacity exhausted")
	}
	lease := Lease{ID: uuid.NewString(), Owner: owner, Capacity: capacity, Acquired: time.Now().UTC()}
	b.used += capacity
	b.leases[lease.ID] = lease
	return lease, nil
}

func (b *LeaseBook) Release(id string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	lease, ok := b.leases[id]
	if !ok {
		return false
	}
	b.used -= lease.Capacity
	delete(b.leases, id)
	return true
}

func (b *LeaseBook) Usage() (int, int, []Lease) {
	b.mu.Lock()
	defer b.mu.Unlock()
	values := make([]Lease, 0, len(b.leases))
	for _, lease := range b.leases {
		values = append(values, lease)
	}
	return b.used, b.capacity, values
}

func (b *LeaseBook) Available() int {
	used, capacity, _ := b.Usage()
	return capacity - used
}
