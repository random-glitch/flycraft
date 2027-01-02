package main

import (
	"fmt"

	"github.com/random-glitch/flycraft/brain"
	"github.com/random-glitch/flycraft/card"
)

type rawStats struct {
	Spikes uint64
	Hash   uint64
	GSat   uint32
	VSat   uint32
}

type runResult struct {
	StepsDone uint32
	Stats     rawStats
}

type liveEngine interface {
	N() int
	SetInputGroups(groups [][]uint32) error
	SetRates(rates [card.Groups]uint32) error
	Run(seed uint32, steps int, reset bool, rates [card.Groups]uint32) (runResult, error)
	ReadCounts(ids []uint32) ([]uint16, error)
	Stats() rawStats
	Learn(params brain.LearnParams) error
	Forget() error
	ClearCounts() error
	Close() error
}

type simEngine struct {
	b *brain.Brain
}

func newSimEngine(dir string) (*simEngine, error) {
	if dir == "" {
		return nil, fmt.Errorf("software brain needs a wiring bundle; pass -bundle or set FLYCRAFT_BUNDLE")
	}
	b, err := brain.Load(dir)
	if err != nil {
		return nil, fmt.Errorf("load software wiring bundle: %w", err)
	}
	return &simEngine{b: b}, nil
}

func (s *simEngine) N() int { return s.b.N() }

func (s *simEngine) SetInputGroups(groups [][]uint32) error {
	return s.b.SetInputGroups(groups)
}

func (s *simEngine) SetRates(rates [card.Groups]uint32) error {
	for group, rate := range rates {
		s.b.SetRate(group, rate)
	}
	return nil
}

func (s *simEngine) Run(seed uint32, steps int, reset bool, rates [card.Groups]uint32) (runResult, error) {
	if err := s.SetRates(rates); err != nil {
		return runResult{}, err
	}
	if reset {
		s.b.Reset()
	}
	s.b.Run(seed, steps)
	stats := s.b.Stats()
	return runResult{
		StepsDone: uint32(steps),
		Stats: rawStats{
			Spikes: stats.Spikes,
			Hash:   stats.Hash,
			GSat:   uint32(stats.GSat),
			VSat:   uint32(stats.VSat),
		},
	}, nil
}

func (s *simEngine) ReadCounts(ids []uint32) ([]uint16, error) {
	if len(ids) > 64 {
		return nil, fmt.Errorf("got %d readout cells, want at most 64", len(ids))
	}
	counts := s.b.Counts()
	out := make([]uint16, len(ids))
	for i, id := range ids {
		if uint64(id) >= uint64(s.b.N()) {
			return nil, fmt.Errorf("readout cell %d is out of range", id)
		}
		// The card exposes uint16 counters.  Taking the low half here makes
		// the before/after delta logic identical on both backends.
		out[i] = uint16(counts[id])
	}
	return out, nil
}

func (s *simEngine) Stats() rawStats {
	stats := s.b.Stats()
	return rawStats{
		Spikes: stats.Spikes,
		Hash:   stats.Hash,
		GSat:   uint32(stats.GSat),
		VSat:   uint32(stats.VSat),
	}
}

func (s *simEngine) Learn(params brain.LearnParams) error {
	s.b.LearnWrapped(params)
	return nil
}

func (s *simEngine) Forget() error {
	s.b.ResetWeights()
	return nil
}

func (s *simEngine) ClearCounts() error {
	s.b.ClearCounts()
	return nil
}

func (s *simEngine) Close() error { return nil }

type cardEngine struct {
	c *card.Card
}

func newCardEngine(resource, bundle string, kDep, lam int64) (*cardEngine, error) {
	c, err := card.Open(resource)
	if err != nil {
		return nil, err
	}
	ok := false
	defer func() {
		if !ok {
			_ = c.Close()
		}
	}()
	if bundle != "" {
		if err := c.LoadBundle(bundle); err != nil {
			return nil, fmt.Errorf("load card wiring bundle: %w", err)
		}
	} else if !c.Loaded() {
		return nil, fmt.Errorf("card wiring tables are not loaded; pass -bundle (missing csr_ptr.bin, ddr_edges.bin, stim_rows.bin, pptr.bin, pmeta.bin, pw0.bin, and dan.bin)")
	}
	if err := c.SetLearnParams(kDep, lam); err != nil {
		return nil, err
	}
	ok = true
	return &cardEngine{c: c}, nil
}

func (c *cardEngine) N() int { return c.c.N() }

func (c *cardEngine) SetInputGroups(groups [][]uint32) error {
	return c.c.SetInputGroups(groups)
}

func (c *cardEngine) SetRates(rates [card.Groups]uint32) error {
	c.c.SetRates(rates)
	return nil
}

func (c *cardEngine) Run(seed uint32, steps int, reset bool, rates [card.Groups]uint32) (runResult, error) {
	result, err := c.c.Run(seed, steps, reset, rates)
	if err != nil {
		return runResult{}, err
	}
	return runResult{
		StepsDone: result.StepsDone,
		Stats: rawStats{
			Spikes: result.Stats.Spikes,
			Hash:   result.Stats.Hash,
			GSat:   result.Stats.GSat,
			VSat:   result.Stats.VSat,
		},
	}, nil
}

func (c *cardEngine) ReadCounts(ids []uint32) ([]uint16, error) {
	return c.c.ReadCounts(ids)
}

func (c *cardEngine) Stats() rawStats {
	stats := c.c.Stats()
	return rawStats{Spikes: stats.Spikes, Hash: stats.Hash, GSat: stats.GSat, VSat: stats.VSat}
}

func (c *cardEngine) Learn(params brain.LearnParams) error {
	return c.c.Learn(card.LearnParams{
		KDep: params.KDep, Lam: params.Lam,
		Lesion: params.Lesion, Shuffle: params.Shuffle,
	})
}

func (c *cardEngine) Forget() error      { return c.c.Forget() }
func (c *cardEngine) ClearCounts() error { return c.c.ClearCounts() }
func (c *cardEngine) Close() error       { return c.c.Close() }
