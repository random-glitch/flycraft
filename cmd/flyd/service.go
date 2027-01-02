package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/random-glitch/flycraft/brain"
	"github.com/random-glitch/flycraft/card"
)

const (
	defaultSteps    = 500
	defaultBudget   = 50 * time.Millisecond
	maxReadoutCells = 64
)

type lifeStats struct {
	Spikes uint64
	Hash   uint64
	// The card exposes these two telemetry counters as 32-bit registers. Keep
	// the same wrapping arithmetic as the card and the software twin.
	GSat uint32
	VSat uint32
}

type tickResponse struct {
	Type        string   `json:"type"`
	OK          bool     `json:"ok"`
	Tick        uint64   `json:"tick"`
	Counts      []uint32 `json:"counts"`
	CellIDs     []uint32 `json:"cell_ids"`
	Spikes      uint64   `json:"spikes"`
	TickSpikes  uint64   `json:"tick_spikes"`
	Hash        string   `json:"hash"`
	Fingerprint string   `json:"fingerprint"`
	Step        uint32   `json:"step"`
	StepsDone   uint32   `json:"steps_done"`
	GSat        uint64   `json:"g_sat"`
	VSat        uint64   `json:"v_sat"`
	TickGSat    uint64   `json:"tick_g_sat"`
	TickVSat    uint64   `json:"tick_v_sat"`
	DurationMS  float64  `json:"duration_ms"`
	Late        bool     `json:"late"`
	LateTicks   uint64   `json:"late_ticks"`
	Learn       bool     `json:"learn"`
	Forget      bool     `json:"forget"`
	NewLife     bool     `json:"new_life"`
}

type service struct {
	mu     sync.Mutex
	engine liveEngine

	seed       uint32
	groups     [][]uint32
	groupsSet  bool
	readout    []uint32
	configured bool

	kDep, lam    int64
	defaultSteps int
	tickBudget   time.Duration
	now          func() time.Time

	tick       uint64
	lateTicks  uint64
	step       uint32
	life       lifeStats
	statsValid bool
}

func newService(engine liveEngine, kDep, lam int64, steps int, budget time.Duration) *service {
	if steps <= 0 {
		steps = defaultSteps
	}
	if budget <= 0 {
		budget = defaultBudget
	}
	return &service{
		engine: engine, kDep: kDep, lam: lam,
		defaultSteps: steps, tickBudget: budget, now: time.Now,
	}
}

func cloneGroups(groups [][]uint32) [][]uint32 {
	if groups == nil {
		return nil
	}
	out := make([][]uint32, len(groups))
	for i := range groups {
		out[i] = append([]uint32(nil), groups[i]...)
	}
	return out
}

func equalGroups(a, b [][]uint32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if len(a[i]) != len(b[i]) {
			return false
		}
		for j := range a[i] {
			if a[i][j] != b[i][j] {
				return false
			}
		}
	}
	return true
}

func (s *service) configure(seed uint32, groups [][]uint32, readout []uint32) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(readout) > maxReadoutCells {
		return fmt.Errorf("got %d readout cells, want at most %d", len(readout), maxReadoutCells)
	}
	n := s.engine.N()
	if n == 0 {
		return fmt.Errorf("brain wiring is not loaded")
	}
	for _, id := range readout {
		if uint64(id) >= uint64(n) {
			return fmt.Errorf("readout cell %d is out of range", id)
		}
	}
	if groups != nil {
		if !s.groupsSet || !equalGroups(s.groups, groups) {
			if err := s.engine.SetInputGroups(groups); err != nil {
				return fmt.Errorf("set input groups: %w", err)
			}
			s.groups = cloneGroups(groups)
			s.groupsSet = true
		}
	}
	s.seed = seed
	s.readout = append([]uint32(nil), readout...)
	s.configured = true
	return nil
}

// tick executes every requested operation synchronously.  In particular, a
// slow or disconnected client never causes a run to be skipped.
func (s *service) runTick(rates [card.Groups]uint32, learn, forget, newLife bool, steps int) (resp tickResponse, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.configured {
		return resp, fmt.Errorf("connect with a seed, input groups, and readout first")
	}
	if steps < 0 {
		return resp, fmt.Errorf("invalid step count %d", steps)
	}
	if steps > 65535 && len(s.readout) != 0 {
		return resp, fmt.Errorf("%d steps exceed the 16-bit readout interval; use at most 65535 steps per tick", steps)
	}

	start := s.now()
	s.tick++
	resp.Type = "tick"
	resp.OK = true
	resp.Tick = s.tick
	resp.CellIDs = append([]uint32(nil), s.readout...)
	resp.Counts = make([]uint32, len(s.readout))
	resp.Learn, resp.Forget, resp.NewLife = learn, forget, newLife
	runCompleted := false
	defer func() {
		elapsed := s.now().Sub(start)
		resp.DurationMS = float64(elapsed) / float64(time.Millisecond)
		// An error before a run has no meaningful step-completion comparison.
		// Once the engine accepted the run, a short result is a late tick.
		if elapsed > s.tickBudget || (runCompleted && resp.StepsDone != uint32(steps)) {
			resp.Late = true
		}
		if resp.Late {
			s.lateTicks++
		}
		resp.LateTicks = s.lateTicks
	}()

	if forget {
		if err = s.engine.Forget(); err != nil {
			return resp, fmt.Errorf("forget: %w", err)
		}
	}

	var beforeCounts []uint16
	var before rawStats
	if !newLife {
		if len(s.readout) != 0 {
			beforeCounts, err = s.engine.ReadCounts(s.readout)
			if err != nil {
				return resp, fmt.Errorf("read counts before tick: %w", err)
			}
		}
		before = s.engine.Stats()
	}

	result, runErr := s.engine.Run(s.seed, steps, newLife, rates)
	if runErr != nil {
		return resp, fmt.Errorf("run tick: %w", runErr)
	}
	resp.StepsDone = result.StepsDone
	runCompleted = true
	after := result.Stats

	if newLife {
		s.life = lifeStats{}
		s.step = 0
		s.statsValid = true
	} else if !s.statsValid {
		// A service can attach to an already-running card.  Establish a
		// baseline rather than pretending that earlier life happened here.
		s.life.Spikes = before.Spikes
		s.life.GSat = before.GSat
		s.life.VSat = before.VSat
		s.life.Hash = before.Hash
		s.statsValid = true
	}

	tickSpikes := after.Spikes
	tickGSat, tickVSat := after.GSat, after.VSat
	if !newLife {
		tickSpikes -= before.Spikes
		tickGSat -= before.GSat
		tickVSat -= before.VSat
	}
	s.life.Spikes += tickSpikes
	s.life.GSat += tickGSat
	s.life.VSat += tickVSat
	s.life.Hash = after.Hash
	s.step += result.StepsDone

	// Update the life bookkeeping before reading the readout.  If this read
	// fails, the next tick must not run again from a stale step or telemetry
	// baseline; the engine has already advanced by result.StepsDone.
	resp.Spikes = s.life.Spikes
	resp.TickSpikes = tickSpikes
	resp.Hash = fmt.Sprintf("0x%016x", after.Hash)
	resp.Fingerprint = resp.Hash
	resp.Step = s.step
	resp.GSat = uint64(s.life.GSat)
	resp.VSat = uint64(s.life.VSat)
	resp.TickGSat = uint64(tickGSat)
	resp.TickVSat = uint64(tickVSat)

	var afterCounts []uint16
	if len(s.readout) != 0 {
		afterCounts, err = s.engine.ReadCounts(s.readout)
		if err != nil {
			return resp, fmt.Errorf("read counts after tick: %w", err)
		}
	}
	for i := range afterCounts {
		if newLife {
			resp.Counts[i] = uint32(afterCounts[i])
		} else {
			// uint16 subtraction is intentionally wrapping: at most 500
			// spikes per cell fit between these two reads.
			resp.Counts[i] = uint32(afterCounts[i] - beforeCounts[i])
		}
	}

	if learn {
		if err = s.engine.Learn(brain.LearnParams{KDep: s.kDep, Lam: s.lam}); err != nil {
			return resp, fmt.Errorf("learn: %w", err)
		}
		// LEARN consumes the current counts.  Clearing them starts the next
		// learning window without resetting state, telemetry, or absolute step.
		if err = s.engine.ClearCounts(); err != nil {
			return resp, fmt.Errorf("clear counts after learn: %w", err)
		}
	}
	return resp, nil
}

func (s *service) close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine.Close()
}
