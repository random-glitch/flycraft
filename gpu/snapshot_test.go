package gpu

import (
	"encoding/binary"
	"math"
	"reflect"
	"strings"
	"testing"
)

func snapshotTestGraph(t *testing.T) *Graph {
	t.Helper()
	g, err := NewGraph(20, []uint32{0, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2}, []Link{{Target: 1, Weight: 3}, {Target: 2, Weight: -2}}, make([]uint8, 20), [Groups]uint32{})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func snapshotTestPlasticGraph(t *testing.T) *Graph {
	t.Helper()
	g, err := NewPlasticGraph(4, []uint32{0, 0, 0, 0, 0}, nil, []uint32{0, 1, 1, 1}, []uint32{1, 2, 2, 2}, []PlasticLink{
		{Target: 2, Memory: 0, Shuffled: 1, InitialWeight: 1000, Weight: 700, Approach: true},
		{Target: 3, Memory: 1, Shuffled: 2, InitialWeight: 500, Weight: 450, Negative: true},
	}, make([]uint32, DANCount), make([]uint8, 4), [Groups]uint32{})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func fillSnapshotTestReference(t *testing.T, r *Reference) {
	t.Helper()
	for i := range r.v {
		r.v[i] = int64(i)*100 - 500
		r.g[i] = int64(i)*200 - 900
		r.acc[i] = int64(i)*30 - 200
		r.r[i] = uint8(i % 7)
		r.counts[i] = uint32(i + 3)
		r.touched[i] = i%3 == 0
	}
	for i := range r.fireMask {
		r.fireMask[i] = uint32(i+1) * 0x101 & snapshotFireMaskValidWord(r.graph.N, i)
	}
	for slot := 0; slot < DelaySteps; slot++ {
		if slot%2 == 0 {
			r.delay[slot] = []uint32{uint32(slot % 4)}
		} else {
			r.delay[slot] = []uint32{0, 3}
		}
	}
	r.stats = Stats{Spikes: 1234, Hash: 0x123456789abcdef0, GSat: 7, VSat: 9}
	r.step = 123
}

func TestSnapshotCompleteReferenceRoundTrip(t *testing.T) {
	g := snapshotTestGraph(t)
	r, err := NewReferenceWithQueue(g, 20)
	if err != nil {
		t.Fatal(err)
	}
	fillSnapshotTestReference(t, r)
	data, err := r.Snapshot(1)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreReference(g, 1, 20, data)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.snapshotState(), restored.snapshotState()) {
		t.Fatal("ordinary snapshot state differs after round trip")
	}
	want, err := r.Run(99, 50)
	if err != nil {
		t.Fatal(err)
	}
	got, err := restored.Run(99, 50)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(restored.Counts(), r.Counts()) || restored.Stats() != r.Stats() {
		t.Fatal("restored ordinary continuation differs")
	}
}

func TestSnapshotPlasticWeightsAndContinuation(t *testing.T) {
	g := snapshotTestPlasticGraph(t)
	r, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	fillSnapshotTestReference(t, r)
	params := LearnParams{KDep: 200000, Lam: 655}
	data, err := r.Snapshot(1, params)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreReference(g, 1, g.N, data, params)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.Weights(), restored.Weights()) {
		t.Fatal("current plastic weights differ after round trip")
	}
	if !reflect.DeepEqual(r.snapshotState().initialWeights, restored.snapshotState().initialWeights) {
		t.Fatal("initial plastic weights differ after round trip")
	}
	for step := 0; step < 12; step++ {
		want, err := r.Step(1)
		if err != nil {
			t.Fatal(err)
		}
		got, err := restored.Step(1)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("plastic step %d differs", step)
		}
		if (step+1)%6 == 0 {
			if err := r.Learn(params); err != nil {
				t.Fatal(err)
			}
			if err := restored.Learn(params); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(restored.Weights(), r.Weights()) {
				t.Fatalf("plastic weights differ at step %d", step+1)
			}
		}
	}
}

func TestSnapshotIdentityMismatch(t *testing.T) {
	g := snapshotTestGraph(t)
	r, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	data, err := r.Snapshot(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreReference(g, 2, g.N, data); err == nil || !strings.Contains(err.Error(), "identity") {
		t.Fatalf("wrong seed error = %v", err)
	}
	other := g.Clone()
	other.Rates[1] = 12345
	if _, err := RestoreReference(other, 1, g.N, data); err == nil || !strings.Contains(err.Error(), "identity") {
		t.Fatalf("wrong rates error = %v", err)
	}
	other = g.Clone()
	other.Links[0].Weight++
	if _, err := RestoreReference(other, 1, g.N, data); err == nil || !strings.Contains(err.Error(), "identity") {
		t.Fatalf("wrong wiring error = %v", err)
	}
	if _, err := RestoreReference(g, 1, g.N+1, data); err == nil || !strings.Contains(err.Error(), "capacity") {
		t.Fatalf("wrong capacity error = %v", err)
	}
	plastic := snapshotTestPlasticGraph(t)
	pr, err := NewReference(plastic)
	if err != nil {
		t.Fatal(err)
	}
	params := LearnParams{KDep: 200000, Lam: 655}
	pdata, err := pr.Snapshot(1, params)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreReference(plastic, 1, plastic.N, pdata, LearnParams{KDep: 200001, Lam: 655}); err == nil || !strings.Contains(err.Error(), "identity") {
		t.Fatalf("wrong learning configuration error = %v", err)
	}
}

func snapshotDelayOffset(n int) int {
	return snapshotHeaderBytes + n*30 + snapshotBlocks(n)*4 + 32
}

func TestSnapshotCheckpointCount(t *testing.T) {
	cases := []struct {
		start      uint32
		steps      int
		checkpoint int
		want       int
	}{
		{start: 0, steps: 360, checkpoint: 60, want: 6},
		{start: 60, steps: 120, checkpoint: 60, want: 2},
		{start: 30, steps: 30, checkpoint: 60, want: 1},
		{start: 61, steps: 59, checkpoint: 60, want: 1},
		{start: 61, steps: 58, checkpoint: 60, want: 0},
		{start: 0, steps: 1, checkpoint: 60, want: 0},
		{start: 0, steps: 0, checkpoint: 60, want: 0},
		{start: 0, steps: 360, checkpoint: 0, want: 0},
	}
	for _, tc := range cases {
		if got := snapshotCheckpointCount(tc.start, tc.steps, tc.checkpoint); got != tc.want {
			t.Errorf("snapshotCheckpointCount(%d, %d, %d) = %d, want %d", tc.start, tc.steps, tc.checkpoint, got, tc.want)
		}
	}
}

func TestSnapshotRejectsMalformedInputAtomically(t *testing.T) {
	g := snapshotTestGraph(t)
	r, err := NewReferenceWithQueue(g, 20)
	if err != nil {
		t.Fatal(err)
	}
	fillSnapshotTestReference(t, r)
	r.delay[0] = []uint32{0}
	valid, err := r.Snapshot(1)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		data func() []byte
		want string
	}{
		{"truncated header", func() []byte { return valid[:20] }, "truncated"},
		{"truncated body", func() []byte { return valid[:len(valid)-1] }, "truncated"},
		{"trailing", func() []byte { return append(append([]byte(nil), valid...), 0) }, "trailing"},
		{"magic", func() []byte { b := append([]byte(nil), valid...); b[0] = 'X'; return b }, "magic"},
		{"version", func() []byte { b := append([]byte(nil), valid...); binary.LittleEndian.PutUint32(b[4:], 99); return b }, "version"},
		{"identity", func() []byte { b := append([]byte(nil), valid...); b[12] ^= 1; return b }, "identity"},
		{"dimensions", func() []byte {
			b := append([]byte(nil), valid...)
			binary.LittleEndian.PutUint32(b[56:], math.MaxUint32)
			return b
		}, "dimensions"},
		{"overflowing delay", func() []byte {
			b := append([]byte(nil), valid...)
			binary.LittleEndian.PutUint32(b[snapshotDelayOffset(g.N):], math.MaxUint32)
			return b
		}, "range"},
		{"out of range state", func() []byte {
			b := append([]byte(nil), valid...)
			binary.LittleEndian.PutUint64(b[snapshotHeaderBytes:], uint64(StateMax+1))
			return b
		}, "range"},
		{"invalid refractory", func() []byte {
			b := append([]byte(nil), valid...)
			b[snapshotHeaderBytes+g.N*16] = RefractorySteps + 1
			return b
		}, "refractory"},
		{"padding fire mask", func() []byte {
			b := append([]byte(nil), valid...)
			b[snapshotHeaderBytes+g.N*30+(g.N/16)*4] |= 0x10
			return b
		}, "padding"},
		{"upper padding fire mask", func() []byte {
			b := append([]byte(nil), valid...)
			offset := snapshotHeaderBytes + g.N*30 + (g.N/16)*4
			binary.LittleEndian.PutUint32(b[offset:], binary.LittleEndian.Uint32(b[offset:])|0x10000)
			return b
		}, "padding"},
		{"invalid touched", func() []byte { b := append([]byte(nil), valid...); b[snapshotHeaderBytes+g.N*29] = 2; return b }, "touched"},
		{"invalid delay source", func() []byte {
			b := append([]byte(nil), valid...)
			binary.LittleEndian.PutUint32(b[snapshotDelayOffset(g.N)+4:], uint32(g.N))
			return b
		}, "source"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := r.snapshotState()
			err := r.Restore(tc.data(), 1)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want substring %q", err, tc.want)
			}
			if !reflect.DeepEqual(before, r.snapshotState()) {
				t.Fatal("failed restore changed reference state")
			}
		})
	}
	t.Run("upper padding full words N32", func(t *testing.T) {
		g32, err := NewGraph(32, make([]uint32, 33), nil, make([]uint8, 32), [Groups]uint32{})
		if err != nil {
			t.Fatal(err)
		}
		r32, err := NewReference(g32)
		if err != nil {
			t.Fatal(err)
		}
		valid32, err := r32.Snapshot(1)
		if err != nil {
			t.Fatal(err)
		}
		bad := append([]byte(nil), valid32...)
		offset := snapshotHeaderBytes + g32.N*30
		binary.LittleEndian.PutUint32(bad[offset:], binary.LittleEndian.Uint32(bad[offset:])|0x10000)
		before := r32.snapshotState()
		err = r32.Restore(bad, 1)
		if err == nil || !strings.Contains(err.Error(), "padding") {
			t.Errorf("error = %v, want padding rejection", err)
		}
		if !reflect.DeepEqual(before, r32.snapshotState()) {
			t.Error("failed full-word padding restore changed reference state")
		}
	})
}

func TestSnapshotRejectsOrdinaryLearningConfiguration(t *testing.T) {
	g := snapshotTestGraph(t)
	r, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	params := LearnParams{KDep: 1}
	t.Run("snapshot", func(t *testing.T) {
		_, err := r.Snapshot(1, params)
		if err == nil || !strings.Contains(err.Error(), "ordinary") || !strings.Contains(err.Error(), "learning configuration") {
			t.Fatalf("Snapshot error = %v, want ordinary learning configuration rejection", err)
		}
	})
	t.Run("restore", func(t *testing.T) {
		data, err := r.Snapshot(1)
		if err != nil {
			t.Fatal(err)
		}
		before := r.snapshotState()
		err = r.Restore(data, 1, params)
		if err == nil || !strings.Contains(err.Error(), "ordinary") || !strings.Contains(err.Error(), "learning configuration") {
			t.Fatalf("Restore error = %v, want ordinary learning configuration rejection", err)
		}
		if !reflect.DeepEqual(before, r.snapshotState()) {
			t.Fatal("failed ordinary learning-configuration restore changed state")
		}
	})
	t.Run("low-level", func(t *testing.T) {
		if _, err := snapshotIdentity(g, 1, params, uint64(g.N)); err == nil || !strings.Contains(err.Error(), "ordinary") || !strings.Contains(err.Error(), "learning configuration") {
			t.Fatalf("identity error = %v, want ordinary learning configuration rejection", err)
		}
		if _, err := encodeSnapshot(g, 1, params, uint64(g.N), r.snapshotState()); err == nil || !strings.Contains(err.Error(), "ordinary") || !strings.Contains(err.Error(), "learning configuration") {
			t.Fatalf("encode error = %v, want ordinary learning configuration rejection", err)
		}
		if _, err := decodeSnapshot(nil, g, 1, params, uint64(g.N)); err == nil || !strings.Contains(err.Error(), "ordinary") || !strings.Contains(err.Error(), "learning configuration") {
			t.Fatalf("decode error = %v, want ordinary learning configuration rejection", err)
		}
	})
}

func TestSnapshotRejectsWrongPlasticIdentityAndWeights(t *testing.T) {
	g := snapshotTestPlasticGraph(t)
	r, err := NewReference(g)
	if err != nil {
		t.Fatal(err)
	}
	params := LearnParams{KDep: 200000, Lam: 655}
	data, err := r.Snapshot(1, params)
	if err != nil {
		t.Fatal(err)
	}
	before := r.snapshotState()
	bad := append([]byte(nil), data...)
	weightOffset := len(bad) - 8
	binary.LittleEndian.PutUint64(bad[weightOffset:], uint64(math.MaxInt32)+1)
	if err := r.Restore(bad, 1, params); err == nil || !strings.Contains(err.Error(), "range") {
		t.Fatalf("out-of-range plastic weight error = %v", err)
	}
	if !reflect.DeepEqual(before, r.snapshotState()) {
		t.Fatal("failed plastic restore changed state")
	}
	badInitial := append([]byte(nil), data...)
	initialOffset := snapshotDelayOffset(g.N) + DelaySteps*4
	binary.LittleEndian.PutUint64(badInitial[initialOffset:], uint64(g.Plastic[0].InitialWeight+1))
	if err := r.Restore(badInitial, 1, params); err == nil || !strings.Contains(err.Error(), "initial") {
		t.Fatalf("wrong plastic initial weight error = %v", err)
	}
	if !reflect.DeepEqual(before, r.snapshotState()) {
		t.Fatal("failed plastic initial-weight restore changed state")
	}
}
