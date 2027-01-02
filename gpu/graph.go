package gpu

import (
	"fmt"
	"math"
)

const Groups = 32

type Link struct {
	Target uint32
	Weight int32
}

type Graph struct {
	N            int
	CSR          []uint32
	Links        []Link
	Groups       []uint8
	Rates        [Groups]uint32
	PlasticLinks uint64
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

func (g *Graph) Clone() *Graph {
	if g == nil {
		return nil
	}
	c := *g
	c.CSR = append([]uint32(nil), g.CSR...)
	c.Links = append([]Link(nil), g.Links...)
	c.Groups = append([]uint8(nil), g.Groups...)
	return &c
}

func (g *Graph) Validate() error {
	if g == nil {
		return fmt.Errorf("nil graph")
	}
	if g.PlasticLinks != 0 {
		return fmt.Errorf("plastic links are unsupported: %d", g.PlasticLinks)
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
	for i, link := range g.Links {
		if uint64(link.Target) >= uint64(g.N) {
			return fmt.Errorf("link %d target %d is out of range", i, link.Target)
		}
		if g.Groups[link.Target] >= Groups {
			return fmt.Errorf("link %d has invalid target group", i)
		}
		delta := int64(link.Weight) << 8
		magnitude := delta
		if magnitude < 0 {
			magnitude = -magnitude
		}
		target := int(link.Target)
		if incoming[target] > uint64(math.MaxInt64)-uint64(magnitude) {
			return fmt.Errorf("link %d arrival sum overflows int64", i)
		}
		incoming[target] += uint64(magnitude)
	}
	for i, group := range g.Groups {
		if group >= Groups {
			return fmt.Errorf("neuron %d group %d is out of range", i, group)
		}
	}
	return nil
}
