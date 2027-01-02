package main

import (
	"fmt"

	"github.com/random-glitch/flycraft/gpu"
)

func makeCatalogue(n int) ([][]uint32, [gpu.Groups]uint32, error) {
	if n < 124 {
		return nil, [gpu.Groups]uint32{}, fmt.Errorf("neuron count %d is too small for the fixed catalogue", n)
	}
	groups := make([][]uint32, gpu.Groups)
	var rates [gpu.Groups]uint32
	used := make([]bool, n)
	for group := 1; group < gpu.Groups; group++ {
		rates[group] = uint32(50000 + group*7919)
		for j := 0; j < 4; j++ {
			id := int((uint64(group)*5003 + uint64(j)*17011 + 123) % uint64(n))
			for used[id] {
				id = (id + 1) % n
			}
			used[id] = true
			groups[group] = append(groups[group], uint32(id))
		}
	}
	return groups, rates, nil
}

func groupsFromCatalogue(n int, catalogue [][]uint32) []uint8 {
	groups := make([]uint8, n)
	for group, cells := range catalogue {
		for _, id := range cells {
			groups[id] = uint8(group)
		}
	}
	return groups
}

func generatedGraph(n int) (*gpu.Graph, error) {
	if n <= 0 {
		return nil, fmt.Errorf("invalid generated graph size")
	}
	state := uint64(1)
	next := func() uint64 {
		state += 0x9E3779B97F4A7C15
		z := state
		z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
		z = (z ^ (z >> 27)) * 0x94D049BB133111EB
		return z ^ (z >> 31)
	}
	offsets := []int{-64, -17, -3, 1, 7, 31}
	csr := make([]uint32, n+1)
	links := make([]gpu.Link, 0, n*4)
	for i := 0; i < n; i++ {
		csr[i] = uint32(len(links))
		for j := 0; j < 4; j++ {
			offset := offsets[next()%uint64(len(offsets))]
			target := (int64(i) + int64(offset) + int64(n)) % int64(n)
			weight := int32(next()%33) - 16
			links = append(links, gpu.Link{Target: uint32(target), Weight: weight})
		}
	}
	csr[n] = uint32(len(links))
	catalogue, rates, err := makeCatalogue(n)
	if err != nil {
		return nil, err
	}
	return gpu.NewGraph(n, csr, links, groupsFromCatalogue(n, catalogue), rates)
}
