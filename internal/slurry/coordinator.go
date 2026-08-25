package slurry

import (
	"errors"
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
		// The bypass may only be energized once the discharge branch is
		// isolated and its flow has decayed to zero. Opening it earlier lets
		// both lines carry flow simultaneously and reverses the face
		// pressure, so the precondition is enforced rather than relying on
		// callers to sequence operations correctly.
		if value.BypassOpen {
			return nil
		}
		if !value.SupplyOpen {
			return errors.New("slurry supply is not active")
		}
		if value.DischargeOpen || !value.DischargeIsolated {
			return errors.New("discharge branch must be isolated before opening bypass")
		}
		if value.FlowM3Minute != 0 {
			return errors.New("discharge flow must be zero before opening bypass")
		}
		value.BypassOpen = true
		return nil
	})
}

func (c *Coordinator) SwitchToBypass() (Circuit, error) {
	// Isolate the discharge branch first so its flow decays to zero before
	// the bypass is ever energized. Reversing this order momentarily opens
	// both lines, which reverses the face pressure and trips the alarm.
	if _, err := c.IsolateDischarge(); err != nil {
		return Circuit{}, err
	}
	return c.OpenBypass()
}

func (c *Coordinator) ReserveReturnLine(owner string, amount int) (Lease, error) {
	return c.leases.Acquire(owner, amount)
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
