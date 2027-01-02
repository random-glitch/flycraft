package gpu

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func emptyTestGraph(t *testing.T, n int) *Graph {
	t.Helper()
	g, err := NewGraph(n, make([]uint32, n+1), nil, make([]uint8, n), [Groups]uint32{})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestRounding(t *testing.T) {
	cases := []struct {
		x     int64
		shift int
		want  int64
	}{
		{32768, 16, 1},
		{-32768, 16, 0},
		{-32769, 16, -1},
		{65535, 16, 1},
		{-65535, 16, -1},
		{123456789, 16, 1884},
		{-123456789, 16, -1884},
	}
	for _, tc := range cases {
		if got := round(tc.x, tc.shift); got != tc.want {
			t.Errorf("round(%d, %d) = %d, want %d", tc.x, tc.shift, got, tc.want)
		}
	}
}

func TestStateClamps(t *testing.T) {
	for _, tc := range []struct {
		name  string
		g     int64
		acc   int64
		wantG int64
	}{
		{"g high", StateMax, 1, StateMax},
		{"g low", StateMin, -1, StateMin},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := NewReference(emptyTestGraph(t, 1))
			if err != nil {
				t.Fatal(err)
			}
			r.g[0] = tc.g
			r.acc[0] = tc.acc
			r.touched[0] = true
			r.r[0] = 1
			if _, err := r.Step(1); err != nil {
				t.Fatal(err)
			}
			if r.stats.GSat != 1 || r.stats.VSat != 0 {
				t.Fatalf("saturation stats = %+v", r.stats)
			}
			if got := round(tc.wantG*synapseDecay, 16); r.g[0] != got {
				t.Fatalf("g = %d, want %d", r.g[0], got)
			}
		})
	}
	for _, tc := range []struct {
		name string
		v    int64
		g    int64
	}{
		{"v high", StateMax, StateMax},
		{"v low", StateMin, StateMin},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := NewReference(emptyTestGraph(t, 1))
			if err != nil {
				t.Fatal(err)
			}
			r.v[0] = tc.v
			r.g[0] = tc.g
			if _, err := r.Step(1); err != nil {
				t.Fatal(err)
			}
			if r.stats.VSat != 1 {
				t.Fatalf("saturation stats = %+v", r.stats)
			}
		})
	}
}

func TestRefractoryCountdown(t *testing.T) {
	r, err := NewReference(emptyTestGraph(t, 1))
	if err != nil {
		t.Fatal(err)
	}
	r.v[0] = VoltageThreshold + 10000
	result, err := r.Step(1)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result.Fired, []uint32{0}) || r.r[0] != RefractorySteps {
		t.Fatalf("first result = %+v, r = %d", result, r.r[0])
	}
	for step := 1; step <= RefractorySteps; step++ {
		result, err = r.Step(1)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Fired) != 0 || r.r[0] != uint8(RefractorySteps-step) {
			t.Fatalf("step %d: fired %v, r = %d", step, result.Fired, r.r[0])
		}
	}
	result, err = r.Step(1)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Fired) != 0 || r.r[0] != 0 {
		t.Fatalf("awake step: fired %v, r = %d", result.Fired, r.r[0])
	}
}

func TestStimulatedAndOrdinaryFiring(t *testing.T) {
	g := emptyTestGraph(t, 2)
	g.Groups[0] = 1
	g.Rates[1] = 1 << 24
	r, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	r.v[1] = VoltageThreshold + 10000
	result, err := r.Step(1)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result.Fired, []uint32{0, 1}) {
		t.Fatalf("fired = %v", result.Fired)
	}
	if r.counts[0] != 1 || r.counts[1] != 1 {
		t.Fatalf("counts = %v", r.counts)
	}
}

func TestRNG24(t *testing.T) {
	cases := []struct {
		seed, step, id uint32
		want           uint32
	}{
		{0, 0, 0, 0},
		{1, 0, 0, 3141468},
		{1, 1, 0, 9329156},
		{1, 17, 31, 7705195},
		{0x12345678, 0x9abcdef0, 0x10203040, 13449150},
	}
	for _, tc := range cases {
		if got := rng24(tc.seed, tc.step, tc.id); got != tc.want {
			t.Errorf("rng24(%d, %d, %d) = %d, want %d", tc.seed, tc.step, tc.id, got, tc.want)
		}
	}
}

func TestExactEighteenStepArrival(t *testing.T) {
	g, err := NewGraph(2, []uint32{0, 1, 1}, []Link{{Target: 1, Weight: 1}}, []uint8{0, 0}, [Groups]uint32{})
	if err != nil {
		t.Fatal(err)
	}
	r, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	r.v[0] = VoltageThreshold + 10000
	for step := 0; step < DelaySteps; step++ {
		result, err := r.Step(1)
		if err != nil {
			t.Fatal(err)
		}
		if step == 0 && !reflect.DeepEqual(result.Fired, []uint32{0}) {
			t.Fatalf("step 0 fired = %v", result.Fired)
		}
		if r.g[1] != 0 {
			t.Fatalf("target g changed at step %d: %d", step, r.g[1])
		}
	}
	if _, err := r.Step(1); err != nil {
		t.Fatal(err)
	}
	if want := round(256*synapseDecay, 16); r.g[1] != want || r.v[1] != 20 {
		t.Fatalf("arrival state g = %d, v = %d; want g = %d, v = 20", r.g[1], r.v[1], want)
	}
}

func TestOrdinaryStepOverflowFailsClosed(t *testing.T) {
	g, err := NewGraph(2, []uint32{0, 1, 1}, []Link{{Target: 1, Weight: 1}}, []uint8{0, 0}, [Groups]uint32{})
	if err != nil {
		t.Fatal(err)
	}
	r, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	r.acc[1] = math.MaxInt64 - 100
	r.delay[0] = []uint32{0}
	if _, err := r.Step(1); err == nil || !strings.Contains(err.Error(), "overflow") {
		t.Fatalf("ordinary arrival overflow error = %v", err)
	}
}

func TestArrivalDeltaScalingAndOverflow(t *testing.T) {
	tests := []struct {
		name     string
		weight   int64
		shift    uint
		negative bool
		want     int64
		wantErr  bool
	}{
		{name: "ordinary positive", weight: 1, shift: 8, want: 256},
		{name: "ordinary negative", weight: -1, shift: 8, want: -256},
		{name: "plastic positive", weight: 3, shift: 0, want: 3},
		{name: "plastic negative", weight: 3, shift: 0, negative: true, want: -3},
		{name: "ordinary positive boundary", weight: math.MaxInt64 >> 8, shift: 8, want: (math.MaxInt64 >> 8) << 8},
		{name: "ordinary negative boundary", weight: math.MinInt64 >> 8, shift: 8, want: math.MinInt64},
		{name: "ordinary positive overflow", weight: (math.MaxInt64 >> 8) + 1, shift: 8, wantErr: true},
		{name: "ordinary negative overflow", weight: (math.MinInt64 >> 8) - 1, shift: 8, wantErr: true},
		{name: "plastic sign minimum", weight: math.MinInt64, shift: 0, negative: true, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := arrivalDelta(tc.weight, tc.shift, tc.negative)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("arrivalDelta(%d, %d, %t) = %d, want error", tc.weight, tc.shift, tc.negative, got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("arrivalDelta(%d, %d, %t) = %d, want %d", tc.weight, tc.shift, tc.negative, got, tc.want)
			}
		})
	}
	if got := arrivalMagnitude(-256); got != 256 {
		t.Fatalf("negative magnitude = %d, want 256", got)
	}
	if got := arrivalMagnitude(math.MinInt64); got != uint64(math.MaxInt64)+1 {
		t.Fatalf("minimum magnitude = %d, want %d", got, uint64(math.MaxInt64)+1)
	}
}

func TestCheckedAddArrivalBoundary(t *testing.T) {
	tests := []struct {
		name    string
		acc     int64
		delta   int64
		want    int64
		wantErr bool
	}{
		{name: "positive boundary", acc: math.MaxInt64 - 256, delta: 256, want: math.MaxInt64},
		{name: "positive overflow", acc: math.MaxInt64 - 255, delta: 256, wantErr: true},
		{name: "negative boundary", acc: math.MinInt64 + 256, delta: -256, want: math.MinInt64},
		{name: "negative overflow", acc: math.MinInt64 + 255, delta: -256, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			acc := tc.acc
			err := checkedAddArrival(&acc, tc.delta)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("checkedAddArrival(%d, %d) succeeded", tc.acc, tc.delta)
				}
				if acc != tc.acc {
					t.Fatalf("failed addition changed accumulator to %d", acc)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if acc != tc.want {
				t.Fatalf("checkedAddArrival(%d, %d) = %d, want %d", tc.acc, tc.delta, acc, tc.want)
			}
		})
	}
}

func TestHashBlocksAndOrder(t *testing.T) {
	g := emptyTestGraph(t, 17)
	for i := range g.Groups {
		g.Groups[i] = 1
	}
	g.Rates[1] = 1 << 24
	r, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	want := hashInit
	for step := uint32(0); step < 2; step++ {
		result, err := r.Step(1)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Fired) != 17 {
			t.Fatalf("step %d fired %d cells", step, len(result.Fired))
		}
		for block, mask := range []uint32{0xFFFF, 1} {
			word := uint64(step)<<32 | (uint64(block)&0x3FFF)<<16 | uint64(mask)
			t := want + (word ^ hashK)
			want = (t<<13 | t>>51) ^ (t >> 17)
		}
		if result.Stats.Hash != want {
			t.Fatalf("step %d hash = %x, want %x", step, result.Stats.Hash, want)
		}
	}
}

func TestMalformedGraphsAndPlastic(t *testing.T) {
	valid := emptyTestGraph(t, 1)
	cases := []struct {
		name   string
		mutate func(*Graph)
	}{
		{"csr length", func(g *Graph) { g.CSR = g.CSR[:1] }},
		{"csr start", func(g *Graph) { g.CSR[0] = 1 }},
		{"csr decrease", func(g *Graph) { g.CSR = []uint32{0, 1, 0} }},
		{"csr end", func(g *Graph) { g.CSR[1] = 1 }},
		{"target", func(g *Graph) { g.CSR = []uint32{0, 1}; g.Links = []Link{{Target: 1}} }},
		{"groups length", func(g *Graph) { g.Groups = nil }},
		{"group value", func(g *Graph) { g.Groups[0] = 32 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := valid.Clone()
			tc.mutate(g)
			if err := g.Validate(); err == nil {
				t.Fatal("malformed graph was accepted")
			}
		})
	}
	plastic := valid.Clone()
	plastic.Plastic = []PlasticLink{{Target: 0, Memory: 0, Shuffled: 0, InitialWeight: 1, Weight: 1}}
	if _, err := NewReference(plastic); err == nil {
		t.Fatal("incomplete plastic metadata was accepted")
	}
	if _, err := NewReference(nil); err == nil {
		t.Fatal("nil graph was accepted")
	}
}

func TestQueueOverflowFailsClosed(t *testing.T) {
	g := emptyTestGraph(t, 2)
	for i := range g.Groups {
		g.Groups[i] = 1
	}
	g.Rates[1] = 1 << 24
	r, err := NewReferenceWithQueue(g, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Step(1); err == nil {
		t.Fatal("queue overflow was accepted")
	}
	if _, err := r.Step(1); err == nil {
		t.Fatal("failed reference accepted another step")
	}
}

func TestBatchingDoesNotChangeSteps(t *testing.T) {
	n := 64
	csr := make([]uint32, n+1)
	links := make([]Link, 0, n*2)
	for i := 0; i < n; i++ {
		csr[i] = uint32(len(links))
		for _, offset := range []int{-1, 1} {
			links = append(links, Link{Target: uint32((i + offset + n) % n), Weight: int32((i % 5) - 2)})
		}
	}
	csr[n] = uint32(len(links))
	groups := make([]uint8, n)
	var rates [Groups]uint32
	rates[1] = 100000
	for i := range groups {
		if i%17 == 0 {
			groups[i] = 1
		}
	}
	g, err := NewGraph(n, csr, links, groups, rates)
	if err != nil {
		t.Fatal(err)
	}
	whole, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	want, err := whole.Run(1, 80)
	if err != nil {
		t.Fatal(err)
	}
	for _, batch := range []int{1, 7, 18, 64} {
		r, err := NewReference(g)
		if err != nil {
			t.Fatal(err)
		}
		got, err := r.RunBatched(1, 80, batch)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(r.Counts(), whole.Counts()) || r.Stats() != whole.Stats() {
			t.Fatalf("batch %d changed per-step results", batch)
		}
	}
}
