package gpu

import (
	"fmt"
	"math"
)

const Groups = 32

const DANCount = 12

type Link struct {
	Target uint32
	Weight int32
}

type PlasticLink struct {
	Target        uint32
	Memory        uint32
	Shuffled      uint32
	InitialWeight int64
	Weight        int64
	Negative      bool
	Approach      bool
}

type Graph struct {
	N            int
	CSR          []uint32
	Links        []Link
	Groups       []uint8
	Rates        [Groups]uint32
	PlasticStart []uint32
	PlasticEnd   []uint32
	Plastic      []PlasticLink
	DAN          []uint32
}

func NewGraph(n int, csr []uint32, links []Link, groups []uint8, rates [Groups]uint32) (*Graph, error) {
	g := &Graph{
		N:      n,
		CSR:    append([]uint32(nil), csr...),
		Links:  append([]Link(nil), links...),
		Groups: append([]uint8(nil), groups...),
		Rates:  rates,
	}
	if err := g.Validate(); err != nil {
		return nil, err
	}
	return g, nil
}

func NewPlasticGraph(n int, csr []uint32, links []Link, plasticStart []uint32, plasticEnd []uint32, plastic []PlasticLink, dan []uint32, groups []uint8, rates [Groups]uint32) (*Graph, error) {
	if len(plastic) == 0 {
		return nil, fmt.Errorf("plastic graph has no links")
	}
	g := &Graph{
		N:            n,
		CSR:          append([]uint32(nil), csr...),
		Links:        append([]Link(nil), links...),
		Groups:       append([]uint8(nil), groups...),
		Rates:        rates,
		PlasticStart: append([]uint32(nil), plasticStart...),
		PlasticEnd:   append([]uint32(nil), plasticEnd...),
		Plastic:      append([]PlasticLink(nil), plastic...),
		DAN:          append([]uint32(nil), dan...),
	}
	if err := g.Validate(); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *Graph) Clone() *Graph {
	if g == nil {
		return nil
	}
	c := *g
	c.CSR = append([]uint32(nil), g.CSR...)
	c.Links = append([]Link(nil), g.Links...)
	c.Groups = append([]uint8(nil), g.Groups...)
	c.PlasticStart = append([]uint32(nil), g.PlasticStart...)
	c.PlasticEnd = append([]uint32(nil), g.PlasticEnd...)
	c.Plastic = append([]PlasticLink(nil), g.Plastic...)
	c.DAN = append([]uint32(nil), g.DAN...)
	return &c
}

func (g *Graph) HasPlastic() bool {
	return g != nil && len(g.Plastic) != 0
}

func arrivalDelta(weight int64, shift uint, negative bool) (int64, error) {
	if negative {
		if weight == math.MinInt64 {
			return 0, fmt.Errorf("signed arrival overflows int64")
		}
		weight = -weight
	}
	if shift == 0 {
		return weight, nil
	}
	if shift >= 63 || weight > math.MaxInt64>>shift || weight < math.MinInt64>>shift {
		return 0, fmt.Errorf("scaled arrival overflows int64")
	}
	return weight << shift, nil
}

func arrivalMagnitude(delta int64) uint64 {
	if delta < 0 {
		return uint64(-(delta + 1)) + 1
	}
	return uint64(delta)
}

func checkedAddArrival(acc *int64, delta int64) error {
	if delta > 0 && *acc > math.MaxInt64-delta {
		return fmt.Errorf("arrival sum overflows int64")
	}
	if delta < 0 && *acc < math.MinInt64-delta {
		return fmt.Errorf("arrival sum overflows int64")
	}
	*acc += delta
	return nil
}

func (g *Graph) Validate() error {
	if g == nil {
		return fmt.Errorf("nil graph")
	}
	if g.N <= 0 || uint64(g.N) > uint64(math.MaxUint32) {
		return fmt.Errorf("invalid neuron count %d", g.N)
	}
	if len(g.CSR) != g.N+1 {
		return fmt.Errorf("CSR length %d, want %d", len(g.CSR), g.N+1)
	}
	if g.CSR[0] != 0 {
		return fmt.Errorf("CSR starts at %d", g.CSR[0])
	}
	for i := 1; i <= g.N; i++ {
		if g.CSR[i] < g.CSR[i-1] {
			return fmt.Errorf("CSR decreases at row %d", i)
		}
	}
	if uint64(g.CSR[g.N]) != uint64(len(g.Links)) {
		return fmt.Errorf("CSR ends at %d, links %d", g.CSR[g.N], len(g.Links))
	}
	if len(g.Groups) != g.N {
		return fmt.Errorf("group length %d, want %d", len(g.Groups), g.N)
	}
	incoming := make([]uint64, g.N)
	addIncoming := func(target uint32, delta int64) error {
		if uint64(target) >= uint64(g.N) {
			return fmt.Errorf("target %d is out of range", target)
		}
		magnitude := arrivalMagnitude(delta)
		row := int(target)
		if magnitude > uint64(math.MaxInt64) || incoming[row] > uint64(math.MaxInt64)-magnitude {
			return fmt.Errorf("arrival sum overflows int64")
		}
		incoming[row] += magnitude
		return nil
	}
	for i, link := range g.Links {
		delta, err := arrivalDelta(int64(link.Weight), 8, false)
		if err != nil {
			return fmt.Errorf("ordinary link %d: %w", i, err)
		}
		if err := addIncoming(link.Target, delta); err != nil {
			return fmt.Errorf("ordinary link %d: %w", i, err)
		}
	}
	for i, group := range g.Groups {
		if group >= Groups {
			return fmt.Errorf("neuron %d group %d is out of range", i, group)
		}
	}
	if !g.HasPlastic() {
		if g.PlasticStart != nil || g.PlasticEnd != nil || g.DAN != nil {
			return fmt.Errorf("ordinary graph has plastic metadata")
		}
	} else {
		if len(g.PlasticStart) != g.N || len(g.PlasticEnd) != g.N {
			return fmt.Errorf("plastic row lengths %d/%d, want %d", len(g.PlasticStart), len(g.PlasticEnd), g.N)
		}
		if len(g.DAN) != DANCount {
			return fmt.Errorf("DAN length %d, want %d", len(g.DAN), DANCount)
		}
		for i, id := range g.DAN {
			if uint64(id) >= uint64(g.N) {
				return fmt.Errorf("DAN %d neuron %d is out of range", i, id)
			}
		}
		for i, link := range g.Plastic {
			if uint64(link.Target) >= uint64(g.N) || uint64(link.Memory) >= uint64(g.N) || uint64(link.Shuffled) >= uint64(g.N) {
				return fmt.Errorf("plastic link %d has an out-of-range neuron", i)
			}
			if link.InitialWeight < 0 || link.InitialWeight > math.MaxInt32 || link.Weight < 0 || link.Weight > math.MaxInt32 {
				return fmt.Errorf("plastic link %d weight is outside int32", i)
			}
		}
		for row := 0; row < g.N; row++ {
			start, end := g.PlasticStart[row], g.PlasticEnd[row]
			if start > end || uint64(end) > uint64(len(g.Plastic)) {
				return fmt.Errorf("plastic row %d range is out of bounds", row)
			}
			for j := start; j < end; j++ {
				link := g.Plastic[j]
				delta, err := arrivalDelta(link.Weight, 0, link.Negative)
				if err != nil {
					return fmt.Errorf("plastic row %d link %d: %w", row, j, err)
				}
				if err := addIncoming(link.Target, delta); err != nil {
					return fmt.Errorf("plastic row %d link %d: %w", row, j, err)
				}
			}
		}
	}
	for i, magnitude := range incoming {
		if magnitude > uint64(math.MaxInt64)-uint64(-StateMin) {
			return fmt.Errorf("neuron %d arrival plus state overflows int64", i)
		}
	}
	return nil
}
