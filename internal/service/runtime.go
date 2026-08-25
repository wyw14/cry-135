package service

import (
	"context"
	"sync"
	"time"

	"github.com/wyw14/cry-135/internal/advance"
	"github.com/wyw14/cry-135/internal/conveyor"
	"github.com/wyw14/cry-135/internal/cutter"
	"github.com/wyw14/cry-135/internal/grout"
	"github.com/wyw14/cry-135/internal/interlock"
	"github.com/wyw14/cry-135/internal/journal"
	"github.com/wyw14/cry-135/internal/model"
	"github.com/wyw14/cry-135/internal/pressure"
	"github.com/wyw14/cry-135/internal/ring"
	"github.com/wyw14/cry-135/internal/segment"
	"github.com/wyw14/cry-135/internal/slurry"
	"github.com/wyw14/cry-135/internal/survey"
)

type Runtime struct {
	mu              sync.RWMutex
	ctx             context.Context
	cancel          context.CancelFunc
	Journal         *journal.Store
	JournalView     *journal.Integration
	RingState       *ring.State
	Rings           *ring.Coordinator
	RingEvidence    *ring.EvidenceIntegration
	AdvanceState    *advance.State
	Advance         *advance.Coordinator
	SlurryState     *slurry.State
	Slurry          *slurry.Coordinator
	PressureState   *pressure.State
	Pressure        *pressure.Coordinator
	PressurePermits *pressure.PermitFactory
	CutterState     *cutter.State
	Cutter          *cutter.Coordinator
	ConveyorState   *conveyor.State
	Conveyor        *conveyor.Coordinator
	SegmentState    *segment.State
	Segments        *segment.Coordinator
	Assembly        *segment.AssemblyGate
	GroutState      *grout.State
	Grout           *grout.Coordinator
	SurveyState     *survey.State
	Survey          *survey.Coordinator
	InterlockState  *interlock.State
	Interlocks      *interlock.Coordinator
	InterlockFlow   *interlock.Integration
	returnLease     slurry.Lease
	incidents       []model.Incident
	startedAt       time.Time
}

func newRuntimeWithStore(store *journal.Store) *Runtime {
	ctx, cancel := context.WithCancel(context.Background())
	ringState := ring.NewState()
	rings := ring.NewCoordinator(ringState)
	ringEvidence := ring.NewEvidenceIntegration(ringState)
	advanceState := advance.NewState()
	advanceController := advance.NewController(advanceState)
	advanceCoordinator := advance.NewCoordinator(advanceState, advanceController, ringState)
	slurryState := slurry.NewState()
	slurryCoordinator := slurry.NewCoordinator(slurryState, slurry.NewLeaseBook(100))
	pressureState := pressure.NewState()
	pressureCoordinator := pressure.NewCoordinator(pressureState)
	pressurePermits := pressure.NewPermitFactory(pressureCoordinator)
	cutterState := cutter.NewState()
	cutterController := cutter.NewController(cutterState)
	cutterCoordinator := cutter.NewCoordinator(cutterController, cutter.NewStopProofs())
	conveyorState := conveyor.NewState()
	conveyorCoordinator := conveyor.NewCoordinator(conveyor.NewController(conveyorState))
	segmentState := segment.NewState(6)
	segmentCoordinator := segment.NewCoordinator(segment.NewErector(segmentState), store, ringEvidence)
	groutState := grout.NewState()
	groutCoordinator := grout.NewCoordinator(grout.NewSequence(groutState), store, ringEvidence)
	surveyState := survey.NewState()
	surveyCoordinator := survey.NewCoordinator(survey.NewAlignmentService(surveyState), ringEvidence, store)
	interlockState := interlock.NewState()
	interlockCoordinator := interlock.NewCoordinator(interlockState, store)
	runtime := &Runtime{
		ctx: ctx, cancel: cancel, Journal: store, JournalView: journal.NewIntegration(store), RingState: ringState, Rings: rings,
		RingEvidence: ringEvidence, AdvanceState: advanceState, Advance: advanceCoordinator, SlurryState: slurryState, Slurry: slurryCoordinator,
		PressureState: pressureState, Pressure: pressureCoordinator, PressurePermits: pressurePermits, CutterState: cutterState, Cutter: cutterCoordinator,
		ConveyorState: conveyorState, Conveyor: conveyorCoordinator, SegmentState: segmentState, Segments: segmentCoordinator,
		GroutState: groutState, Grout: groutCoordinator, SurveyState: surveyState, Survey: surveyCoordinator,
		InterlockState: interlockState, Interlocks: interlockCoordinator, startedAt: time.Now().UTC(),
	}
	runtime.Assembly = segment.NewAssemblyGate(segmentCoordinator)
	runtime.InterlockFlow = interlock.NewIntegration(interlockCoordinator)
	return runtime
}

func (r *Runtime) Close() {
	r.cancel()
	r.Advance.Suspend()
}

func (r *Runtime) Context() context.Context {
	return r.ctx
}

func (r *Runtime) StartedAt() time.Time {
	return r.startedAt
}
