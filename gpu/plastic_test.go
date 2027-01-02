package gpu

import (
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"reflect"
	"testing"
)

func TestPlasticSignedCurrentWeightArrival(t *testing.T) {
	g, err := NewPlasticGraph(2, []uint32{0, 0, 0}, nil, []uint32{0, 0}, []uint32{1, 1}, []PlasticLink{{
		Target: 1, Memory: 0, Shuffled: 0, InitialWeight: 3, Weight: 3, Negative: true,
	}}, make([]uint32, DANCount), []uint8{0, 0}, [Groups]uint32{})
	if err != nil {
		t.Fatal(err)
	}
	r, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	r.v[0] = VoltageThreshold + 10000
	result, err := r.Step(1)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result.Fired, []uint32{0}) {
		t.Fatalf("source fired = %v", result.Fired)
	}
	r.graph.Plastic[0].Weight = 5
	for step := 1; step < DelaySteps; step++ {
		if _, err := r.Step(1); err != nil {
			t.Fatal(err)
		}
		if r.g[1] != 0 {
			t.Fatalf("plastic arrival happened at step %d", step)
		}
	}
	if _, err := r.Step(1); err != nil {
		t.Fatal(err)
	}
	want := round(-5*synapseDecay, 16)
	if r.g[1] != want {
		t.Fatalf("signed current-weight arrival g = %d, want %d", r.g[1], want)
	}
	weights := r.Weights()
	weights[0] = 99
	if r.Weights()[0] != 5 || g.Plastic[0].Weight != 3 {
		t.Fatal("weight ownership leaked")
	}
}

func TestPlasticLearnSemantics(t *testing.T) {
	links := []PlasticLink{
		{Target: 0, Memory: 0, Shuffled: 0, InitialWeight: 1000, Weight: 1000, Approach: true},
		{Target: 0, Memory: 0, Shuffled: 0, InitialWeight: 1000, Weight: 500},
		{Target: 0, Memory: 4, Shuffled: 0, InitialWeight: 1000, Weight: 2000, Approach: true},
		{Target: 0, Memory: 4, Shuffled: 0, InitialWeight: 1000, Weight: 50, Approach: true},
	}
	dan := make([]uint32, DANCount)
	for i := range dan {
		dan[i] = 4
	}
	dan[0], dan[1] = 1, 2
	g, err := NewPlasticGraph(5, make([]uint32, 6), nil, make([]uint32, 5), make([]uint32, 5), links, dan, make([]uint8, 5), [Groups]uint32{})
	if err != nil {
		t.Fatal(err)
	}
	r, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	r.counts[0], r.counts[1], r.counts[2] = 2, 3, 4
	params := LearnParams{KDep: 50000000, Lam: 655}
	if err := r.Learn(params); err != nil {
		t.Fatal(err)
	}
	want := []int64{355, 505, 1000, 109}
	if got := r.Weights(); !reflect.DeepEqual(got, want) {
		t.Fatalf("first learned weights = %v, want %v", got, want)
	}
	if err := r.Learn(params); err != nil {
		t.Fatal(err)
	}
	want = []int64{109, 510, 1000, 118}
	if got := r.Weights(); !reflect.DeepEqual(got, want) {
		t.Fatalf("cumulative learned weights = %v, want %v", got, want)
	}
}

func TestPlasticLearnRejectsUnsupportedAndOverflow(t *testing.T) {
	g, err := NewPlasticGraph(2, []uint32{0, 0, 0}, nil, []uint32{0, 0}, []uint32{1, 1}, []PlasticLink{{
		Target: 1, Memory: 0, Shuffled: 1, InitialWeight: 1000, Weight: 1000, Approach: true,
	}}, make([]uint32, DANCount), []uint8{0, 0}, [Groups]uint32{})
	if err != nil {
		t.Fatal(err)
	}
	r, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	before := r.Weights()
	for _, params := range []LearnParams{
		{KDep: 1, Lam: 1, Lesion: true},
		{KDep: 1, Lam: 1, Shuffle: true},
		{KDep: -1, Lam: 1},
		{KDep: 1, Lam: -1},
	} {
		if err := r.Learn(params); err == nil {
			t.Fatalf("unsupported parameters accepted: %+v", params)
		}
		if !reflect.DeepEqual(r.Weights(), before) {
			t.Fatal("failed learning changed weights")
		}
	}
	r.counts[0] = math.MaxUint32
	if err := r.Learn(LearnParams{KDep: math.MaxInt64, Lam: 655}); err == nil {
		t.Fatal("learning overflow was accepted")
	}
	if !reflect.DeepEqual(r.Weights(), before) {
		t.Fatal("overflow changed weights")
	}
}

func TestPlasticGraphValidation(t *testing.T) {
	valid, err := NewPlasticGraph(2, []uint32{0, 0, 0}, nil, []uint32{0, 0}, []uint32{1, 1}, []PlasticLink{{
		Target: 1, Memory: 0, Shuffled: 1, InitialWeight: 1, Weight: 1,
	}}, make([]uint32, DANCount), []uint8{0, 0}, [Groups]uint32{})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		mutate func(*Graph)
	}{
		{"plastic row", func(g *Graph) { g.PlasticEnd[0] = 2 }},
		{"plastic target", func(g *Graph) { g.Plastic[0].Target = 2 }},
		{"plastic memory", func(g *Graph) { g.Plastic[0].Memory = 2 }},
		{"plastic weight", func(g *Graph) { g.Plastic[0].Weight = -1 }},
		{"DAN length", func(g *Graph) { g.DAN = g.DAN[:1] }},
		{"DAN target", func(g *Graph) { g.DAN[0] = 2 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := valid.Clone()
			tc.mutate(g)
			if err := g.Validate(); err == nil {
				t.Fatal("malformed plastic graph was accepted")
			}
		})
	}
}

func TestRealCUDAPlasticParity(t *testing.T) {
	if os.Getenv("FLYCRAFT_GPU_TEST") == "" {
		t.Skip("real CUDA test disabled")
	}
	if _, err := exec.LookPath("nvcc"); err != nil {
		t.Skip("nvcc unavailable")
	}
	plasticStart := []uint32{0, 1, 2, 2, 2, 2, 2, 2}
	plasticEnd := []uint32{1, 2, 2, 2, 2, 2, 2, 2}
	plastic := []PlasticLink{
		{Target: 2, Memory: 4, Shuffled: 5, InitialWeight: 1000, Weight: 1000, Approach: true},
		{Target: 3, Memory: 4, Shuffled: 5, InitialWeight: 500, Weight: 500, Negative: true, Approach: true},
	}
	dan := make([]uint32, DANCount)
	for i := range dan {
		dan[i] = 4
	}
	groups := make([]uint8, 8)
	for i := range groups {
		groups[i] = 1
	}
	var rates [Groups]uint32
	rates[1] = 1 << 24
	g, err := NewPlasticGraph(8, make([]uint32, 9), nil, plasticStart, plasticEnd, plastic, dan, groups, rates)
	if err != nil {
		t.Fatal(err)
	}
	reference, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	c, err := NewCUDA()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	params := LearnParams{KDep: 50000000, Lam: 655}
	const steps = 18
	const checkpoint = 6
	initial := reference.Weights()
	var saved [][]int64
	var got []StepResult
	final, err := c.RunPlastic(g, 1, steps, g.N, checkpoint, params, func(result StepResult) error {
		want, err := reference.Step(1)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(result, want) {
			return fmt.Errorf("step %d differs: got %+v want %+v", result.Step, result, want)
		}
		got = append(got, result)
		if (int(result.Step)+1)%checkpoint == 0 {
			if err := reference.Learn(params); err != nil {
				return err
			}
			saved = append(saved, reference.Weights())
		}
		return nil
	})
	if errors.Is(err, ErrCUDUnavailable) {
		t.Skip("CUDA device unavailable")
	}
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(final.InitialWeights, initial) {
		t.Fatalf("initial CUDA weights = %v, want %v", final.InitialWeights, initial)
	}
	if len(saved) != len(final.CheckpointWeights) {
		t.Fatalf("checkpoint counts = %d and %d", len(saved), len(final.CheckpointWeights))
	}
	for i := range saved {
		if !reflect.DeepEqual(saved[i], final.CheckpointWeights[i]) {
			t.Fatalf("checkpoint %d weights = %v, want %v", i, final.CheckpointWeights[i], saved[i])
		}
	}
	if !reflect.DeepEqual(final.Counts, reference.Counts()) || final.Stats != reference.Stats() {
		t.Fatal("final CUDA state differs")
	}
	changed := 0
	for i, weight := range saved[len(saved)-1] {
		if weight != initial[i] {
			changed++
		}
	}
	if changed == 0 {
		t.Fatal("plastic learning did not change a weight")
	}
}
