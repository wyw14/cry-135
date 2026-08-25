package slurry

import (
	"errors"
	"time"
)

type Coordinator struct {
	state  *State
	leases *LeaseBook
}

func NewCoordinator(state *State, leases *LeaseBook) *Coordinator {
	return &Coordinator{state: state, leases: leases}
}

func (c *Coordinator) Start(ringID string, flow float64) (Circuit, error) {
	if ringID == "" || flow <= 0 {
		return Circuit{}, errors.New("invalid slurry start request")
	}
	return c.state.Update(func(value *Circuit) error {
		value.RingID = ringID
		value.SupplyOpen = true
		value.DischargeOpen = true
		value.DischargeIsolated = false
		value.BypassOpen = false
		value.FlowM3Minute = flow
		return nil
	})
}

func (c *Coordinator) IsolateDischarge() (Circuit, error) {
	return c.state.Update(func(value *Circuit) error {
		if !value.SupplyOpen {
			return errors.New("slurry supply is not active")
		}
		value.DischargeOpen = false
		value.DischargeIsolated = true
		value.FlowM3Minute = 0
		return nil
	})
}

func (c *Coordinator) OpenBypass() (Circuit, error) {
	return c.state.Update(func(value *Circuit) error {
		if !value.DischargeIsolated || value.DischargeOpen {
			return errors.New("discharge line must be isolated before bypass opens")
		}
		value.BypassOpen = true
		return nil
	})
}

func (c *Coordinator) SwitchToBypass() (Circuit, error) {
	if _, err := c.IsolateDischarge(); err != nil {
		return Circuit{}, err
	}
	time.Sleep(time.Millisecond)
	return c.OpenBypass()
}

func (c *Coordinator) ReserveReturnLine(owner string, amount int) (Lease, error) {
	lease, err := c.leases.Acquire(owner, amount)
	if err != nil {
		return Lease{}, err
	}
	return lease, nil
}

func (c *Coordinator) ReleaseReturnLine(lease Lease) bool {
	return c.leases.Release(lease.ID)
}

func (c *Coordinator) Capacity() (int, int, []Lease) {
	return c.leases.Usage()
}

func (c *Coordinator) Available() int {
	return c.leases.Available()
}

func (c *Coordinator) Equipment() interface{} {
	return c.state.Equipment()
}

func (c *Coordinator) PeakFlow() float64 {
	return c.state.PeakFlow()
}
