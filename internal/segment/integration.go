package segment

import (
	"errors"

	"github.com/wyw14/cry-135/internal/model"
)

type AssemblyGate struct {
	segments *Coordinator
}

func NewAssemblyGate(segments *Coordinator) *AssemblyGate {
	return &AssemblyGate{segments: segments}
}

func (g *AssemblyGate) Evaluate(ringValue model.Ring, cutter model.EquipmentState, conveyor model.EquipmentState) error {
	if ringValue.Phase != model.RingAssembling {
		return errors.New("ring is not assembling")
	}
	if cutter.Running || cutter.Mode != "stopped" {
		return errors.New("cutter zero speed proof is missing")
	}
	if !conveyor.Healthy || conveyor.Running {
		return errors.New("conveyor stop proof is missing")
	}
	return nil
}

func (g *AssemblyGate) Complete(ringValue model.Ring) error {
	return g.segments.RequireComplete(ringValue)
}

func (g *AssemblyGate) Summary(ringValue model.Ring) map[string]any {
	proofs := g.segments.Proofs(ringValue.ID)
	return map[string]any{"ring_id": ringValue.ID, "generation": ringValue.Stroke, "proofs": proofs, "pending": g.segments.Pending(ringValue.ID), "complete": len(g.segments.Pending(ringValue.ID)) == 0}
}
