package flyarena

import (
	"fmt"
	"math"
	"math/rand/v2"
)

type Link struct {
	Source      int
	Destination int
	Strength    float64
}

var FixedShuffleSeeds = [...]uint64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

func ShuffleLinks(links []Link, seed uint64) ([]Link, error) {
	var out []Link
	if links != nil {
		out = make([]Link, len(links))
		copy(out, links)
	}
	destinations := make([]int, len(links))
	distinct := make(map[int]struct{}, len(links))
	for i, link := range links {
		if math.IsNaN(link.Strength) || math.IsInf(link.Strength, 0) {
			return nil, fmt.Errorf("link %d has non-finite strength", i)
		}
		destinations[i] = link.Destination
		distinct[link.Destination] = struct{}{}
	}
	original := append([]int(nil), destinations...)
	random := rand.New(rand.NewPCG(seed, 0))
	if len(destinations) > 1 {
		random.Shuffle(len(destinations), func(i, j int) {
			destinations[i], destinations[j] = destinations[j], destinations[i]
		})
	}
	changed := false
	for i := range destinations {
		if destinations[i] != links[i].Destination {
			changed = true
			break
		}
	}
	if !changed && len(distinct) > 1 {
		for i := range destinations {
			destinations[i] = original[(i+1)%len(original)]
		}
	}
	for i := range out {
		out[i].Destination = destinations[i]
	}
	return out, nil
}
