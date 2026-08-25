package advance

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Controller struct {
	state  *State
	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
}

func NewController(state *State) *Controller {
	return &Controller{state: state}
}

func (c *Controller) Start(parent context.Context, ringID string, generation int64, target float64) error {
	if ringID == "" || generation <= 0 || target <= 0 {
		return errors.New("invalid thrust ramp command")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cancel != nil {
		return errors.New("thrust ramp is already running")
	}
	ctx, cancel := context.WithCancel(parent)
	done := make(chan struct{})
	c.cancel = cancel
	c.done = done
	go c.run(ctx, done, ringID, generation, target)
	return nil
}

func (c *Controller) run(ctx context.Context, done chan struct{}, ringID string, generation int64, target float64) {
	defer close(done)
	ticker := time.NewTicker(8 * time.Millisecond)
	defer ticker.Stop()
	thrust := 0.0
	for {
		select {
		case <-ctx.Done():
			c.state.Set(ringID, generation, thrust, false)
			return
		case <-ticker.C:
			thrust += 25
			if thrust >= target {
				c.state.Set(ringID, generation, target, true)
				return
			}
			c.state.Set(ringID, generation, thrust, true)
		}
	}
}

func (c *Controller) Suspend() {
	c.mu.Lock()
	cancel := c.cancel
	done := c.done
	c.cancel = nil
	c.done = nil
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
}

func (c *Controller) Running() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cancel != nil
}
